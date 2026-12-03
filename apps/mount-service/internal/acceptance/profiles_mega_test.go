package acceptance_test

import (
	"context"
	"testing"
	"time"

	pb "mount-service/gen/mount/v1"
	"mount-service/internal/config"
	"mount-service/internal/device"
	serialadapter "mount-service/internal/serial"
)

func TestMegaAndBothUnoProfilesRemainExactAndStartupPassive(t *testing.T) {
	profiles := []struct {
		name, fw, board string
		focus           bool
		make            func() device.Adapter
	}{
		{"default-mega", "1.3.0", "MEGA2560", true, serialadapter.NewSimulator},
		{"explicit-mega", "1.3.0", "MEGA2560", true, serialadapter.NewMegaSimulator},
		{"uno-focus", "1.1.0", "UNO", true, serialadapter.NewUnoFocusSimulator},
		{"uno-legacy", "1.0.0", "UNO", false, serialadapter.NewLegacySimulator},
	}
	for _, p := range profiles {
		t.Run(p.name, func(t *testing.T) {
			a := &focusAuditAdapter{Adapter: p.make()}
			f := newAdapterFixture(t, config.Default(), a, nil, nil)
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			info, err := f.client.GetInfo(ctx, &pb.Empty{})
			expectNoError(t, err)
			if info.Firmware != p.fw || info.Board != p.board || info.Protocol != 1 || !info.Simulated || info.Capabilities["focus"] != p.focus {
				t.Fatalf("exact profile changed: got=%v expectedfw=%s board=%s focus=%v", info, p.fw, p.board, p.focus)
			}
			s := f.status()
			if s.Armed || s.Outputs != 36 || s.LinkState != string(device.Ready) {
				t.Fatalf("passive startup/logicaloutputs: %v", s)
			}
			for _, v := range s.Axes {
				if v.Enabled || v.Energized {
					t.Fatal("startup energized/enabled an axis")
				}
			}
			for _, kind := range []device.Kind{device.Arm, device.Enable, device.Move, device.Rate, device.SetMaxRate, device.SetAcceleration, device.SetLimits, device.SetFocusHoldMode, device.SetFocusOffDelay, device.SetFocusSettle, device.SetFocusMaxFinite} {
				if a.count(kind, "") != 0 {
					t.Fatalf("startup auto-applied executive/config command %s", kind)
				}
			}
			f.arm()
			f.success(f.mutation(pb.Action_START_TRACKING, pb.Axis_AXIS_UNSPECIFIED))
			if !f.status().Tracking.GetIntent() {
				t.Fatal("profile broke existing mount tracking")
			}
			if p.focus {
				f.success(f.mutation(pb.Action_ENABLE_AXIS, pb.Axis_FOCUS))
				l := focusLease(f, "", 0, 10000)
				r := focusMutation(f, l, pb.Action_MOVE_RELATIVE)
				r.DeltaSteps = 1
				r.RateMhz = 100000
				focusDone(f, f.success(r))
				focusRefresh(t, a)
				if focusState(f).PositionSteps != 1 {
					t.Fatal("profile broke existing Focus finite counter")
				}
			}
		})
	}
}
