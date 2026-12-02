package acceptance_test

import (
	pb "mount-service/gen/mount/v1"
	"mount-service/internal/config"
	"mount-service/internal/device"
	"testing"
	"time"
)

func TestStopMountDoesNotCancelUnsentFocusAdmission(t *testing.T) {
	for _, kind := range []device.Kind{device.Rate, device.Move} {
		t.Run(string(kind), func(t *testing.T) {
			a := newFake()
			a.mu.Lock()
			a.snap.Identity.Axes = append(a.snap.Identity.Axes, device.FOCUS)
			a.snap.Identity.Capabilities["focus"] = true
			a.snap.Axes[device.FOCUS] = device.AxisStatus{Axis: device.FOCUS, Mode: "IDLE", MaxRate: 200000, Acceleration: 200000, MaxFiniteSteps: 20, AutoOffDelayMS: 500, SettleMS: 20, HoldMode: "AUTO_OFF", Ready: true, FocusConfigAt: time.Now(), ReceivedAt: time.Now()}
			a.mu.Unlock()
			f := newFixture(t, config.Default(), a, nil)
			focusEnable(f)
			f.success(f.mutation(pb.Action_START_TRACKING, pb.Axis_AXIS_UNSPECIFIED))
			f.success(f.mutation(pb.Action_ENABLE_AXIS, pb.Axis_DEC))
			acq := f.mutation(pb.Action_ACQUIRE_LEASE, pb.Axis_DEC)
			acq.LeaseTtlMs = 10000
			decLease := f.success(acq).Lease
			rate := f.mutation(pb.Action_SET_RATE, pb.Axis_DEC)
			rate.RateMhz = 50000
			rate.LeaseToken = decLease.Token
			rate.LeaseGeneration = decLease.Generation
			decOp := f.success(rate)
			l := focusLease(f, "", 0, 10000)
			gate := a.gate(kind, device.FOCUS, false)
			action := pb.Action_SET_RATE
			if kind == device.Move {
				action = pb.Action_MOVE_RELATIVE
			}
			r := focusMutation(f, l, action)
			r.RateMhz = 100000
			if kind == device.Move {
				r.DeltaSteps = 10
			}
			pending := asyncExecute(f, r)
			select {
			case <-gate.entered:
			case <-time.After(time.Second):
				t.Fatal("Focus unsent admission gate not entered")
			}
			stop := f.mutation(pb.Action_STOP_MOUNT, pb.Axis_AXIS_UNSPECIFIED)
			stopping := asyncExecute(f, stop)
			pendingForKey(f, stop)
			f.wait("STOP MOUNT revokes mount intent and DEC lease", func() bool {
				s := f.status()
				if s.Tracking.GetIntent() {
					return false
				}
				for _, v := range s.Leases {
					if v.Axis == pb.Axis_DEC {
						return false
					}
				}
				return true
			})
			select {
			case <-gate.cancelled:
				t.Fatal("STOP MOUNT cancelled unrelated pending Focus context")
			case <-time.After(30 * time.Millisecond):
			}
			gate.unblock()
			o := awaitRPC(f, pending)
			if o.State != pb.OperationState_RUNNING || o.WireRequest == 0 {
				t.Fatalf("Focus admission lost after mount stop: %v", o)
			}
			awaitRPC(f, stopping)
			if f.operation(decOp.Id).State != pb.OperationState_CANCELLED {
				t.Fatal("STOP MOUNT did not cancel DEC manual rate")
			}
			if f.operation(o.Id).State != pb.OperationState_RUNNING || count(a.wire(), kind, device.FOCUS) != 1 {
				t.Fatal("Focus was cancelled or admitted more than once")
			}
			found := false
			for _, v := range f.status().Leases {
				if v.Axis == pb.Axis_FOCUS && v.Token == l.Token && v.Generation == l.Generation {
					found = true
				}
			}
			if !found {
				t.Fatal("STOP MOUNT revoked Focus lease")
			}
		})
	}
}
