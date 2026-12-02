package control

import (
	"context"
	"errors"
	"math/big"
	pb "mount-service/gen/mount/v1"
	"mount-service/internal/device"
)

func (c *Controller) focusAvailable() bool {
	s := c.adapter.Snapshot()
	if !s.Identity.Capabilities["focus"] {
		return false
	}
	for _, a := range s.Identity.Axes {
		if a == device.FOCUS {
			return true
		}
	}
	return false
}
func (c *Controller) supportedAxes() []device.Axis {
	out := []device.Axis{device.RA, device.DEC}
	if c.focusAvailable() {
		out = append(out, device.FOCUS)
	}
	return out
}
func (c *Controller) focusFinite(ctx context.Context, j *job) (error, bool) {
	r := j.req
	c.mu.RLock()
	owner := c.leases[device.FOCUS]
	other := owner != nil && owner.OwnerClientInstanceId != r.ClientInstanceId
	c.mu.RUnlock()
	if other {
		return &actionError{"BUSY", "FOCUS belongs to another client"}, false
	}
	if _, err := c.lease(r, device.FOCUS); err != nil {
		return &actionError{"NOT_READY", err.Error()}, false
	}
	s := c.adapter.Snapshot().Axes[device.FOCUS]
	if !s.Enabled {
		return &actionError{"NOT_READY", "FOCUS must be explicitly enabled"}, false
	}
	if r.Action == pb.Action_MOVE_TO && !s.PositionReferenced {
		return &actionError{"NOT_READY", "FOCUS MOVE_TO requires explicit position-set in this controller session"}, false
	}
	delta := big.NewInt(r.DeltaSteps)
	if r.Action == pb.Action_MOVE_TO {
		delta.Sub(big.NewInt(r.PositionSteps), big.NewInt(s.Position))
	}
	delta.Abs(delta)
	if s.MaxFiniteSteps == 0 || delta.Cmp(new(big.Int).SetUint64(uint64(s.MaxFiniteSteps))) > 0 {
		return &actionError{"RANGE", "FOCUS displacement exceeds actual confirmed maximum"}, false
	}
	c.mu.RLock()
	deadline := c.leaseDeadlines[device.FOCUS]
	busy := c.stopObligations[device.FOCUS] != 0
	for _, v := range c.active {
		if v.axis == device.FOCUS {
			busy = true
		}
	}
	c.mu.RUnlock()
	if busy {
		return &actionError{"BUSY", "FOCUS already has an active operation; no queue"}, false
	}
	leaseCtx, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()
	cmd := device.Command{Kind: device.Move, Axis: device.FOCUS, Rate: r.RateMhz, Delta: r.DeltaSteps}
	if r.Action == pb.Action_MOVE_TO {
		cmd.Kind = device.MoveTo
		cmd.Position = r.PositionSteps
	}
	a, err := c.send(leaseCtx, j, cmd)
	return err, a.Running
}
func focusConfiguration(cfg *pb.AxisConfiguration, a device.Axis) ([]device.Command, error) {
	if a != device.FOCUS {
		return nil, nil
	}
	var out []device.Command
	if cfg.SetFocusHoldMode {
		if cfg.FocusHoldMode != "AUTO_OFF" && cfg.FocusHoldMode != "HOLD" {
			return nil, errors.New("hold mode must be AUTO_OFF or HOLD")
		}
		out = append(out, device.Command{Kind: device.SetFocusHoldMode, Axis: a, HoldMode: cfg.FocusHoldMode})
	}
	if cfg.SetFocusOffDelay {
		if cfg.FocusOffDelayMs > 60000 {
			return nil, errors.New("focus off delay must be0..60000ms")
		}
		out = append(out, device.Command{Kind: device.SetFocusOffDelay, Axis: a, Value: cfg.FocusOffDelayMs})
	}
	if cfg.SetFocusSettle {
		if cfg.FocusSettleMs < 1 || cfg.FocusSettleMs > 60000 {
			return nil, errors.New("focus settle must be1..60000ms")
		}
		out = append(out, device.Command{Kind: device.SetFocusSettle, Axis: a, Value: cfg.FocusSettleMs})
	}
	if cfg.SetFocusMaxFinite {
		if cfg.FocusMaxFiniteSteps == 0 {
			return nil, errors.New("focus maximum finite displacement must be positive")
		}
		out = append(out, device.Command{Kind: device.SetFocusMaxFinite, Axis: a, Value: cfg.FocusMaxFiniteSteps})
	}
	return out, nil
}
