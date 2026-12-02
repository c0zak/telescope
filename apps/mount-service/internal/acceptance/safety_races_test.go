package acceptance_test

import (
	"testing"
	"time"

	"google.golang.org/protobuf/proto"
	pb "mount-service/gen/mount/v1"
	"mount-service/internal/config"
	"mount-service/internal/device"
)

func TestSafetyQueueOverflowCoalescesPersistentESTOP(t *testing.T) {
	f := trackingFixture(t)
	gate := f.fake.gate(device.Stop, device.DEC, false)
	blocked := asyncExecute(f, f.mutation(pb.Action_STOP_AXIS, pb.Axis_DEC))
	select {
	case <-gate.entered:
	case <-time.After(time.Second):
		t.Fatal("urgent worker not held")
	}
	var calls []<-chan rpcResult
	overflow := 0
	for i := 0; i < 20; i++ {
		r := f.mutation(pb.Action_STOP_AXIS, pb.Axis_DEC)
		calls = append(calls, asyncExecute(f, r))
		o := retainedForKey(f, r)
		if codeContains(o, "SAFETY_QUEUE_FULL") {
			overflow++
		}
	}
	if overflow < 2 {
		t.Fatalf("fixture did not exercise repeated reserved-queue overflow: %d", overflow)
	}
	gate.unblock()
	awaitRPC(f, blocked)
	for _, c := range calls {
		awaitRPC(f, c)
	}
	f.wait("coalesced ESTOP reaches wire", func() bool { return count(f.fake.wire(), device.Estop, "") > 0 })
	if got := count(f.fake.wire(), device.Estop, ""); got != 1 {
		t.Fatalf("overflow created %d ESTOPs instead of bounded coalescing", got)
	}
	s := f.status()
	if s.Armed || s.Tracking.Intent {
		t.Fatal("overflow left armed/tracking state")
	}
}

func TestLateAcceptedCallbacksCannotResurrectUnknownOperations(t *testing.T) {
	for _, action := range []pb.Action{pb.Action_SET_RATE, pb.Action_MOVE_RELATIVE} {
		t.Run(action.String(), func(t *testing.T) {
			f := newFixture(t, config.Default(), nil, nil)
			f.arm()
			f.success(f.mutation(pb.Action_ENABLE_AXIS, pb.Axis_RA))
			time.Sleep(3 * time.Millisecond)
			kind := device.Move
			req := f.mutation(action, pb.Axis_RA)
			req.RateMhz = 100000
			req.DeltaSteps = 5
			if action == pb.Action_SET_RATE {
				l := acquireRA(f, 1000)
				req = manualRate(f, l, 100000)
				kind = device.Rate
			}
			gate := f.fake.gate(kind, device.RA, true)
			result := asyncExecute(f, req)
			var admitted wireRecord
			select {
			case admitted = <-gate.entered:
			case <-time.After(time.Second):
				t.Fatal("wire admission not held")
			}
			pending := pendingForKey(f, req)
			f.fake.mu.Lock()
			f.fake.boundaryKnown = false
			f.fake.mu.Unlock()
			f.fake.state(func(s *device.Snapshot) {
				s.State = device.Uncertain
				s.LastError = "SIMULATED transport loss after earlier admission"
			}, device.EventUncertain)
			f.wait("operation becomes UNKNOWN", func() bool { return f.operation(pending.Id).State == pb.OperationState_UNKNOWN })
			gate.unblock()
			awaitRPC(f, result)
			f.fake.complete(admitted.Session, admitted.Request)
			time.Sleep(10 * time.Millisecond)
			retry := f.execute(proto.Clone(req).(*pb.Mutation))
			if retry.Id != pending.Id || retry.State != pb.OperationState_UNKNOWN {
				t.Fatalf("late admission/terminal overwrote UNKNOWN: %v", retry)
			}
			if count(f.fake.wire(), kind, device.RA) != 1 {
				t.Fatal("uncertain request was replayed")
			}
		})
	}
}

func TestAllStopSafetyAndLinkEventsClearTrackingIntent(t *testing.T) {
	for _, action := range []pb.Action{pb.Action_STOP_TRACKING, pb.Action_STOP_MOUNT, pb.Action_STOP_ALL, pb.Action_EMERGENCY_STOP, pb.Action_DISARM} {
		t.Run(action.String(), func(t *testing.T) {
			f := trackingFixture(t)
			f.success(f.mutation(action, pb.Axis_AXIS_UNSPECIFIED))
			if f.status().Tracking.Intent {
				t.Fatal("stop/safety retained tracking intent")
			}
		})
	}
	t.Run("disconnect_immediately_after_start", func(t *testing.T) {
		f := trackingFixture(t)
		f.fake.state(func(s *device.Snapshot) { s.State = device.Disconnected; s.LastError = "SIMULATED USB disconnect" }, device.EventState)
		f.wait("disconnect clears intent", func() bool { return !f.status().Tracking.Intent })
		if f.status().LinkState != string(device.Disconnected) {
			t.Fatal("test link state not disconnected")
		}
	})
	t.Run("MCU_BOOT", func(t *testing.T) {
		f := trackingFixture(t)
		f.fake.state(func(s *device.Snapshot) { s.Session++; s.System.Armed = false; s.State = device.Ready }, device.EventBoot)
		f.wait("boot clears intent", func() bool { return !f.status().Tracking.Intent })
		if count(f.fake.wire(), device.Arm, "") != 1 {
			t.Fatal("reset auto-armed")
		}
	})
	t.Run("UNCERTAIN", func(t *testing.T) {
		f := trackingFixture(t)
		f.fake.state(func(s *device.Snapshot) { s.State = device.Uncertain }, device.EventUncertain)
		f.wait("uncertainty clears intent", func() bool { return !f.status().Tracking.Intent })
	})
}
