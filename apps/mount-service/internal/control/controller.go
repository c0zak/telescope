package control

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	pb "mount-service/gen/mount/v1"
	"mount-service/internal/config"
	"mount-service/internal/device"
	"mount-service/internal/operations"
)

type job struct {
	req          *pb.Mutation
	id           string
	axis         device.Axis
	gen, global  uint64
	reply        chan struct{}
	internal     bool
	restore      bool
	requestCtx   context.Context
	admitted     bool
	gate         chan struct{}
	released     bool
	preflightErr error
	stopGens     map[device.Axis]uint64
}
type pending struct {
	axis   device.Axis
	cancel context.CancelFunc
}
type active struct {
	axis             device.Axis
	gen              uint64
	action           pb.Action
	session, request uint32
}
type wireKey struct{ s, r uint32 }
type Controller struct {
	focusAdmissions            map[string]bool
	adapter                    device.Adapter
	cfg                        config.Config
	instance                   string
	registry                   *operations.Registry
	ctx                        context.Context
	cancel                     context.CancelFunc
	wg                         sync.WaitGroup
	normal, urgent             chan *job
	mu                         sync.RWMutex
	generation                 map[device.Axis]uint64
	stopConfirmed              map[device.Axis]uint64
	stopObligations            map[device.Axis]uint64
	global                     uint64
	uncertainEpoch             uint64
	leases                     map[device.Axis]*pb.Lease
	leaseDeadlines             map[device.Axis]time.Time
	pending                    map[string]pending
	active                     map[string]active
	wire                       map[wireKey]string
	early                      map[wireKey]device.Event
	tracking, trackingAccepted bool
	trackingRate               int64
	closing                    bool
	closeOnce                  sync.Once
	closeErr                   error
	estopLatch                 chan struct{}
	safetyFault                bool
	latchPending               bool
	audit                      chan AuditRecord
	auditDropped               atomic.Uint64
	lastSession                uint32
	lastLink                   device.LinkState
	sequence                   uint64
	subscribers                map[uint64]chan *pb.Event
	nextSubscriber             uint64
}

func New(a device.Adapter, cfg config.Config) *Controller {
	instance := operations.UUID()
	return &Controller{focusAdmissions: make(map[string]bool), adapter: a, cfg: cfg, instance: instance, trackingRate: cfg.TrackingRate, registry: operations.New(instance, cfg.MaxClients, cfg.MaxOperations), audit: make(chan AuditRecord, 128), estopLatch: make(chan struct{}, 1), normal: make(chan *job, cfg.QueueSize), urgent: make(chan *job, 16), generation: map[device.Axis]uint64{device.RA: 1, device.DEC: 1, device.FOCUS: 1}, stopConfirmed: make(map[device.Axis]uint64), stopObligations: make(map[device.Axis]uint64), leases: make(map[device.Axis]*pb.Lease), leaseDeadlines: make(map[device.Axis]time.Time), pending: make(map[string]pending), active: make(map[string]active), wire: make(map[wireKey]string), early: make(map[wireKey]device.Event), subscribers: make(map[uint64]chan *pb.Event)}
}
func (c *Controller) InstanceID() string { return c.instance }
func (c *Controller) Start(ctx context.Context) error {
	c.ctx, c.cancel = context.WithCancel(ctx)
	if err := c.adapter.Start(c.ctx); err != nil {
		return err
	}
	snapshot := c.adapter.Snapshot()
	c.mu.Lock()
	c.lastSession = snapshot.Session
	c.lastLink = snapshot.State
	c.mu.Unlock()
	c.wg.Add(4)
	go c.worker(c.normal)
	go c.urgentWorker()
	go c.events()
	go c.expiry()
	return nil
}
func (c *Controller) Close() error {
	c.closeOnce.Do(func() { c.closeErr = c.close() })
	return c.closeErr
}
func (c *Controller) close() error {
	if c.cancel == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(c.cfg.RequestTimeoutMS+500)*time.Millisecond)
	defer cancel()
	c.mu.Lock()
	c.closing = true
	c.mu.Unlock()
	c.clearAll("SERVICE_SHUTDOWN", pb.OperationState_UNKNOWN)
	_, disarmErr := c.adapter.Send(ctx, device.Command{Kind: device.Disarm})
	c.cancel()
	err := c.adapter.Close()
	c.wg.Wait()
	c.clearAll("SERVICE_SHUTDOWN", pb.OperationState_UNKNOWN)
	if err == nil {
		err = disarmErr
	}
	return err
}
func axis(a pb.Axis) device.Axis {
	if a == pb.Axis_FOCUS {
		return device.FOCUS
	}
	if a == pb.Axis_RA {
		return device.RA
	}
	if a == pb.Axis_DEC {
		return device.DEC
	}
	return ""
}
func protoAxis(a device.Axis) pb.Axis {
	if a == device.FOCUS {
		return pb.Axis_FOCUS
	}
	if a == device.RA {
		return pb.Axis_RA
	}
	if a == device.DEC {
		return pb.Axis_DEC
	}
	return pb.Axis_AXIS_UNSPECIFIED
}
func actionAxis(r *pb.Mutation) device.Axis {
	switch r.Action {
	case pb.Action_START_TRACKING, pb.Action_STOP_TRACKING, pb.Action_SET_TRACKING_RATE:
		return device.RA
	}
	return axis(r.Axis)
}
func urgent(a pb.Action) bool {
	switch a {
	case pb.Action_DISARM, pb.Action_DISABLE_AXIS, pb.Action_STOP_AXIS, pb.Action_STOP_MOUNT, pb.Action_STOP_ALL, pb.Action_EMERGENCY_STOP, pb.Action_STOP_TRACKING, pb.Action_RELEASE_LEASE:
		return true
	}
	return false
}
func (c *Controller) Execute(ctx context.Context, r *pb.Mutation) (*pb.Operation, error) {
	if ctx.Err() != nil {
		return nil, status.FromContextError(ctx.Err()).Err()
	}
	op, fresh, err := c.registry.Begin(r)
	if status.Code(err) == codes.ResourceExhausted && r != nil && r.ExpectedServiceInstanceId == c.instance && urgent(r.Action) && validateRequest(r) == nil {
		valid := true
		if r.Action == pb.Action_RELEASE_LEASE {
			_, e := c.lease(r, actionAxis(r))
			valid = e == nil
		}
		if valid {
			c.latchSafety(nil, "SAFETY_LEDGER_EXHAUSTED")
		}
	}
	if err != nil || !fresh {
		return op, err
	}
	j := &job{req: proto.Clone(r).(*pb.Mutation), id: op.Id, axis: actionAxis(r), reply: make(chan struct{}, 1), requestCtx: ctx}
	c.record(AuditRecord{Kind: "mutation_requested", Operation: op, Request: proto.Clone(r).(*pb.Mutation)})
	if err := validateRequest(r); err != nil {
		c.fail(j, "INVALID_ARGUMENT", err)
		return c.registry.Get(op.Id)
	}
	if r.Axis == pb.Axis_FOCUS && !c.focusAvailable() {
		c.fail(j, "UNSUPPORTED", errors.New("FOCUS is not available in controller CAPS"))
		return c.registry.Get(op.Id)
	}
	c.mu.RLock()
	closing := c.closing
	c.mu.RUnlock()
	if closing {
		c.fail(j, "SERVICE_CLOSING", errors.New("service is shutting down"))
		return c.registry.Get(op.Id)
	}
	if j.axis == device.FOCUS && (r.Action == pb.Action_MOVE_RELATIVE || r.Action == pb.Action_MOVE_TO || r.Action == pb.Action_SET_RATE) {
		finite := r.Action != pb.Action_SET_RATE
		c.mu.Lock()
		busy := false
		for _, isFinite := range c.focusAdmissions {
			if finite || isFinite {
				busy = true
			}
		}
		for _, v := range c.active {
			if v.axis == device.FOCUS && (finite || v.action == pb.Action_MOVE_RELATIVE || v.action == pb.Action_MOVE_TO) {
				busy = true
			}
		}
		if !busy {
			c.focusAdmissions[j.id] = finite
		}
		c.mu.Unlock()
		if busy {
			c.fail(j, "BUSY", errors.New("FOCUS has a pending or active conflicting motion; no queue"))
			return c.registry.Get(op.Id)
		}
	}
	c.mu.RLock()
	j.gen = c.generation[j.axis]
	j.global = c.global
	c.mu.RUnlock()
	if r.Action == pb.Action_RENEW_LEASE {
		c.finish(j, c.renew(j), false)
		return c.registry.Get(op.Id)
	}
	if urgent(r.Action) {
		j.gate = make(chan struct{})
		select {
		case c.urgent <- j:
			if r.Action == pb.Action_RELEASE_LEASE {
				j.preflightErr = c.releaseAdmission(j)
			} else {
				c.revoke(j, true)
			}
			close(j.gate)
		case <-c.ctx.Done():
			c.fail(j, "SERVICE_STOPPED", c.ctx.Err())
		default:
			c.latchSafety(j, "SAFETY_QUEUE_FULL")
		}
	} else {
		select {
		case c.normal <- j:
		case <-c.ctx.Done():
			c.fail(j, "SERVICE_STOPPED", c.ctx.Err())
		case <-ctx.Done():
			c.fail(j, "CANCELLED_BEFORE_QUEUE", ctx.Err())
		default:
			c.fail(j, "QUEUE_FULL", errors.New("bounded command queue is full"))
		}
	}

	select {
	case <-j.reply:
		return c.registry.Get(op.Id)
	case <-ctx.Done():
		return nil, status.FromContextError(ctx.Err()).Err()
	case <-c.ctx.Done():
		return nil, status.Error(codes.Unavailable, "service stopped")
	}
}
func (c *Controller) worker(queue <-chan *job) {
	defer c.wg.Done()
	for {
		select {
		case <-c.ctx.Done():
			return
		case j := <-queue:
			c.executeJob(j)
		}
	}
}
func (c *Controller) executeJob(j *job) {
	ctx, cancel := context.WithCancel(c.ctx)
	defer cancel()
	if j.gate != nil {
		select {
		case <-j.gate:
		case <-c.ctx.Done():
			return
		}
	}
	if j.preflightErr != nil {
		c.finish(j, j.preflightErr, false)
		return
	}
	if !urgent(j.req.Action) && !j.internal && j.requestCtx != nil && j.requestCtx.Err() != nil {
		c.finish(j, j.requestCtx.Err(), false)
		return
	}
	if !urgent(j.req.Action) {
		c.mu.Lock()
		c.pending[j.id] = pending{j.axis, cancel}
		c.mu.Unlock()
		defer func() { c.mu.Lock(); delete(c.pending, j.id); c.mu.Unlock() }()
	}
	if j.internal {
		if !c.current(j) {
			return
		}
		if err := c.expireJob(ctx, j); err != nil && c.current(j) {
			c.latchSafety(nil, "LEASE_STOP_FAILED")
		}
		return
	}
	err, running := c.run(ctx, j)
	c.finish(j, err, running)
}
func (c *Controller) fail(j *job, code string, err error) {
	c.mu.Lock()
	delete(c.focusAdmissions, j.id)
	c.mu.Unlock()
	_, _ = c.registry.Update(j.id, func(o *pb.Operation) { o.State = pb.OperationState_FAILED; o.ErrorCode = code; o.Message = err.Error() })
	select {
	case j.reply <- struct{}{}:
	default:
	}
	c.publish(j.id, code)
}
func (c *Controller) finish(j *job, err error, running bool) {
	c.mu.Lock()
	delete(c.focusAdmissions, j.id)
	c.mu.Unlock()
	if j.internal {
		return
	}
	if err != nil && urgent(j.req.Action) && len(j.stopGens) > 0 && c.current(j) {
		c.latchSafety(j, "SAFETY_STOP_FAILED")
		return
	}
	if err != nil {
		state := pb.OperationState_FAILED
		code := "REJECTED"
		var classified *actionError
		if errors.As(err, &classified) {
			code = classified.code
		}
		var rejection *device.RejectedError
		if errors.As(err, &rejection) {
			code = rejection.Code
			if code == "CANCELLED" {
				state = pb.OperationState_CANCELLED
			}
		}
		if errors.Is(err, device.ErrUncertain) {
			state = pb.OperationState_UNKNOWN
			code = "SERIAL_UNCERTAIN"
			c.clearAll(code, pb.OperationState_UNKNOWN)
		} else if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			state = pb.OperationState_CANCELLED
			code = "EXPIRED_OR_SUPERSEDED"
		}
		_, _ = c.registry.Update(j.id, func(o *pb.Operation) {
			if operations.Terminal(o.State) {
				return
			}
			o.State = state
			o.ErrorCode = code
			o.Message = err.Error()
		})
	} else if !running {
		_, _ = c.registry.Update(j.id, func(o *pb.Operation) {
			if !operations.Terminal(o.State) {
				o.State = pb.OperationState_COMPLETED
			}
		})
	}
	select {
	case j.reply <- struct{}{}:
	default:
	}
	c.publish(j.id, "")
}
func (c *Controller) current(j *job) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return j.global == c.global && (j.axis == "" || j.gen == c.generation[j.axis])
}
func (c *Controller) ready(armed bool) error {
	c.mu.RLock()
	poisoned := c.safetyFault
	c.mu.RUnlock()
	if poisoned {
		return errors.New("safety stop obligation requires explicit fault recovery before movement")
	}
	s := c.adapter.Snapshot()
	if s.State != device.Ready || !s.System.Linked {
		return fmt.Errorf("controller is %s; movement is blocked", s.State)
	}
	if s.System.Fault != "" && s.System.Fault != "NONE" {
		return fmt.Errorf("controller fault %s", s.System.Fault)
	}
	if armed && !s.System.Armed {
		return errors.New("explicit ARM is required; tracking never automatically arms")
	}
	return nil
}
func (c *Controller) send(ctx context.Context, j *job, cmd device.Command) (device.Admission, error) {
	c.mu.RLock()
	retired := j.global < c.uncertainEpoch
	c.mu.RUnlock()
	if retired {
		return device.Admission{}, context.Canceled
	}
	if !urgent(j.req.Action) && !c.current(j) {
		return device.Admission{}, context.Canceled
	}
	wireCtx := ctx
	var cancel context.CancelFunc
	var stop func() bool
	if !urgent(j.req.Action) && !j.admitted && j.requestCtx != nil {
		wireCtx, cancel = context.WithCancel(ctx)
		stop = context.AfterFunc(j.requestCtx, cancel)
		if j.requestCtx.Err() != nil {
			cancel()
		}
		defer cancel()
		defer stop()
	}
	a, err := c.adapter.Send(wireCtx, cmd)
	if err != nil {
		return a, err
	}
	j.admitted = true
	if !j.internal {
		_, _ = c.registry.Update(j.id, func(o *pb.Operation) {
			o.WireSession = a.Session
			o.WireRequest = a.Request
			if a.Running && !operations.Terminal(o.State) {
				o.State = pb.OperationState_RUNNING
			}
		})
	}
	if a.Running {
		c.mu.Lock()
		current, _ := c.registry.Get(j.id)
		if j.global < c.uncertainEpoch || (current != nil && operations.Terminal(current.State)) {
			c.mu.Unlock()
			return a, nil
		}
		c.active[j.id] = active{j.axis, j.gen, j.req.Action, a.Session, a.Request}
		c.wire[wireKey{a.Session, a.Request}] = j.id
		e, early := c.early[wireKey{a.Session, a.Request}]
		delete(c.early, wireKey{a.Session, a.Request})
		alreadyStopped := c.stopConfirmed[j.axis] > j.gen
		c.mu.Unlock()
		if early {
			c.onEvent(e)
		} else if alreadyStopped {
			c.cancelActive(j.axis, "STOP_CONFIRMED")
		}
	}
	return a, nil
}
func (c *Controller) revoke(j *job, clearIntent bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	all := j.axis == ""
	mountOnly := all && j.req != nil && j.req.Action == pb.Action_STOP_MOUNT
	if all && !mountOnly {
		c.global++
	}
	for _, a := range []device.Axis{device.RA, device.DEC, device.FOCUS} {
		if mountOnly && a == device.FOCUS {
			continue
		}
		if !all && a != j.axis {
			continue
		}
		c.generation[a]++
		if j.req != nil {
			if j.stopGens == nil {
				j.stopGens = make(map[device.Axis]uint64)
			}
			j.stopGens[a] = c.generation[a]
			c.stopObligations[a] = c.generation[a]
		}
		delete(c.leases, a)
		delete(c.leaseDeadlines, a)
		for _, p := range c.pending {
			if (all && !mountOnly) || p.axis == a || p.axis == "" {
				p.cancel()
			}
		}
	}
	if clearIntent && (all || j.axis == device.RA) {
		c.tracking = false
		c.trackingAccepted = false
	}
	j.gen = c.generation[j.axis]
	j.global = c.global
}
func (c *Controller) cancelActive(a device.Axis, reason string) {
	c.mu.Lock()
	var ids []string
	for id, v := range c.active {
		if a == "" || v.axis == a {
			ids = append(ids, id)
			delete(c.active, id)
			delete(c.wire, wireKey{v.session, v.request})
		}
	}
	if a == "" {
		for _, ax := range []device.Axis{device.RA, device.DEC, device.FOCUS} {
			c.stopConfirmed[ax] = c.generation[ax]
		}
	} else {
		c.stopConfirmed[a] = c.generation[a]
	}
	c.mu.Unlock()
	for _, id := range ids {
		_, _ = c.registry.Update(id, func(o *pb.Operation) {
			if !operations.Terminal(o.State) {
				o.State = pb.OperationState_CANCELLED
				o.ErrorCode = reason
			}
		})
	}
}
func (c *Controller) clearAll(reason string, state pb.OperationState) {
	j := &job{}
	c.revoke(j, true)
	c.mu.Lock()
	c.uncertainEpoch = c.global
	c.stopObligations = make(map[device.Axis]uint64)
	c.active = make(map[string]active)
	c.wire = make(map[wireKey]string)
	c.early = make(map[wireKey]device.Event)
	c.focusAdmissions = make(map[string]bool)
	c.mu.Unlock()
	for _, o := range c.registry.Active() {
		_, _ = c.registry.Update(o.Id, func(v *pb.Operation) {
			v.State = state
			v.ErrorCode = reason
			v.Message = "result is not known after loss/reset; no automatic replay"
		})
	}
	c.publish("", reason)
}
func (c *Controller) lease(r *pb.Mutation, a device.Axis) (*pb.Lease, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	l := c.leases[a]
	if l == nil || l.OwnerClientInstanceId != r.ClientInstanceId || l.Token != r.LeaseToken || l.Generation != r.LeaseGeneration || !time.Now().Before(c.leaseDeadlines[a]) {
		return nil, errors.New("manual lease is missing, expired, or belongs to another client/generation")
	}
	return proto.Clone(l).(*pb.Lease), nil
}
func (c *Controller) releaseAdmission(j *job) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	l := c.leases[j.axis]
	if l == nil || l.OwnerClientInstanceId != j.req.ClientInstanceId || l.Token != j.req.LeaseToken || l.Generation != j.req.LeaseGeneration || !time.Now().Before(c.leaseDeadlines[j.axis]) {
		return errors.New("manual lease is missing, expired, or belongs to another client/generation")
	}
	j.restore = j.axis == device.RA && c.tracking
	delete(c.leases, j.axis)
	delete(c.leaseDeadlines, j.axis)
	c.generation[j.axis]++
	j.stopGens = map[device.Axis]uint64{j.axis: c.generation[j.axis]}
	c.stopObligations[j.axis] = c.generation[j.axis]
	for _, p := range c.pending {
		if p.axis == j.axis {
			p.cancel()
		}
	}
	j.gen = c.generation[j.axis]
	j.global = c.global
	j.released = true
	return nil
}
func (c *Controller) renew(j *job) error {
	if !j.axis.Valid() {
		return errors.New("axis RA/DEC required")
	}
	if _, err := c.lease(j.req, j.axis); err != nil {
		return err
	}
	ttl, err := leaseTTL(j.req.LeaseTtlMs)
	if err != nil {
		return err
	}
	c.mu.Lock()
	l := c.leases[j.axis]
	if l == nil || l.Token != j.req.LeaseToken || !time.Now().Before(c.leaseDeadlines[j.axis]) {
		c.mu.Unlock()
		return errors.New("lease expired before renewal")
	}
	deadline := time.Now().Add(ttl)
	c.leaseDeadlines[j.axis] = deadline
	l.ExpiresAtUnixNano = deadline.UnixNano()
	copy := proto.Clone(l).(*pb.Lease)
	c.mu.Unlock()
	_, _ = c.registry.Update(j.id, func(o *pb.Operation) { o.Lease = copy })
	return nil
}
func leaseTTL(ms uint32) (time.Duration, error) {
	if ms == 0 {
		ms = 1000
	}
	if ms < 500 || ms > 10000 {
		return 0, errors.New("manual lease TTL must be500..10000ms")
	}
	return time.Duration(ms) * time.Millisecond, nil
}
func (c *Controller) busy(a device.Axis, includePulse bool) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.stopObligations[a] != 0 {
		return true
	}
	if c.leases[a] != nil {
		return true
	}
	for _, v := range c.active {
		if v.axis == a && (v.action == pb.Action_MOVE_RELATIVE || v.action == pb.Action_MOVE_TO || includePulse && v.action == pb.Action_PULSE_GUIDE) {
			return true
		}
	}
	return false
}
func (c *Controller) restore(ctx context.Context, j *job) error {
	if !j.restore || !c.current(j) {
		return nil
	}
	c.mu.RLock()
	intent := c.tracking
	c.mu.RUnlock()
	if !intent {
		return nil
	}
	resumeCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	key := j.id + "/restore"
	if j.internal {
		key = operations.UUID() + "/restore"
	}
	c.mu.Lock()
	if j.gen != c.generation[device.RA] || j.global != c.global || !c.tracking {
		c.mu.Unlock()
		return nil
	}
	c.pending[key] = pending{device.RA, cancel}
	c.mu.Unlock()
	defer func() { c.mu.Lock(); delete(c.pending, key); c.mu.Unlock() }()
	if err := c.ready(true); err != nil {
		return err
	}
	if _, err := c.send(resumeCtx, j, device.Command{Kind: device.Rate, Axis: device.RA, Rate: c.trackRate()}); err != nil {
		return err
	}
	c.mu.Lock()
	if j.gen == c.generation[device.RA] && j.global == c.global && c.tracking {
		c.trackingAccepted = true
	}
	c.mu.Unlock()
	return nil
}
