package acceptance

import (
	pb "mount-service/gen/mount/v1"
	"testing"
	"time"
	"wasd/internal/control"
)

func TestStartupReadOnlyExplicitPreparationAndIndependentAxes(t *testing.T) {
	f := setup(t)
	time.Sleep(110 * time.Millisecond)
	if got := len(f.m.audit()); got != 0 {
		t.Fatalf("startup mutated controller: %v", f.m.audit())
	}
	f.c.KeyDown(control.W, false)
	time.Sleep(30 * time.Millisecond)
	if len(f.m.audit()) != 0 {
		t.Fatal("key without manual permission mutated controller")
	}
	f.c.KeyUp(control.W)
	f.manual()
	for _, a := range []pb.Axis{pb.Axis_RA, pb.Axis_DEC} {
		if f.m.count(pb.Action_ENABLE_AXIS, a) != 1 {
			t.Fatalf("explicit preparation missing %s enable", a)
		}
	}
	f.c.KeyDown(control.W, false)
	f.c.KeyDown(control.D, false)
	f.sent(pb.Axis_DEC, 50000)
	f.sent(pb.Axis_RA, 100000)
	// The public API must keep UI callbacks responsive while RPC is asynchronous.
	start := time.Now()
	for i := 0; i < 100; i++ {
		f.c.KeyDown(control.D, true)
	}
	if time.Since(start) > 100*time.Millisecond {
		t.Fatal("repeat callbacks blocked UI")
	}
	base := f.m.count(pb.Action_SET_RATE, pb.Axis_RA)
	time.Sleep(30 * time.Millisecond)
	if f.m.count(pb.Action_SET_RATE, pb.Axis_RA) != base {
		t.Fatal("autorepeat dispatched duplicate RATE")
	}
	f.c.KeyUp(control.W)
	f.until("DEC release", func() bool { return f.m.count(pb.Action_RELEASE_LEASE, pb.Axis_DEC) > 0 })
	if f.m.count(pb.Action_RELEASE_LEASE, pb.Axis_RA) != 0 {
		t.Fatal("DEC keyup released RA")
	}
	f.c.KeyDown(control.A, false)
	f.until("RA opposing keys release", func() bool { return f.m.count(pb.Action_RELEASE_LEASE, pb.Axis_RA) > 0 })
	f.c.KeyUp(control.A)
	f.until("remaining D reacquires", func() bool { return f.m.count(pb.Action_ACQUIRE_LEASE, pb.Axis_RA) >= 2 })
	f.c.KeyUp(control.D)
	for _, c := range f.m.audit() {
		if c.Action == pb.Action_DISABLE_AXIS || c.Action == pb.Action_STOP_TRACKING || c.Action == pb.Action_STOP_MOUNT {
			t.Fatalf("normal release has unintended side effect: %v", c)
		}
	}
}

func TestIndependentShiftsAndRateLimits(t *testing.T) {
	f := setup(t)
	f.manual()
	f.c.KeyDown(control.D, false)
	f.sent(pb.Axis_RA, 100000)
	f.c.KeyDown(control.ShiftLeft, false)
	f.sent(pb.Axis_RA, 20000)
	f.c.KeyDown(control.ShiftRight, false)
	f.c.KeyUp(control.ShiftLeft)
	if !f.c.Snapshot().Precision {
		t.Fatal("releasing left shift lost held right shift")
	}
	base := f.m.count(pb.Action_SET_RATE, pb.Axis_RA)
	time.Sleep(30 * time.Millisecond)
	if f.m.count(pb.Action_SET_RATE, pb.Axis_RA) != base {
		t.Fatal("one shift release changed effective rate")
	}
	f.c.KeyUp(control.ShiftRight)
	f.until("normal rate restored", func() bool { return f.m.count(pb.Action_SET_RATE, pb.Axis_RA) >= 3 })
	f.c.SetRates(999999, 999999)
	time.Sleep(60 * time.Millisecond)
	for _, c := range f.m.audit() {
		if c.Action == pb.Action_SET_RATE {
			max := int64(625000)
			if c.Axis == pb.Axis_DEC {
				max = 312500
			}
			if c.RateMhz > max || c.RateMhz < -max {
				t.Fatalf("exceeded confirmed bound %v", c)
			}
		}
	}
}

func TestLateAcquireAfterKeyUpIsReleasedWithoutRate(t *testing.T) {
	for _, focus := range []bool{false, true} {
		t.Run(map[bool]string{false: "keyup", true: "focus-loss"}[focus], func(t *testing.T) {
			f := setup(t)
			f.manual()
			gate := make(chan struct{})
			entered := make(chan struct{}, 1)
			f.m.mu.Lock()
			f.m.acquireGate = gate
			f.m.acquireEntered = entered
			f.m.mu.Unlock()
			f.c.KeyDown(control.W, false)
			select {
			case <-entered:
			case <-time.After(time.Second):
				t.Fatal("acquire not entered")
			}
			if focus {
				f.c.SetFocused(false)
			} else {
				f.c.KeyUp(control.W)
			}
			close(gate)
			f.until("late lease cleanup", func() bool { return f.m.count(pb.Action_RELEASE_LEASE, pb.Axis_DEC) > 0 })
			if f.m.count(pb.Action_SET_RATE, pb.Axis_DEC) != 0 {
				t.Fatal("stale acquire started movement")
			}
			if focus {
				f.c.SetFocused(true)
				f.c.KeyDown(control.W, true)
				time.Sleep(40 * time.Millisecond)
				if f.c.Snapshot().ManualAllowed || f.m.count(pb.Action_SET_RATE, pb.Axis_DEC) != 0 {
					t.Fatal("focus/repeat revived manual control")
				}
			}
		})
	}
}

func TestStopHeldRepeatAndFocusCannotReviveMotion(t *testing.T) {
	f := setup(t)
	f.manual()
	f.c.KeyDown(control.D, false)
	f.sent(pb.Axis_RA, 100000)
	f.c.Stop()
	f.until("StopMount", func() bool { return f.m.count(pb.Action_STOP_MOUNT, pb.Axis_AXIS_UNSPECIFIED) > 0 })
	time.Sleep(40 * time.Millisecond)
	base := f.m.count(pb.Action_SET_RATE, pb.Axis_AXIS_UNSPECIFIED)
	f.c.KeyDown(control.D, true)
	f.c.SetFocused(false)
	f.c.SetFocused(true)
	f.c.KeyDown(control.D, true)
	time.Sleep(60 * time.Millisecond)
	if f.m.count(pb.Action_SET_RATE, pb.Axis_AXIS_UNSPECIFIED) != base {
		t.Fatal("held repeat/focus return restarted motion")
	}
	if f.c.Snapshot().ManualAllowed {
		t.Fatal("focus loss failed to clear manual permission")
	}
	f.c.KeyUp(control.D)
	f.c.AllowManual(pb.Axis_RA)
	f.until("new explicit permission", func() bool { return f.c.Snapshot().ManualAllowed })
	f.c.KeyDown(control.D, false)
	f.until("fresh press motion", func() bool { return f.m.count(pb.Action_SET_RATE, pb.Axis_RA) > base })
}

func TestStaleTelemetryClearsManualRenewalAndRequiresNewPermission(t *testing.T) {
	f := setup(t)
	f.manual()
	f.c.KeyDown(control.W, false)
	f.sent(pb.Axis_DEC, 50000)
	f.m.mu.Lock()
	f.m.stale = true
	f.m.mu.Unlock()
	f.until("stale clears allow", func() bool { return !f.c.Snapshot().ManualAllowed })
	f.until("stale releases lease", func() bool { return f.m.count(pb.Action_RELEASE_LEASE, pb.Axis_DEC) > 0 })
	time.Sleep(150 * time.Millisecond)
	baseRenew := f.m.count(pb.Action_RENEW_LEASE, pb.Axis_AXIS_UNSPECIFIED)
	baseRate := f.m.count(pb.Action_SET_RATE, pb.Axis_AXIS_UNSPECIFIED)
	time.Sleep(220 * time.Millisecond)
	if f.m.count(pb.Action_RENEW_LEASE, pb.Axis_AXIS_UNSPECIFIED) != baseRenew {
		t.Fatal("renewal continues after stale state")
	}
	f.m.mu.Lock()
	f.m.stale = false
	f.m.mu.Unlock()
	f.until("fresh returns", func() bool { return f.c.Snapshot().Trusted })
	f.c.KeyDown(control.W, true)
	time.Sleep(50 * time.Millisecond)
	if f.c.Snapshot().ManualAllowed || f.m.count(pb.Action_SET_RATE, pb.Axis_AXIS_UNSPECIFIED) != baseRate {
		t.Fatal("fresh/repeat auto resumed motion")
	}
}

func TestUnknownLimitsNeverUseFallbackAndEpochNeverReplays(t *testing.T) {
	f := setup(t)
	f.m.mu.Lock()
	f.m.unknown = true
	f.m.mu.Unlock()
	time.Sleep(100 * time.Millisecond)
	f.c.Arm()
	f.until("armed", func() bool { return f.c.Snapshot().Service.Armed })
	f.c.AllowManual(pb.Axis_RA)
	time.Sleep(100 * time.Millisecond)
	f.c.KeyDown(control.D, false)
	time.Sleep(60 * time.Millisecond)
	if f.m.count(pb.Action_SET_RATE, pb.Axis_AXIS_UNSPECIFIED) > 0 || f.m.count(pb.Action_ACQUIRE_LEASE, pb.Axis_AXIS_UNSPECIFIED) > 0 {
		t.Fatal("UNKNOWN limit used local fallback")
	}
	f.m.mu.Lock()
	f.m.unknown = false
	f.m.mu.Unlock()
	f.c.KeyUp(control.D)
	time.Sleep(100 * time.Millisecond)
	f.c.AllowManual(pb.Axis_RA)
	f.until("manual reallow", func() bool { return f.c.Snapshot().ManualAllowed })
	f.c.KeyDown(control.D, false)
	f.sent(pb.Axis_RA, 100000)
	f.m.mu.Lock()
	f.m.epoch = "synthetic-epoch-2"
	clear(f.m.leases)
	f.m.armed = false
	f.m.mu.Unlock()
	f.until("epoch invalidates allow", func() bool { return !f.c.Snapshot().ManualAllowed })
	base := len(f.m.audit())
	f.c.KeyDown(control.D, true)
	time.Sleep(100 * time.Millisecond)
	for _, m := range f.m.audit()[base:] {
		if m.Action == pb.Action_ARM || m.Action == pb.Action_SET_RATE || m.Action == pb.Action_ACQUIRE_LEASE {
			t.Fatalf("epoch auto replay %v", m)
		}
	}
}

func TestDecOnlyAndCloseDoNotCancelServiceTracking(t *testing.T) {
	f := setup(t)
	f.manual()
	f.m.mu.Lock()
	f.m.tracking = true
	f.m.axes[pb.Axis_RA].BaseMhz = 139046
	f.m.mu.Unlock()
	f.c.KeyDown(control.W, false)
	f.sent(pb.Axis_DEC, 50000)
	f.c.KeyUp(control.W)
	f.until("DEC lease released", func() bool { return f.m.count(pb.Action_RELEASE_LEASE, pb.Axis_DEC) > 0 })
	f.c.Close()
	for _, m := range f.m.audit() {
		switch m.Action {
		case pb.Action_STOP_TRACKING, pb.Action_STOP_MOUNT, pb.Action_STOP_ALL, pb.Action_DISARM:
			t.Fatalf("client ended service-owned tracking: %v", m)
		}
	}
	f.m.mu.Lock()
	defer f.m.mu.Unlock()
	if !f.m.tracking || f.m.axes[pb.Axis_RA].BaseMhz != 139046 {
		t.Fatal("DEC-only interaction changed tracking")
	}
}

func TestLatestStateBoundedAndStopBypassesBlockedAcquire(t *testing.T) {
	f := setup(t)
	f.manual()
	gate := make(chan struct{})
	entered := make(chan struct{}, 1)
	f.m.mu.Lock()
	f.m.acquireGate = gate
	f.m.acquireEntered = entered
	f.m.mu.Unlock()
	defer func() {
		select {
		case <-gate:
		default:
			close(gate)
		}
	}()
	f.c.KeyDown(control.D, false)
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("acquire not entered")
	}
	start := time.Now()
	for i := 0; i < 500; i++ {
		f.c.KeyDown(control.A, false)
		f.c.KeyUp(control.A)
		f.c.KeyDown(control.D, true)
	}
	f.c.KeyUp(control.D)
	f.c.Stop()
	if time.Since(start) > 200*time.Millisecond {
		t.Fatal("UI callbacks blocked behind RPC")
	}
	f.until("safety dispatch while Acquire is blocked", func() bool { return f.m.count(pb.Action_STOP_MOUNT, pb.Axis_AXIS_UNSPECIFIED) > 0 })
	f.m.mu.Lock()
	peak := f.m.peak
	f.m.mu.Unlock()
	if peak > 8 {
		t.Fatalf("unbounded in-flight RPCs: %d", peak)
	}
	close(gate)
	time.Sleep(100 * time.Millisecond)
	if f.m.count(pb.Action_SET_RATE, pb.Axis_RA) != 0 {
		t.Fatal("queued stale state restarted motion after STOP")
	}
	if got := f.m.count(pb.Action_ACQUIRE_LEASE, pb.Axis_RA); got > 4 {
		t.Fatalf("obsolete desired states queued %d lease acquisitions", got)
	}
}

func TestQueuedEstopCannotBeDisplacedByTrackingOff(t *testing.T) {
	f := setup(t)
	gate := make(chan struct{})
	entered := make(chan struct{}, 1)
	f.m.mu.Lock()
	f.m.stopGate = gate
	f.m.stopEntered = entered
	f.m.mu.Unlock()
	defer func() {
		select {
		case <-gate:
		default:
			close(gate)
		}
	}()
	f.c.Stop()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("safety response barrier not entered")
	}
	// The safety worker awaits a real gRPC response, so ESTOP is definitely
	// queued before the lower-priority tracking action arrives.
	f.c.Estop()
	f.c.SetTracking(false)
	close(gate)
	f.until("queued ESTOP survives tracking-off", func() bool { return f.m.count(pb.Action_EMERGENCY_STOP, pb.Axis_AXIS_UNSPECIFIED) > 0 })
}

func TestLateRaAcquireCleanupAfterTrackingOffPreservesDecLease(t *testing.T) {
	f := setup(t)
	f.manual()
	f.c.KeyDown(control.W, false)
	f.sent(pb.Axis_DEC, 50000)
	token := f.c.Snapshot().Axes[pb.Axis_DEC].Lease.Token
	gate := make(chan struct{})
	entered := make(chan struct{}, 1)
	f.m.mu.Lock()
	f.m.acquireGate = gate
	f.m.acquireEntered = entered
	f.m.mu.Unlock()
	defer func() {
		select {
		case <-gate:
		default:
			close(gate)
		}
	}()
	f.c.KeyDown(control.D, false)
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("RA acquire admission/reply barrier not entered")
	}
	// The server accepted RA lease, then RA-only StopTracking revoked it before
	// its delayed reply reached WASD. Cleanup rejection is expected; DEC is live.
	f.c.SetTracking(false)
	f.until("RA-only StopTracking", func() bool { return f.m.count(pb.Action_STOP_TRACKING, pb.Axis_AXIS_UNSPECIFIED) > 0 })
	close(gate)
	f.until("late RA cleanup attempted", func() bool { return f.m.count(pb.Action_RELEASE_LEASE, pb.Axis_RA) > 0 })
	time.Sleep(150 * time.Millisecond)
	s := f.c.Snapshot()
	if !s.ManualAllowed || s.Axes[pb.Axis_DEC].Lease == nil || s.Axes[pb.Axis_DEC].Lease.Token != token || f.m.count(pb.Action_RELEASE_LEASE, pb.Axis_DEC) > 0 {
		t.Fatalf("obsolete RA cleanup fault interrupted unrelated DEC lease: %+v", s)
	}
	renew := f.m.count(pb.Action_RENEW_LEASE, pb.Axis_DEC)
	f.until("DEC keeps renewing", func() bool { return f.m.count(pb.Action_RENEW_LEASE, pb.Axis_DEC) > renew })
}
