package linux

import (
	"camera-split/internal/core"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"
)

// tailBuffer keeps diagnostics bounded even when a faulty subprocess is noisy.
type tailBuffer struct {
	mu        sync.Mutex
	data      []byte
	limit     int
	truncated bool
}

func (b *tailBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	n := len(p)
	if len(b.data)+len(p) > b.limit {
		b.truncated = true
	}
	if len(p) >= b.limit {
		b.data = append(b.data[:0], p[len(p)-b.limit:]...)
	} else {
		if over := len(b.data) + len(p) - b.limit; over > 0 {
			copy(b.data, b.data[over:])
			b.data = b.data[:len(b.data)-over]
		}
		b.data = append(b.data, p...)
	}
	return n, nil
}
func (b *tailBuffer) String() string  { b.mu.Lock(); defer b.mu.Unlock(); return string(b.data) }
func (b *tailBuffer) Truncated() bool { b.mu.Lock(); defer b.mu.Unlock(); return b.truncated }

type process struct {
	cmd        *exec.Cmd
	cancel     context.CancelFunc
	read       *os.File
	write      *os.File
	diagnostic *tailBuffer
	done       chan struct{}
	err        error // published by closing done
	once       sync.Once
}

func (b *Backend) startProcess(ctx context.Context, args []string, capture bool) (*process, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	cmd := b.command(ctx, "ffmpeg", args...)
	cmd.Env = environment()
	cmd.WaitDelay = time.Second
	p := &process{cmd: cmd, cancel: cancel, diagnostic: &tailBuffer{limit: 32 << 10}, done: make(chan struct{})}
	cmd.Stderr = p.diagnostic
	// We own both ends explicitly: Cmd.Wait must not close a StdoutPipe before
	// the reader has consumed complete frames already buffered in the OS pipe.
	r, w, err := os.Pipe()
	if err != nil {
		cancel()
		return nil, err
	}
	if capture {
		p.read = r
		cmd.Stdout = w
	} else {
		p.write = w
		cmd.Stdin = r
		cmd.Stdout = io.Discard
	}
	if err = cmd.Start(); err != nil {
		r.Close()
		w.Close()
		cancel()
		return nil, fmt.Errorf("start FFmpeg: %w", err)
	}
	if capture {
		w.Close()
	} else {
		r.Close()
	}
	go func() { p.err = cmd.Wait(); close(p.done) }()
	return p, nil
}

func (p *process) Close() error {
	p.once.Do(func() {
		p.cancel()
		if p.read != nil {
			p.read.Close()
		}
		if p.write != nil {
			p.write.Close()
		}
		// CommandContext also kills on context cancellation; an explicit Kill
		// covers injected commands in tests and avoids relying on scheduling.
		if p.cmd.Process != nil {
			_ = p.cmd.Process.Kill()
		}
		<-p.done
	})
	return nil
}

func (p *process) failure(action string, cause error) error {
	p.Close()
	return fmt.Errorf("FFmpeg %s: %w; process: %v; stderr: %s", action, cause, p.err, p.diagnostic.String())
}

type frameReader struct {
	process       *process
	mu            sync.Mutex
	width, height int
	sequence      uint64
	verify        func(context.Context) error
	verified      bool
}

func (r *frameReader) Close() error { return r.process.Close() }

func (r *frameReader) ReadFrame(ctx context.Context) (core.Frame, error) {
	// Cancellation closes the stream, including if this call is waiting for
	// another outstanding ReadFrame to release the serialization mutex.
	stop := context.AfterFunc(ctx, func() { r.Close() })
	defer stop()
	if err := ctx.Err(); err != nil {
		return core.Frame{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	data := make([]byte, r.width*r.height*2)
	if _, err := io.ReadFull(r.process.read, data); err != nil {
		if ctx.Err() != nil {
			r.Close()
			return core.Frame{}, ctx.Err()
		}
		return core.Frame{}, r.process.failure("capture read", err)
	}
	// Time is host receipt of a full decoded frame, not the camera's timestamp.
	frame := core.Frame{Data: data, Width: r.width, Height: r.height, Sequence: r.sequence, Time: time.Now()}
	if !r.verified && r.verify != nil {
		if err := r.verify(ctx); err != nil {
			r.Close()
			return core.Frame{}, fmt.Errorf("verify negotiated capture: %w", err)
		}
		r.verified = true
	}
	r.sequence++
	return frame, nil
}

type frameWriter struct {
	process       *process
	mu            sync.Mutex
	width, height int
}

func (w *frameWriter) Close() error { return w.process.Close() }
func (w *frameWriter) WriteFrame(ctx context.Context, f core.Frame) error {
	if f.Width != w.width || f.Height != w.height || len(f.Data) != w.width*w.height*2 {
		return fmt.Errorf("output frame dimensions/payload do not match negotiated YUYV mode")
	}
	stop := context.AfterFunc(ctx, func() { w.Close() })
	defer stop()
	if err := ctx.Err(); err != nil {
		return err
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	data := f.Data
	for len(data) > 0 {
		n, err := w.process.write.Write(data)
		if err != nil {
			if ctx.Err() != nil {
				w.Close()
				return ctx.Err()
			}
			return w.process.failure("virtual output write", err)
		}
		if n == 0 {
			return w.process.failure("virtual output write", io.ErrShortWrite)
		}
		data = data[n:]
	}
	// FFmpeg may reject the node/format after Start succeeds. If it has already
	// exited, surface its diagnostic now instead of calling this a good write.
	select {
	case <-w.process.done:
		return w.process.failure("virtual output exited", io.ErrClosedPipe)
	default:
	}
	return nil
}
