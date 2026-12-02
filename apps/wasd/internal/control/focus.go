package control

import (
	"context"
	"errors"
	"google.golang.org/protobuf/proto"
	pb "mount-service/gen/mount/v1"
	"time"
)

func keyInAxes(k Key, axes []pb.Axis) bool {
	for _, a := range axes {
		if a == pb.Axis_RA && (k == A || k == D) || a == pb.Axis_DEC && (k == W || k == S) || a == pb.Axis_FOCUS && (k == Q || k == E) {
			return true
		}
	}
	return false
}
func (c *Controller) actionCurrentLocked(a action) bool {
	if a.generation != c.generation {
		return false
	}
	if a.kind == "command" && a.operatorGeneration != c.operatorGeneration {
		return false
	}
	for axis, v := range a.versions {
		if c.axes[axis].version != v {
			return false
		}
	}
	return true
}
func (c *Controller) allowGuard(a action, epoch string) func() bool {
	return func() bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		return c.actionCurrentLocked(a) && epoch == c.epoch && c.telemetryFreshLocked() && c.s.Focused && !c.s.Minimized && !c.s.DialogOpen && !c.s.TextEntry
	}
}
func (c *Controller) commandGuard(a action, epoch string) func() bool {
	return func() bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		return c.actionCurrentLocked(a) && epoch == c.epoch && c.telemetryFreshLocked()
	}
}
func (c *Controller) scopedInhibitLocked(axes []pb.Axis, reason string) {
	c.s.Preparing = false
	for _, a := range axes {
		r := c.axes[a]
		r.version++
		r.view.DesiredMhz = 0
		r.view.LastSentMhz = 0
		r.view.Prepared = false
		r.view.Lease = nil
		r.view.Releasing = false
		r.view.Finite = false
		r.view.FinitePending = false
		r.finiteID = ""
		for token, item := range c.cleanups {
			if item.lease.Axis == a {
				delete(c.cleanups, token)
			}
		}
	}
	for k, held := range c.down {
		if keyInAxes(k, axes) {
			if held {
				c.s.Blocked[k] = true
			}
			delete(c.s.Pressed, k)
		}
	}
	c.s.ManualAllowed = false
	for _, r := range c.axes {
		c.s.ManualAllowed = c.s.ManualAllowed || r.view.Prepared
	}
	c.s.Reason = reason
	c.changedLocked()
	wake(c.normalWake)
}
func (c *Controller) StopFocus() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.scopedInhibitLocked([]pb.Axis{pb.Axis_FOCUS}, "STOP FOCUS: требуется новое разрешение")
	c.chooseSafetyLockedAction(&pb.Mutation{Action: pb.Action_STOP_AXIS, Axis: pb.Axis_FOCUS})
	wake(c.safetyWake)
}
func (c *Controller) StopAll() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stopLocked(pb.Action_STOP_ALL, "STOP ALL: требуется новое разрешение")
}
func (c *Controller) SetFocusRate(rate int64) {
	if rate <= 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cfg.RateFocus = rate
	c.s.RateFocus = rate
	c.recomputeLocked()
}
func (c *Controller) SetFocusInversion(v bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cfg.InvertFocus = v
	c.s.InvertFocus = v
	c.recomputeLocked()
}
func (c *Controller) FocusNudge(delta int64) {
	c.queueFinite(&pb.Mutation{Action: pb.Action_MOVE_RELATIVE, Axis: pb.Axis_FOCUS, DeltaSteps: delta})
}
func (c *Controller) FocusMoveTo(pos int64) {
	c.queueFinite(&pb.Mutation{Action: pb.Action_MOVE_TO, Axis: pb.Axis_FOCUS, PositionSteps: pos})
}
func (c *Controller) FocusSetPosition(pos int64) {
	c.queueAction(action{kind: "command", body: &pb.Mutation{Action: pb.Action_SET_POSITION, Axis: pb.Axis_FOCUS, PositionSteps: pos}})
}
func (c *Controller) FocusInvalidateReference() {
	c.queueAction(action{kind: "command", body: &pb.Mutation{Action: pb.Action_CLEAR_FOCUS_REFERENCE, Axis: pb.Axis_FOCUS}})
}
func (c *Controller) ConfigureFocus(hold string, off, settle, max uint32) {
	c.queueAction(action{kind: "command", body: &pb.Mutation{Action: pb.Action_SET_AXIS_CONFIGURATION, Axis: pb.Axis_FOCUS, OperatorAuthorized: true, AxisConfiguration: &pb.AxisConfiguration{SetFocusHoldMode: true, FocusHoldMode: hold, SetFocusOffDelay: true, FocusOffDelayMs: off, SetFocusSettle: true, FocusSettleMs: settle, SetFocusMaxFinite: true, FocusMaxFiniteSteps: max}}})
}
func (c *Controller) queueFinite(body *pb.Mutation) {
	c.mu.Lock()
	r := c.axes[pb.Axis_FOCUS]
	if !c.focusFreshLocked() || !c.inputActiveLocked() || !r.view.Prepared || r.view.DesiredMhz != 0 || r.view.Finite || r.view.FinitePending || r.view.Acquiring || r.view.Releasing {
		c.s.Reason = "FOCUS BUSY/NOT_READY: конечное движение не поставлено в очередь"
		c.changedLocked()
		c.mu.Unlock()
		return
	}
	r.view.FinitePending = true
	body.RateMhz = c.cfg.RateFocus
	if body.RateMhz > r.view.MaxRateMhz {
		body.RateMhz = r.view.MaxRateMhz
	}
	c.changedLocked()
	c.mu.Unlock()
	c.queueAction(action{kind: "finite", body: body, axes: []pb.Axis{pb.Axis_FOCUS}})
}
func (c *Controller) finiteGuard(a action, epoch string) func() bool {
	return func() bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		r := c.axes[pb.Axis_FOCUS]
		return c.actionCurrentLocked(a) && epoch == c.epoch && c.inputActiveLocked() && c.focusFreshLocked() && r.view.Prepared && r.view.FinitePending && r.view.DesiredMhz == 0
	}
}
func (c *Controller) runFinite(a action, epoch string) {
	guard := c.finiteGuard(a, epoch)
	c.mu.Lock()
	r := c.axes[pb.Axis_FOCUS]
	lease := r.view.Lease
	c.mu.Unlock()
	if lease == nil {
		c.mu.Lock()
		c.axes[pb.Axis_FOCUS].view.Acquiring = true
		c.changedLocked()
		c.mu.Unlock()
		op, err := c.performGuarded(epoch, &pb.Mutation{Action: pb.Action_ACQUIRE_LEASE, Axis: pb.Axis_FOCUS, LeaseTtlMs: c.cfg.LeaseTTLMS}, guard)
		c.mu.Lock()
		c.axes[pb.Axis_FOCUS].view.Acquiring = false
		c.changedLocked()
		c.mu.Unlock()
		if op != nil && op.Lease != nil {
			lease = proto.Clone(op.Lease).(*pb.Lease)
			current := guard()
			c.mu.Lock()
			r = c.axes[pb.Axis_FOCUS]
			if !current || err != nil {
				c.cleanups[lease.Token] = cleanup{lease: lease, epoch: epoch, generation: a.generation, version: a.versions[pb.Axis_FOCUS]}
				r.view.Releasing = true
				c.wakeCleanup(pb.Axis_FOCUS)
			} else {
				r.view.Lease = lease
				r.leaseEpoch = epoch
				r.renewed = time.Now()
			}
			c.mu.Unlock()
		}
		if err != nil {
			if !errors.Is(err, errObsolete) {
				c.focusFailure("FOCUS lease: "+err.Error(), op, err)
			}
			return
		}
	}
	if lease == nil || !guard() {
		return
	}
	body := proto.Clone(a.body).(*pb.Mutation)
	body.LeaseToken = lease.Token
	body.LeaseGeneration = lease.Generation
	op, err := c.performGuarded(epoch, body, guard)
	c.mu.Lock()
	r = c.axes[pb.Axis_FOCUS]
	current := c.actionCurrentLocked(a) && r.view.FinitePending && r.view.Lease != nil && r.view.Lease.Token == lease.Token
	if current {
		r.view.FinitePending = false
		if err == nil && op != nil && op.State == pb.OperationState_RUNNING {
			r.view.Finite = true
			r.finiteID = op.Id
			r.finiteEpoch = epoch
		} else {
			c.releaseLocked(pb.Axis_FOCUS)
		}
		c.changedLocked()
	}
	c.mu.Unlock()
	if err != nil && current && !errors.Is(err, errObsolete) {
		c.focusFailure("FOCUS finite: "+err.Error(), op, err)
	}
	wake(c.normalWake)
}

type operationReader interface {
	GetOperation(context.Context, string, string) (*pb.Operation, error)
}

func (c *Controller) finiteLoop() {
	defer c.wg.Done()
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-c.ctx.Done():
			return
		case <-ticker.C:
			c.mu.Lock()
			r := c.axes[pb.Axis_FOCUS]
			id, epoch := r.finiteID, r.finiteEpoch
			c.mu.Unlock()
			if id == "" {
				continue
			}
			reader, ok := c.t.(operationReader)
			if !ok {
				c.fault("FOCUS operation result query unavailable")
				continue
			}
			ctx, cancel := c.deadline()
			op, err := reader.GetOperation(ctx, epoch, id)
			cancel()
			if err != nil {
				c.mu.Lock()
				current := c.axes[pb.Axis_FOCUS].finiteID == id && c.epoch == epoch
				c.mu.Unlock()
				if current {
					c.fault("FOCUS completion unknown: " + err.Error())
				}
				continue
			}
			if op == nil || op.State == pb.OperationState_RUNNING || op.State == pb.OperationState_PENDING {
				continue
			}
			c.mu.Lock()
			r = c.axes[pb.Axis_FOCUS]
			current := r.finiteID == id && c.epoch == epoch
			if current {
				r.view.Finite = false
				r.finiteID = ""
				if r.view.DesiredMhz == 0 {
					c.releaseLocked(pb.Axis_FOCUS)
				}
				c.changedLocked()
			}
			c.mu.Unlock()
			if current && op.State == pb.OperationState_UNKNOWN {
				c.fault("FOCUS completion UNKNOWN; no replay")
			}
		}
	}
}

func (c *Controller) focusFreshLocked() bool {
	r := c.axes[pb.Axis_FOCUS]
	return c.s.FocusAvailable && r.view.State != nil && !r.view.State.Stale && fresh(r.view.State.ReceivedAtUnixNano, time.Duration(c.cfg.StaleAfterMS)*time.Millisecond) && r.view.MaxRateMhz > 0
}
func (c *Controller) focusFaultLocked(reason string) {
	r := c.axes[pb.Axis_FOCUS]
	r.version++
	r.view.DesiredMhz = 0
	r.view.Prepared = false
	r.view.Finite = false
	r.view.FinitePending = false
	r.finiteID = ""
	c.releaseLocked(pb.Axis_FOCUS)
	for _, k := range []Key{Q, E} {
		if c.down[k] {
			c.s.Blocked[k] = true
		}
		delete(c.s.Pressed, k)
	}
	c.s.ManualAllowed = false
	for _, a := range c.axes {
		c.s.ManualAllowed = c.s.ManualAllowed || a.view.Prepared
	}
	c.s.Reason = reason
	c.changedLocked()
}

func (c *Controller) focusFailure(reason string, op *pb.Operation, err error) {
	if op != nil && (op.State == pb.OperationState_FAILED || op.State == pb.OperationState_CANCELLED) {
		c.mu.Lock()
		c.focusFaultLocked(reason)
		c.mu.Unlock()
		return
	}
	c.fault(reason)
}

func (c *Controller) wakeCleanup(a pb.Axis) {
	if a == pb.Axis_FOCUS {
		wake(c.focusUrgentWake)
	} else {
		wake(c.urgentWake)
	}
}
