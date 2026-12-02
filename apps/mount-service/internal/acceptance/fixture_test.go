package acceptance_test

// These acceptance fixtures use the production controller and gRPC server over
// a real private AF_UNIX socket. The adapter below is explicitly synthetic; no
// physical serial device, SSH endpoint, reset line or motor is opened.
import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/proto"
	pb "mount-service/gen/mount/v1"
	"mount-service/internal/config"
	"mount-service/internal/control"
	"mount-service/internal/device"
	"mount-service/internal/service"
)

type wireRecord struct {
	Session, Request uint32
	Command          device.Command
	At               time.Time
}
type sendGate struct {
	kind                    device.Kind
	axis                    device.Axis
	afterAdmission          bool
	entered                 chan wireRecord
	release                 chan struct{}
	cancelled               chan struct{}
	releaseOnce, cancelOnce sync.Once
}

func (g *sendGate) unblock() { g.releaseOnce.Do(func() { close(g.release) }) }
func (g *sendGate) wait(ctx context.Context, done <-chan struct{}) error {
	cancel := ctx.Done()
	for {
		select {
		case <-g.release:
			return nil
		case <-done:
			return context.Canceled
		case <-cancel:
			g.cancelOnce.Do(func() { close(g.cancelled) })
			if !g.afterAdmission {
				return ctx.Err()
			}
			// Detect accidental propagation of an RPC context after MCU admission,
			// without inventing a serial failure or stopping an accepted operation.
			cancel = nil
		}
	}
}

type fakeAdapter struct {
	mu            sync.Mutex
	snap          device.Snapshot
	events        chan device.Event
	done          chan struct{}
	slot          chan struct{}
	gates         []*sendGate
	allGates      []*sendGate
	uncertainKind device.Kind
	uncertainAxis device.Axis
	records       []wireRecord
	active        map[uint32]device.Command
	enabledAt     map[device.Axis]time.Time
	next          uint32
	boundaryKnown bool
	slowRates     bool
	closeOnce     sync.Once
	wg            sync.WaitGroup
	heartbeats    atomic.Uint64
}

func newFake() *fakeAdapter {
	now := time.Now()
	f := &fakeAdapter{events: make(chan device.Event, 128), done: make(chan struct{}), slot: make(chan struct{}, 1), active: make(map[uint32]device.Command), enabledAt: make(map[device.Axis]time.Time), boundaryKnown: true, slowRates: true}
	f.snap = device.Snapshot{State: device.Ready, Session: 17, Identity: device.Identity{Firmware: "SIMULATED acceptance adapter", Protocol: 1, Board: "SIMULATED UNO", Simulated: true, Axes: []device.Axis{device.RA, device.DEC}, Capabilities: map[string]bool{"rate": true, "move": true, "pulse": true, "focus": false, "heaters": false}}, System: device.SystemStatus{Linked: true, Fault: "NONE", Outputs: 36, HeartbeatMS: 1000, ReceivedAt: now}, Axes: map[device.Axis]device.AxisStatus{device.RA: {Axis: device.RA, Mode: "IDLE", MaxRate: 625000, Acceleration: 250000, ReceivedAt: now}, device.DEC: {Axis: device.DEC, Mode: "IDLE", MaxRate: 312500, Acceleration: 250000, ReceivedAt: now}}, Bounds: map[device.Axis]device.Bounds{}, LastHeartbeat: now, UpdatedAt: now}
	return f
}
func (f *fakeAdapter) cloneLocked() device.Snapshot {
	s := f.snap
	s.Axes = make(map[device.Axis]device.AxisStatus, len(f.snap.Axes))
	for k, v := range f.snap.Axes {
		s.Axes[k] = v
	}
	s.Bounds = make(map[device.Axis]device.Bounds, len(f.snap.Bounds))
	for k, v := range f.snap.Bounds {
		s.Bounds[k] = v
	}
	s.Identity.Axes = append([]device.Axis(nil), f.snap.Identity.Axes...)
	s.Identity.Capabilities = make(map[string]bool, len(f.snap.Identity.Capabilities))
	for k, v := range f.snap.Identity.Capabilities {
		s.Identity.Capabilities[k] = v
	}
	return s
}
func (f *fakeAdapter) Snapshot() device.Snapshot {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.cloneLocked()
}
func (f *fakeAdapter) Events() <-chan device.Event { return f.events }
func (f *fakeAdapter) Start(ctx context.Context) error {
	f.wg.Add(1)
	go func() {
		defer f.wg.Done()
		ticker := time.NewTicker(20 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-f.done:
				return
			case now := <-ticker.C:
				f.heartbeats.Add(1)
				f.mu.Lock()
				f.snap.LastHeartbeat = now
				s := f.cloneLocked()
				f.mu.Unlock()
				f.emit(device.Event{Kind: device.EventState, Session: s.Session, At: now, Snapshot: s}, false)
			}
		}
	}()
	return nil
}
func (f *fakeAdapter) Close() error {
	f.closeOnce.Do(func() { close(f.done) })
	f.wg.Wait()
	return nil
}
func (f *fakeAdapter) gate(kind device.Kind, axis device.Axis, after bool) *sendGate {
	g := &sendGate{kind: kind, axis: axis, afterAdmission: after, entered: make(chan wireRecord, 1), release: make(chan struct{}), cancelled: make(chan struct{})}
	f.mu.Lock()
	f.gates = append(f.gates, g)
	f.allGates = append(f.allGates, g)
	f.mu.Unlock()
	return g
}
func (f *fakeAdapter) releaseGates() {
	f.mu.Lock()
	g := append([]*sendGate(nil), f.allGates...)
	f.mu.Unlock()
	for _, v := range g {
		v.unblock()
	}
}
func (f *fakeAdapter) wire() []wireRecord {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]wireRecord(nil), f.records...)
}
func safeKind(k device.Kind) bool {
	return k == device.Stop || k == device.Disarm || k == device.Estop || k == device.Status || k == device.AxisStatusQuery || k == device.Info || k == device.Caps
}
func (f *fakeAdapter) Send(ctx context.Context, cmd device.Command) (device.Admission, error) {
	select {
	case f.slot <- struct{}{}:
		defer func() { <-f.slot }()
	case <-ctx.Done():
		return device.Admission{}, ctx.Err()
	case <-f.done:
		return device.Admission{}, context.Canceled
	}
	f.mu.Lock()
	var gate *sendGate
	for i, g := range f.gates {
		if g.kind == cmd.Kind && (g.axis == "" || g.axis == cmd.Axis) {
			gate = g
			f.gates = append(f.gates[:i], f.gates[i+1:]...)
			break
		}
	}
	f.mu.Unlock()
	if gate != nil && !gate.afterAdmission {
		gate.entered <- wireRecord{Command: cmd}
		if err := gate.wait(ctx, f.done); err != nil {
			return device.Admission{}, err
		}
	}
	f.mu.Lock()
	if f.snap.State != device.Ready && (!f.boundaryKnown || !safeKind(cmd.Kind)) {
		f.mu.Unlock()
		return device.Admission{}, device.ErrUncertain
	}
	if err := ctx.Err(); err != nil {
		f.mu.Unlock()
		return device.Admission{}, err
	}
	f.next++
	record := wireRecord{Session: f.snap.Session, Request: f.next, Command: cmd, At: time.Now()}
	f.records = append(f.records, record)
	if f.uncertainKind == cmd.Kind && (f.uncertainAxis == "" || f.uncertainAxis == cmd.Axis) {
		f.uncertainKind = ""
		f.snap.State = device.Uncertain
		f.boundaryKnown = false
		f.snap.LastError = "SIMULATED partial write; parser boundary UNKNOWN"
		snapshot := f.cloneLocked()
		f.mu.Unlock()
		f.emit(device.Event{Kind: device.EventUncertain, Session: snapshot.Session, Snapshot: snapshot, At: time.Now()}, true)
		return device.Admission{Session: record.Session, Request: record.Request}, device.ErrUncertain
	}
	events, running, err := f.applyLocked(record)
	admission := device.Admission{Session: record.Session, Request: record.Request, Running: running, Reply: device.Event{Kind: device.EventDone, Session: record.Session, Request: record.Request, At: time.Now()}}
	f.mu.Unlock()
	if gate != nil && gate.afterAdmission {
		gate.entered <- record
		if e := gate.wait(ctx, f.done); e != nil {
			return admission, e
		}
	}
	for _, e := range events {
		f.emit(e, true)
	}
	f.emit(device.Event{Kind: device.EventState, Session: record.Session, At: time.Now(), Snapshot: f.Snapshot()}, false)
	return admission, err
}
func (f *fakeAdapter) applyLocked(r wireRecord) ([]device.Event, bool, error) {
	c := r.Command
	now := time.Now()
	var events []device.Event
	axis := f.snap.Axes[c.Axis]
	cancel := func(a device.Axis) {
		for id, cmd := range f.active {
			if a == "" || cmd.Axis == a {
				delete(f.active, id)
				events = append(events, device.Event{Kind: device.EventCancelled, Session: r.Session, Request: id, At: now})
			}
		}
	}
	stop := func(a device.Axis, disable bool) {
		v := f.snap.Axes[a]
		v.Mode = "IDLE"
		v.Base = 0
		v.Correction = 0
		v.Rate = 0
		v.Remaining = 0
		v.PulseMS = 0
		if disable {
			v.Enabled = false
		}
		v.ReceivedAt = now
		f.snap.Axes[a] = v
		cancel(a)
	}
	switch c.Kind {
	case device.Arm:
		if f.snap.State != device.Ready || f.snap.System.Fault != "NONE" {
			return nil, false, errors.New("FAULT")
		}
		f.snap.System.Armed = true
	case device.Disarm:
		f.snap.System.Armed = false
		stop(device.RA, true)
		stop(device.DEC, true)
	case device.Estop:
		f.snap.System.Armed = false
		f.snap.System.Fault = "ESTOP"
		stop(device.RA, true)
		stop(device.DEC, true)
	case device.ClearFault:
		if f.snap.System.Armed {
			return nil, false, errors.New("BUSY")
		}
		f.snap.System.Fault = "NONE"
	case device.Enable:
		if !f.snap.System.Armed {
			return nil, false, errors.New("NOT_ARMED")
		}
		axis.Enabled = true
		axis.ReceivedAt = now
		f.snap.Axes[c.Axis] = axis
		f.enabledAt[c.Axis] = now
	case device.Disable:
		stop(c.Axis, true)
	case device.Stop:
		if c.Scope == device.ScopeMount || c.Scope == device.ScopeAll {
			stop(device.RA, false)
			stop(device.DEC, false)
		} else {
			stop(c.Axis, false)
		}
	case device.Rate:
		if !f.snap.System.Armed {
			return nil, false, errors.New("NOT_ARMED")
		}
		if !axis.Enabled {
			return nil, false, errors.New("DISABLED")
		}
		if axis.Mode == "MOVE" {
			return nil, false, errors.New("BUSY")
		}
		axis.Base = c.Rate
		axis.Mode = "RATE"
		if !f.slowRates {
			axis.Rate = c.Rate
		}
		axis.ReceivedAt = now
		f.snap.Axes[c.Axis] = axis
	case device.Move, device.MoveTo, device.Pulse:
		if !f.snap.System.Armed {
			return nil, false, errors.New("NOT_ARMED")
		}
		if !axis.Enabled {
			return nil, false, errors.New("DISABLED")
		}
		if axis.Mode == "MOVE" || axis.PulseMS != 0 {
			return nil, false, errors.New("BUSY")
		}
		if c.Kind == device.Pulse {
			if time.Since(f.enabledAt[c.Axis]) < 2048*time.Microsecond {
				return nil, false, errors.New("NOT_READY")
			}
			axis.Correction = c.Rate
			axis.PulseMS = c.DurationMS
			axis.Mode = "RATE"
		} else {
			axis.Mode = "MOVE"
			axis.Target = axis.Position + c.Delta
			if c.Kind == device.MoveTo {
				axis.Target = c.Position
			}
			delta := axis.Target - axis.Position
			if delta < 0 {
				delta = -delta
			}
			axis.Remaining = uint64(delta)
		}
		axis.ReceivedAt = now
		f.snap.Axes[c.Axis] = axis
		f.active[r.Request] = c
		return nil, true, nil
	case device.Zero:
		axis.Position = c.Position
		axis.ReceivedAt = now
		f.snap.Axes[c.Axis] = axis
	case device.SetHeartbeat:
		f.snap.System.HeartbeatMS = c.Value
	case device.SetTelemetry:
		f.snap.TelemetryMS = c.Value
	case device.SetMaxRate:
		axis.MaxRate = c.Value
		axis.ReceivedAt = now
		f.snap.Axes[c.Axis] = axis
	case device.SetAcceleration:
		axis.Acceleration = c.Value
		axis.ReceivedAt = now
		f.snap.Axes[c.Axis] = axis
	case device.SetLimits:
		axis.LimitsEnabled = c.LimitsEnabled
		f.snap.Axes[c.Axis] = axis
		f.snap.Bounds[c.Axis] = device.Bounds{Enabled: c.LimitsEnabled, LowHighKnown: true, Low: c.Low, High: c.High, Source: "CONFIRMED", ConfirmedAt: now}
	}
	f.snap.System.Outputs = 0
	for a, v := range f.snap.Axes {
		if !v.Enabled {
			if a == device.RA {
				f.snap.System.Outputs |= 4
			} else {
				f.snap.System.Outputs |= 32
			}
		}
	}
	f.snap.System.ReceivedAt = now
	f.snap.UpdatedAt = now
	return events, false, nil
}
func (f *fakeAdapter) emit(e device.Event, critical bool) {
	if critical {
		select {
		case f.events <- e:
		case <-f.done:
		}
	} else {
		select {
		case f.events <- e:
		default:
		}
	}
}
func (f *fakeAdapter) complete(session, request uint32) {
	f.mu.Lock()
	c, ok := f.active[request]
	if ok && session == f.snap.Session {
		delete(f.active, request)
		a := f.snap.Axes[c.Axis]
		if c.Kind == device.Move || c.Kind == device.MoveTo {
			a.Position = a.Target
			a.Remaining = 0
			a.Mode = "IDLE"
		} else {
			a.Correction = 0
			a.PulseMS = 0
			a.Rate = a.Base
			if a.Base == 0 {
				a.Mode = "IDLE"
			}
		}
		a.ReceivedAt = time.Now()
		f.snap.Axes[c.Axis] = a
	}
	s := f.cloneLocked()
	f.mu.Unlock()
	f.emit(device.Event{Kind: device.EventDone, Session: session, Request: request, At: time.Now(), Snapshot: s}, true)
}
func (f *fakeAdapter) uncertainNext(kind device.Kind, axis device.Axis) {
	f.mu.Lock()
	f.uncertainKind = kind
	f.uncertainAxis = axis
	f.mu.Unlock()
}
func (f *fakeAdapter) state(change func(*device.Snapshot), kind device.EventKind) {
	f.mu.Lock()
	change(&f.snap)
	f.snap.UpdatedAt = time.Now()
	s := f.cloneLocked()
	f.mu.Unlock()
	f.emit(device.Event{Kind: kind, Session: s.Session, At: time.Now(), Snapshot: s}, true)
}

// A dropped reply is injected only after the actual server handler completed.
// This models RPC response loss without inventing a second serial admission.
type replyDropper struct {
	client   string
	request  uint64
	used     atomic.Bool
	accepted chan *pb.Operation
}

func (d *replyDropper) intercept(ctx context.Context, req any, _ *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
	r, err := next(ctx, req)
	m, ok := req.(*pb.Mutation)
	if err == nil && ok && m.ClientInstanceId == d.client && m.ClientRequestId == d.request && d.used.CompareAndSwap(false, true) {
		d.accepted <- proto.Clone(r.(*pb.Operation)).(*pb.Operation)
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return r, err
}

type fixture struct {
	asyncMu       sync.Mutex
	asyncCalls    map[string]chan rpcResult
	t             *testing.T
	fake          *fakeAdapter
	controller    *control.Controller
	server        *grpc.Server
	listener      net.Listener
	conn          *grpc.ClientConn
	client        pb.MountClient
	socket, epoch string
	next          uint64
	nextMu        sync.Mutex
	closed        bool
}

func newFixture(t *testing.T, cfg config.Config, f *fakeAdapter, drop *replyDropper) *fixture {
	t.Helper()
	if f == nil {
		f = newFake()
	}
	return newAdapterFixture(t, cfg, f, f, drop)
}
func newAdapterFixture(t *testing.T, cfg config.Config, a device.Adapter, f *fakeAdapter, drop *replyDropper) *fixture {
	t.Helper()
	c := control.New(a, cfg)
	ctx, cancel := context.WithCancel(context.Background())
	if err := c.Start(ctx); err != nil {
		cancel()
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp("", "ms-accept-")
	if err != nil {
		t.Fatal(err)
	}
	socket := filepath.Join(dir, "mount.sock")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	var options []grpc.ServerOption
	if drop != nil {
		options = append(options, grpc.UnaryInterceptor(drop.intercept))
	}
	server := grpc.NewServer(options...)
	pb.RegisterMountServer(server, service.NewServer(c))
	go func() { _ = server.Serve(listener) }()
	conn, client := dialUnix(t, socket)
	callCtx, ccancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer ccancel()
	info, err := client.GetInfo(callCtx, &pb.Empty{})
	if err != nil {
		t.Fatal(err)
	}
	fixture := &fixture{t: t, fake: f, controller: c, server: server, listener: listener, conn: conn, client: client, socket: socket, epoch: info.ServiceInstanceId, asyncCalls: make(map[string]chan rpcResult)}
	t.Cleanup(func() {
		if f != nil {
			f.releaseGates()
		}
		conn.Close()
		server.Stop()
		listener.Close()
		_ = c.Close()
		cancel()
		os.RemoveAll(dir)
	})
	return fixture
}
func dialUnix(t *testing.T, path string) (*grpc.ClientConn, pb.MountClient) {
	t.Helper()
	conn, err := grpc.NewClient("passthrough:///synthetic-acceptance", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", path)
	}))
	if err != nil {
		t.Fatal(err)
	}
	return conn, pb.NewMountClient(conn)
}
func (f *fixture) mutation(action pb.Action, axis pb.Axis) *pb.Mutation {
	f.nextMu.Lock()
	f.next++
	id := f.next
	f.nextMu.Unlock()
	return &pb.Mutation{ExpectedServiceInstanceId: f.epoch, ClientInstanceId: "acceptance-client", ClientRequestId: id, Action: action, Axis: axis}
}
func (f *fixture) execute(r *pb.Mutation) *pb.Operation {
	f.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	o, err := f.client.Execute(ctx, r)
	if err != nil {
		f.t.Fatal(err)
	}
	return o
}
func (f *fixture) success(r *pb.Mutation) *pb.Operation {
	f.t.Helper()
	o := f.execute(r)
	if o.State == pb.OperationState_FAILED || o.State == pb.OperationState_UNKNOWN || o.State == pb.OperationState_CANCELLED {
		f.t.Fatalf("unexpected operation state %s: %s %s", o.State, o.ErrorCode, o.Message)
	}
	return o
}
func (f *fixture) status() *pb.StatusResponse {
	f.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	s, err := f.client.GetStatus(ctx, &pb.Empty{})
	if err != nil {
		f.t.Fatal(err)
	}
	return s
}
func (f *fixture) operation(id string) *pb.Operation {
	f.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	o, err := f.client.GetOperation(ctx, &pb.OperationRequest{ServiceInstanceId: f.epoch, OperationId: id})
	if err != nil {
		f.t.Fatal(err)
	}
	return o
}
func (f *fixture) wait(label string, p func() bool) {
	f.t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if p() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	f.t.Fatal("timeout: " + label)
}
func (f *fixture) arm() { f.success(f.mutation(pb.Action_ARM, pb.Axis_AXIS_UNSPECIFIED)) }
func count(records []wireRecord, kind device.Kind, axis device.Axis) int {
	n := 0
	for _, r := range records {
		if r.Command.Kind == kind && (axis == "" || r.Command.Axis == axis) {
			n++
		}
	}
	return n
}
func codeContains(o *pb.Operation, s string) bool {
	return strings.Contains(o.ErrorCode, s) || strings.Contains(o.Message, s)
}
func expectNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

var _ device.Adapter = (*fakeAdapter)(nil)
