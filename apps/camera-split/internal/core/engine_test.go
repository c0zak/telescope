package core

import (
	"context"
	"errors"
	"math"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type testReader struct {
	frames chan Frame
	closed chan struct{}
	once   sync.Once
}

func newTestReader() *testReader {
	return &testReader{frames: make(chan Frame, 512), closed: make(chan struct{})}
}
func (r *testReader) ReadFrame(ctx context.Context) (Frame, error) {
	select {
	case <-ctx.Done():
		return Frame{}, ctx.Err()
	case <-r.closed:
		return Frame{}, errors.New("closed")
	case f := <-r.frames:
		return f, nil
	}
}
func (r *testReader) Close() error { r.once.Do(func() { close(r.closed) }); return nil }

type testWriter struct {
	blocked   bool
	fail      bool
	started   chan struct{}
	closed    chan struct{}
	once      sync.Once
	startOnce sync.Once
	count     atomic.Uint64
}

func newTestWriter(blocked bool) *testWriter {
	return &testWriter{blocked: blocked, started: make(chan struct{}), closed: make(chan struct{})}
}
func (w *testWriter) WriteFrame(ctx context.Context, f Frame) error {
	w.startOnce.Do(func() { close(w.started) })
	if w.fail {
		return errors.New("simulated sink failure")
	}
	if w.blocked {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-w.closed:
			return errors.New("closed")
		}
	}
	w.count.Add(1)
	return nil
}
func (w *testWriter) Close() error { w.once.Do(func() { close(w.closed) }); return nil }

type testBackend struct {
	reader      *testReader
	writers     map[string]*testWriter
	openFailure string
	captures    atomic.Uint64
}

func (b *testBackend) ListCameras(context.Context) ([]Device, error)           { return nil, nil }
func (b *testBackend) Describe(context.Context, Device) (CameraInfo, error)    { return CameraInfo{}, nil }
func (b *testBackend) SetControl(context.Context, Device, string, int64) error { return nil }
func (b *testBackend) ListOutputs(context.Context) ([]Device, error)           { return nil, nil }
func (b *testBackend) OpenCapture(context.Context, Config) (FrameReader, error) {
	b.captures.Add(1)
	return b.reader, nil
}
func (b *testBackend) OpenOutput(_ context.Context, d Device, m Mode) (FrameWriter, error) {
	if m.PixelFormat != "YUYV" {
		return nil, errors.New("output not normalized")
	}
	if d.ID == b.openFailure {
		return nil, errors.New("cannot open")
	}
	return b.writers[d.ID], nil
}
func testConfig() Config {
	return Config{Device: Device{ID: "camera", Path: "test://camera"}, Mode: Mode{PixelFormat: "MJPG", Width: 2, Height: 2, FPS: 30}}
}
func testFrame(seq uint64) Frame {
	return Frame{Width: 2, Height: 2, Data: []byte{16, 128, 235, 128, 16, 128, 235, 128}, Sequence: seq, Time: time.Now()}
}
func await(t *testing.T, predicate func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if predicate() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("condition did not become true")
}

func TestSlowOutputDoesNotStallCaptureOrOtherOutput(t *testing.T) {
	r := newTestReader()
	slow, fast := newTestWriter(true), newTestWriter(false)
	b := &testBackend{reader: r, writers: map[string]*testWriter{"slow": slow, "fast": fast}}
	e := NewEngine(b)
	c := testConfig()
	c.Outputs = []Device{{ID: "slow", Path: "test://slow"}, {ID: "fast", Path: "test://fast"}}
	if err := e.Start(context.Background(), c); err != nil {
		t.Fatal(err)
	}
	defer e.Stop()
	r.frames <- testFrame(1)
	select {
	case <-slow.started:
	case <-time.After(3 * time.Second):
		t.Fatal("slow writer did not start")
	}
	for i := 2; i <= 200; i++ {
		r.frames <- testFrame(uint64(i))
	}
	await(t, func() bool { return e.Snapshot().InputFrames == 200 && fast.count.Load() > 0 })
	s := e.Snapshot()
	if s.Outputs[0].Dropped == 0 {
		t.Fatal("slow output did not report dropped frames")
	}
	if b.captures.Load() != 1 {
		t.Fatal("more than one source capture")
	}
	if err := e.Stop(); err != nil {
		t.Fatal(err)
	}
	if e.Snapshot().State != "stopped" {
		t.Fatal("stop did not finish blocked writer")
	}
}

func TestOutputFailureStopsSourceAndRetainsError(t *testing.T) {
	r := newTestReader()
	w := newTestWriter(false)
	w.fail = true
	e := NewEngine(&testBackend{reader: r, writers: map[string]*testWriter{"bad": w}})
	c := testConfig()
	c.Outputs = []Device{{ID: "bad", Path: "test://bad"}}
	if err := e.Start(context.Background(), c); err != nil {
		t.Fatal(err)
	}
	defer e.Stop()
	r.frames <- testFrame(1)
	await(t, func() bool { return e.Snapshot().State == "error" })
	if !strings.Contains(e.Snapshot().LastError, "simulated sink failure") {
		t.Fatal(e.Snapshot().LastError)
	}
	select {
	case <-r.closed:
	default:
		t.Fatal("source not closed after sink failure")
	}
}

func TestStartupFailureRollsBackAlreadyOpenedDevices(t *testing.T) {
	r := newTestReader()
	w := newTestWriter(false)
	e := NewEngine(&testBackend{reader: r, writers: map[string]*testWriter{"first": w}, openFailure: "second"})
	c := testConfig()
	c.Outputs = []Device{{ID: "first", Path: "test://first"}, {ID: "second", Path: "test://second"}}
	if err := e.Start(context.Background(), c); err == nil {
		t.Fatal("expected startup error")
	}
	select {
	case <-r.closed:
	default:
		t.Fatal("source leaked")
	}
	select {
	case <-w.closed:
	default:
		t.Fatal("first sink leaked")
	}
	if e.Snapshot().State != "error" {
		t.Fatal("missing error status")
	}
}

func TestParentCancellationAndSnapshotIsolation(t *testing.T) {
	r := newTestReader()
	w := newTestWriter(true)
	e := NewEngine(&testBackend{reader: r, writers: map[string]*testWriter{"sink": w}})
	c := testConfig()
	c.Outputs = []Device{{ID: "sink", Path: "test://sink"}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := e.Start(ctx, c); err != nil {
		t.Fatal(err)
	}
	c.Outputs[0].ID = "modified"
	snapshot := e.Snapshot()
	snapshot.Config.Outputs[0].ID = "also modified"
	if e.Snapshot().Config.Outputs[0].ID != "sink" {
		t.Fatal("caller mutated live configuration")
	}
	r.frames <- testFrame(1)
	cancel()
	await(t, func() bool { return e.Snapshot().State == "stopped" })
	if err := e.Stop(); err != nil {
		t.Fatal(err)
	}
}

func TestInvalidFrameRatesNeverOpenSource(t *testing.T) {
	for _, fps := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), 0, -30, 1001} {
		b := &testBackend{reader: newTestReader()}
		e := NewEngine(b)
		c := testConfig()
		c.Mode.FPS = fps
		if err := e.Start(context.Background(), c); err == nil {
			t.Errorf("Start accepted invalid FPS %v", fps)
		}
		if b.captures.Load() != 0 {
			t.Errorf("invalid FPS %v opened the camera", fps)
		}
	}
}
