// Package demo provides explicitly simulated devices without opening OS cameras.
package demo

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"camera-split/internal/core"
)

type Backend struct{}

func NewBackend() *Backend { return &Backend{} }

var source = core.Device{ID: "demo-source", Path: "demo://synthetic", Name: "DEMO — synthetic camera", Virtual: true}
var modes = []core.Mode{{PixelFormat: "YUYV", Width: 640, Height: 480, FPS: 30}, {PixelFormat: "YUYV", Width: 1280, Height: 720, FPS: 30}}

func (*Backend) ListCameras(ctx context.Context) ([]core.Device, error) {
	return []core.Device{source}, ctx.Err()
}
func (*Backend) Describe(ctx context.Context, d core.Device) (core.CameraInfo, error) {
	if d.ID != source.ID {
		return core.CameraInfo{}, errors.New("unknown demo camera")
	}
	return core.CameraInfo{Device: source, Modes: append([]core.Mode(nil), modes...)}, ctx.Err()
}
func (*Backend) SetControl(context.Context, core.Device, string, int64) error {
	return errors.New("synthetic camera has no hardware controls")
}
func (*Backend) ListOutputs(ctx context.Context) ([]core.Device, error) {
	var result []core.Device
	for i := 1; i <= 10; i++ {
		result = append(result, core.Device{ID: fmt.Sprintf("demo-sink-%d", i), Path: fmt.Sprintf("demo://discard/%d", i), Name: fmt.Sprintf("DEMO sink %d — not a Linux camera", i), Virtual: true})
	}
	return result, ctx.Err()
}
func (*Backend) OpenCapture(ctx context.Context, c core.Config) (core.FrameReader, error) {
	if c.Device.ID != source.ID {
		return nil, errors.New("unknown demo source")
	}
	allowed := false
	for _, m := range modes {
		if m == c.Mode {
			allowed = true
		}
	}
	if !allowed {
		return nil, errors.New("unsupported synthetic mode")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &reader{mode: c.Mode, ticker: time.NewTicker(time.Duration(float64(time.Second) / c.Mode.FPS)), closed: make(chan struct{})}, nil
}
func (*Backend) OpenOutput(ctx context.Context, d core.Device, _ core.Mode) (core.FrameWriter, error) {
	ok := false
	for i := 1; i <= 10; i++ {
		if d.ID == fmt.Sprintf("demo-sink-%d", i) && d.Path == fmt.Sprintf("demo://discard/%d", i) {
			ok = true
		}
	}
	if !ok {
		return nil, errors.New("demo output must be an explicitly simulated sink")
	}
	return &writer{closed: make(chan struct{})}, ctx.Err()
}

type reader struct {
	mode     core.Mode
	ticker   *time.Ticker
	closed   chan struct{}
	once     sync.Once
	sequence uint64
}

func (r *reader) Close() error { r.once.Do(func() { close(r.closed); r.ticker.Stop() }); return nil }
func (r *reader) ReadFrame(ctx context.Context) (core.Frame, error) {
	select {
	case <-ctx.Done():
		return core.Frame{}, ctx.Err()
	case <-r.closed:
		return core.Frame{}, errors.New("demo source closed")
	case t := <-r.ticker.C:
		r.sequence++
		w, h := r.mode.Width, r.mode.Height
		data := make([]byte, w*h*2)
		shift := int(r.sequence*4) % w
		for y := 0; y < h; y++ {
			for x := 0; x < w; x += 2 {
				i := (y*w + x) * 2
				y0 := byte(32 + ((x+shift)/48+y/48)%2*160)
				if x >= shift && x < shift+12 {
					y0 = 235
				}
				data[i], data[i+1], data[i+2], data[i+3] = y0, 128, y0, 128
			}
		}
		return core.Frame{Data: data, Width: w, Height: h, Sequence: r.sequence, Time: t}, nil
	}
}

type writer struct {
	closed chan struct{}
	once   sync.Once
}

func (w *writer) Close() error { w.once.Do(func() { close(w.closed) }); return nil }
func (w *writer) WriteFrame(ctx context.Context, _ core.Frame) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-w.closed:
		return errors.New("demo sink closed")
	default:
		return nil
	}
}
