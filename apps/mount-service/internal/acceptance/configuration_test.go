package acceptance_test

import (
	"context"
	"testing"
	"time"

	pb "mount-service/gen/mount/v1"
	"mount-service/internal/config"
	"mount-service/internal/device"
)

func axisConfig(t *testing.T, c *pb.Configuration, axis pb.Axis) *pb.AxisConfigurationView {
	t.Helper()
	for _, a := range c.Axes {
		if a.Axis == axis {
			return a
		}
	}
	t.Fatal("axis config absent")
	return nil
}
func getConfig(f *fixture) *pb.Configuration {
	f.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	c, err := f.client.GetConfiguration(ctx, &pb.Empty{})
	expectNoError(f.t, err)
	return c
}

func TestConfigurationDesiredReadbackAndBoundsProvenancePerSession(t *testing.T) {
	cfg := config.Default()
	cfg.RA.MaxRate = 700000
	cfg.RA.Acceleration = 300000
	cfg.RA.LimitsEnabled = true
	cfg.RA.Low = -1234
	cfg.RA.High = 5678
	fake := newFake()
	fake.state(func(s *device.Snapshot) {
		a := s.Axes[device.RA]
		a.LimitsEnabled = true
		s.Axes[device.RA] = a
		s.Bounds[device.RA] = device.Bounds{Enabled: true}
	}, device.EventState)
	f := newFixture(t, cfg, fake, nil)
	c := axisConfig(t, getConfig(f), pb.Axis_RA)
	if c.Desired.MaxRateMhz != 700000 || c.MaxRateMhz.Value != 625000 || c.MaxRateMhz.Source != pb.Source_CONFIRMED {
		t.Fatalf("desired replaced controller readback: %v", c)
	}
	if c.BoundsKnown || c.LowSteps.Source != pb.Source_SOURCE_UNKNOWN || c.HighSteps.Source != pb.Source_SOURCE_UNKNOWN || c.LowSteps.Value != 0 || c.HighSteps.Value != 0 {
		t.Fatalf("limits flag/file invented confirmed bounds: %v", c)
	}
	if len(f.fake.wire()) != 0 {
		t.Fatal("startup automatically applied desired dangerous configuration")
	}
	req := f.mutation(pb.Action_SET_AXIS_CONFIGURATION, pb.Axis_RA)
	req.OperatorAuthorized = true
	req.AxisConfiguration = &pb.AxisConfiguration{SetLimits: true, LimitsEnabled: true, LowSteps: -22, HighSteps: 33}
	gate := f.fake.gate(device.SetLimits, device.RA, false)
	pending := asyncExecute(f, req)
	select {
	case <-gate.entered:
	case <-time.After(time.Second):
		t.Fatal("SET not waiting for complete protocol result")
	}
	if axisConfig(t, getConfig(f), pb.Axis_RA).BoundsKnown {
		t.Fatal("queued/unconfirmed SET pre-confirmed bounds")
	}
	gate.unblock()
	op := awaitRPC(f, pending)
	if op.State != pb.OperationState_COMPLETED {
		t.Fatalf("SET failed: %v", op)
	}
	c = axisConfig(t, getConfig(f), pb.Axis_RA)
	if !c.BoundsKnown || c.LowSteps.Value != -22 || c.HighSteps.Value != 33 || c.LowSteps.Source != pb.Source_CONFIRMED || c.LowSteps.Session != 17 {
		t.Fatalf("same-session successful SET not confirmed: %v", c)
	}
	before := len(f.fake.wire())
	f.fake.state(func(s *device.Snapshot) {
		s.Session = 18
		s.System.Armed = false
		for a, v := range s.Axes {
			v.Enabled = false
			v.Base = 0
			v.Correction = 0
			v.Rate = 0
			v.Mode = "IDLE"
			v.LimitsEnabled = true
			v.ReceivedAt = time.Now()
			s.Axes[a] = v
		}
		s.Bounds = map[device.Axis]device.Bounds{device.RA: {Enabled: true}}
	}, device.EventBoot)
	f.wait("new session snapshot", func() bool { return f.status().Session == 18 })
	c = axisConfig(t, getConfig(f), pb.Axis_RA)
	if c.BoundsKnown || c.LowSteps.Source != pb.Source_SOURCE_UNKNOWN || c.HighSteps.Source != pb.Source_SOURCE_UNKNOWN || c.LowSteps.Session != 18 {
		t.Fatalf("old confirmed bounds survived reset as current: %v", c)
	}
	if len(f.fake.wire()) != before {
		t.Fatal("reconnect automatically applied configuration/ARM/rates")
	}
}

func TestUnknownSerialBoundaryBlocksAllWireAndFreshSessionDoesNotResume(t *testing.T) {
	f := trackingFixture(t)
	f.fake.uncertainNext(device.Pulse, device.RA)
	req := f.mutation(pb.Action_PULSE_GUIDE, pb.Axis_RA)
	req.RateMhz = 10000
	req.DurationMs = 100
	op := f.execute(req)
	if op.State != pb.OperationState_UNKNOWN {
		t.Fatalf("serial partial/unknown outcome not marked UNKNOWN: %v", op)
	}
	f.wait("uncertainty clears intent", func() bool { return !f.status().Tracking.Intent && f.status().Stale })
	before := len(f.fake.wire())
	f.execute(f.mutation(pb.Action_START_TRACKING, pb.Axis_AXIS_UNSPECIFIED))
	if len(f.fake.wire()) != before {
		t.Fatal("unknown parser boundary allowed later TX")
	}
	f.fake.mu.Lock()
	f.fake.boundaryKnown = true
	f.fake.active = make(map[uint32]device.Command)
	f.fake.mu.Unlock()
	f.fake.state(func(s *device.Snapshot) {
		s.Session++
		s.State = device.Ready
		s.System.Armed = false
		s.System.Linked = true
		s.System.Fault = "NONE"
		for a, v := range s.Axes {
			v.Enabled = false
			v.Base = 0
			v.Correction = 0
			v.Rate = 0
			v.PulseMS = 0
			v.Mode = "IDLE"
			s.Axes[a] = v
		}
		s.Bounds = make(map[device.Axis]device.Bounds)
	}, device.EventBoot)
	f.wait("fresh safe session", func() bool {
		s := f.status()
		return s.LinkState == string(device.Ready) && !s.Armed && !s.Tracking.Intent
	})
	if len(f.fake.wire()) != before {
		t.Fatal("parser-reset/session recovery auto-armed or replayed motion")
	}
	// The fake models the adapter's reset/session event only. Actual partial byte,
	// LF/PING suppression and DTR mechanics belong to the separate PTY tests.
}

func TestUnknownParserBoundarySafetyRequestsNeverReachWire(t *testing.T) {
	f := trackingFixture(t)
	f.fake.uncertainNext(device.Pulse, device.RA)
	r := f.mutation(pb.Action_PULSE_GUIDE, pb.Axis_RA)
	r.RateMhz = 10000
	r.DurationMs = 100
	op := f.execute(r)
	if op.State != pb.OperationState_UNKNOWN {
		t.Fatalf("expected uncertain serial outcome: %v", op)
	}
	before := len(f.fake.wire())
	f.execute(f.mutation(pb.Action_EMERGENCY_STOP, pb.Axis_AXIS_UNSPECIFIED))
	f.execute(f.mutation(pb.Action_STOP_MOUNT, pb.Axis_AXIS_UNSPECIFIED))
	if len(f.fake.wire()) != before {
		t.Fatal("unknown parser boundary admitted safety bytes")
	}
	if !f.status().Stale {
		t.Fatal("unconfirmed safety stop was presented as fresh physical state")
	}
	// Failed safety confirmation intentionally poisons/closes the adapter. Do not
	// mutate that closed fixture into READY: recovery of that health fault uses a
	// fresh service/adapter. The separate test above models a live adapter's
	// guaranteed parser reset/new MCU session without failed safety confirmation.
}
