package acceptance_test

import (
	"context"
	"testing"
	"time"

	pb "mount-service/gen/mount/v1"
	"mount-service/internal/config"
	"mount-service/internal/device"
)

func TestTrackingRequiresARMSeparatesAcceptedFromReachedAndLabelsSimulation(t *testing.T) {
	f := newFixture(t, config.Default(), nil, nil)
	info, err := f.client.GetInfo(context.Background(), &pb.Empty{})
	expectNoError(t, err)
	if !info.Simulated {
		t.Fatal("synthetic adapter advertised physical execution")
	}
	denied := f.execute(f.mutation(pb.Action_START_TRACKING, pb.Axis_AXIS_UNSPECIFIED))
	if denied.State != pb.OperationState_FAILED || count(f.fake.wire(), device.Arm, "") != 0 {
		t.Fatal("tracking auto-armed or ignored explicit ARM requirement")
	}
	f.arm()
	f.success(f.mutation(pb.Action_START_TRACKING, pb.Axis_AXIS_UNSPECIFIED))
	s := f.status()
	if !s.Tracking.Intent || !s.Tracking.TargetRateAccepted || s.Tracking.TargetRateReached {
		t.Fatalf("accepted target was reported as reached before measured rate: %v", s.Tracking)
	}
	if count(f.fake.wire(), device.Enable, device.RA) != 1 || count(f.fake.wire(), device.Rate, device.RA) != 1 || count(f.fake.wire(), device.Arm, "") != 1 {
		t.Fatal("tracking did not use only explicit ARM + RA enable/rate")
	}
	f.fake.state(func(s *device.Snapshot) {
		a := s.Axes[device.RA]
		a.Rate = a.Base
		a.ReceivedAt = time.Now()
		s.Axes[device.RA] = a
	}, device.EventState)
	f.wait("reached reported MCU rate", func() bool { return f.status().Tracking.TargetRateReached })
}

func TestUnpreparedDECGuideReportsNotReadyWithoutImplicitEnable(t *testing.T) {
	f := newFixture(t, config.Default(), nil, nil)
	f.arm()
	f.success(f.mutation(pb.Action_START_TRACKING, pb.Axis_AXIS_UNSPECIFIED))
	req := f.mutation(pb.Action_PULSE_GUIDE, pb.Axis_DEC)
	req.RateMhz = 10000
	req.DurationMs = 20
	denied := f.execute(req)
	if denied.State != pb.OperationState_FAILED || !codeContains(denied, "NOT_READY") {
		t.Fatalf("unprepared DEC must be NOT_READY: %v", denied)
	}
	if count(f.fake.wire(), device.Enable, device.DEC) != 0 {
		t.Fatal("guide silently enabled DEC")
	}
}

func TestStopTrackingStopsOnlyRAKeepsENABLEAndDECOperation(t *testing.T) {
	f := newFixture(t, config.Default(), nil, nil)
	f.arm()
	f.success(f.mutation(pb.Action_START_TRACKING, pb.Axis_AXIS_UNSPECIFIED))
	f.success(f.mutation(pb.Action_ENABLE_AXIS, pb.Axis_DEC))
	time.Sleep(3 * time.Millisecond)
	ra := f.mutation(pb.Action_PULSE_GUIDE, pb.Axis_RA)
	ra.RateMhz = 10000
	ra.DurationMs = 500
	raOp := f.success(ra)
	dec := f.mutation(pb.Action_PULSE_GUIDE, pb.Axis_DEC)
	dec.RateMhz = -10000
	dec.DurationMs = 500
	decOp := f.success(dec)
	before := len(f.fake.wire())
	f.success(f.mutation(pb.Action_STOP_TRACKING, pb.Axis_AXIS_UNSPECIFIED))
	calls := f.fake.wire()[before:]
	if len(calls) != 1 || calls[0].Command.Kind != device.Stop || calls[0].Command.Axis != device.RA || calls[0].Command.Scope != device.ScopeAxis {
		t.Fatalf("StopTracking touched other channels: %v", calls)
	}
	s := f.status()
	if s.Tracking.Intent {
		t.Fatal("StopTracking kept intent")
	}
	snapshot := f.fake.Snapshot()
	if !snapshot.Axes[device.RA].Enabled || snapshot.Axes[device.DEC].PulseMS == 0 {
		t.Fatal("StopTracking removed RA hold or stopped DEC")
	}
	f.wait("RA pulse cancelled", func() bool { return f.operation(raOp.Id).State == pb.OperationState_CANCELLED })
	if f.operation(decOp.Id).State != pb.OperationState_RUNNING {
		t.Fatal("DEC pulse was cancelled by StopTracking")
	}
}

func TestAxisStopIntentDistinguishesRAAndDEC(t *testing.T) {
	f := newFixture(t, config.Default(), nil, nil)
	f.arm()
	f.success(f.mutation(pb.Action_START_TRACKING, pb.Axis_AXIS_UNSPECIFIED))
	f.success(f.mutation(pb.Action_STOP_AXIS, pb.Axis_DEC))
	if !f.status().Tracking.Intent {
		t.Fatal("StopAxisDEC cleared RA tracking intent")
	}
	f.success(f.mutation(pb.Action_STOP_AXIS, pb.Axis_RA))
	if f.status().Tracking.Intent {
		t.Fatal("StopAxisRA retained tracking intent")
	}
}
