package control

import (
	"context"
	"errors"
	"fmt"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	pb "mount-service/gen/mount/v1"
	"mount-service/internal/device"
	"mount-service/internal/operations"
)

type actionError struct{ code, message string }

func (e *actionError) Error() string { return e.code + ": " + e.message }

func validateRequest(r *pb.Mutation) error {
	allowed := map[protoreflect.FieldNumber]bool{1: true, 2: true, 3: true, 4: true}
	add := func(fields ...protoreflect.FieldNumber) {
		for _, n := range fields {
			allowed[n] = true
		}
	}
	axisRequired := false
	switch r.Action {
	case pb.Action_ARM, pb.Action_DISARM, pb.Action_CLEAR_FAULT, pb.Action_STOP_MOUNT, pb.Action_STOP_ALL, pb.Action_EMERGENCY_STOP, pb.Action_START_TRACKING, pb.Action_STOP_TRACKING:
	case pb.Action_ENABLE_AXIS, pb.Action_DISABLE_AXIS, pb.Action_STOP_AXIS, pb.Action_CLEAR_FOCUS_REFERENCE:
		axisRequired = true
		add(5)
	case pb.Action_SET_RATE:
		axisRequired = true
		add(5, 6, 12, 13)
	case pb.Action_MOVE_RELATIVE:
		axisRequired = true
		add(5, 6, 7, 12, 13)
	case pb.Action_MOVE_TO:
		axisRequired = true
		add(5, 6, 8, 12, 13)
	case pb.Action_PULSE_GUIDE:
		axisRequired = true
		add(5, 6, 9)
	case pb.Action_SET_POSITION:
		axisRequired = true
		add(5, 8)
	case pb.Action_SET_AXIS_CONFIGURATION:
		axisRequired = true
		add(5, 10, 15)
	case pb.Action_SET_HEARTBEAT, pb.Action_SET_TELEMETRY:
		add(11, 15)
	case pb.Action_SET_TRACKING_RATE:
		add(6)
	case pb.Action_ACQUIRE_LEASE:
		axisRequired = true
		add(5, 14)
	case pb.Action_RENEW_LEASE:
		axisRequired = true
		add(5, 12, 13, 14)
	case pb.Action_RELEASE_LEASE:
		axisRequired = true
		add(5, 12, 13)
	default:
		return errors.New("unsupported action")
	}
	var bad error
	r.ProtoReflect().Range(func(d protoreflect.FieldDescriptor, _ protoreflect.Value) bool {
		if !allowed[d.Number()] {
			bad = fmt.Errorf("field %s is not applicable to %s", d.Name(), r.Action)
			return false
		}
		return true
	})
	if bad != nil {
		return bad
	}
	if axisRequired && !axis(r.Axis).Valid() {
		return errors.New("axis RA, DEC or FOCUS required")
	}
	if r.Action == pb.Action_CLEAR_FOCUS_REFERENCE && r.Axis != pb.Axis_FOCUS {
		return errors.New("reference invalidation applies only to FOCUS")
	}
	if r.Action == pb.Action_PULSE_GUIDE && r.Axis == pb.Axis_FOCUS {
		return errors.New("PULSE is not supported on FOCUS")
	}
	if r.Axis != pb.Axis_FOCUS && (r.Action == pb.Action_MOVE_RELATIVE || r.Action == pb.Action_MOVE_TO) && (r.LeaseToken != "" || r.LeaseGeneration != 0) {
		return errors.New("mount finite operations do not use manual leases")
	}
	if r.Action == pb.Action_SET_RATE || r.Action == pb.Action_RENEW_LEASE || r.Action == pb.Action_RELEASE_LEASE || r.Axis == pb.Axis_FOCUS && (r.Action == pb.Action_MOVE_RELATIVE || r.Action == pb.Action_MOVE_TO) {
		if r.LeaseToken == "" || r.LeaseGeneration == 0 {
			return errors.New("manual lease token and generation required")
		}
	}
	if (r.Action == pb.Action_MOVE_RELATIVE || r.Action == pb.Action_MOVE_TO) && (r.RateMhz <= 0 || r.RateMhz > 1597444) {
		return errors.New("MOVE speed must be positive STEP mHz within hardware ceiling")
	}
	if r.Action == pb.Action_PULSE_GUIDE && (r.DurationMs < 1 || r.DurationMs > 60000) {
		return errors.New("pulse duration must be1..60000ms")
	}
	if r.RateMhz > 1597444 || r.RateMhz < -1597444 {
		return errors.New("rate/correction exceeds hardware ceiling")
	}
	if r.Action == pb.Action_ACQUIRE_LEASE || r.Action == pb.Action_RENEW_LEASE {
		_, err := leaseTTL(r.LeaseTtlMs)
		return err
	}
	return nil
}

func (c *Controller) run(ctx context.Context, j *job) (error, bool) {
	r := j.req
	a := j.axis
	if !urgent(r.Action) && !c.current(j) {
		return context.Canceled, false
	}
	send := func(cmd device.Command) (device.Admission, error) { return c.send(ctx, j, cmd) }
	switch r.Action {
	case pb.Action_ARM:
		if err := c.ready(false); err != nil {
			return err, false
		}
		_, err := send(device.Command{Kind: device.Arm})
		if err == nil {
			_, err = c.adapter.Send(ctx, device.Command{Kind: device.Status})
		}
		return err, false
	case pb.Action_CLEAR_FAULT:
		c.mu.RLock()
		pending := c.latchPending
		c.mu.RUnlock()
		if pending {
			return errors.New("safety stop has not yet been confirmed"), false
		}
		_, err := send(device.Command{Kind: device.ClearFault})
		if err == nil {
			_, err = c.adapter.Send(ctx, device.Command{Kind: device.Status})
			if err == nil {
				c.mu.Lock()
				c.safetyFault = false
				c.mu.Unlock()
			}
		}
		return err, false
	case pb.Action_DISARM, pb.Action_EMERGENCY_STOP, pb.Action_STOP_MOUNT, pb.Action_STOP_ALL, pb.Action_STOP_AXIS, pb.Action_STOP_TRACKING, pb.Action_DISABLE_AXIS:
		cmd := device.Command{Kind: device.Stop, Axis: a, Scope: device.ScopeAxis}
		switch r.Action {
		case pb.Action_DISARM:
			cmd.Kind = device.Disarm
			cmd.Axis = ""
		case pb.Action_EMERGENCY_STOP:
			cmd.Kind = device.Estop
			cmd.Axis = ""
		case pb.Action_STOP_MOUNT:
			cmd.Scope = device.ScopeMount
			cmd.Axis = ""
		case pb.Action_STOP_ALL:
			cmd.Scope = device.ScopeAll
			cmd.Axis = ""
		case pb.Action_DISABLE_AXIS:
			cmd.Kind = device.Disable
		}
		_, err := send(cmd)
		if err == nil {
			if r.Action == pb.Action_STOP_MOUNT {
				c.cancelActive(device.RA, "EXPLICIT_STOP")
				c.cancelActive(device.DEC, "EXPLICIT_STOP")
			} else {
				c.cancelActive(a, "EXPLICIT_STOP")
			}
			c.stopDone(j)
		}
		return err, false
	case pb.Action_ENABLE_AXIS:
		if err := c.ready(true); err != nil {
			return err, false
		}
		if c.busy(a, false) {
			return errors.New("axis is owned or busy"), false
		}
		_, err := send(device.Command{Kind: device.Enable, Axis: a})
		if err == nil {
			_, err = c.adapter.Send(ctx, device.Command{Kind: device.AxisStatusQuery, Axis: a})
		}
		return err, false
	case pb.Action_SET_RATE:
		if err := c.ready(true); err != nil {
			return err, false
		}
		lease, err := c.lease(r, a)
		if err != nil {
			return err, false
		}
		c.mu.RLock()
		deadline := c.leaseDeadlines[a]
		c.mu.RUnlock()
		_ = lease
		leaseCtx, cancel := context.WithDeadline(ctx, deadline)
		defer cancel()
		admission, err := c.send(leaseCtx, j, device.Command{Kind: device.Rate, Axis: a, Rate: r.RateMhz})
		if err != nil {
			return err, false
		}
		c.mu.Lock()
		current, _ := c.registry.Get(j.id)
		if j.global < c.uncertainEpoch || (current != nil && operations.Terminal(current.State)) {
			c.mu.Unlock()
			return nil, true
		}
		var old []string
		for id, v := range c.active {
			if v.axis == a && v.action == pb.Action_SET_RATE {
				old = append(old, id)
				delete(c.active, id)
			}
		}
		c.active[j.id] = active{a, j.gen, r.Action, admission.Session, admission.Request}
		stopped := c.stopConfirmed[a] > j.gen
		c.mu.Unlock()
		for _, id := range old {
			_, _ = c.registry.Update(id, func(o *pb.Operation) { o.State = pb.OperationState_CANCELLED; o.ErrorCode = "RATE_REPLACED" })
		}
		_, _ = c.registry.Update(j.id, func(o *pb.Operation) {
			if !operations.Terminal(o.State) {
				o.State = pb.OperationState_RUNNING
			}
		})
		if stopped {
			c.cancelActive(a, "STOP_CONFIRMED")
		}
		return nil, true
	case pb.Action_MOVE_RELATIVE, pb.Action_MOVE_TO, pb.Action_PULSE_GUIDE, pb.Action_SET_POSITION:
		needsArm := r.Action != pb.Action_SET_POSITION
		if err := c.ready(needsArm); err != nil {
			return err, false
		}
		if a == device.FOCUS && (r.Action == pb.Action_MOVE_RELATIVE || r.Action == pb.Action_MOVE_TO) {
			return c.focusFinite(ctx, j)
		}
		if c.busy(a, r.Action != pb.Action_SET_POSITION) {
			return errors.New("BUSY: axis owned by manual lease or conflicting finite operation"), false
		}
		if r.Action == pb.Action_PULSE_GUIDE && !c.adapter.Snapshot().Axes[a].Enabled {
			return &actionError{"NOT_READY", "guide axis must be explicitly enabled and settled"}, false
		}
		cmd := device.Command{Axis: a, Rate: r.RateMhz}
		switch r.Action {
		case pb.Action_MOVE_RELATIVE:
			cmd.Kind = device.Move
			cmd.Delta = r.DeltaSteps
		case pb.Action_MOVE_TO:
			cmd.Kind = device.MoveTo
			cmd.Position = r.PositionSteps
		case pb.Action_PULSE_GUIDE:
			cmd.Kind = device.Pulse
			cmd.DurationMS = r.DurationMs
		case pb.Action_SET_POSITION:
			cmd.Kind = device.Zero
			cmd.Position = r.PositionSteps
		}
		admission, err := send(cmd)
		if err == nil && a == device.FOCUS && r.Action == pb.Action_SET_POSITION {
			_, err = c.adapter.Send(ctx, device.Command{Kind: device.AxisStatusQuery, Axis: a})
		}
		return err, admission.Running
	case pb.Action_START_TRACKING:
		if err := c.ready(true); err != nil {
			return err, false
		}
		if c.busy(device.RA, false) {
			return errors.New("RA manual/finite control prevents tracking start"), false
		}
		if _, err := send(device.Command{Kind: device.Enable, Axis: device.RA}); err != nil {
			return err, false
		}
		select {
		case <-ctx.Done():
			return ctx.Err(), false
		case <-time.After(3 * time.Millisecond):
		}
		if !c.current(j) {
			return context.Canceled, false
		}
		if _, err := send(device.Command{Kind: device.Rate, Axis: device.RA, Rate: c.trackRate()}); err != nil {
			return err, false
		}
		c.mu.Lock()
		if j.gen == c.generation[device.RA] && j.global == c.global {
			c.tracking = true
			c.trackingAccepted = true
		}
		c.mu.Unlock()
		return nil, false
	case pb.Action_SET_TRACKING_RATE:
		if r.RateMhz == 0 {
			return errors.New("tracking rate must be nonzero"), false
		}
		observed := c.adapter.Snapshot().Axes[device.RA]
		max := observed.MaxRate
		if max == 0 {
			max = c.cfg.RA.MaxRate
		}
		if r.RateMhz > int64(max) || r.RateMhz < -int64(max) {
			return errors.New("tracking rate exceeds observed/default safe max"), false
		}
		c.mu.RLock()
		apply := c.tracking && c.leases[device.RA] == nil
		c.mu.RUnlock()
		if apply {
			if err := c.ready(true); err != nil {
				return err, false
			}
			if _, err := send(device.Command{Kind: device.Rate, Axis: device.RA, Rate: r.RateMhz}); err != nil {
				return err, false
			}
		}
		c.mu.Lock()
		if j.gen == c.generation[device.RA] && j.global == c.global {
			c.trackingRate = r.RateMhz
			if apply {
				c.trackingAccepted = true
			}
		}
		c.mu.Unlock()
		return nil, false
	case pb.Action_ACQUIRE_LEASE:
		if err := c.ready(true); err != nil {
			return err, false
		}
		if c.busy(a, false) {
			if a == device.FOCUS {
				return &actionError{"BUSY", "FOCUS already owned or moving"}, false
			}
			return errors.New("BUSY: axis already owned or slewing"), false
		}
		ttl, err := leaseTTL(r.LeaseTtlMs)
		if err != nil {
			return err, false
		}
		if _, err = send(device.Command{Kind: device.Stop, Axis: a, Scope: device.ScopeAxis}); err != nil {
			return err, false
		}
		c.cancelActive(a, "MANUAL_ACQUIRE")
		if !c.current(j) {
			return context.Canceled, false
		}
		c.mu.Lock()
		observed := c.adapter.Snapshot()
		if j.gen != c.generation[a] || j.global != c.global || observed.State != device.Ready || !observed.System.Armed || (observed.System.Fault != "" && observed.System.Fault != "NONE") {
			c.mu.Unlock()
			return context.Canceled, false
		}
		c.generation[a]++
		for id, p := range c.pending {
			if id != j.id && p.axis == a {
				p.cancel()
			}
		}
		j.gen = c.generation[a]
		deadline := time.Now().Add(ttl)
		l := &pb.Lease{Axis: r.Axis, OwnerClientInstanceId: r.ClientInstanceId, Token: operations.UUID(), Generation: j.gen, ExpiresAtUnixNano: deadline.UnixNano()}
		c.leaseDeadlines[a] = deadline
		c.leases[a] = l
		if a == device.RA {
			c.trackingAccepted = false
		}
		copy := proto.Clone(l).(*pb.Lease)
		c.mu.Unlock()
		_, _ = c.registry.Update(j.id, func(o *pb.Operation) { o.Lease = copy })
		return nil, false
	case pb.Action_RELEASE_LEASE:
		if !j.released {
			return errors.New("lease release was not admitted"), false
		}

		if _, err := send(device.Command{Kind: device.Stop, Axis: a, Scope: device.ScopeAxis}); err != nil {
			return err, false
		}
		c.cancelActive(a, "LEASE_RELEASED")
		c.stopDone(j)
		return c.restore(ctx, j), false
	case pb.Action_CLEAR_FOCUS_REFERENCE:
		if err := c.ready(false); err != nil {
			return err, false
		}
		if c.busy(a, true) {
			return errors.New("BUSY: focus is owned or moving"), false
		}
		_, err := send(device.Command{Kind: device.ClearFocusReference, Axis: device.FOCUS})
		if err == nil {
			_, err = c.adapter.Send(ctx, device.Command{Kind: device.AxisStatusQuery, Axis: device.FOCUS})
		}
		return err, false
	case pb.Action_SET_HEARTBEAT, pb.Action_SET_TELEMETRY, pb.Action_SET_AXIS_CONFIGURATION:
		if !r.OperatorAuthorized {
			return errors.New("explicit operator_authorized is required for controller configuration"), false
		}
		if err := c.ready(false); err != nil {
			return err, false
		}
		if c.adapter.Snapshot().System.Armed {
			return errors.New("configuration changes require DISARM first"), false
		}
		if r.Action == pb.Action_SET_HEARTBEAT {
			if r.Value < 500 || r.Value > 10000 || r.Value <= c.cfg.RequestTimeoutMS+c.cfg.HeartbeatIntervalMS+100 {
				return errors.New("watchdog incompatible with host response/heartbeat budget"), false
			}
			_, err := send(device.Command{Kind: device.SetHeartbeat, Value: r.Value})
			return err, false
		}
		if r.Action == pb.Action_SET_TELEMETRY {
			if r.Value != 0 && (r.Value < 250 || r.Value > 60000) {
				return errors.New("telemetry must be0or250..60000ms"), false
			}
			_, err := send(device.Command{Kind: device.SetTelemetry, Value: r.Value})
			return err, false
		}
		cfg := r.AxisConfiguration
		if cfg == nil {
			return errors.New("axis_configuration required"), false
		}
		if a != device.FOCUS && (cfg.SetFocusHoldMode || cfg.SetFocusOffDelay || cfg.SetFocusSettle || cfg.SetFocusMaxFinite) {
			return errors.New("focus configuration applies only to FOCUS"), false
		}
		if !cfg.SetMaxRate && !cfg.SetAcceleration && !cfg.SetLimits && !cfg.SetFocusHoldMode && !cfg.SetFocusOffDelay && !cfg.SetFocusSettle && !cfg.SetFocusMaxFinite {
			return errors.New("empty configuration change"), false
		}
		if cfg.SetMaxRate && (cfg.MaxRateMhz == 0 || cfg.MaxRateMhz > 1597444) {
			return errors.New("invalid maximum STEP mHz"), false
		}
		if cfg.SetAcceleration && (cfg.AccelerationMhzPerS == 0 || cfg.AccelerationMhzPerS > 2000000) {
			return errors.New("invalid acceleration"), false
		}
		if cfg.SetLimits && cfg.LimitsEnabled && cfg.LowSteps >= cfg.HighSteps {
			return errors.New("limits require low<high"), false
		}
		focusCmds, err := focusConfiguration(cfg, a)
		if err != nil {
			return err, false
		}
		var cmds []device.Command
		cmds = append(cmds, focusCmds...)
		if cfg.SetMaxRate {
			cmds = append(cmds, device.Command{Kind: device.SetMaxRate, Axis: a, Value: cfg.MaxRateMhz})
		}
		if cfg.SetAcceleration {
			cmds = append(cmds, device.Command{Kind: device.SetAcceleration, Axis: a, Value: cfg.AccelerationMhzPerS})
		}
		if cfg.SetLimits {
			cmds = append(cmds, device.Command{Kind: device.SetLimits, Axis: a, LimitsEnabled: cfg.LimitsEnabled, Low: cfg.LowSteps, High: cfg.HighSteps})
		}
		for _, cmd := range cmds {
			if _, err := send(cmd); err != nil {
				return fmt.Errorf("configuration is not atomic; prior confirmed fields remain: %w", err), false
			}
		}
		if a == device.FOCUS {
			_, err := c.adapter.Send(ctx, device.Command{Kind: device.ConfigGet, Axis: a})
			return err, false
		}
		return nil, false
	}
	return errors.New("unsupported action"), false
}
