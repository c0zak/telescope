package linux

import (
	"camera-split/internal/core"
	"camera-split/internal/service"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestJumperServiceTenPersistentOutputs uses an isolated runtime directory and
// an explicitly deployed production executable. It never provisions root nodes.
func TestJumperServiceTenPersistentOutputs(t *testing.T) {
	if os.Getenv("CAMERA_SPLIT_HARDWARE_SERVICE_TEST") != "1" {
		t.Skip("explicit service hardware opt-in required")
	}
	exe, source := os.Getenv("CAMERA_SPLIT_EXECUTABLE"), os.Getenv("CAMERA_SPLIT_SOURCE")
	if exe == "" || source == "" || !strings.Contains(os.Getenv("XDG_RUNTIME_DIR"), "camera-split-smoke-") {
		t.Fatal("explicit executable/source and isolated temporary runtime required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	c, err := service.ConnectOrStart(ctx, exe, false)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		c.Stop()
		c.Close()
		shutdownCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if e := service.Shutdown(shutdownCtx, false); e != nil {
			t.Logf("cleanup shutdown: %v", e)
		}
	}()
	pool, err := c.Backend().(interface {
		OutputPool(context.Context) ([]core.Device, error)
	}).OutputPool(ctx)
	if err != nil || len(pool) != 10 {
		t.Fatalf("pool=%+v err=%v", pool, err)
	}
	outputs, err := c.Backend().ListOutputs(ctx)
	if err != nil || len(outputs) != 10 {
		t.Fatalf("available=%+v err=%v", outputs, err)
	}
	config := core.Config{Device: core.Device{ID: source, Path: source, Name: "SVBONY SV105"}, Mode: core.Mode{PixelFormat: "MJPG", Width: 640, Height: 480, FPS: 30}, Outputs: outputs}
	if err = c.Start(ctx, config); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		s := c.Snapshot()
		img, seq := c.PreviewLatest()
		if s.State == "error" {
			t.Fatal(s.LastError)
		}
		ready := len(s.Outputs) == 10
		for _, out := range s.Outputs {
			ready = ready && out.Frames >= 5
		}
		if ready && img != nil && seq > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("service/preview not ready: %+v", s)
		}
		time.Sleep(50 * time.Millisecond)
	}
	initial := c.Snapshot()
	pid := initial.WorkerPID
	t.Logf("attached status=%+v", initial)
	type result struct {
		index  int
		frames int
		hashes map[string]bool
		err    error
		stderr string
		wall   time.Duration
	}
	done := make(chan result, 10)
	for i, d := range outputs {
		go func(i int, d core.Device) {
			cc, stop := context.WithTimeout(ctx, 12*time.Second)
			defer stop()
			args := []string{"-nostdin", "-hide_banner", "-loglevel", "warning", "-f", "v4l2", "-input_format", "yuyv422", "-video_size", "640x480", "-framerate", "30", "-i", d.Path, "-frames:v", "30", "-fps_mode", "passthrough", "-c:v", "rawvideo", "-threads", "1", "-pix_fmt", "yuyv422", "-f", "framemd5", "pipe:1"}
			t.Logf("consumer %d args=%q", i+1, args)
			cmd := exec.CommandContext(cc, "ffmpeg", args...)
			cmd.WaitDelay = time.Second
			out, log := &tailBuffer{limit: 64 << 10}, &tailBuffer{limit: 16 << 10}
			cmd.Stdout = out
			cmd.Stderr = log
			start := time.Now()
			err := cmd.Run()
			count := 0
			hashes := map[string]bool{}
			if err == nil {
				if !strings.Contains(out.String(), "#dimensions 0: 640x480") {
					err = fmt.Errorf("invalid decoded dimensions")
				}
				for _, line := range strings.Split(out.String(), "\n") {
					if strings.HasPrefix(line, "#") || strings.TrimSpace(line) == "" {
						continue
					}
					f := strings.Split(line, ",")
					if len(f) != 6 {
						err = fmt.Errorf("invalid framemd5 row")
						break
					}
					size, e := strconv.Atoi(strings.TrimSpace(f[4]))
					hash := strings.TrimSpace(f[5])
					if e != nil || size != 614400 || len(hash) != 32 {
						err = fmt.Errorf("invalid frame size/hash")
						break
					}
					count++
					hashes[hash] = true
				}
				if count != 30 {
					err = fmt.Errorf("got %d decoded frames, want30", count)
				}
			}
			t.Logf("consumer %d framemd5:\n%s", i+1, out.String())
			done <- result{i, count, hashes, err, log.String(), time.Since(start)}
		}(i, d)
	}
	if err = c.Close(); err != nil {
		t.Fatal(err)
	}
	var headless core.Status
	deadline = time.Now().Add(3 * time.Second)
	for {
		headless, err = service.WorkerStatus(ctx, false)
		if err != nil {
			t.Fatal(err)
		}
		if !headless.PreviewEnabled {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("preview did not disable after client detach")
		}
		time.Sleep(50 * time.Millisecond)
	}
	time.Sleep(300 * time.Millisecond)
	headless, err = service.WorkerStatus(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("detached baseline=%+v", headless)
	time.Sleep(3400 * time.Millisecond)
	after, err := service.WorkerStatus(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("detached after3.4s=%+v", after)
	if after.State != "running" || after.WorkerPID != pid || after.CaptureStarts != 1 || after.InputFrames <= headless.InputFrames {
		t.Fatalf("worker/capture did not persist: %+v", after)
	}
	if after.PreviewEnabled || after.PreviewFrames != headless.PreviewFrames || after.PreviewEncodes != headless.PreviewEncodes {
		t.Fatal("preview work continued without GUI client")
	}
	for i, out := range after.Outputs {
		if out.Frames <= headless.Outputs[i].Frames {
			t.Errorf("output %d stopped while detached", i+1)
		}
	}
	var results [10]result
	for n := 0; n < 10; n++ {
		select {
		case r := <-done:
			results[r.index] = r
			t.Logf("consumer %d frames=%d wall=%s err=%v stderr=%s", r.index+1, r.frames, r.wall, r.err, r.stderr)
			if r.err != nil {
				t.Fatal(r.err)
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
	common := 0
	for hash := range results[0].hashes {
		all := true
		for _, r := range results[1:] {
			all = all && r.hashes[hash]
		}
		if all {
			common++
		}
	}
	t.Logf("hashes common to all ten consumers=%d", common)
	if common == 0 {
		t.Fatal("no common upstream frame decoded by all ten consumers")
	}
	c2, err := service.ConnectOrStart(ctx, exe, false)
	if err != nil {
		t.Fatal(err)
	}
	defer c2.Close()
	reconnected := c2.Snapshot()
	t.Logf("reconnected status=%+v", reconnected)
	if reconnected.WorkerPID != pid || reconnected.CaptureStarts != 1 {
		t.Fatal("reconnect started another worker/capture")
	}
	if err = c2.EnsureOutputPool(ctx, 10); err != nil {
		t.Fatalf("already-prepared active pool requested admin work: %v", err)
	}
	startStop := time.Now()
	if err = c2.Stop(); err != nil {
		t.Fatal(err)
	}
	t.Logf("explicit Stop wall=%s status=%+v", time.Since(startStop), c2.Snapshot())
	if c2.Snapshot().State != "stopped" {
		t.Fatal("worker stream did not stop")
	}
	pool, err = c2.Backend().(interface {
		OutputPool(context.Context) ([]core.Device, error)
	}).OutputPool(ctx)
	if err != nil || len(pool) != 10 {
		t.Fatalf("kernel devices removed on stop: %d %v", len(pool), err)
	}
	t.Logf("persistent kernel pool after explicit Stop=%+v", pool)
}
