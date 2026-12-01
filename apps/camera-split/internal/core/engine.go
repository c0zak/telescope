package core

import (
	"context"
	"errors"
	"fmt"
	"image"
	"math"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

type OutputStatus struct {
	Device  Device
	Frames  uint64
	Dropped uint64
}

type Status struct {
	State          string
	Config         Config
	InputFrames    uint64
	InputFPS       float64
	Outputs        []OutputStatus
	LastError      string
	StartedAt      time.Time
	WorkerPID      int
	CaptureStarts  uint64
	PreviewEnabled bool
	PreviewFrames  uint64
	PreviewEncodes uint64 // Populated by the worker IPC service.
}

type Engine struct {
	backend        Backend
	opMu           sync.Mutex
	mu             sync.RWMutex
	status         Status
	session        *session
	preview        image.Image
	previewSeq     uint64
	notify         chan struct{}
	previewEnabled atomic.Bool
	captureStarts  atomic.Uint64
}

type session struct {
	ctx       context.Context
	cancel    context.CancelFunc
	reader    FrameReader
	writers   []FrameWriter
	queues    []chan Frame
	preview   chan Frame
	done      chan struct{}
	wg        sync.WaitGroup
	closeOnce sync.Once
	errMu     sync.Mutex
	err       error
}

func NewEngine(b Backend) *Engine {
	e := &Engine{backend: b, status: Status{State: "stopped"}, notify: make(chan struct{}, 1)}
	e.previewEnabled.Store(true)
	return e
}

func (e *Engine) SetPreviewEnabled(enabled bool) {
	e.previewEnabled.Store(enabled)
	if !enabled {
		e.mu.Lock()
		e.preview = nil
		e.previewSeq = 0
		e.mu.Unlock()
	}
}
func (e *Engine) Backend() Backend               { return e.backend }
func (e *Engine) Notifications() <-chan struct{} { return e.notify }
func (e *Engine) changed() {
	select {
	case e.notify <- struct{}{}:
	default:
	}
}
func (e *Engine) Snapshot() Status {
	e.mu.RLock()
	defer e.mu.RUnlock()
	s := e.status
	s.WorkerPID = os.Getpid()
	s.CaptureStarts = e.captureStarts.Load()
	s.PreviewEnabled = e.previewEnabled.Load()
	s.Config.Outputs = append([]Device(nil), s.Config.Outputs...)
	s.Outputs = append([]OutputStatus(nil), s.Outputs...)
	return s
}
func (e *Engine) PreviewLatest() (image.Image, uint64) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.preview, e.previewSeq
}

func validate(c Config) error {
	if c.Device.ID == "" || c.Device.Path == "" {
		return errors.New("select a source camera")
	}
	if len(c.Outputs) > 10 {
		return errors.New("at most 10 virtual outputs are supported")
	}
	if c.Mode.Width <= 0 || c.Mode.Width > 16384 || c.Mode.Width%2 != 0 || c.Mode.Height <= 0 || c.Mode.Height > 16384 || math.IsNaN(c.Mode.FPS) || math.IsInf(c.Mode.FPS, 0) || c.Mode.FPS <= 0 || c.Mode.FPS > 1000 {
		return errors.New("invalid capture dimensions or FPS")
	}
	seen := make(map[string]bool)
	for _, d := range c.Outputs {
		if d.ID == "" || d.Path == "" {
			return errors.New("output device is missing identity or path")
		}
		if d.ID == c.Device.ID || d.Path == c.Device.Path {
			return errors.New("source cannot also be an output")
		}
		if seen[d.ID] || seen[d.Path] {
			return errors.New("duplicate output device")
		}
		seen[d.ID], seen[d.Path] = true, true
	}
	return nil
}

func (e *Engine) Start(ctx context.Context, c Config) error {
	if err := validate(c); err != nil {
		return err
	}
	e.opMu.Lock()
	defer e.opMu.Unlock()
	e.mu.Lock()
	if e.session != nil {
		e.mu.Unlock()
		return errors.New("capture is already active")
	}
	c.Outputs = append([]Device(nil), c.Outputs...)
	e.status = Status{State: "starting", Config: c}
	e.preview = nil
	e.previewSeq = 0
	e.mu.Unlock()
	e.changed()
	sctx, cancel := context.WithCancel(ctx)
	s := &session{ctx: sctx, cancel: cancel, done: make(chan struct{}), preview: make(chan Frame, 1)}
	failure := func(err error) error {
		cancel()
		s.closeIO()
		e.mu.Lock()
		e.status.State = "error"
		e.status.LastError = err.Error()
		e.mu.Unlock()
		e.changed()
		return err
	}
	r, err := e.backend.OpenCapture(sctx, c)
	if err != nil {
		return failure(fmt.Errorf("open source: %w", err))
	}
	s.reader = r
	e.captureStarts.Add(1)
	outMode := c.Mode
	outMode.PixelFormat = "YUYV"
	for _, d := range c.Outputs {
		w, err := e.backend.OpenOutput(sctx, d, outMode)
		if err != nil {
			return failure(fmt.Errorf("open output %s: %w", d.Name, err))
		}
		s.writers = append(s.writers, w)
		s.queues = append(s.queues, make(chan Frame, 1))
	}
	if err := sctx.Err(); err != nil {
		return failure(err)
	}
	e.mu.Lock()
	e.session = s
	e.status.State = "running"
	e.status.StartedAt = time.Now()
	for _, d := range c.Outputs {
		e.status.Outputs = append(e.status.Outputs, OutputStatus{Device: d})
	}
	e.mu.Unlock()
	e.changed()
	for i := range s.writers {
		s.wg.Add(1)
		go e.writeLoop(s, i)
	}
	s.wg.Add(1)
	go e.previewLoop(s)
	s.wg.Add(1)
	go e.captureLoop(s, c.Mode)
	go func() { <-sctx.Done(); s.closeIO() }()
	go func() {
		s.wg.Wait()
		cancel()
		s.closeIO()
		s.errMu.Lock()
		runErr := s.err
		s.errMu.Unlock()
		e.mu.Lock()
		if e.session == s {
			e.session = nil
			if runErr != nil {
				e.status.State = "error"
				e.status.LastError = runErr.Error()
			} else {
				e.status.State = "stopped"
			}
		}
		e.mu.Unlock()
		close(s.done)
		e.changed()
	}()
	return nil
}

func (s *session) closeIO() {
	s.closeOnce.Do(func() {
		if s.reader != nil {
			_ = s.reader.Close()
		}
		for _, w := range s.writers {
			_ = w.Close()
		}
	})
}
func (s *session) fail(err error) {
	s.errMu.Lock()
	if s.err == nil {
		s.err = err
	}
	s.errMu.Unlock()
	s.cancel()
}

func (e *Engine) Stop() error {
	e.opMu.Lock()
	defer e.opMu.Unlock()
	e.mu.Lock()
	s := e.session
	if s == nil {
		e.mu.Unlock()
		return nil
	}
	e.status.State = "stopping"
	e.mu.Unlock()
	e.changed()
	s.cancel()
	s.closeIO()
	<-s.done
	return nil
}

func (e *Engine) SetControl(ctx context.Context, d Device, id string, value int64) error {
	e.opMu.Lock()
	defer e.opMu.Unlock()
	return e.backend.SetControl(ctx, d, id, value)
}

func (e *Engine) captureLoop(s *session, mode Mode) {
	defer s.wg.Done()
	var first time.Time
	for {
		frame, err := s.reader.ReadFrame(s.ctx)
		if err != nil {
			if s.ctx.Err() == nil {
				s.fail(fmt.Errorf("capture: %w", err))
			}
			return
		}
		if s.ctx.Err() != nil {
			return
		}
		if frame.Width != mode.Width || frame.Height != mode.Height || len(frame.Data) != mode.Width*mode.Height*2 {
			s.fail(errors.New("capture returned malformed YUYV frame"))
			return
		}
		now := time.Now()
		if first.IsZero() {
			first = now
		}
		e.mu.Lock()
		e.status.InputFrames++
		count := e.status.InputFrames
		if elapsed := now.Sub(first).Seconds(); elapsed > 0 && count > 1 {
			e.status.InputFPS = float64(count-1) / elapsed
		}
		e.mu.Unlock()
		for i, q := range s.queues {
			select {
			case q <- frame:
			default:
				select {
				case <-q:
					e.mu.Lock()
					e.status.Outputs[i].Dropped++
					e.mu.Unlock()
				default:
				}
				select {
				case q <- frame:
				case <-s.ctx.Done():
					return
				}
			}
		}
		if !e.previewEnabled.Load() {
			continue
		}
		select {
		case s.preview <- frame:
		default:
			select {
			case <-s.preview:
			default:
			}
			select {
			case s.preview <- frame:
			case <-s.ctx.Done():
				return
			}
		}
	}
}

func (e *Engine) previewLoop(s *session) {
	defer s.wg.Done()
	ticker := time.NewTicker(time.Second / 15)
	defer ticker.Stop()
	var generation uint64
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			select {
			case f := <-s.preview:
				if !e.previewEnabled.Load() {
					continue
				}
				img := YUYVToRGBA(f)
				if !e.previewEnabled.Load() {
					continue
				}
				generation++
				e.mu.Lock()
				if !e.previewEnabled.Load() {
					e.mu.Unlock()
					continue
				}
				e.preview = img
				e.previewSeq = generation
				e.status.PreviewFrames++
				e.mu.Unlock()
				e.changed()
			default:
			}
		}
	}
}

func (e *Engine) writeLoop(s *session, i int) {
	defer s.wg.Done()
	for {
		select {
		case <-s.ctx.Done():
			return
		case frame := <-s.queues[i]:
			if s.ctx.Err() != nil {
				return
			}
			if err := s.writers[i].WriteFrame(s.ctx, frame); err != nil {
				if s.ctx.Err() == nil {
					s.fail(fmt.Errorf("output %d: %w", i+1, err))
				}
				return
			}
			e.mu.Lock()
			e.status.Outputs[i].Frames++
			e.mu.Unlock()
		}
	}
}
