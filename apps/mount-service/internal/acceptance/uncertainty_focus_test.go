package acceptance_test

import (
	pb "mount-service/gen/mount/v1"
	"mount-service/internal/config"
	"mount-service/internal/device"
	"testing"
	"time"
)

func TestUncertainFocusAdmissionRetainsIdentityAndInvalidatesAllIntent(t *testing.T) {
	// This typed fake injects only the uncertain admission boundary. It is not a
	// phase/timing simulator; those results belong to the firmware owner.
	a := newFake()
	a.mu.Lock()
	a.snap.Identity.Axes = append(a.snap.Identity.Axes, device.FOCUS)
	a.snap.Identity.Capabilities["focus"] = true
	a.snap.Axes[device.FOCUS] = device.AxisStatus{Axis: device.FOCUS, Mode: "IDLE", MaxRate: 200000, Acceleration: 200000, MaxFiniteSteps: 20, AutoOffDelayMS: 500, SettleMS: 20, HoldMode: "AUTO_OFF", Ready: true, FocusConfigAt: time.Now(), ReceivedAt: time.Now()}
	a.mu.Unlock()
	f := newFixture(t, config.Default(), a, nil)
	focusEnable(f)
	f.success(f.mutation(pb.Action_START_TRACKING, pb.Axis_AXIS_UNSPECIFIED))
	l := focusLease(f, "", 0, 10000)
	unsupported := f.mutation(pb.Action_PULSE_GUIDE, pb.Axis_FOCUS)
	unsupported.RateMhz = 10000
	unsupported.DurationMs = 100
	if o := f.execute(unsupported); o.State != pb.OperationState_FAILED || count(a.wire(), device.Pulse, device.FOCUS) != 0 {
		t.Fatal("Focus PULSE reached adapter")
	}
	a.uncertainNext(device.Move, device.FOCUS)
	r := focusMutation(f, l, pb.Action_MOVE_RELATIVE)
	r.RateMhz = 100000
	r.DeltaSteps = 10
	o := f.execute(r)
	if o.State != pb.OperationState_UNKNOWN {
		t.Fatalf("uncertain Focus was not UNKNOWN: %v", o)
	}
	retry := f.execute(r)
	if retry.Id != o.Id || retry.State != pb.OperationState_UNKNOWN || count(a.wire(), device.Move, device.FOCUS) != 1 {
		t.Fatal("UNKNOWN retry re-executed Focus move or lost operation")
	}
	if f.status().Tracking.GetIntent() {
		t.Fatal("global serial uncertainty retained tracking intent")
	}
	next := focusMutation(f, l, pb.Action_MOVE_RELATIVE)
	next.RateMhz = 100000
	next.DeltaSteps = 1
	f.execute(next)
	if count(a.wire(), device.Move, device.FOCUS) != 1 {
		t.Fatal("new motion crossed unknown parser boundary")
	}
}
