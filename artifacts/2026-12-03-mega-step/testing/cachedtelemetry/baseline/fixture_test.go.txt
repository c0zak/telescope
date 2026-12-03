package acceptance

import (
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	pb "mount-service/gen/mount/v1"
	"wasd/internal/client"
	"wasd/internal/config"
	"wasd/internal/control"
)

// SyntheticMount is a local generated-gRPC peer, never a serial endpoint.
// Calls and barriers observe the actual WASD client/controller across a Unix socket.
type syntheticMount struct {
	pb.UnimplementedMountServer
	mu             sync.Mutex
	epoch          string
	armed          bool
	axes           map[pb.Axis]*pb.AxisState
	leases         map[pb.Axis]*pb.Lease
	calls          []*pb.Mutation
	ops            map[string]*pb.Operation
	fault          string
	tracking       bool
	stale          bool
	unknown        bool
	acquireGate    <-chan struct{}
	acquireEntered chan struct{}
	releaseGate    <-chan struct{}
	releaseEntered chan struct{}
	stopGate       <-chan struct{}
	stopEntered    chan struct{}
	readGate       <-chan struct{}
	readEntered    chan struct{}
	hwm            map[string]uint64
	receipts       map[string]*pb.Operation
	bodies         map[string]*pb.Mutation
	streamNext     int
	streams        map[string]map[int]chan streamItem
	streamCalls    map[string]int
	active, peak   int
}

func newMount() *syntheticMount {
	return &syntheticMount{epoch: "synthetic-epoch-1", axes: map[pb.Axis]*pb.AxisState{pb.Axis_RA: {Axis: pb.Axis_RA, MaxRateMhz: 625000, AccelerationMhzPerS: 250000, Mode: "IDLE"}, pb.Axis_DEC: {Axis: pb.Axis_DEC, MaxRateMhz: 312500, AccelerationMhzPerS: 250000, Mode: "IDLE"}}, leases: map[pb.Axis]*pb.Lease{}, ops: map[string]*pb.Operation{}, hwm: map[string]uint64{}, receipts: map[string]*pb.Operation{}, bodies: map[string]*pb.Mutation{}, streams: map[string]map[int]chan streamItem{}, streamCalls: map[string]int{}}
}
func (m *syntheticMount) GetInfo(context.Context, *pb.Empty) (*pb.InfoResponse, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return &pb.InfoResponse{ServiceInstanceId: m.epoch, Protocol: 1, Simulated: true, Axes: []pb.Axis{pb.Axis_RA, pb.Axis_DEC}, Capabilities: map[string]bool{"rate": true}}, nil
}
func (m *syntheticMount) GetCapabilities(c context.Context, e *pb.Empty) (*pb.InfoResponse, error) {
	return m.GetInfo(c, e)
}
func (m *syntheticMount) GetConfiguration(context.Context, *pb.Empty) (*pb.Configuration, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c := &pb.Configuration{ServiceInstanceId: m.epoch, TrackingRateMhz: 139046}
	for _, a := range []pb.Axis{pb.Axis_RA, pb.Axis_DEC} {
		source := pb.Source_CONFIRMED
		if m.unknown {
			source = pb.Source_SOURCE_UNKNOWN
		}
		c.Axes = append(c.Axes, &pb.AxisConfigurationView{Axis: a, MaxRateMhz: &pb.ObservedInteger{Value: int64(m.axes[a].MaxRateMhz), Source: source, Session: 1}, AccelerationMhzPerS: &pb.ObservedInteger{Value: 250000, Source: source, Session: 1}, StepsPerDegree: 10000, PreliminaryGearing: true})
	}
	return c, nil
}
func (m *syntheticMount) GetStatus(ctx context.Context, _ *pb.Empty) (*pb.StatusResponse, error) {
	m.mu.Lock()
	gate, entered := m.readGate, m.readEntered
	m.mu.Unlock()
	if gate != nil {
		if entered != nil {
			select {
			case entered <- struct{}{}:
			default:
			}
		}
		select {
		case <-gate:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	fault := m.fault
	if fault == "" {
		fault = "NONE"
	}
	s := &pb.StatusResponse{ServiceInstanceId: m.epoch, LinkState: "READY", Session: 1, Armed: m.armed, Linked: true, Fault: fault, Simulated: true, Stale: m.stale, ReceivedAtUnixNano: time.Now().UnixNano(), Tracking: &pb.TrackingState{Intent: m.tracking, ConfiguredRateMhz: 139046}}
	for _, a := range []pb.Axis{pb.Axis_RA, pb.Axis_DEC} {
		st := proto.Clone(m.axes[a]).(*pb.AxisState)
		st.ReceivedAtUnixNano = time.Now().UnixNano()
		s.Axes = append(s.Axes, st)
		if l := m.leases[a]; l != nil {
			s.Leases = append(s.Leases, proto.Clone(l).(*pb.Lease))
		}
	}
	return s, nil
}
func (m *syntheticMount) Execute(ctx context.Context, r *pb.Mutation) (*pb.Operation, error) {
	m.mu.Lock()
	if r.ExpectedServiceInstanceId != m.epoch {
		m.mu.Unlock()
		return nil, status.Error(codes.FailedPrecondition, "SERVICE_INSTANCE_CHANGED")
	}
	key := fmt.Sprintf("%s/%d", r.ClientInstanceId, r.ClientRequestId)
	if old := m.receipts[key]; old != nil {
		if !proto.Equal(m.bodies[key], r) {
			m.mu.Unlock()
			return nil, status.Error(codes.AlreadyExists, "CONFLICT")
		}
		out := proto.Clone(old).(*pb.Operation)
		m.mu.Unlock()
		return out, nil
	}
	if r.ClientRequestId <= m.hwm[r.ClientInstanceId] {
		m.mu.Unlock()
		return nil, status.Error(codes.OutOfRange, "STALE")
	}
	m.hwm[r.ClientInstanceId] = r.ClientRequestId
	m.active++
	if m.active > m.peak {
		m.peak = m.active
	}
	m.calls = append(m.calls, proto.Clone(r).(*pb.Mutation))
	id := fmt.Sprintf("op-%d", len(m.calls))
	op := &pb.Operation{Id: id, ServiceInstanceId: m.epoch, Action: r.Action, Axis: r.Axis, ClientInstanceId: r.ClientInstanceId, ClientRequestId: r.ClientRequestId, State: pb.OperationState_COMPLETED}
	gate := m.acquireGate
	entered := m.acquireEntered
	if r.Action == pb.Action_RELEASE_LEASE {
		gate = m.releaseGate
		entered = m.releaseEntered
	}
	if r.Action == pb.Action_STOP_MOUNT {
		gate = m.stopGate
		entered = m.stopEntered
	}
	switch r.Action {
	case pb.Action_ARM:
		m.armed = true
	case pb.Action_DISARM:
		m.armed = false
	case pb.Action_ENABLE_AXIS:
		m.axes[r.Axis].Enabled = true
	case pb.Action_START_TRACKING:
		m.tracking = true
		m.axes[pb.Axis_RA].BaseMhz = 139046
	case pb.Action_STOP_TRACKING:
		delete(m.leases, pb.Axis_RA)
		m.tracking = false
		m.axes[pb.Axis_RA].BaseMhz = 0
	case pb.Action_ACQUIRE_LEASE:
		if !m.armed || !m.axes[r.Axis].Enabled {
			op.State = pb.OperationState_FAILED
			op.ErrorCode = "NOT_READY"
		} else {
			l := &pb.Lease{Axis: r.Axis, Token: fmt.Sprintf("token-%d", len(m.calls)), Generation: uint64(len(m.calls)), OwnerClientInstanceId: r.ClientInstanceId, ExpiresAtUnixNano: time.Now().Add(2 * time.Second).UnixNano()}
			m.leases[r.Axis] = l
			op.Lease = proto.Clone(l).(*pb.Lease)
		}
	case pb.Action_RENEW_LEASE:
		op.Lease = m.leases[r.Axis]
	case pb.Action_RELEASE_LEASE:
		if l := m.leases[r.Axis]; l == nil || l.Token != r.LeaseToken || l.Generation != r.LeaseGeneration || l.OwnerClientInstanceId != r.ClientInstanceId {
			op.State = pb.OperationState_FAILED
			op.ErrorCode = "REJECTED"
			op.Message = "manual lease is missing, expired, or belongs to another client/generation"
			break
		}
		delete(m.leases, r.Axis)
		m.axes[r.Axis].BaseMhz = 0
		if r.Axis == pb.Axis_RA && m.tracking {
			m.axes[r.Axis].BaseMhz = 139046
		}
	case pb.Action_SET_RATE:
		if l := m.leases[r.Axis]; l == nil || l.Token != r.LeaseToken {
			op.State = pb.OperationState_FAILED
			op.ErrorCode = "LEASE"
		} else {
			m.axes[r.Axis].BaseMhz = r.RateMhz
		}
	case pb.Action_STOP_AXIS:
		m.axes[r.Axis].BaseMhz = 0
		if r.Axis == pb.Axis_RA {
			m.tracking = false
		}
	case pb.Action_STOP_MOUNT, pb.Action_STOP_ALL, pb.Action_EMERGENCY_STOP:
		m.tracking = false
		for _, a := range m.axes {
			a.BaseMhz = 0
		}
		clear(m.leases)
	}
	m.ops[id] = proto.Clone(op).(*pb.Operation)
	m.receipts[key] = proto.Clone(op).(*pb.Operation)
	m.bodies[key] = proto.Clone(r).(*pb.Mutation)
	m.mu.Unlock()
	defer func() { m.mu.Lock(); m.active--; m.mu.Unlock() }()
	if (r.Action == pb.Action_ACQUIRE_LEASE || r.Action == pb.Action_RELEASE_LEASE || r.Action == pb.Action_STOP_MOUNT) && gate != nil {
		if entered != nil {
			select {
			case entered <- struct{}{}:
			default:
			}
		}
		select {
		case <-gate:
		case <-time.After(3 * time.Second):
			return nil, status.Error(codes.DeadlineExceeded, "fixture acquire barrier")
		}
	}
	return proto.Clone(op).(*pb.Operation), nil
}
func (m *syntheticMount) GetOperation(_ context.Context, r *pb.OperationRequest) (*pb.Operation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if o := m.ops[r.OperationId]; o != nil {
		return proto.Clone(o).(*pb.Operation), nil
	}
	return nil, status.Error(codes.NotFound, "operation")
}
func (m *syntheticMount) WaitOperation(c context.Context, r *pb.OperationRequest) (*pb.Operation, error) {
	return m.GetOperation(c, r)
}
func (m *syntheticMount) audit() []*pb.Mutation {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]*pb.Mutation, len(m.calls))
	for i, c := range m.calls {
		out[i] = proto.Clone(c).(*pb.Mutation)
	}
	return out
}
func (m *syntheticMount) count(a pb.Action, axis pb.Axis) int {
	n := 0
	for _, c := range m.audit() {
		if c.Action == a && (axis == pb.Axis_AXIS_UNSPECIFIED || c.Axis == axis) {
			n++
		}
	}
	return n
}

type fixture struct {
	t *testing.T
	c *control.Controller
	m *syntheticMount
}

func setup(t *testing.T) *fixture { return setupWith(t, nil, nil) }
func setupWith(t *testing.T, configure func(*config.Config), wrap func(client.Transport) client.Transport) *fixture {
	t.Helper()
	dir, err := os.MkdirTemp("", "wasd-acceptance-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	socket := filepath.Join(dir, "mount.sock")
	l, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Chmod(socket, 0600); err != nil {
		t.Fatal(err)
	}
	m := newMount()
	srv := grpc.NewServer()
	pb.RegisterMountServer(srv, m)
	go srv.Serve(l)
	t.Cleanup(srv.Stop)
	cfg := config.Default()
	cfg.Socket = socket
	cfg.IdentityFile = filepath.Join(dir, "identity.json")
	cfg.PollIntervalMS = 50
	cfg.RPCDeadlineMS = 500
	cfg.RenewEveryMS = 100
	cfg.LeaseTTLMS = 1000
	cfg.StaleAfterMS = 1000
	if configure != nil {
		configure(&cfg)
	}
	transport, err := client.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	var tr client.Transport = transport
	if wrap != nil {
		tr = wrap(tr)
	}
	c := control.New(tr, cfg)
	c.SetFocused(true) // Synthetic focus event; real Ubuntu focus delivery is a separate gate.
	ctx, cancel := context.WithCancel(context.Background())
	if err = c.Start(ctx); err != nil {
		cancel()
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close(); cancel() })
	f := &fixture{t, c, m}
	t.Cleanup(func() {
		seen := map[string]*pb.Mutation{}
		clientID := ""
		for _, r := range m.audit() {
			if r.ClientInstanceId == "" || r.ClientRequestId == 0 || r.ExpectedServiceInstanceId == "" {
				t.Errorf("unidentified mutation: %v", r)
			}
			if clientID == "" {
				clientID = strings.Split(r.ClientInstanceId, "/")[0]
			}
			if clientID != strings.Split(r.ClientInstanceId, "/")[0] {
				t.Errorf("client identity changed in one runtime")
			}
			if old := seen[fmt.Sprintf("%s/%d", r.ClientInstanceId, r.ClientRequestId)]; old != nil && !proto.Equal(old, r) {
				t.Errorf("request counter reused for changed body: %d", r.ClientRequestId)
			}
			seen[fmt.Sprintf("%s/%d", r.ClientInstanceId, r.ClientRequestId)] = r
			switch r.Action {
			case pb.Action_SET_AXIS_CONFIGURATION, pb.Action_SET_HEARTBEAT, pb.Action_SET_TELEMETRY, pb.Action_SET_POSITION:
				t.Errorf("WASD changed hardware configuration: %v", r)
			}
		}
	})
	f.until("trusted initial status", func() bool { return c.Snapshot().Trusted })
	if wrap == nil {
		f.until("both subscription initial connections", func() bool {
			m.mu.Lock()
			defer m.mu.Unlock()
			return m.streamCalls["telemetry"] > 0 && m.streamCalls["events"] > 0
		})
		time.Sleep(30 * time.Millisecond)
	}
	return f
}
func (f *fixture) until(label string, p func() bool) {
	f.t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if p() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	f.t.Fatalf("timeout %s: %+v audit=%v", label, f.c.Snapshot(), f.m.audit())
}
func (f *fixture) manual() {
	f.t.Helper()
	f.c.Arm()
	f.until("explicit ARM", func() bool { return f.c.Snapshot().Service != nil && f.c.Snapshot().Service.Armed })
	f.c.AllowManual(pb.Axis_RA, pb.Axis_DEC)
	f.until("manual readiness", func() bool { return f.c.Snapshot().ManualAllowed && !f.c.Snapshot().Preparing })
}
func (f *fixture) sent(axis pb.Axis, rate int64) {
	f.t.Helper()
	f.until(fmt.Sprintf("axis %s rate %d", axis, rate), func() bool {
		for _, c := range f.m.audit() {
			if c.Action == pb.Action_SET_RATE && c.Axis == axis && c.RateMhz == rate {
				return true
			}
		}
		return false
	})
}
