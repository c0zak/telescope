package control

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	pb "mount-service/gen/mount/v1"
	"mount-service/internal/device"
	"time"
)

func wrongInstance() error             { return status.Error(codes.FailedPrecondition, "SERVICE_INSTANCE_CHANGED") }
func (c *Controller) trackRate() int64 { c.mu.RLock(); defer c.mu.RUnlock(); return c.trackingRate }
func (c *Controller) GetInfo() *pb.InfoResponse {
	s := c.adapter.Snapshot()
	info := &pb.InfoResponse{ServiceInstanceId: c.instance, Firmware: s.Identity.Firmware, Protocol: s.Identity.Protocol, Board: s.Identity.Board, Capabilities: make(map[string]bool), Simulated: s.Identity.Simulated}
	for _, a := range s.Identity.Axes {
		info.Axes = append(info.Axes, protoAxis(a))
	}
	for k, v := range s.Identity.Capabilities {
		info.Capabilities[k] = v
	}
	return info
}
func (c *Controller) GetStatus() *pb.StatusResponse {
	s := c.adapter.Snapshot()
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := &pb.StatusResponse{ServiceInstanceId: c.instance, LinkState: string(s.State), Session: s.Session, Armed: s.System.Armed, Linked: s.System.Linked, Fault: s.System.Fault, Outputs: s.System.Outputs, LastHeartbeatUnixNano: stamp(s.LastHeartbeat), ReceivedAtUnixNano: stamp(s.System.ReceivedAt), Stale: s.State != device.Ready, LastError: s.LastError, EventSequence: c.sequence, Simulated: s.Identity.Simulated, Tracking: &pb.TrackingState{Intent: c.tracking, PausedByManual: c.leases[device.RA] != nil, TargetRateAccepted: c.trackingAccepted, ConfiguredRateMhz: c.trackingRate}}
	for _, a := range c.supportedAxes() {
		v := s.Axes[a]
		stale := out.Stale || v.ReceivedAt.IsZero() || time.Since(v.ReceivedAt) > time.Duration(c.cfg.PollIntervalMS*3+1000)*time.Millisecond
		view := &pb.AxisState{Energized: v.Energized, Phase: v.Phase, PositionReferenced: v.PositionReferenced, Ready: v.Ready, HoldMode: v.HoldMode, AutoOffDelayMs: v.AutoOffDelayMS, SettleMs: v.SettleMS, MaxFiniteSteps: v.MaxFiniteSteps, Axis: protoAxis(a), Enabled: v.Enabled, Mode: v.Mode, PositionSteps: v.Position, BaseMhz: v.Base, CorrectionMhz: v.Correction, RateMhz: v.Rate, TargetSteps: v.Target, RemainingSteps: v.Remaining, PulseRemainingMs: v.PulseMS, MaxRateMhz: v.MaxRate, AccelerationMhzPerS: v.Acceleration, LimitsEnabled: v.LimitsEnabled, ReceivedAtUnixNano: stamp(v.ReceivedAt), Stale: stale}
		for id, active := range c.active {
			if active.axis == a {
				view.ActiveOperationId = id
				break
			}
		}
		out.Axes = append(out.Axes, view)
	}
	ra := s.Axes[device.RA]
	if c.safetyFault {
		out.Stale = true
		if out.Fault == "" || out.Fault == "NONE" {
			out.LinkState = string(device.Uncertain)
			out.LastError = "safety stop obligation is unconfirmed or requires explicit recovery"
		}
	}
	out.Tracking.TargetRateReached = c.tracking && c.trackingAccepted && c.leases[device.RA] == nil && s.State == device.Ready && ra.Enabled && ra.Base == c.trackingRate && ra.Rate == c.trackingRate+ra.Correction
	for _, a := range c.supportedAxes() {
		if l := c.leases[a]; l != nil {
			out.Leases = append(out.Leases, proto.Clone(l).(*pb.Lease))
		}
	}
	return out
}
func stamp(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixNano()
}
func (c *Controller) GetAxisStatus(a pb.Axis) (*pb.AxisState, error) {
	if !axis(a).Valid() {
		return nil, status.Error(codes.InvalidArgument, "axis RA/DEC required")
	}
	for _, v := range c.GetStatus().Axes {
		if v.Axis == a {
			return v, nil
		}
	}
	return nil, status.Error(codes.NotFound, "axis unavailable")
}
func observed(v int64, s device.Snapshot, t time.Time) *pb.ObservedInteger {
	source := pb.Source_SOURCE_UNKNOWN
	if s.State == device.Ready && !t.IsZero() {
		source = pb.Source_CONFIRMED
	}
	return &pb.ObservedInteger{Value: v, Source: source, Session: s.Session, ConfirmedAtUnixNano: stamp(t)}
}
func (c *Controller) GetConfiguration() *pb.Configuration {
	s := c.adapter.Snapshot()
	out := &pb.Configuration{ServiceInstanceId: c.instance, DesiredHeartbeatMs: c.cfg.WatchdogMS, HeartbeatIntervalMs: c.cfg.HeartbeatIntervalMS, RequestTimeoutMs: c.cfg.RequestTimeoutMS, TrackingRateMhz: c.trackRate(), GuideFactor: c.cfg.GuideFactor, HeartbeatMs: observed(int64(s.System.HeartbeatMS), s, s.System.ReceivedAt), TelemetryMs: observed(int64(s.TelemetryMS), s, s.UpdatedAt)}
	for _, a := range c.supportedAxes() {
		d := c.cfg.Axis(protoAxis(a))
		v := s.Axes[a]
		b := s.Bounds[a]
		boundsKnown := s.State == device.Ready && b.LowHighKnown && (b.Source == "CONFIRMED_SETTER" || b.Source == "CONFIRMED" || b.Source == "confirmed")
		view := &pb.AxisConfigurationView{Axis: protoAxis(a), Desired: &pb.AxisConfiguration{SetMaxRate: true, MaxRateMhz: d.MaxRate, SetAcceleration: true, AccelerationMhzPerS: d.Acceleration, SetLimits: true, LimitsEnabled: d.LimitsEnabled, LowSteps: d.Low, HighSteps: d.High}, MaxRateMhz: observed(int64(v.MaxRate), s, v.ReceivedAt), AccelerationMhzPerS: observed(int64(v.Acceleration), s, v.ReceivedAt), LimitsEnabled: v.LimitsEnabled, BoundsKnown: boundsKnown, LowSteps: &pb.ObservedInteger{Source: pb.Source_SOURCE_UNKNOWN, Session: s.Session}, HighSteps: &pb.ObservedInteger{Source: pb.Source_SOURCE_UNKNOWN, Session: s.Session}, StepsPerDegree: d.StepsPerDegree, PreliminaryGearing: true}
		if a == device.FOCUS {
			view.PreliminaryGearing = false
			view.StepsPerDegree = 0
			view.Desired.SetFocusHoldMode = true
			view.Desired.FocusHoldMode = c.cfg.Focus.HoldMode
			view.Desired.SetFocusOffDelay = true
			view.Desired.FocusOffDelayMs = c.cfg.Focus.AutoOffDelayMS
			view.Desired.SetFocusSettle = true
			view.Desired.FocusSettleMs = c.cfg.Focus.SettleMS
			view.Desired.SetFocusMaxFinite = true
			view.Desired.FocusMaxFiniteSteps = c.cfg.Focus.MaxFiniteSteps
			view.FocusHoldMode = v.HoldMode
			view.FocusConfigSource = observed(0, s, v.FocusConfigAt).Source
			view.FocusOffDelayMs = observed(int64(v.AutoOffDelayMS), s, v.FocusConfigAt)
			view.FocusSettleMs = observed(int64(v.SettleMS), s, v.FocusConfigAt)
			view.FocusMaxFiniteSteps = observed(int64(v.MaxFiniteSteps), s, v.FocusConfigAt)
		}
		if boundsKnown {
			view.LowSteps = observed(b.Low, s, b.ConfirmedAt)
			view.HighSteps = observed(b.High, s, b.ConfirmedAt)
		}
		out.Axes = append(out.Axes, view)
	}
	return out
}
