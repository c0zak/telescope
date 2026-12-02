package control

import (
	"errors"
	"fmt"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	pb "mount-service/gen/mount/v1"
	"wasd/internal/client"
)

var errObsolete = errors.New("action revoked before admission")

func (c *Controller) perform(epoch string, body *pb.Mutation) (*pb.Operation, error) {
	return c.performGuarded(epoch, body, nil)
}
func (c *Controller) performGuarded(epoch string, body *pb.Mutation, guard func() bool) (*pb.Operation, error) {
	lane := 0
	switch client.Lane(body) {
	case "ra":
		lane = 1
	case "dec":
		lane = 2
	case "safety":
		lane = 3
	case "focus":
		lane = 4
	}
	if body.Action == pb.Action_RELEASE_LEASE && body.Axis == pb.Axis_FOCUS {
		lane = 5
	}
	c.lanes[lane].Lock()
	defer c.lanes[lane].Unlock()
	if guard != nil && !guard() {
		return nil, errObsolete
	}

	ctx, cancel := c.deadline()
	prepared, err := c.t.Prepare(ctx, epoch, body)
	cancel()
	if err != nil {
		return nil, err
	}
	if guard != nil && !guard() {
		return nil, errObsolete
	}
	var op *pb.Operation
	for attempt := 0; attempt < 3; attempt++ {
		ctx, cancel = c.deadline()
		op, err = c.t.Execute(ctx, prepared)
		cancel()
		if err == nil {
			if op == nil {
				return nil, errors.New("empty operation")
			}
			if op.State != pb.OperationState_PENDING {
				return op, operationError(op)
			}
		} else if status.Code(err) != codes.Unavailable && status.Code(err) != codes.DeadlineExceeded {
			return op, err
		}
		if c.ctx.Err() != nil {
			return op, c.ctx.Err()
		}
		select {
		case <-c.ctx.Done():
			return op, c.ctx.Err()
		case <-time.After(20 * time.Millisecond):
		}
	}
	if err == nil {
		err = errors.New("operation result remains pending; no fresh-ID replay")
	}
	return op, err
}
func (c *Controller) readOnce() error {
	ctx, cancel := c.deadline()
	snapshot, err := c.t.Read(ctx)
	cancel()
	if err != nil {
		c.mu.Lock()
		c.s.Connected = false
		c.s.Trusted = false
		if c.s.ManualAllowed || c.s.Preparing || c.hasWorkLocked() {
			c.inhibitLocked("Связь с Mount Service потеряна: " + err.Error())
		} else {
			c.s.Reason = "Нет связи с Mount Service: " + err.Error()
			c.changedLocked()
		}
		c.mu.Unlock()
		return err
	}
	c.apply(snapshot)
	return nil
}
func (c *Controller) hasWorkLocked() bool {
	for _, r := range c.axes {
		if r.view.Lease != nil || r.view.Acquiring || r.view.DesiredMhz != 0 {
			return true
		}
	}
	return false
}
func (c *Controller) pollLoop() {
	defer c.wg.Done()
	_ = c.readOnce()
	lastRefresh := time.Now()
	ticker := time.NewTicker(time.Duration(c.cfg.PollIntervalMS) * time.Millisecond)
	defer ticker.Stop()
	timer := time.NewTimer(time.Hour)
	timer.Stop()
	defer timer.Stop()
	var pending <-chan time.Time
	refresh := func() {
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		pending = nil
		_ = c.readOnce()
		lastRefresh = time.Now()
	}
	for {
		select {
		case <-c.ctx.Done():
			return
		case <-c.refreshWake:
			remaining := 50*time.Millisecond - time.Since(lastRefresh)
			if remaining <= 0 {
				refresh()
			} else if pending == nil {
				timer.Reset(remaining)
				pending = timer.C
			}
		case <-pending:
			refresh()
		case <-ticker.C:
			refresh()
		}
	}
}
func fresh(ts int64, age time.Duration) bool {
	if ts == 0 {
		return false
	}
	d := time.Since(time.Unix(0, ts))
	return d >= -time.Second && d <= age
}
func (c *Controller) apply(v client.Snapshot) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if v.Info == nil || v.Status == nil || v.Configuration == nil {
		return
	}
	epochChanged := c.epoch != "" && c.epoch != v.Info.ServiceInstanceId
	sessionChanged := c.session != 0 && c.session != v.Status.Session
	if epochChanged || sessionChanged {
		c.inhibitLocked("Экземпляр сервиса/сессия Arduino изменились: требуется новое разрешение")
		for token, cl := range c.cleanups {
			if cl.epoch != v.Info.ServiceInstanceId {
				delete(c.cleanups, token)
			}
		}
	}
	c.epoch = v.Info.ServiceInstanceId
	c.session = v.Status.Session
	c.s.Connected = true
	c.s.Simulated = v.Info.Simulated
	c.s.FocusAvailable = false
	for _, axis := range v.Info.Axes {
		if axis == pb.Axis_FOCUS && v.Info.Capabilities["focus"] {
			c.s.FocusAvailable = true
		}
	}
	c.s.Service = proto.Clone(v.Status).(*pb.StatusResponse)
	c.s.LastUpdate = v.ReceivedAt
	age := time.Duration(c.cfg.StaleAfterMS) * time.Millisecond
	common := c.epoch != "" && v.Status.Session != 0 && v.Status.LinkState == "READY" && v.Status.Linked && !v.Status.Stale && fresh(v.Status.ReceivedAtUnixNano, age) && (v.Status.Fault == "" || v.Status.Fault == "NONE")
	c.s.Trusted = common
	badPrepared := false
	for _, a := range []pb.Axis{pb.Axis_RA, pb.Axis_DEC, pb.Axis_FOCUS} {
		r := c.axes[a]
		r.view.State = nil
		r.view.MaxRateMhz = 0
		r.view.StepsPerDegree = 0
		for _, st := range v.Status.Axes {
			if st.Axis == a {
				r.view.State = proto.Clone(st).(*pb.AxisState)
			}
		}
		for _, cfg := range v.Configuration.Axes {
			if cfg.Axis == a {
				if cfg.MaxRateMhz != nil && cfg.MaxRateMhz.Source == pb.Source_CONFIRMED && cfg.MaxRateMhz.Session == v.Status.Session && cfg.MaxRateMhz.Value > 0 {
					r.view.MaxRateMhz = cfg.MaxRateMhz.Value
				}
				r.view.StepsPerDegree = cfg.StepsPerDegree
			}
		}
		axisOK := common && r.view.State != nil && !r.view.State.Stale && fresh(r.view.State.ReceivedAtUnixNano, age) && r.view.MaxRateMhz > 0
		if r.view.Prepared && !axisOK {
			if a == pb.Axis_FOCUS {
				c.focusFaultLocked("FOCUS telemetry/limits unavailable; manual focus disabled")
			} else {
				badPrepared = true
			}
		}
	}
	if (!common || badPrepared) && (c.s.ManualAllowed || c.s.Preparing || c.hasWorkLocked()) {
		c.inhibitLocked("Телеметрия/пределы недостоверны: ручное управление выключено")
	}
	c.recomputeLocked()
}
func (c *Controller) normalLoop() {
	defer c.wg.Done()
	for {
		select {
		case <-c.ctx.Done():
			return
		case a := <-c.actions:
			c.runAction(a)
			continue
		default:
		}
		select {
		case <-c.ctx.Done():
			return
		case a := <-c.actions:
			c.runAction(a)
		case <-c.normalWake:
			for _, a := range []pb.Axis{pb.Axis_RA, pb.Axis_DEC, pb.Axis_FOCUS} {
				c.runAxis(a)
			}
		}
	}
}
func (c *Controller) runAction(a action) {
	c.mu.Lock()
	valid := c.actionCurrentLocked(a)
	epoch := c.epoch
	trusted := c.telemetryFreshLocked()
	focused := c.s.Focused && !c.s.Minimized && !c.s.TextEntry && !c.s.DialogOpen
	fault := ""
	if c.s.Service != nil {
		fault = c.s.Service.Fault
	}
	c.mu.Unlock()
	if !valid {
		return
	}
	if epoch == "" || !trusted {
		if a.body != nil && a.body.Action == pb.Action_ARM && fault != "" && fault != "NONE" {
			c.fault("ARM не отправлен: блокировка Mount Service " + fault)
		} else {
			c.fault("Нет свежего состояния Mount Service")
		}
		return
	}
	if a.kind == "finite" {
		c.runFinite(a, epoch)
		return
	}
	if a.kind == "command" {
		guard := c.commandGuard(a, epoch)
		_, err := c.performGuarded(epoch, a.body, guard)
		if err != nil && !errors.Is(err, errObsolete) {
			c.fault(err.Error())
		}
		_ = c.readOnce()
		return
	}
	if a.kind != "allow" {
		return
	}
	if !focused {
		c.fault("Разрешение ручного управления требует активного окна")
		return
	}
	c.mu.Lock()
	if !c.actionCurrentLocked(a) {
		c.mu.Unlock()
		return
	}
	c.s.Preparing = true
	c.s.Reason = "Подготовка драйверов"
	for k, held := range c.down {
		if held && keyInAxes(k, a.axes) {
			c.s.Blocked[k] = true
		}
	}
	for k := range c.s.Pressed {
		if keyInAxes(k, a.axes) {
			delete(c.s.Pressed, k)
		}
	}
	c.changedLocked()
	armed := c.s.Service != nil && c.s.Service.Armed
	c.mu.Unlock()
	if !armed {
		c.fault("Сначала явно выполните ARM")
		return
	}
	for _, axis := range a.axes {
		if axis != pb.Axis_RA && axis != pb.Axis_DEC && axis != pb.Axis_FOCUS {
			c.fault("Неизвестная ось")
			return
		}
		c.mu.Lock()
		r := c.axes[axis]
		ok := c.actionCurrentLocked(a) && c.s.Trusted && r.view.MaxRateMhz > 0 && r.view.State != nil && !r.view.State.Stale && fresh(r.view.State.ReceivedAtUnixNano, time.Duration(c.cfg.StaleAfterMS)*time.Millisecond)
		enabled := ok && r.view.State.Enabled
		c.mu.Unlock()
		if !ok {
			c.fault("Нет подтверждённых пределов/состояния оси")
			return
		}
		if !enabled {
			if _, err := c.performGuarded(epoch, &pb.Mutation{Action: pb.Action_ENABLE_AXIS, Axis: axis}, c.allowGuard(a, epoch)); err != nil {
				c.fault(err.Error())
				return
			}
			if err := c.readOnce(); err != nil {
				return
			}
		}
		c.mu.Lock()
		stillValid := c.actionCurrentLocked(a) && c.epoch == epoch && c.s.Trusted && c.axes[axis].view.State != nil && c.axes[axis].view.State.Enabled
		c.mu.Unlock()
		if !stillValid {
			c.fault("ENABLE не подтверждён актуальным состоянием")
			return
		}
	}
	select {
	case <-c.ctx.Done():
		return
	case <-time.After(3 * time.Millisecond):
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.actionCurrentLocked(a) || c.epoch != epoch || !c.s.Trusted {
		return
	}
	for _, axis := range a.axes {
		c.axes[axis].view.Prepared = true
	}
	c.s.Preparing = false
	c.s.ManualAllowed = true
	c.s.Reason = "Ручное управление разрешено; нажмите клавиши заново"
	c.recomputeLocked()
}
func (c *Controller) runAxis(a pb.Axis) {
	c.mu.Lock()
	r := c.axes[a]
	if !c.inputActiveLocked() || !r.view.Prepared || r.view.DesiredMhz == 0 || r.view.Acquiring || r.view.Releasing {
		c.mu.Unlock()
		return
	}
	desired, version, epoch, generation := r.view.DesiredMhz, r.version, c.epoch, c.generation
	if r.view.Lease == nil {
		r.view.Acquiring = true
		c.changedLocked()
		c.mu.Unlock()
		op, err := c.performGuarded(epoch, &pb.Mutation{Action: pb.Action_ACQUIRE_LEASE, Axis: a, LeaseTtlMs: c.cfg.LeaseTTLMS}, c.axisGuard(a, generation, version, epoch, ""))
		c.mu.Lock()
		r = c.axes[a]
		r.view.Acquiring = false
		stale := generation != c.generation || version != r.version || c.epoch != epoch || !c.inputActiveLocked() || r.view.DesiredMhz == 0
		if op != nil && op.Lease != nil {
			l := proto.Clone(op.Lease).(*pb.Lease)
			if stale || err != nil {
				c.cleanups[l.Token] = cleanup{lease: l, epoch: epoch, generation: generation, version: version}
				r.view.Releasing = true
				c.wakeCleanup(a)
			} else {
				r.view.Lease = l
				r.leaseEpoch = epoch
				r.renewed = time.Now()
			}
		}
		c.changedLocked()
		c.mu.Unlock()
		if err != nil && !stale {
			if a == pb.Axis_FOCUS {
				c.focusFailure("Аренда FOCUS не подтверждена: "+err.Error(), op, err)
			} else {
				c.fault("Аренда не подтверждена: " + err.Error())
			}
		}
		wake(c.normalWake)
		return
	}
	if r.view.LastSentMhz == desired {
		c.mu.Unlock()
		return
	}
	lease := proto.Clone(r.view.Lease).(*pb.Lease)
	c.mu.Unlock()
	op, err := c.performGuarded(epoch, &pb.Mutation{Action: pb.Action_SET_RATE, Axis: a, RateMhz: desired, LeaseToken: lease.Token, LeaseGeneration: lease.Generation}, c.axisGuard(a, generation, version, epoch, lease.Token))
	c.mu.Lock()
	r = c.axes[a]
	current := generation == c.generation && version == r.version && c.epoch == epoch && r.view.Lease != nil && r.view.Lease.Token == lease.Token && r.view.DesiredMhz == desired
	if err == nil && op != nil && current {
		r.view.LastSentMhz = desired
	}
	c.changedLocked()
	c.mu.Unlock()
	if err != nil && current && !errors.Is(err, errObsolete) {
		if a == pb.Axis_FOCUS {
			c.focusFailure("FOCUS rate: "+err.Error(), op, err)
		} else {
			c.fault("Скорость не подтверждена: " + err.Error())
		}
	}
	wake(c.normalWake)
}
func (c *Controller) urgentLoop(focusOnly bool) {
	signal := c.urgentWake
	if focusOnly {
		signal = c.focusUrgentWake
	}
	defer c.wg.Done()
	for {
		select {
		case <-c.ctx.Done():
			return
		case <-signal:
			for {
				c.mu.Lock()
				var token string
				var item cleanup
				for k, v := range c.cleanups {
					if (v.lease.Axis == pb.Axis_FOCUS) != focusOnly {
						continue
					}
					token, item = k, v
					break
				}
				c.mu.Unlock()
				if token == "" {
					break
				}
				op, err := c.perform(item.epoch, &pb.Mutation{Action: pb.Action_RELEASE_LEASE, Axis: item.lease.Axis, LeaseToken: item.lease.Token, LeaseGeneration: item.lease.Generation})
				c.mu.Lock()
				delete(c.cleanups, token)
				r := c.axes[item.lease.Axis]
				r.view.Releasing = false
				obsolete := c.epoch != item.epoch
				staleCleanup := item.generation != c.generation || item.version != r.version
				knownRejected := op != nil && (op.State == pb.OperationState_FAILED || op.State == pb.OperationState_CANCELLED)
				knownRejected = knownRejected || status.Code(err) == codes.FailedPrecondition || status.Code(err) == codes.NotFound
				// A later axis stop may already have revoked this token. A known rejection
				// of its stale cleanup must not disable an unrelated current axis. Unknown
				// transport/outcome failures retain fail-closed handling.
				obsolete = obsolete || staleCleanup && knownRejected
				c.changedLocked()
				c.mu.Unlock()
				if err != nil && !obsolete {
					c.fault("Освобождение не подтверждено; renewal прекращён: " + err.Error())
				}
				wake(c.normalWake)
			}
		}
	}
}
func (c *Controller) safetyLoop() {
	defer c.wg.Done()
	for {
		select {
		case <-c.ctx.Done():
			return
		case <-c.safetyWake:
			for {
				c.mu.Lock()
				body := c.safety
				c.safety = nil
				if body == nil {
					body = c.safetyFocus
					c.safetyFocus = nil
				}
				epoch := c.epoch
				if body != nil {
					c.safetyBusy = true
				}
				c.mu.Unlock()
				if body == nil {
					break
				}
				var err error
				if epoch == "" {
					err = errors.New("нет известного экземпляра Mount Service")
				} else {
					_, err = c.perform(epoch, body)
				}
				c.mu.Lock()
				c.safetyBusy = false
				if err != nil {
					c.s.Reason = "Остановка не подтверждена: " + err.Error()
				} else {
					c.s.Reason = "Остановка подтверждена Mount Service"
				}
				c.changedLocked()
				c.mu.Unlock()
				_ = c.readOnce()
			}
		}
	}
}
func (c *Controller) renewLoop() {
	defer c.wg.Done()
	ticker := time.NewTicker(time.Duration(c.cfg.RenewEveryMS) * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-c.ctx.Done():
			return
		case <-ticker.C:
			for _, a := range []pb.Axis{pb.Axis_RA, pb.Axis_DEC, pb.Axis_FOCUS} {
				c.mu.Lock()
				r := c.axes[a]
				if !c.inputActiveLocked() || r.view.DesiredMhz == 0 && !r.view.Finite && !r.view.FinitePending || r.view.Lease == nil {
					c.mu.Unlock()
					continue
				}
				l := proto.Clone(r.view.Lease).(*pb.Lease)
				epoch, generation := r.leaseEpoch, c.generation
				c.mu.Unlock()
				op, err := c.performGuarded(epoch, &pb.Mutation{Action: pb.Action_RENEW_LEASE, Axis: a, LeaseToken: l.Token, LeaseGeneration: l.Generation, LeaseTtlMs: c.cfg.LeaseTTLMS}, c.leaseGuard(a, generation, epoch, l.Token))
				c.mu.Lock()
				r = c.axes[a]
				current := generation == c.generation && r.view.Lease != nil && r.view.Lease.Token == l.Token
				if err == nil && op != nil && op.Lease != nil && current {
					r.view.Lease = proto.Clone(op.Lease).(*pb.Lease)
					r.renewed = time.Now()
				}
				c.mu.Unlock()
				if err != nil && current && !errors.Is(err, errObsolete) {
					if a == pb.Axis_FOCUS {
						c.focusFailure("FOCUS renewal: "+err.Error(), op, err)
					} else {
						c.fault(fmt.Sprintf("Аренда %s потеряна: %v", a, err))
					}
				}
			}
		}
	}
}

func (c *Controller) telemetryFreshLocked() bool {
	age := time.Duration(c.cfg.StaleAfterMS) * time.Millisecond
	if !c.s.Trusted || !c.s.Connected || c.s.LastUpdate.IsZero() || time.Since(c.s.LastUpdate) > age || c.s.Service == nil || !fresh(c.s.Service.ReceivedAtUnixNano, age) {
		return false
	}
	for a, r := range c.axes {
		if a == pb.Axis_FOCUS {
			continue
		}
		if r.view.Prepared && (r.view.State == nil || !fresh(r.view.State.ReceivedAtUnixNano, age)) {
			return false
		}
	}
	return true
}
func (c *Controller) freshnessLoop() {
	defer c.wg.Done()
	tick := time.NewTicker(25 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-c.ctx.Done():
			return
		case <-tick.C:
			c.mu.Lock()
			if c.s.Trusted && !c.telemetryFreshLocked() {
				c.s.Trusted = false
				if c.s.ManualAllowed || c.s.Preparing || c.hasWorkLocked() {
					c.inhibitLocked("Телеметрия устарела: требуется новое разрешение")
				} else {
					c.changedLocked()
				}
			}
			if c.axes[pb.Axis_FOCUS].view.Prepared && !c.focusFreshLocked() {
				c.focusFaultLocked("FOCUS telemetry stale; explicit permission required")
			}
			c.mu.Unlock()
		}
	}
}
func (c *Controller) actionGuard(g uint64, epoch string) func() bool {
	return func() bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		return g == c.generation && c.epoch == epoch && c.telemetryFreshLocked() && c.s.Focused && !c.s.Minimized && !c.s.DialogOpen && !c.s.TextEntry
	}
}
func (c *Controller) axisGuard(a pb.Axis, g, v uint64, epoch, token string) func() bool {
	return func() bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		r := c.axes[a]
		return g == c.generation && v == r.version && epoch == c.epoch && c.inputActiveLocked() && (a != pb.Axis_FOCUS || c.focusFreshLocked()) && r.view.DesiredMhz != 0 && (token == "" || r.view.Lease != nil && r.view.Lease.Token == token)
	}
}

func (c *Controller) leaseGuard(a pb.Axis, g uint64, epoch, token string) func() bool {
	return func() bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		r := c.axes[a]
		return g == c.generation && epoch == c.epoch && c.inputActiveLocked() && (a != pb.Axis_FOCUS || c.focusFreshLocked()) && (r.view.DesiredMhz != 0 || r.view.Finite || r.view.FinitePending) && r.view.Lease != nil && r.view.Lease.Token == token
	}
}

func (c *Controller) watchLoop(w client.Watcher) {
	defer c.wg.Done()
	notices := w.Watch(c.ctx)
	for {
		select {
		case <-c.ctx.Done():
			return
		case n, ok := <-notices:
			if !ok {
				return
			}
			c.mu.Lock()
			focusInvalid := n.FocusInvalid
			invalid := n.Invalid || n.Epoch != "" && c.epoch != "" && n.Epoch != c.epoch
			if s := n.Status; s != nil && (c.s.Service == nil || n.Epoch != c.epoch || n.Sequence >= c.s.Service.EventSequence) {
				invalid = invalid || s.Stale || s.LinkState != "READY" || !s.Linked || s.Fault != "" && s.Fault != "NONE" || c.session != 0 && s.Session != c.session
				if c.s.ManualAllowed && !s.Armed {
					invalid = true
				}
				age := time.Duration(c.cfg.StaleAfterMS) * time.Millisecond
				invalid = invalid || !fresh(s.ReceivedAtUnixNano, age)
				for axis, r := range c.axes {
					if axis == pb.Axis_FOCUS {
						continue
					}
					if !r.view.Prepared {
						continue
					}
					found := false
					for _, a := range s.Axes {
						if a.Axis == axis {
							found = true
							invalid = invalid || a.Stale || !a.Enabled || !fresh(a.ReceivedAtUnixNano, age)
						}
					}
					if !found {
						invalid = true
					}
				}
			}
			if focusInvalid && c.axes[pb.Axis_FOCUS].view.Prepared {
				c.focusFaultLocked("FOCUS state changed; explicit permission required")
			}
			if invalid {
				c.s.Trusted = false
				reason := n.Reason
				if reason == "" {
					reason = "Состояние подписки Mount Service требует синхронизации"
				}
				if c.s.ManualAllowed || c.s.Preparing || c.hasWorkLocked() {
					c.inhibitLocked(reason)
				} else {
					c.s.Reason = reason
					c.changedLocked()
				}
			}
			c.mu.Unlock()
			wake(c.refreshWake)
		}
	}
}

// Deliberate ARM and tracking button actions are independent of the manual keyboard pad.
// Healthy authoritative state, epoch and revocation generation remain required.
// ENABLE and motion continue to use their stronger input-focus guards.
func (c *Controller) operatorGuard(g uint64, epoch string) func() bool {
	return func() bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		return g == c.generation && epoch == c.epoch && c.telemetryFreshLocked()
	}
}
