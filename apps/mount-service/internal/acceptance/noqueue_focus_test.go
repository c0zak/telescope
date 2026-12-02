package acceptance_test

import (
	pb "mount-service/gen/mount/v1"
	"mount-service/internal/config"
	"mount-service/internal/device"
	"testing"
	"time"
)

func TestPendingFocusFiniteRejectsSecondFiniteAndRateWithoutQueue(t *testing.T) {
	// The gate holds the first operation before admission; the second finite
	// must fail now rather than wait until the first DONE and execute later.
	a := newFake()
	a.mu.Lock()
	a.snap.Identity.Axes = append(a.snap.Identity.Axes, device.FOCUS)
	a.snap.Identity.Capabilities["focus"] = true
	a.snap.Axes[device.FOCUS] = device.AxisStatus{Axis: device.FOCUS, Mode: "IDLE", MaxRate: 200000, Acceleration: 200000, MaxFiniteSteps: 20, AutoOffDelayMS: 500, SettleMS: 20, HoldMode: "AUTO_OFF", Ready: true, FocusConfigAt: time.Now(), ReceivedAt: time.Now()}
	a.mu.Unlock()
	f := newFixture(t, config.Default(), a, nil)
	focusEnable(f)
	l := focusLease(f, "", 0, 10000)
	gate := a.gate(device.Move, device.FOCUS, false)
	first := focusMutation(f, l, pb.Action_MOVE_RELATIVE)
	first.DeltaSteps = 10
	first.RateMhz = 100000
	waiting := asyncExecute(f, first)
	select {
	case <-gate.entered:
	case <-time.After(time.Second):
		t.Fatal("first pending Focus not held")
	}
	pendingForKey(f, first)
	second := focusMutation(f, l, pb.Action_MOVE_RELATIVE)
	second.DeltaSteps = 1
	second.RateMhz = 100000
	rejected := f.execute(second)
	if rejected.State != pb.OperationState_FAILED || !codeContains(rejected, "BUSY") {
		t.Fatalf("second finite was not immediately BUSY: %v", rejected)
	}
	rate := focusMutation(f, l, pb.Action_SET_RATE)
	rate.RateMhz = 20000
	r := f.execute(rate)
	if r.State != pb.OperationState_FAILED || !codeContains(r, "BUSY") {
		t.Fatalf("RATE bypassed pending finite arbitration: %v", r)
	}
	gate.unblock()
	running := awaitRPC(f, waiting)
	if running.State != pb.OperationState_RUNNING {
		t.Fatalf("first finite admission: %v", running)
	}
	a.complete(running.WireSession, running.WireRequest)
	f.wait("first DONE", func() bool { return f.operation(running.Id).State == pb.OperationState_COMPLETED })
	time.Sleep(50 * time.Millisecond)
	if count(a.wire(), device.Move, device.FOCUS) != 1 || count(a.wire(), device.Rate, device.FOCUS) != 0 || f.operation(rejected.Id).State != pb.OperationState_FAILED {
		t.Fatal("rejected stale intent executed after first DONE")
	}
}
