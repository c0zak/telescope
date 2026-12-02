package acceptance_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	pb "mount-service/gen/mount/v1"
	"mount-service/internal/config"
	"mount-service/internal/device"
	serialadapter "mount-service/internal/serial"
)

// Audits typed commands at the actual serial actor boundary. The wrapped
// simulator has no real TTY fallback; GPIO/timing proof belongs to AVR tests.
type focusAuditAdapter struct {
	device.Adapter
	mu       sync.Mutex
	commands []device.Command
}

func (a *focusAuditAdapter) Send(ctx context.Context, c device.Command) (device.Admission, error) {
	a.mu.Lock()
	a.commands = append(a.commands, c)
	a.mu.Unlock()
	return a.Adapter.Send(ctx, c)
}
func (a *focusAuditAdapter) count(kind device.Kind, axis device.Axis) int {
	a.mu.Lock()
	defer a.mu.Unlock()
	n := 0
	for _, c := range a.commands {
		if c.Kind == kind && (axis == "" || c.Axis == axis) {
			n++
		}
	}
	return n
}
func newFocusFixture(t *testing.T, legacy bool, drop *replyDropper) (*fixture, *focusAuditAdapter) {
	t.Helper()
	var d device.Adapter
	if legacy {
		d = serialadapter.NewLegacySimulator()
	} else {
		d = serialadapter.NewSimulator()
	}
	a := &focusAuditAdapter{Adapter: d}
	return newAdapterFixture(t, config.Default(), a, nil, drop), a
}
func focusEventually(t *testing.T, label string, p func() bool) {
	t.Helper()
	end := time.Now().Add(5 * time.Second)
	for time.Now().Before(end) {
		if p() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("timeout: " + label)
}
func focusState(f *fixture) *pb.AxisState {
	f.t.Helper()
	for _, s := range f.status().Axes {
		if s.Axis == pb.Axis_FOCUS {
			return s
		}
	}
	f.t.Fatal("FOCUS status missing from new simulator profile")
	return nil
}
func focusRefresh(t *testing.T, a *focusAuditAdapter) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, err := a.Send(ctx, device.Command{Kind: device.AxisStatusQuery, Axis: device.FOCUS}); err != nil {
		t.Fatal(err)
	}
}
func focusLease(f *fixture, client string, id uint64, ttl uint32) *pb.Lease {
	f.t.Helper()
	r := f.mutation(pb.Action_ACQUIRE_LEASE, pb.Axis_FOCUS)
	if client != "" {
		r.ClientInstanceId = client
		r.ClientRequestId = id
	}
	r.LeaseTtlMs = ttl
	o := f.success(r)
	if o.Lease == nil {
		f.t.Fatal("Focus lease missing")
	}
	return o.Lease
}
func focusMutation(f *fixture, l *pb.Lease, action pb.Action) *pb.Mutation {
	r := f.mutation(action, pb.Axis_FOCUS)
	r.ClientInstanceId = l.OwnerClientInstanceId
	r.LeaseToken = l.Token
	r.LeaseGeneration = l.Generation
	return r
}
func focusDone(f *fixture, o *pb.Operation) {
	f.t.Helper()
	focusEventually(f.t, "Focus finite completion", func() bool {
		now := f.operation(o.Id)
		if now.State == pb.OperationState_FAILED || now.State == pb.OperationState_UNKNOWN || now.State == pb.OperationState_CANCELLED {
			f.t.Fatalf("unexpected finite result %v", now)
		}
		return now.State == pb.OperationState_COMPLETED
	})
}
func focusEnable(f *fixture) { f.arm(); f.success(f.mutation(pb.Action_ENABLE_AXIS, pb.Axis_FOCUS)) }

func TestLegacyFirmwareFocusUnavailableKeepsMountWorking(t *testing.T) {
	f, a := newFocusFixture(t, true, nil)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	info, err := f.client.GetInfo(ctx, &pb.Empty{})
	expectNoError(t, err)
	if info.Capabilities["focus"] || info.Firmware != "1.0.0" {
		t.Fatalf("legacy profile identity: %v", info)
	}
	f.arm()
	f.success(f.mutation(pb.Action_START_TRACKING, pb.Axis_AXIS_UNSPECIFIED))
	focusEventually(t, "legacy tracking intent", func() bool { return f.status().Tracking.GetIntent() })
	bad := f.execute(f.mutation(pb.Action_ENABLE_AXIS, pb.Axis_FOCUS))
	if bad.State != pb.OperationState_FAILED || !codeContains(bad, "UNSUPPORTED") {
		t.Fatalf("legacy Focus should be unavailable: %v", bad)
	}
	if a.count(device.Enable, device.FOCUS) != 0 || a.count(device.Move, device.FOCUS) != 0 {
		t.Fatal("legacy profile received unsupported Focus actuator command")
	}
	if !f.status().Tracking.GetIntent() {
		t.Fatal("Focus rejection stopped legacy RA tracking")
	}
	for _, s := range f.status().Axes {
		if s.Axis == pb.Axis_FOCUS {
			t.Fatal("legacy profile fabricated Focus state")
		}
	}
}

func TestFocusFiniteReplyLossDedupAndAutoOffDoNotReenergize(t *testing.T) {
	drop := &replyDropper{client: "focus-lost-reply", request: 101, accepted: make(chan *pb.Operation, 1)}
	f, a := newFocusFixture(t, false, drop)
	focusEnable(f)
	l := focusLease(f, "focus-lost-reply", 100, 10000)
	req := &pb.Mutation{ExpectedServiceInstanceId: f.epoch, ClientInstanceId: l.OwnerClientInstanceId, ClientRequestId: 101, Action: pb.Action_MOVE_RELATIVE, Axis: pb.Axis_FOCUS, LeaseToken: l.Token, LeaseGeneration: l.Generation, RateMhz: 100000, DeltaSteps: 10}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
	_, err := f.client.Execute(ctx, req)
	cancel()
	if status.Code(err) != codes.DeadlineExceeded {
		t.Fatalf("lost-reply result %v", err)
	}
	accepted := <-drop.accepted
	retry := f.execute(proto.Clone(req).(*pb.Mutation))
	if retry.Id != accepted.Id || retry.WireRequest != accepted.WireRequest || retry.WireSession != accepted.WireSession {
		t.Fatal("Focus retry changed operation or serial identity")
	}
	focusDone(f, retry)
	focusEventually(t, "auto-off preserves logical enabled and exact counter", func() bool {
		focusRefresh(t, a)
		s := focusState(f)
		return s.Enabled && !s.Energized && s.PositionSteps == 10
	})
	before := focusState(f)
	for i := 0; i < 3; i++ {
		again := f.execute(proto.Clone(req).(*pb.Mutation))
		if again.Id != accepted.Id || again.State != pb.OperationState_COMPLETED {
			t.Fatalf("completed retry not current: %v", again)
		}
		focusRefresh(t, a)
	}
	after := focusState(f)
	if after.Energized || after.PositionSteps != before.PositionSteps || after.Phase != before.Phase || a.count(device.Move, device.FOCUS) != 1 {
		t.Fatal("queries/duplicate finite reenergized, moved, or produced another serial Move")
	}
	changed := proto.Clone(req).(*pb.Mutation)
	changed.DeltaSteps = 11
	ctx2, cancel2 := context.WithTimeout(context.Background(), time.Second)
	defer cancel2()
	_, err = f.client.Execute(ctx2, changed)
	if status.Code(err) != codes.AlreadyExists {
		t.Fatalf("changed Focus body not CONFLICT: %v", err)
	}
	if f.status().LinkState == string(device.Uncertain) {
		t.Fatal("lost RPC response alone made serial uncertain")
	}
}

func TestFocusReferenceBoundAndAuthorizedConfiguration(t *testing.T) {
	f, a := newFocusFixture(t, false, nil)
	zero := f.mutation(pb.Action_SET_POSITION, pb.Axis_FOCUS)
	zero.PositionSteps = 0
	f.success(zero)
	focusEnable(f)
	l := focusLease(f, "", 0, 10000)
	focusRefresh(t, a)
	s := focusState(f)
	if !s.PositionReferenced || s.MaxFiniteSteps != 20 || s.MaxRateMhz != 200000 || s.AutoOffDelayMs != 500 || s.SettleMs != 20 {
		t.Fatalf("confirmed Focus defaults/reference: %v", s)
	}
	r := focusMutation(f, l, pb.Action_MOVE_RELATIVE)
	r.DeltaSteps = 100
	r.RateMhz = 100000
	bad := f.execute(r)
	if bad.State != pb.OperationState_FAILED || a.count(device.Move, device.FOCUS) != 0 {
		t.Fatalf("default20 admitted preset100: %v", bad)
	}
	relative := focusMutation(f, l, pb.Action_MOVE_RELATIVE)
	relative.DeltaSteps = 10
	relative.RateMhz = 100000
	focusDone(f, f.success(relative))
	focusEventually(t, "normal auto-off keeps conditional reference", func() bool {
		focusRefresh(t, a)
		v := focusState(f)
		return !v.Energized && v.PositionSteps == 10 && v.PositionReferenced
	})
	release := focusMutation(f, l, pb.Action_RELEASE_LEASE)
	f.success(release)
	invalidate := f.mutation(pb.Action_CLEAR_FOCUS_REFERENCE, pb.Axis_FOCUS)
	f.success(invalidate)
	focusRefresh(t, a)
	if focusState(f).PositionReferenced {
		t.Fatal("explicit reference invalidation did not clear reference")
	}
	l = focusLease(f, "", 0, 10000)
	to := focusMutation(f, l, pb.Action_MOVE_TO)
	to.PositionSteps = 0
	to.RateMhz = 100000
	bad = f.execute(to)
	if bad.State != pb.OperationState_FAILED || !codeContains(bad, "NOT_READY") {
		t.Fatalf("unreferenced MoveTo admitted: %v", bad)
	}
	f.success(focusMutation(f, l, pb.Action_RELEASE_LEASE))
	f.success(f.mutation(pb.Action_DISARM, pb.Axis_AXIS_UNSPECIFIED))
	focusEventually(t, "confirmed disarmed readback before configuration", func() bool { return !f.status().Armed })
	cfg := f.mutation(pb.Action_SET_AXIS_CONFIGURATION, pb.Axis_FOCUS)
	cfg.AxisConfiguration = &pb.AxisConfiguration{SetFocusMaxFinite: true, FocusMaxFiniteSteps: 100}
	bad = f.execute(cfg)
	if bad.State != pb.OperationState_FAILED || a.count(device.SetFocusMaxFinite, device.FOCUS) != 0 {
		t.Fatal("unauthorized preference changed finite bound")
	}
	cfg = f.mutation(pb.Action_SET_AXIS_CONFIGURATION, pb.Axis_FOCUS)
	cfg.OperatorAuthorized = true
	cfg.AxisConfiguration = &pb.AxisConfiguration{SetFocusMaxFinite: true, FocusMaxFiniteSteps: 100}
	f.success(cfg)
	zero = f.mutation(pb.Action_SET_POSITION, pb.Axis_FOCUS)
	f.success(zero)
	focusEnable(f)
	l = focusLease(f, "", 0, 10000)
	r = focusMutation(f, l, pb.Action_MOVE_RELATIVE)
	r.DeltaSteps = 100
	r.RateMhz = 100000
	focusDone(f, f.success(r))
	focusRefresh(t, a)
	if focusState(f).PositionSteps != 100 {
		t.Fatal("authorized100 finite count wrong")
	}
	to = focusMutation(f, l, pb.Action_MOVE_TO)
	to.PositionSteps = -1
	to.RateMhz = 100000
	bad = f.execute(to)
	if bad.State != pb.OperationState_FAILED {
		t.Fatal("MoveTo absolute displacement101 exceeded confirmed bound100")
	}
}

func TestFocusLeaseOwnershipExpiryDoesNotCancelTrackingOrGuide(t *testing.T) {
	f, a := newFocusFixture(t, false, nil)
	focusEnable(f)
	f.success(f.mutation(pb.Action_START_TRACKING, pb.Axis_AXIS_UNSPECIFIED))
	f.success(f.mutation(pb.Action_ENABLE_AXIS, pb.Axis_DEC))
	time.Sleep(4 * time.Millisecond)
	guide := f.mutation(pb.Action_PULSE_GUIDE, pb.Axis_DEC)
	guide.RateMhz = 10000
	guide.DurationMs = 2000
	g := f.success(guide)
	l := focusLease(f, "", 0, 500)
	other := f.mutation(pb.Action_ACQUIRE_LEASE, pb.Axis_FOCUS)
	other.ClientInstanceId = "future-autofocus"
	other.ClientRequestId = 1
	other.LeaseTtlMs = 1000
	bad := f.execute(other)
	if bad.State != pb.OperationState_FAILED || !codeContains(bad, "BUSY") {
		t.Fatalf("another owner acquired Focus: %v", bad)
	}
	wrong := focusMutation(f, l, pb.Action_MOVE_RELATIVE)
	wrong.ClientInstanceId = "future-autofocus"
	wrong.ClientRequestId = 2
	wrong.DeltaSteps = 1
	wrong.RateMhz = 100000
	bad = f.execute(wrong)
	if bad.State != pb.OperationState_FAILED || a.count(device.Move, device.FOCUS) != 0 {
		t.Fatal("another owner used Focus token")
	}
	r := focusMutation(f, l, pb.Action_MOVE_RELATIVE)
	r.DeltaSteps = 20
	r.RateMhz = 10000
	o := f.success(r)
	focusEventually(t, "expired Focus finite cancelled", func() bool { return f.operation(o.Id).State == pb.OperationState_CANCELLED })
	if !f.status().Tracking.GetIntent() || f.operation(g.Id).State != pb.OperationState_RUNNING {
		t.Fatal("Focus expiry cancelled unrelated tracking/guide")
	}
	if a.count(device.Stop, device.FOCUS) == 0 {
		t.Fatal("lease expiry did not stop Focus")
	}
}

func TestFocusAndMountStopDomainsStayIndependent(t *testing.T) {
	f, _ := newFocusFixture(t, false, nil)
	focusEnable(f)
	f.success(f.mutation(pb.Action_START_TRACKING, pb.Axis_AXIS_UNSPECIFIED))
	l := focusLease(f, "", 0, 10000)
	r := focusMutation(f, l, pb.Action_MOVE_RELATIVE)
	r.DeltaSteps = 20
	r.RateMhz = 10000
	o := f.success(r)
	f.success(f.mutation(pb.Action_STOP_AXIS, pb.Axis_FOCUS))
	focusEventually(t, "Focus-only stop cancels finite", func() bool { return f.operation(o.Id).State == pb.OperationState_CANCELLED })
	if !f.status().Tracking.GetIntent() {
		t.Fatal("STOP FOCUS cancelled RA tracking")
	}
	l = focusLease(f, "", 0, 10000)
	r = focusMutation(f, l, pb.Action_MOVE_RELATIVE)
	r.DeltaSteps = 20
	r.RateMhz = 10000
	o = f.success(r)
	f.success(f.mutation(pb.Action_STOP_MOUNT, pb.Axis_AXIS_UNSPECIFIED))
	if f.operation(o.Id).State != pb.OperationState_RUNNING {
		t.Fatal("STOP MOUNT cancelled Focus finite")
	}
	f.success(f.mutation(pb.Action_STOP_ALL, pb.Axis_AXIS_UNSPECIFIED))
	focusEventually(t, "STOP ALL cancels Focus", func() bool { return f.operation(o.Id).State == pb.OperationState_CANCELLED })
}
