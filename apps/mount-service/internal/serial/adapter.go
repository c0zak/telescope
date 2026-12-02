package serial

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"sync"
	"time"

	"mount-service/internal/device"
)

type Config struct {
	Port                                                                         string
	ConfirmedFirmware                                                            bool
	HeartbeatInterval, RequestTimeout, PollInterval, ReconnectDelay, StartupWait time.Duration
	QueueSize                                                                    int
	Trace                                                                        func(string)
	// Open is injectable for deterministic wire tests. Production leaves it nil.
	Open Opener
}
type Failure struct {
	Code                   string
	Cause                  error
	Session, Request       uint32
	BytesWritten           int
	Unknown, BoundaryKnown bool
}

func (f *Failure) Error() string {
	return fmt.Sprintf("%s (session=%d request=%d bytes=%d boundary=%t): %v", f.Code, f.Session, f.Request, f.BytesWritten, f.BoundaryKnown, f.Cause)
}
func (f *Failure) Unwrap() error        { return f.Cause }
func (f *Failure) Is(target error) bool { return target == device.ErrUncertain && f.Unknown }

type call struct {
	ctx     context.Context
	session uint32
	command device.Command
	body    string
	result  chan outcome
}
type outcome struct {
	admission device.Admission
	err       error
}
type attempt struct {
	call           *call
	id             uint32
	body           string
	wire           []byte
	sent, deadline time.Time
	acked          bool
	retries        int
}
type activeOperation struct {
	command          device.Command
	session, request uint32
	idleSince        time.Time
}
type received struct {
	frame frame
	err   error
}
type connection struct {
	port   Transport
	frames chan received
	cancel context.CancelFunc
	done   chan struct{}
}

type Adapter struct {
	cfg                  Config
	mu                   sync.RWMutex
	snapshot             device.Snapshot
	events               chan device.Event
	queue                chan *call
	safetyQueue          chan *call
	closeRequest         chan struct{}
	done                 chan struct{}
	ready                chan struct{}
	readyOnce            sync.Once
	closeErr             error
	startOnce, closeOnce sync.Once
	started              bool
	ctx                  context.Context
	cancel               context.CancelFunc
	traces               chan string
	// The following fields belong exclusively to the serial actor.
	session, next uint32
	identified    bool
	profile       string
	lastPingSent  time.Time
	active        map[uint32]activeOperation
	completed     []uint32
	deferred      []device.Event
	queued        []*call
	pollStep      int
	foreign       int
	closing       bool
	lastFailure   *Failure
	simulated     bool
}

func New(c Config) (*Adapter, error) {
	if c.HeartbeatInterval == 0 {
		c.HeartbeatInterval = 200 * time.Millisecond
	}
	if c.RequestTimeout == 0 {
		c.RequestTimeout = 500 * time.Millisecond
	}
	if c.PollInterval == 0 {
		c.PollInterval = time.Second
	}
	if c.ReconnectDelay == 0 {
		c.ReconnectDelay = time.Second
	}
	if c.StartupWait == 0 {
		c.StartupWait = 3 * time.Second
	}
	if c.QueueSize == 0 {
		c.QueueSize = 16
	}
	if c.QueueSize < 1 || c.QueueSize > 128 || c.HeartbeatInterval < 10*time.Millisecond || c.HeartbeatInterval > 250*time.Millisecond || c.RequestTimeout < 10*time.Millisecond || c.RequestTimeout > 5*time.Second || c.PollInterval < 10*time.Millisecond || c.ReconnectDelay < time.Millisecond || c.StartupWait < time.Millisecond {
		return nil, errors.New("invalid serial budgets")
	}
	if !c.ConfirmedFirmware {
		return nil, errors.New("explicit confirmed EQ3Controller firmware acknowledgement required before any port access")
	}
	if c.Open == nil {
		if c.Port == "" {
			return nil, errors.New("explicit serial device path required")
		}
		c.Open = func(context.Context) (Transport, error) { return openTTY(c.Port) }
	}
	a := &Adapter{cfg: c, events: make(chan device.Event, 128), queue: make(chan *call, c.QueueSize), safetyQueue: make(chan *call, 4), closeRequest: make(chan struct{}), done: make(chan struct{}), ready: make(chan struct{}), active: make(map[uint32]activeOperation)}
	a.snapshot = device.Snapshot{State: device.Disconnected, Axes: make(map[device.Axis]device.AxisStatus), Bounds: make(map[device.Axis]device.Bounds)}
	if c.Trace != nil {
		a.traces = make(chan string, 64)
	}
	return a, nil
}
func (a *Adapter) Start(ctx context.Context) error {
	var result error
	a.startOnce.Do(func() {
		if e := ctx.Err(); e != nil {
			result = e
			return
		}
		a.mu.Lock()
		a.started = true
		a.ctx, a.cancel = context.WithCancel(ctx)
		a.mu.Unlock()
		if a.traces != nil {
			go func() {
				for {
					select {
					case <-a.ctx.Done():
						return
					case s := <-a.traces:
						a.cfg.Trace(s)
					}
				}
			}()
		}
		go a.run()
	})
	if result == nil && a.simulated {
		select {
		case <-a.ready:
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(a.cfg.StartupWait):
			return errors.New("synthetic startup timeout")
		}
	}
	return result
}
func (a *Adapter) Events() <-chan device.Event { return a.events }
func clone(s device.Snapshot) device.Snapshot {
	o := s
	o.Axes = make(map[device.Axis]device.AxisStatus, len(s.Axes))
	for k, v := range s.Axes {
		o.Axes[k] = v
	}
	o.Bounds = make(map[device.Axis]device.Bounds, len(s.Bounds))
	for k, v := range s.Bounds {
		o.Bounds[k] = v
	}
	o.Identity.Axes = append([]device.Axis(nil), s.Identity.Axes...)
	o.Identity.Capabilities = make(map[string]bool, len(s.Identity.Capabilities))
	for k, v := range s.Identity.Capabilities {
		o.Identity.Capabilities[k] = v
	}
	return o
}
func (a *Adapter) Snapshot() device.Snapshot {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return clone(a.snapshot)
}
func (a *Adapter) trace(s string) {
	if a.traces != nil {
		select {
		case a.traces <- s:
		default:
		}
	}
}
func (a *Adapter) change(fn func(*device.Snapshot)) {
	a.mu.Lock()
	fn(&a.snapshot)
	a.snapshot.UpdatedAt = time.Now()
	a.mu.Unlock()
}
func (a *Adapter) state(state device.LinkState, err error) {
	a.change(func(s *device.Snapshot) {
		s.State = state
		if err != nil {
			s.LastError = err.Error()
		}
	})
	a.emit(device.Event{Kind: device.EventState, At: time.Now(), Snapshot: a.Snapshot()}, false)
}
func (a *Adapter) emit(e device.Event, critical bool) bool {
	if e.At.IsZero() {
		e.At = time.Now()
	}
	if e.Session == 0 && e.Kind != device.EventBoot {
		e.Session = a.session
	}
	if e.Snapshot.Axes == nil {
		e.Snapshot = a.Snapshot()
	}
	select {
	case a.events <- e:
		return true
	default:
	}
	if critical && len(a.deferred) < 16 {
		a.deferred = append(a.deferred, e)
	}
	return !critical
}
func (a *Adapter) flushEvents() bool {
	for len(a.deferred) > 0 {
		select {
		case a.events <- a.deferred[0]:
			a.deferred = a.deferred[1:]
		default:
			return false
		}
	}
	return true
}
func (a *Adapter) Send(ctx context.Context, c device.Command) (device.Admission, error) {
	var zero device.Admission
	if e := ctx.Err(); e != nil {
		return zero, e
	}
	if c.Axis == device.FOCUS && !a.Snapshot().Identity.Capabilities["focus"] {
		return zero, &device.RejectedError{Code: "UNSUPPORTED"}
	}
	body, e := commandBody(c)
	if e != nil {
		return zero, e
	}
	if c.Kind == device.SetHeartbeat {
		if e := a.validTiming(c.Value); e != nil {
			return zero, e
		}
	}
	s := a.Snapshot()
	if s.State != device.Ready {
		return zero, fmt.Errorf("serial not ready: %s: %w", s.State, device.ErrUncertain)
	}
	r := &call{ctx: ctx, session: s.Session, command: c, body: body, result: make(chan outcome, 1)}
	queue := a.queue
	if urgent(c) {
		queue = a.safetyQueue
	}
	select {
	case <-ctx.Done():
		return zero, ctx.Err()
	case <-a.done:
		return zero, io.EOF
	case queue <- r:
	default:
		return zero, errors.New("serial admission queue full")
	}
	select {
	case o := <-r.result:
		return o.admission, o.err
	case <-a.done:
		return zero, io.EOF
	}
}
func (a *Adapter) Close() error {
	a.mu.RLock()
	started := a.started
	a.mu.RUnlock()
	if !started {
		return nil
	}
	a.closeOnce.Do(func() { close(a.closeRequest) })
	if a.Snapshot().State != device.Ready {
		a.cancel()
	}
	<-a.done
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.closeErr
}
func nonce() (uint32, error) {
	for {
		var b [4]byte
		if _, e := rand.Read(b[:]); e != nil {
			return 0, e
		}
		n := binary.LittleEndian.Uint32(b[:])
		if n != 0 {
			return n, nil
		}
	}
}
func readFrames(ctx context.Context, p Transport, out chan<- received, done chan<- struct{}) {
	defer close(done)
	buf := make([]byte, 128)
	line := make([]byte, 0, maxResponse)
	send := func(v received) bool {
		select {
		case out <- v:
			return true
		case <-ctx.Done():
			return false
		}
	}
	for {
		n, e := p.Read(ctx, buf)
		if n < 0 || n > len(buf) {
			cause := e
			if cause == nil {
				cause = errors.New("transport Read contract violation")
			}
			send(received{err: fmt.Errorf("invalid transport read count%d: %w", n, cause)})
			return
		}
		for _, b := range buf[:n] {
			if b == '\n' {
				if len(line) > 0 && line[len(line)-1] == '\r' {
					line = line[:len(line)-1]
				}
				if len(line) > 0 {
					f, err := parseFrame(string(line))
					if !send(received{f, err}) {
						return
					}
				}
				line = line[:0]
				continue
			}
			if len(line) >= maxResponse+1 {
				send(received{err: errors.New("serial response exceeds bound")})
				return
			}
			line = append(line, b)
		}
		if e != nil {
			if ctx.Err() == nil {
				send(received{err: e})
			}
			return
		}
		if n == 0 {
			send(received{err: io.ErrNoProgress})
			return
		}
	}
}
func (a *Adapter) open(ctx context.Context) (*connection, error) {
	p, e := a.cfg.Open(ctx)
	if e != nil {
		return nil, e
	}
	if e = p.Reset(ctx); e != nil {
		_ = p.Close()
		return nil, fmt.Errorf("controller parser reset not established: %w", e)
	}
	// Keep reading until bounded shutdown DISARM can be verified; close owns it.
	rctx, cancel := context.WithCancel(context.Background())
	c := &connection{port: p, frames: make(chan received, 64), cancel: cancel, done: make(chan struct{})}
	go readFrames(rctx, p, c.frames, c.done)
	deadline := time.NewTimer(a.cfg.StartupWait)
	defer deadline.Stop()
	skipped := 0
	for {
		select {
		case <-ctx.Done():
			c.close()
			return nil, ctx.Err()
		case <-deadline.C:
			c.close()
			return nil, errors.New("fresh BOOT marker missing after explicit DTR reset; no wire commands sent")
		case r := <-c.frames:
			if r.err == nil {
				if version, ok := profileForBoot(r.frame.raw); ok {
					a.profile = version
					return c, nil
				}
			}
			skipped++
			if skipped > 32 {
				c.close()
				return nil, errors.New("unrecognized startup stream")
			}
		}
	}
}
func (c *connection) close() { c.cancel(); <-c.done; _ = c.port.Close() }
func (a *Adapter) newAttempt(c *call, body string) (*attempt, error) {
	if a.next == math.MaxUint32 {
		return nil, &Failure{Code: "RequestExhausted", Cause: errors.New("fresh session required"), Unknown: true, BoundaryKnown: true}
	}
	a.next++
	wire, e := encode(a.session, a.next, body)
	if e != nil {
		return nil, e
	}
	return &attempt{call: c, id: a.next, body: body, wire: wire}, nil
}
func (a *Adapter) write(ctx context.Context, c *connection, p *attempt) error {
	if p.body == "PING" && !a.identified {
		return errors.New("PING forbidden before verified HELLO and INFO")
	}
	if p.body != "DISARM" {
		select {
		case <-a.closeRequest:
			return context.Canceled
		default:
		}
	}
	if p.call != nil && p.call.session != a.session {
		return context.Canceled
	}
	// Caller cancellation is checked exactly before the first byte. Once a write
	// starts, only actor/deadline lifetime controls completing the command frame.
	if p.call != nil {
		if e := p.call.ctx.Err(); e != nil {
			return e
		}
	}
	wctx, cancel := context.WithTimeout(ctx, a.cfg.RequestTimeout)
	defer cancel()
	count := 0
	firstCtx, firstCancel := context.WithCancel(wctx)
	defer firstCancel()
	stopFirst := func() bool { return false }
	if p.call != nil {
		stopFirst = context.AfterFunc(p.call.ctx, firstCancel)
	}
	defer stopFirst()
	for count < len(p.wire) {
		writeCtx := wctx
		if count == 0 {
			writeCtx = firstCtx
		}
		n, e := c.port.Write(writeCtx, p.wire[count:])
		if n < 0 || n > len(p.wire)-count {
			e = errors.New("invalid transport write count")
			n = 0
		}
		count += n
		if n > 0 {
			stopFirst()
			if p.call != nil && p.call.ctx.Err() != nil && (errors.Is(e, context.Canceled) || errors.Is(e, context.DeadlineExceeded)) && wctx.Err() == nil {
				e = nil
			}
		}
		if count == 0 && p.call != nil && p.call.ctx.Err() != nil && (errors.Is(e, context.Canceled) || errors.Is(e, context.DeadlineExceeded)) && wctx.Err() == nil {
			return p.call.ctx.Err()
		}
		if e != nil || n == 0 {
			if e == nil {
				e = io.ErrNoProgress
			}
			code := "IOFailure"
			if count > 0 && count < len(p.wire) {
				code = "PartialWrite"
			}
			return &Failure{Code: code, Cause: e, Session: a.session, Request: p.id, BytesWritten: count, Unknown: count > 0, BoundaryKnown: count == 0 || count == len(p.wire)}
		}
	}
	p.sent = time.Now()
	p.deadline = p.sent.Add(a.cfg.RequestTimeout)
	if p.body == "PING" && p.retries == 0 {
		a.lastPingSent = p.sent
	}
	a.trace("TX " + string(p.wire))
	return nil
}
func (a *Adapter) initial(ctx context.Context, c *connection, body string) error {
	p, e := a.newAttempt(nil, body)
	if e != nil {
		return e
	}
	if e = a.write(ctx, c, p); e != nil {
		return e
	}
	timer := time.NewTimer(a.cfg.RequestTimeout)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
			return &Failure{Code: "InitialTimeout", Cause: context.DeadlineExceeded, Session: a.session, Request: p.id, Unknown: true, BoundaryKnown: true}
		case r := <-c.frames:
			if r.err != nil {
				return r.err
			}
			f := r.frame
			a.trace("RX " + f.raw)
			if f.kind == "EVENT" && f.tag == "BOOT" {
				return &Failure{Code: "ControllerReset", Cause: errors.New("BOOT during handshake"), Unknown: true, BoundaryKnown: true}
			}
			if f.session != a.session {
				continue
			}
			if f.request != p.id {
				if e = a.unsolicited(f); e != nil {
					return e
				}
				continue
			}
			if f.kind == "ACK" {
				if p.acked || f.running {
					return errors.New("unexpected handshake ACK")
				}
				p.acked = true
				continue
			}
			if f.kind == "ERR" {
				return fmt.Errorf("handshake %s: %s", body, f.code)
			}
			if !p.acked {
				return errors.New("handshake terminal without ACK")
			}
			if e = a.validateTerminal(p, f, false); e != nil {
				return e
			}
			return a.apply(p, f)
		}
	}
}
func (a *Adapter) handshake(ctx context.Context, c *connection) error {
	var e error
	previous := a.session
	for {
		a.session, e = nonce()
		if e != nil || a.session != previous {
			break
		}
	}
	if e != nil {
		return e
	}
	a.next = 0
	a.identified = false
	a.foreign = 0
	a.completed = nil
	a.change(func(s *device.Snapshot) {
		s.Session = a.session
		s.Bounds = make(map[device.Axis]device.Bounds)
		s.Identity = device.Identity{Simulated: a.simulated}
		s.Axes = make(map[device.Axis]device.AxisStatus)
	})
	if e = a.initial(ctx, c, "HELLO 1"); e != nil {
		return e
	}
	if e = a.initial(ctx, c, "INFO"); e != nil {
		return e
	}
	a.identified = true
	// No PING or command containing its historical G before both identity replies.
	for _, body := range []string{"PING", "CAPS", "CONFIG GET", "STATUS", "STATUS RA", "STATUS DEC"} {
		if e = a.initial(ctx, c, body); e != nil {
			return e
		}
	}
	if profileHasFocus(a.profile) {
		for _, body := range []string{"STATUS FOCUS", "CONFIG GET FOCUS"} {
			if e = a.initial(ctx, c, body); e != nil {
				return e
			}
		}
	}
	return nil
}
func priority(c device.Command) int {
	switch c.Kind {
	case device.Estop, device.Disarm:
		return 0
	case device.Stop, device.Disable:
		return 1
	case device.Info, device.Caps, device.Status, device.AxisStatusQuery, device.ConfigGet:
		return 4
	default:
		return 3
	}
}
func urgent(c device.Command) bool {
	return c.Kind == device.Estop || c.Kind == device.Disarm || c.Kind == device.Stop
}
func (a *Adapter) enqueue(c *call) {
	if c.session != a.session {
		c.result <- outcome{err: context.Canceled}
		return
	}
	if e := c.ctx.Err(); e != nil {
		c.result <- outcome{err: e}
		return
	}
	if urgent(c.command) {
		kept := a.queued[:0]
		for _, q := range a.queued {
			move := q.command.Kind == device.Rate || q.command.Kind == device.Move || q.command.Kind == device.MoveTo || q.command.Kind == device.Pulse || q.command.Kind == device.Enable
			same := c.command.Kind != device.Stop || c.command.Scope != device.ScopeAxis || q.command.Axis == c.command.Axis
			if move && same {
				q.result <- outcome{err: context.Canceled}
			} else {
				kept = append(kept, q)
			}
		}
		a.queued = kept
	}
	if len(a.queued) >= a.cfg.QueueSize {
		if !urgent(c.command) {
			c.result <- outcome{err: errors.New("serial actor queue full")}
			return
		}
		victim := -1
		for i, q := range a.queued {
			if !urgent(q.command) && (victim < 0 || priority(q.command) >= priority(a.queued[victim].command)) {
				victim = i
			}
		}
		if victim < 0 {
			c.result <- outcome{err: errors.New("safety queue full")}
			return
		}
		a.queued[victim].result <- outcome{err: context.Canceled}
		a.queued = append(a.queued[:victim], a.queued[victim+1:]...)
	}
	a.queued = append(a.queued, c)
}
func (a *Adapter) take(onlyUrgent bool) *call {
	best := -1
	for i, q := range a.queued {
		if onlyUrgent && !urgent(q.command) {
			continue
		}
		if best < 0 || priority(q.command) < priority(a.queued[best].command) {
			best = i
		}
	}
	if best < 0 {
		return nil
	}
	q := a.queued[best]
	a.queued = append(a.queued[:best], a.queued[best+1:]...)
	return q
}
func (a *Adapter) run() {
	defer close(a.done)
	defer close(a.events)
	defer a.cancel()
	for {
		if a.ctx.Err() != nil {
			a.state(device.Disconnected, a.ctx.Err())
			return
		}
		select {
		case <-a.closeRequest:
			a.state(device.Disconnected, nil)
			return
		default:
		}
		if !a.flushEvents() {
			if e := pause(a.ctx, 10*time.Millisecond); e != nil {
				return
			}
			continue
		}
		a.state(device.Connecting, nil)
		connectCtx, cancel := context.WithTimeout(a.ctx, a.cfg.StartupWait+time.Second)
		c, e := a.open(connectCtx)
		if e == nil {
			e = a.handshake(connectCtx, c)
		}
		cancel()
		if e == nil {
			a.state(device.Ready, nil)
			a.readyOnce.Do(func() { close(a.ready) })
			e = a.serve(c)
		}
		if c != nil {
			c.close()
		}
		if a.closing || a.ctx.Err() != nil {
			a.rejectQueued(io.EOF)
			a.mu.Lock()
			a.closeErr = e
			a.mu.Unlock()
			a.state(device.Disconnected, e)
			return
		}
		f := asFailure(e)
		a.markUncertain(f)
		if f.Code == "UnsafeTiming" {
			select {
			case <-a.ctx.Done():
				return
			case <-a.closeRequest:
				a.closing = true
				return
			}
		}
		// Waiting for the firmware watchdog is not proof of a physical stop. The
		// next connection explicitly resets its parser and verifies fresh readback.
		hb := a.Snapshot().System.HeartbeatMS
		if hb < 500 || hb > 10000 {
			hb = 1000
		}
		wait := time.Duration(hb)*time.Millisecond + 50*time.Millisecond
		if f.Code != "PartialWrite" && f.Code != "InitialTimeout" {
			wait = a.cfg.ReconnectDelay
		}
		if e := pause(a.ctx, wait); e != nil {
			return
		}
	}
}
func asFailure(e error) *Failure {
	var f *Failure
	if errors.As(e, &f) {
		return f
	}
	return &Failure{Code: "IOFailure", Cause: e, Unknown: true, BoundaryKnown: false}
}
func (a *Adapter) rejectQueued(e error) {
	for _, q := range a.queued {
		q.result <- outcome{err: e}
	}
	a.queued = nil
	for {
		select {
		case q := <-a.safetyQueue:
			q.result <- outcome{err: e}
		case q := <-a.queue:
			q.result <- outcome{err: e}
		default:
			return
		}
	}
}
func (a *Adapter) markUncertain(f *Failure) {
	a.lastFailure = f
	a.state(device.Uncertain, f)
	a.rejectQueued(f)
	for id, op := range a.active {
		a.emit(device.Event{Kind: device.EventUncertain, Session: op.session, Request: id, Code: "TerminalUnknown"}, true)
		delete(a.active, id)
	}
	a.emit(device.Event{Kind: device.EventUncertain, Session: a.session, Request: f.Request, Code: f.Code}, true)
}
func (a *Adapter) serve(c *connection) (serveErr error) {
	tick := time.NewTicker(5 * time.Millisecond)
	defer tick.Stop()
	nextPoll := time.Now().Add(a.cfg.PollInterval)
	var current, safety *attempt
	finish := func(p *attempt, f frame) error {
		if e := a.apply(p, f); e != nil {
			return e
		}
		event := device.Event{Kind: device.EventDone, Session: a.session, Request: p.id, At: time.Now(), Snapshot: a.Snapshot()}
		if f.kind == "ERR" {
			event.Kind = device.EventError
			event.Code = f.code
		}
		if f.kind == "CANCELLED" {
			event.Kind = device.EventCancelled
		}
		if f.kind == "ACK" && f.running {
			a.active[p.id] = activeOperation{command: p.call.command, session: a.session, request: p.id}
		}
		if p.call != nil {
			var err error
			if f.kind == "ERR" {
				err = &device.RejectedError{Code: f.code}
			}
			if f.kind == "CANCELLED" {
				err = &device.RejectedError{Code: "CANCELLED"}
			}
			p.call.result <- outcome{admission: device.Admission{Session: a.session, Request: p.id, Running: f.running, Reply: event}, err: err}
		}
		return nil
	}
	defer func() {
		for _, p := range []*attempt{current, safety} {
			if p != nil && p.call != nil {
				cause := asFailure(serveErr)
				f := *cause
				f.Session = a.session
				f.Request = p.id
				f.Unknown = true
				if cause.Request != p.id {
					f.BytesWritten = len(p.wire)
					if cause.Code == "PartialWrite" {
						f.Code = "TerminalUnknown"
					}
				}
				p.call.result <- outcome{err: &f}
			}
		}
	}()
	for {
		select {
		case <-a.closeRequest:
			a.closing = true
			return a.shutdown(c, current, safety)
		default:
		}
		if a.ctx.Err() != nil {
			a.closing = true
			return a.shutdown(c, current, safety)
		}
		for {
			select {
			case q := <-a.safetyQueue:
				a.enqueue(q)
			case q := <-a.queue:
				a.enqueue(q)
			default:
				goto queued
			}
		}
	queued:
		if current == nil && safety == nil {
			var q *call
			body := ""
			// Safety before heartbeat; heartbeat before ordinary queue and polls.
			q = a.take(true)
			if q == nil && time.Since(a.lastPingSent) >= a.cfg.HeartbeatInterval {
				body = "PING"
			}
			if q == nil && body == "" {
				q = a.take(false)
			}
			if q == nil && body == "" && time.Now().After(nextPoll) {
				bodies := []string{"STATUS", "STATUS RA", "STATUS DEC", "CONFIG GET"}
				if profileHasFocus(a.profile) {
					bodies = append(bodies, "STATUS FOCUS", "CONFIG GET FOCUS")
				}
				body = bodies[a.pollStep%len(bodies)]
				a.pollStep++
				nextPoll = time.Now().Add(a.cfg.PollInterval / time.Duration(len(bodies)))
			}
			if q != nil {
				if e := q.ctx.Err(); e != nil {
					q.result <- outcome{err: e}
					continue
				}
				body = q.body
			}
			if body != "" {
				p, e := a.newAttempt(q, body)
				if e != nil {
					if q != nil {
						q.result <- outcome{err: e}
					}
					return e
				}
				if e = a.write(a.ctx, c, p); e != nil {
					if q != nil {
						q.result <- outcome{err: e}
					}
					var transportFailure *Failure
					if (errors.Is(e, context.Canceled) || errors.Is(e, context.DeadlineExceeded)) && !errors.As(e, &transportFailure) && a.ctx.Err() == nil {
						continue
					}
					return e
				}
				current = p
			}
		} else if current != nil && safety == nil {
			// Exactly one urgent frame may use the firmware's one bounded RX
			// transport slot while a fully written initial reply is outstanding.
			if q := a.take(true); q != nil {
				if e := q.ctx.Err(); e != nil {
					q.result <- outcome{err: e}
					continue
				}
				p, e := a.newAttempt(q, q.body)
				if e != nil {
					q.result <- outcome{err: e}
					return e
				}
				if e = a.write(a.ctx, c, p); e != nil {
					q.result <- outcome{err: e}
					return e
				}
				safety = p
			}
		}
		select {
		case <-a.ctx.Done():
			a.closing = true
			return a.shutdown(c, current, safety)
		case <-a.closeRequest:
			a.closing = true
			return a.shutdown(c, current, safety)
		case q := <-a.queue:
			a.enqueue(q)
		case q := <-a.safetyQueue:
			a.enqueue(q)
		case r := <-c.frames:
			if r.err != nil {
				return &Failure{Code: "IOFailure", Cause: r.err, Unknown: true, BoundaryKnown: true}
			}
			f := r.frame
			a.trace("RX " + f.raw)
			if f.kind == "EVENT" && f.tag == "BOOT" {
				a.emit(device.Event{Kind: device.EventBoot, Code: "ControllerReset"}, true)
				return &Failure{Code: "ControllerReset", Cause: errors.New("unexpected BOOT"), Unknown: true, BoundaryKnown: true}
			}
			if f.session != a.session {
				a.foreign++
				if a.foreign > 32 {
					return errors.New("excess stale session frames")
				}
				continue
			}
			var p *attempt
			isSafety := false
			if current != nil && f.request == current.id {
				p = current
			} else if safety != nil && f.request == safety.id {
				p = safety
				isSafety = true
			}
			if p == nil {
				if e := a.unsolicited(f); e != nil {
					return e
				}
				continue
			}
			if f.kind == "ACK" && !f.running {
				if p.acked {
					if p.retries > 0 {
						continue
					}
					return errors.New("duplicate ACK")
				}
				p.acked = true
				continue
			}
			if e := a.validateTerminal(p, f, p.retries > 0); e != nil {
				return e
			}
			if f.kind == "ERR" && (f.code == "STALE" || f.code == "ID_CONFLICT" || f.code == "SESSION") {
				return &Failure{Code: "TerminalUnknown", Cause: fmt.Errorf("firmware %s", f.code), Session: a.session, Request: p.id, Unknown: true, BoundaryKnown: true}
			}
			if e := finish(p, f); e != nil {
				return e
			}
			if isSafety {
				safety = nil
			} else {
				current = nil
			}
		case <-tick.C:
			now := time.Now()
			for _, p := range []*attempt{current, safety} {
				if p == nil || now.Before(p.deadline) {
					continue
				}
				// One byte-identical retry, never a new request ID. With no other
				// ordinary traffic its four-entry record cannot have been evicted.
				hb := time.Duration(a.Snapshot().System.HeartbeatMS) * time.Millisecond
				if hb < 500*time.Millisecond {
					hb = time.Second
				}
				if p == current && safety == nil && p.retries == 0 && time.Since(a.lastPingSent)+a.cfg.RequestTimeout < hb-20*time.Millisecond {
					p.retries++
					if e := a.write(a.ctx, c, p); e != nil {
						return e
					}
					continue
				}
				return &Failure{Code: "InitialTimeout", Cause: context.DeadlineExceeded, Session: a.session, Request: p.id, Unknown: true, BoundaryKnown: true}
			}
		}
	}
}

func (a *Adapter) validateTerminal(p *attempt, f frame, retry bool) error {
	if f.kind == "ACK" && f.running {
		if p.call == nil || (p.call.command.Kind != device.Move && p.call.command.Kind != device.MoveTo && p.call.command.Kind != device.Pulse) {
			return errors.New("RUNNING for non-finite operation")
		}
		return nil
	}
	if f.kind == "ERR" || f.kind == "CANCELLED" {
		return nil
	}
	if f.kind != "DONE" && f.kind != "STATUS" {
		return errors.New("unexpected initial response type")
	}
	if !p.acked && !retry {
		return &Failure{Code: "AckLost", Cause: errors.New("terminal without initial ACK"), Session: a.session, Request: p.id, Unknown: true, BoundaryKnown: true}
	}
	switch p.body {
	case "HELLO 1":
		if f.kind != "DONE" || f.tag != "HELLO" {
			return errors.New("HELLO terminal")
		}
		return exact(f.fields, map[string]string{"proto": "1", "fw": a.profile})
	case "INFO":
		if f.kind != "DONE" || f.tag != "INFO" {
			return errors.New("INFO terminal")
		}
		return exact(f.fields, map[string]string{"proto": "1", "fw": a.profile, "board": profileBoard(a.profile)})
	case "CAPS":
		if f.kind != "DONE" || f.tag != "CAPS" {
			return errors.New("CAPS terminal")
		}
		axes, focus := "RA,DEC", "0"
		if profileHasFocus(a.profile) {
			axes, focus = "RA,DEC,FOCUS", "1"
		}
		return exact(f.fields, map[string]string{"axes": axes, "rate": "1", "move": "1", "move_to": "1", "pulse": "1", "ramp": "1", "stop": "1", "estop": "1", "focus": focus, "heaters": "0", "eeprom": "0", "hw_wdt": "0", "window": "1"})
	case "PING":
		if f.kind != "DONE" || (f.tag != "PONG" && !(retry && f.tag == "")) {
			return errors.New("PING terminal")
		}
	case "STATUS":
		if f.kind != "STATUS" || f.tag != "SYSTEM" {
			return errors.New("STATUS terminal")
		}
	case "STATUS RA", "STATUS DEC", "STATUS FOCUS":
		if f.kind != "STATUS" || f.tag != p.body[len("STATUS "):] {
			return errors.New("axis STATUS terminal")
		}
	case "CONFIG GET FOCUS":
		if f.kind != "DONE" || f.tag != "FOCUS_CONFIG" {
			return errors.New("FOCUS CONFIG terminal")
		}
	case "CONFIG GET":
		if f.kind != "DONE" || f.tag != "CONFIG" {
			return errors.New("CONFIG terminal")
		}
	default:
		if f.kind != "DONE" || f.tag != "" {
			return errors.New("unexpected command payload")
		}
	}
	return nil
}
func (a *Adapter) apply(p *attempt, f frame) error {
	if f.kind == "ERR" || f.kind == "CANCELLED" || f.kind == "ACK" {
		return nil
	}
	if f.kind == "STATUS" {
		if f.tag == "SYSTEM" {
			s, e := systemFrom(f)
			if e != nil {
				return e
			}
			a.change(func(v *device.Snapshot) { v.System = s })
			if e := a.validTiming(s.HeartbeatMS); e != nil {
				return e
			}
		} else {
			if f.tag == "FOCUS" && !profileHasFocus(a.profile) {
				return errors.New("FOCUS status contradicts supported profile")
			}
			s, e := axisFrom(f)
			if e != nil {
				return e
			}
			a.change(func(v *device.Snapshot) {
				if s.Axis == device.FOCUS {
					old := v.Axes[s.Axis]
					s.HoldMode = old.HoldMode
					s.AutoOffDelayMS = old.AutoOffDelayMS
					s.SettleMS = old.SettleMS
					s.MaxFiniteSteps = old.MaxFiniteSteps
					s.FocusConfigAt = old.FocusConfigAt
				}
				v.Axes[s.Axis] = s
				b := v.Bounds[s.Axis]
				wasEnabled := b.Enabled
				b.Enabled = s.LimitsEnabled
				if b.Source == "" {
					b.Source = "STATUS_BOOLEAN_ONLY"
				}
				if b.LowHighKnown && wasEnabled != s.LimitsEnabled {
					b.LowHighKnown = false
					b.Source = "STATUS_BOOLEAN_ONLY"
				}
				v.Bounds[s.Axis] = b
			})
			for id, op := range a.active {
				if op.command.Axis != s.Axis {
					continue
				}
				ended := s.Mode == "IDLE"
				if op.command.Kind == device.Pulse {
					ended = s.PulseMS == 0 && s.Correction == 0
				}
				if ended {
					if op.idleSince.IsZero() {
						op.idleSince = time.Now()
						a.active[id] = op
					} else if time.Since(op.idleSince) > 2*a.cfg.RequestTimeout {
						return &Failure{Code: "TerminalUnknown", Cause: errors.New("controller reports operation inactive but terminal frame was not received"), Session: a.session, Request: id, Unknown: true, BoundaryKnown: true}
					}
				} else {
					op.idleSince = time.Time{}
					a.active[id] = op
				}
			}
		}
		a.emit(device.Event{Kind: device.EventState, Session: a.session, Snapshot: a.Snapshot()}, false)
		return nil
	}
	switch p.body {
	case "INFO":
		a.change(func(s *device.Snapshot) {
			s.Identity.Firmware = a.profile
			s.Identity.Protocol = 1
			s.Identity.Board = profileBoard(a.profile)
		})
	case "CAPS":
		a.change(func(s *device.Snapshot) {
			s.Identity.Axes = []device.Axis{device.RA, device.DEC}
			if profileHasFocus(a.profile) {
				s.Identity.Axes = append(s.Identity.Axes, device.FOCUS)
			}
			s.Identity.Capabilities = map[string]bool{}
			for k, v := range f.fields {
				if k != "axes" && k != "window" {
					s.Identity.Capabilities[k] = v == "1"
				}
			}
		})
	case "PING":
		a.change(func(s *device.Snapshot) { s.LastHeartbeat = time.Now() })
	case "CONFIG GET FOCUS":
		if len(f.fields) != 4 || (f.fields["hold"] != "AUTO_OFF" && f.fields["hold"] != "HOLD") {
			return errors.New("FOCUS CONFIG schema")
		}
		off, e := unsigned(f.fields["off_ms"], 32)
		if e != nil || off > 60000 {
			return errors.New("FOCUS off range")
		}
		settle, e := unsigned(f.fields["settle_ms"], 32)
		if e != nil || settle < 1 || settle > 60000 {
			return errors.New("FOCUS settle range")
		}
		max, e := unsigned(f.fields["max_move"], 32)
		if e != nil || max < 1 {
			return errors.New("FOCUS max finite range")
		}
		a.change(func(s *device.Snapshot) {
			v := s.Axes[device.FOCUS]
			v.Axis = device.FOCUS
			v.HoldMode = f.fields["hold"]
			v.AutoOffDelayMS = uint32(off)
			v.SettleMS = uint32(settle)
			v.MaxFiniteSteps = uint32(max)
			v.FocusConfigAt = time.Now()
			s.Axes[device.FOCUS] = v
		})
	case "CONFIG GET":
		if len(f.fields) != 2 {
			return errors.New("CONFIG schema")
		}
		hb, e := unsigned(f.fields["heartbeat_ms"], 32)
		if e != nil || hb < 500 || hb > 10000 {
			return errors.New("CONFIG heartbeat")
		}
		tm, e := unsigned(f.fields["telemetry_ms"], 32)
		if e != nil || (tm != 0 && (tm < 250 || tm > 60000)) {
			return errors.New("CONFIG telemetry")
		}
		a.change(func(s *device.Snapshot) { s.System.HeartbeatMS = uint32(hb); s.TelemetryMS = uint32(tm) })
		if e := a.validTiming(uint32(hb)); e != nil {
			return e
		}
	}
	if p.call != nil {
		c := p.call.command
		a.change(func(s *device.Snapshot) {
			switch c.Kind {
			case device.SetLimits:
				s.Bounds[c.Axis] = device.Bounds{Enabled: c.LimitsEnabled, LowHighKnown: c.LimitsEnabled, Low: c.Low, High: c.High, Source: "CONFIRMED_SETTER", ConfirmedAt: time.Now()}
			case device.SetHeartbeat:
				s.System.HeartbeatMS = c.Value
			case device.SetTelemetry:
				s.TelemetryMS = c.Value
			}
		})
	}
	return nil
}
func (a *Adapter) validTiming(hb uint32) error {
	if time.Duration(hb)*time.Millisecond <= a.cfg.RequestTimeout+a.cfg.HeartbeatInterval+50*time.Millisecond {
		return &Failure{Code: "UnsafeTiming", Cause: fmt.Errorf("actual watchdog%dms is insufficient for request timeout%s + heartbeat%s +50ms margin", hb, a.cfg.RequestTimeout, a.cfg.HeartbeatInterval), Unknown: false, BoundaryKnown: true}
	}
	return nil
}
func (a *Adapter) unsolicited(f frame) error {
	if f.kind == "STATUS" && f.request == 0 {
		return a.apply(&attempt{body: "STATUS"}, f)
	}
	if f.kind == "EVENT" {
		if f.tag == "FAULT" {
			a.change(func(s *device.Snapshot) { s.System.Fault = f.code })
			if !a.emit(device.Event{Kind: device.EventFault, Code: f.code}, true) {
				return errors.New("critical event subscriber overflow")
			}
			if f.code == "LINK_LOST" {
				return &Failure{Code: "IOFailure", Cause: errors.New("firmware LINK_LOST"), Unknown: true, BoundaryKnown: true}
			}
			return nil
		}
		return &Failure{Code: "IOFailure", Cause: fmt.Errorf("firmware INPUT %s", f.code), Unknown: true, BoundaryKnown: true}
	}
	if op, ok := a.active[f.request]; ok {
		if f.kind == "ACK" && f.running {
			return nil
		} // delayed confirmation of the same retry, not another operation
		if f.kind != "DONE" && f.kind != "CANCELLED" && f.kind != "ERR" {
			return errors.New("invalid asynchronous operation response")
		}
		if f.kind == "DONE" && f.tag != "" {
			return errors.New("unexpected asynchronous DONE payload")
		}
		kind := device.EventDone
		if f.kind == "CANCELLED" {
			kind = device.EventCancelled
		}
		if f.kind == "ERR" {
			kind = device.EventError
		}
		delete(a.active, f.request)
		a.completed = append(a.completed, f.request)
		if len(a.completed) > 32 {
			a.completed = a.completed[1:]
		}
		if !a.emit(device.Event{Kind: kind, Session: op.session, Request: f.request, Code: f.code}, true) {
			return errors.New("critical terminal subscriber overflow")
		}
		return nil
	}
	for _, id := range a.completed {
		if f.request == id {
			return nil
		}
	}
	if f.request > 0 && f.request <= a.next {
		return nil
	} // bounded late query replies, never admission of a different ID
	return errors.New("unmatched controller response")
}
func (a *Adapter) shutdown(c *connection, current, safety *attempt) error {
	a.rejectQueued(io.EOF)
	if safety != nil {
		return &Failure{Code: "TerminalUnknown", Cause: errors.New("shutdown with urgent frame outstanding"), Unknown: true, BoundaryKnown: true}
	}
	ctx, cancel := context.WithTimeout(context.Background(), a.cfg.RequestTimeout)
	defer cancel()
	// A fully written frame is a known parser boundary. One DISARM can occupy
	// the firmware pending transport slot; no bytes are sent after partial writes.
	p, e := a.newAttempt(nil, "DISARM")
	if e != nil {
		return e
	}
	if e = a.write(ctx, c, p); e != nil {
		return e
	}
	for {
		select {
		case <-ctx.Done():
			return &Failure{Code: "TerminalUnknown", Cause: ctx.Err(), Unknown: true, BoundaryKnown: true}
		case r := <-c.frames:
			if r.err != nil {
				return r.err
			}
			f := r.frame
			if f.session != a.session {
				continue
			}
			if f.request == p.id {
				if f.kind == "ACK" {
					p.acked = true
					continue
				}
				if f.kind == "DONE" && p.acked {
					return nil
				}
				return errors.New("DISARM not confirmed")
			}
			if current != nil && f.request == current.id {
				continue
			}
			_ = a.unsolicited(f)
		}
	}
}
