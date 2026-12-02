package control

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"google.golang.org/protobuf/proto"
	pb "mount-service/gen/mount/v1"
	"wasd/internal/client"
	"wasd/internal/config"
)

type axisRuntime struct {
	finiteID    string
	finiteEpoch string
	view        AxisView
	version     uint64
	leaseEpoch  string
	renewed     time.Time
}
type action struct {
	operatorGeneration uint64
	versions           map[pb.Axis]uint64
	kind               string
	body               *pb.Mutation
	axes               []pb.Axis
	generation         uint64
}
type cleanup struct {
	lease               *pb.Lease
	epoch               string
	generation, version uint64
}
type Controller struct {
	t                                          client.Transport
	cfg                                        config.Config
	ctx                                        context.Context
	cancel                                     context.CancelFunc
	wg                                         sync.WaitGroup
	closeOnce                                  sync.Once
	mu                                         sync.Mutex
	s                                          State
	down                                       map[Key]bool
	axes                                       map[pb.Axis]*axisRuntime
	generation                                 uint64
	operatorGeneration                         uint64
	epoch                                      string
	session                                    uint32
	cleanups                                   map[string]cleanup
	safety                                     *pb.Mutation
	safetyFocus                                *pb.Mutation
	normalWake, urgentWake, safetyWake, notify chan struct{}
	refreshWake                                chan struct{}
	focusUrgentWake                            chan struct{}
	actions                                    chan action
	lanes                                      [6]sync.Mutex
	safetyBusy                                 bool
}

func New(t client.Transport, cfg config.Config) *Controller {
	c := &Controller{t: t, cfg: cfg, down: make(map[Key]bool), axes: make(map[pb.Axis]*axisRuntime), cleanups: make(map[string]cleanup), normalWake: make(chan struct{}, 1), urgentWake: make(chan struct{}, 1), safetyWake: make(chan struct{}, 1), notify: make(chan struct{}, 1), refreshWake: make(chan struct{}, 1), focusUrgentWake: make(chan struct{}, 1), actions: make(chan action, 8)}
	c.s = State{RateFocus: cfg.RateFocus, InvertFocus: cfg.InvertFocus, Pressed: make(map[Key]bool), Blocked: make(map[Key]bool), Axes: make(map[pb.Axis]AxisView), Reason: "Ручное управление выключено", RateRA: cfg.RateRA, RateDEC: cfg.RateDEC, PrecisionFactor: cfg.PrecisionFactor, InvertRA: cfg.InvertRA, InvertDEC: cfg.InvertDEC}
	for _, a := range []pb.Axis{pb.Axis_RA, pb.Axis_DEC, pb.Axis_FOCUS} {
		c.axes[a] = &axisRuntime{}
	}
	return c
}
func (c *Controller) Start(ctx context.Context) error {
	if err := c.cfg.Validate(); err != nil {
		return err
	}
	c.ctx, c.cancel = context.WithCancel(ctx)
	c.wg.Add(8)
	go c.pollLoop()
	go c.normalLoop()
	go c.urgentLoop(false)
	go c.urgentLoop(true)
	go c.safetyLoop()
	go c.renewLoop()
	go c.freshnessLoop()
	go c.finiteLoop()
	if watcher, ok := c.t.(client.Watcher); ok {
		c.wg.Add(1)
		go c.watchLoop(watcher)
	}
	return nil
}
func (c *Controller) Notifications() <-chan struct{} { return c.notify }
func wake(ch chan struct{}) {
	select {
	case ch <- struct{}{}:
	default:
	}
}
func (c *Controller) changedLocked() { c.s.Revision++; wake(c.notify) }
func (c *Controller) Snapshot() State {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := c.s
	s.Pressed = make(map[Key]bool)
	for k, v := range c.s.Pressed {
		s.Pressed[k] = v
	}
	s.Blocked = make(map[Key]bool)
	for k, v := range c.s.Blocked {
		s.Blocked[k] = v
	}
	s.Axes = make(map[pb.Axis]AxisView)
	if s.Service != nil {
		s.Service = proto.Clone(s.Service).(*pb.StatusResponse)
	}
	for a, r := range c.axes {
		v := r.view
		if v.Lease != nil {
			v.Lease = proto.Clone(v.Lease).(*pb.Lease)
		}
		if v.State != nil {
			v.State = proto.Clone(v.State).(*pb.AxisState)
		}
		s.Axes[a] = v
	}
	return s
}
func movement(k Key) bool { return k == W || k == A || k == S || k == D || k == Q || k == E }
func (c *Controller) inputActiveLocked() bool {
	return c.s.ManualAllowed && c.s.Focused && !c.s.Minimized && !c.s.TextEntry && !c.s.DialogOpen && c.telemetryFreshLocked()
}
func (c *Controller) recomputeLocked() {
	precision := c.s.Pressed[ShiftLeft] || c.s.Pressed[ShiftRight]
	c.s.Precision = precision
	for _, a := range []pb.Axis{pb.Axis_RA, pb.Axis_DEC, pb.Axis_FOCUS} {
		r := c.axes[a]
		desired := int64(0)
		if c.inputActiveLocked() && r.view.Prepared && r.view.MaxRateMhz > 0 {
			pos, neg := D, A
			rate := c.cfg.RateRA
			invert := c.cfg.InvertRA
			if a == pb.Axis_DEC {
				pos, neg = W, S
				rate = c.cfg.RateDEC
				invert = c.cfg.InvertDEC
			}
			if a == pb.Axis_FOCUS {
				pos, neg = E, Q
				rate = c.cfg.RateFocus
				invert = c.cfg.InvertFocus
			}
			if precision {
				rate = int64(math.Round(float64(rate) * c.cfg.PrecisionFactor))
				if a == pb.Axis_FOCUS {
					rate = c.cfg.PrecisionFocusRate
				}
				if rate < 1 {
					rate = 1
				}
			}
			if rate > r.view.MaxRateMhz {
				rate = r.view.MaxRateMhz
			}
			if c.s.Pressed[pos] != c.s.Pressed[neg] {
				if c.s.Pressed[pos] {
					desired = rate
				} else {
					desired = -rate
				}
				if invert {
					desired = -desired
				}
			}
		}
		if desired != r.view.DesiredMhz {
			r.version++
			r.view.DesiredMhz = desired
			if a == pb.Axis_FOCUS && (r.view.Finite || r.view.FinitePending) && desired != 0 {
				r.view.Finite = false
				r.view.FinitePending = false
				r.finiteID = ""
				c.releaseLocked(a)
			}
			if desired == 0 && !r.view.Finite && !r.view.FinitePending {
				c.releaseLocked(a)
			}
		}
	}
	wake(c.normalWake)
	c.changedLocked()
}
func (c *Controller) KeyDown(k Key, repeat bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if repeat || c.down[k] {
		return
	}
	c.down[k] = true
	if k == Space {
		c.stopLocked(pb.Action_STOP_MOUNT, "STOP: отпустите клавиши и разрешите управление снова")
		return
	}
	if k == Escape {
		c.s.CloseRequested = true
		c.inhibitLocked("Выход из ручного управления")
		return
	}
	if k == Plus || k == Minus {
		factor := c.cfg.SpeedStep
		if k == Minus {
			factor = 1 / factor
		}
		c.scaleLocked(factor)
		return
	}
	if c.s.Blocked[k] || !c.inputActiveLocked() {
		if movement(k) {
			c.s.Blocked[k] = true
		}
		return
	}
	c.s.Pressed[k] = true
	c.recomputeLocked()
}
func (c *Controller) KeyUp(k Key) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.down, k)
	delete(c.s.Blocked, k)
	delete(c.s.Pressed, k)
	c.recomputeLocked()
}
func (c *Controller) inhibitLocked(reason string) {
	c.generation++
	c.operatorGeneration++
	c.s.ManualAllowed = false
	c.s.Preparing = false
	c.s.Reason = reason
	for k, held := range c.down {
		if held && movement(k) {
			c.s.Blocked[k] = true
		}
	}
	c.s.Pressed = make(map[Key]bool)
	c.s.Precision = false
	for _, a := range []pb.Axis{pb.Axis_RA, pb.Axis_DEC, pb.Axis_FOCUS} {
		r := c.axes[a]
		r.version++
		r.view.DesiredMhz = 0
		r.view.Prepared = false
		r.view.Finite = false
		r.view.FinitePending = false
		r.finiteID = ""
		c.releaseLocked(a)
	}
	c.changedLocked()
	wake(c.normalWake)
}
func (c *Controller) releaseLocked(a pb.Axis) {
	r := c.axes[a]
	if r.view.Lease == nil {
		return
	}
	l := proto.Clone(r.view.Lease).(*pb.Lease)
	r.view.Lease = nil
	r.view.LastSentMhz = 0
	r.view.Releasing = true
	c.cleanups[l.Token] = cleanup{lease: l, epoch: r.leaseEpoch, generation: c.generation, version: r.version}
	c.wakeCleanup(a)
}
func (c *Controller) SetFocused(v bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.s.Focused = v
	if !v {
		c.inhibitLocked("Окно потеряло фокус: требуется новое разрешение")
	} else {
		c.changedLocked()
	}
}
func (c *Controller) SetMinimized(v bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.s.Minimized = v
	if v {
		c.inhibitLocked("Окно свёрнуто: ручное управление выключено")
	} else {
		c.changedLocked()
	}
}
func (c *Controller) SetTextEntry(v bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.s.TextEntry = v
	if v {
		c.inhibitLocked("Ввод текста: ручное управление выключено")
	} else {
		c.changedLocked()
	}
}
func (c *Controller) SetDialogOpen(v bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.s.DialogOpen = v
	if v {
		c.inhibitLocked("Открыт диалог: ручное управление выключено")
	} else {
		c.changedLocked()
	}
}
func (c *Controller) queueAction(a action) {
	c.mu.Lock()
	a.generation = c.generation
	a.operatorGeneration = c.operatorGeneration
	a.versions = make(map[pb.Axis]uint64)
	for _, axis := range a.axes {
		a.versions[axis] = c.axes[axis].version
	}
	c.mu.Unlock()
	select {
	case c.actions <- a:
		wake(c.normalWake)
	default:
		c.fault("Очередь действий занята; повторите явное действие")
	}
}
func (c *Controller) Arm() {
	c.queueAction(action{kind: "command", body: &pb.Mutation{Action: pb.Action_ARM}})
}
func (c *Controller) AllowManual(axes ...pb.Axis) {
	if len(axes) == 0 {
		axes = []pb.Axis{pb.Axis_RA, pb.Axis_DEC}
	}
	c.queueAction(action{kind: "allow", axes: append([]pb.Axis(nil), axes...)})
}
func (c *Controller) Disarm() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stopLocked(pb.Action_DISARM, "DISARM: управление выключено")
}
func (c *Controller) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stopLocked(pb.Action_STOP_MOUNT, "STOP: требуется новое разрешение")
}
func (c *Controller) Estop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stopLocked(pb.Action_EMERGENCY_STOP, "ESTOP: остановка запрошена")
}
func (c *Controller) stopLocked(kind pb.Action, reason string) {
	if kind == pb.Action_STOP_MOUNT {
		c.operatorGeneration++
		c.scopedInhibitLocked([]pb.Axis{pb.Axis_RA, pb.Axis_DEC}, reason)
	} else {
		c.inhibitLocked(reason)
	}
	c.chooseSafetyLocked(kind)
	wake(c.safetyWake)
}
func (c *Controller) SetTracking(v bool) {
	if v {
		c.queueAction(action{kind: "command", body: &pb.Mutation{Action: pb.Action_START_TRACKING}})
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.operatorGeneration++
	r := c.axes[pb.Axis_RA]
	r.version++
	r.view.DesiredMhz = 0
	r.view.Prepared = false
	r.view.Lease = nil
	r.view.LastSentMhz = 0
	for _, k := range []Key{A, D} {
		if c.down[k] {
			c.s.Blocked[k] = true
		}
		delete(c.s.Pressed, k)
	}
	for token, item := range c.cleanups {
		if item.lease.Axis == pb.Axis_RA {
			delete(c.cleanups, token)
		}
	}
	r.view.Releasing = false
	c.chooseSafetyLocked(pb.Action_STOP_TRACKING)
	c.changedLocked()
	wake(c.safetyWake)
}
func safetyRank(a pb.Action) int {
	switch a {
	case pb.Action_EMERGENCY_STOP:
		return 3
	case pb.Action_DISARM:
		return 2
	case pb.Action_STOP_MOUNT, pb.Action_STOP_ALL:
		return 1
	}
	return 0
}
func (c *Controller) chooseSafetyLocked(kind pb.Action) {
	c.chooseSafetyLockedAction(&pb.Mutation{Action: kind})
}
func (c *Controller) chooseSafetyLockedAction(body *pb.Mutation) {
	kind := body.Action
	if kind == pb.Action_STOP_AXIS && body.Axis == pb.Axis_FOCUS {
		c.safetyFocus = body
		return
	}
	if kind == pb.Action_STOP_ALL || kind == pb.Action_EMERGENCY_STOP || kind == pb.Action_DISARM {
		c.safetyFocus = nil
	}
	if c.safety == nil || safetyRank(kind) >= safetyRank(c.safety.Action) {
		c.safety = body
	}
}
func (c *Controller) scaleLocked(f float64) {
	c.cfg.RateRA = scaled(c.cfg.RateRA, f)
	c.cfg.RateDEC = scaled(c.cfg.RateDEC, f)
	c.s.RateRA = c.cfg.RateRA
	c.s.RateDEC = c.cfg.RateDEC
	c.recomputeLocked()
}
func scaled(v int64, f float64) int64 {
	n := math.Round(float64(v) * f)
	if n < 1 {
		return 1
	}
	if n > float64(math.MaxInt32) {
		return math.MaxInt32
	}
	return int64(n)
}
func (c *Controller) SetRates(ra, dec int64) {
	if ra < 1 || dec < 1 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cfg.RateRA = ra
	c.cfg.RateDEC = dec
	c.s.RateRA = ra
	c.s.RateDEC = dec
	c.recomputeLocked()
}
func (c *Controller) SetInversion(ra, dec bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cfg.InvertRA = ra
	c.cfg.InvertDEC = dec
	c.s.InvertRA = ra
	c.s.InvertDEC = dec
	c.recomputeLocked()
}
func (c *Controller) fault(reason string) { c.mu.Lock(); defer c.mu.Unlock(); c.inhibitLocked(reason) }
func (c *Controller) deadline() (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.ctx, time.Duration(c.cfg.RPCDeadlineMS)*time.Millisecond)
}
func (c *Controller) Close() error {
	c.closeOnce.Do(func() {
		c.mu.Lock()
		c.inhibitLocked("Приложение закрывается")
		c.mu.Unlock()
		limit := time.NewTimer(2 * time.Second)
		defer limit.Stop()
		ticker := time.NewTicker(10 * time.Millisecond)
		defer ticker.Stop()
		for {
			c.mu.Lock()
			pending := len(c.cleanups) > 0 || c.safety != nil || c.safetyFocus != nil || c.safetyBusy
			for _, r := range c.axes {
				pending = pending || r.view.Acquiring || r.view.Releasing
			}
			c.mu.Unlock()
			if !pending {
				break
			}
			select {
			case <-limit.C:
				goto done
			case <-ticker.C:
			}
		}
	done:
		if c.cancel != nil {
			c.cancel()
			c.wg.Wait()
		}
		_ = c.t.Close()
	})
	return nil
}
func operationError(o *pb.Operation) error {
	if o == nil {
		return errors.New("пустой ответ сервиса")
	}
	if o.State == pb.OperationState_FAILED || o.State == pb.OperationState_UNKNOWN || o.State == pb.OperationState_CANCELLED {
		return fmt.Errorf("%s: %s %s", o.State, o.ErrorCode, o.Message)
	}
	return nil
}
