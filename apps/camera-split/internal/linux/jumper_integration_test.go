package linux

import (
	"camera-split/internal/core"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestJumperHardwareTwoOutputs is opt-in. It never provisions devices or writes
// camera controls. Its caller owns the current camera-format snapshot/restore.
func TestJumperHardwareTwoOutputs(t *testing.T) {
	if os.Getenv("CAMERA_SPLIT_HARDWARE_TEST") != "1" {
		t.Skip("requires explicit hardware-test opt-in")
	}
	path := os.Getenv("CAMERA_SPLIT_SOURCE")
	if path == "" {
		t.Fatal("CAMERA_SPLIT_SOURCE is required")
	}
	paths := strings.Split(os.Getenv("CAMERA_SPLIT_OUTPUTS"), ",")
	if len(paths) != 2 || paths[0] == "" || paths[1] == "" {
		t.Fatal("exactly two explicit output paths are required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	b := NewBackend()
	var mu sync.Mutex
	var children []*exec.Cmd
	var captureCommands int
	b.command = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, name, args...)
		if name == "ffmpeg" {
			mu.Lock()
			children = append(children, cmd)
			if strings.Contains(strings.Join(args, " "), "-input_format") {
				captureCommands++
			}
			mu.Unlock()
			t.Logf("backend command: %s %q", name, args)
		}
		return cmd
	}
	cameras, err := b.ListCameras(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var source core.Device
	sourceReal, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range cameras {
		st, e := os.Stat(d.Path)
		if e == nil && os.SameFile(st, sourceReal) {
			source = d
			break
		}
	}
	if source.Path == "" {
		t.Fatalf("explicit source is not an enumerated physical camera: %s", path)
	}
	outputs, err := b.ListOutputs(ctx)
	if err != nil {
		t.Fatal(err)
	}
	chosen := make([]core.Device, 0, 2)
	for _, p := range paths {
		wanted, e := os.Stat(p)
		if e != nil {
			t.Fatal(e)
		}
		for _, d := range outputs {
			st, e := os.Stat(d.Path)
			if e == nil && os.SameFile(st, wanted) {
				chosen = append(chosen, d)
				break
			}
		}
	}
	if len(chosen) != 2 {
		t.Fatalf("two explicit available labelled loopback outputs not found: %+v", outputs)
	}
	engine := core.NewEngine(b)
	config := core.Config{Device: source, Mode: core.Mode{PixelFormat: "MJPG", Width: 640, Height: 480, FPS: 30}, Outputs: chosen}
	t.Logf("config=%+v", config)
	if err = engine.Start(ctx, config); err != nil {
		t.Fatal(err)
	}
	defer engine.Stop()
	readyDeadline := time.Now().Add(8 * time.Second)
	for {
		s := engine.Snapshot()
		if s.State == "error" {
			t.Fatalf("engine failed: %+v", s)
		}
		if len(s.Outputs) == 2 && s.Outputs[0].Frames >= 5 && s.Outputs[1].Frames >= 5 {
			break
		}
		if time.Now().After(readyDeadline) {
			t.Fatalf("outputs did not become ready: %+v", s)
		}
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(50 * time.Millisecond):
		}
	}
	t.Logf("ready status=%+v", engine.Snapshot())
	type result struct {
		index   int
		count   int
		hashes  map[string]bool
		err     error
		stderr  string
		elapsed time.Duration
	}
	results := make(chan result, 2)
	for i, d := range chosen {
		// One client closes earlier, exercising continued operation of the other.
		count := 40
		if i == 1 {
			count = 60
		}
		go func(i, count int, d core.Device) {
			clientctx, stop := context.WithTimeout(ctx, 15*time.Second)
			defer stop()
			args := []string{"-nostdin", "-hide_banner", "-loglevel", "warning", "-f", "v4l2", "-input_format", "yuyv422", "-video_size", "640x480", "-framerate", "30", "-i", d.Path, "-frames:v", strconv.Itoa(count), "-fps_mode", "passthrough", "-c:v", "rawvideo", "-threads", "1", "-pix_fmt", "yuyv422", "-f", "framemd5", "pipe:1"}
			t.Logf("consumer %d command: ffmpeg %q", i+1, args)
			cmd := exec.CommandContext(clientctx, "ffmpeg", args...)
			cmd.WaitDelay = time.Second
			out, diagnostic := &tailBuffer{limit: 64 << 10}, &tailBuffer{limit: 32 << 10}
			cmd.Stdout = out
			cmd.Stderr = diagnostic
			started := time.Now()
			err := cmd.Run()
			hashes := map[string]bool{}
			got := 0
			if err == nil {
				if !strings.Contains(out.String(), "#dimensions 0: 640x480") {
					err = fmt.Errorf("missing expected decoded dimensions")
				}
				for _, line := range strings.Split(out.String(), "\n") {
					if strings.HasPrefix(line, "#") || strings.TrimSpace(line) == "" {
						continue
					}
					fields := strings.Split(line, ",")
					if len(fields) != 6 {
						err = fmt.Errorf("invalid framemd5 row: %s", line)
						break
					}
					size, e := strconv.Atoi(strings.TrimSpace(fields[4]))
					hash := strings.TrimSpace(fields[5])
					if e != nil || size != 640*480*2 || len(hash) != 32 {
						err = fmt.Errorf("invalid decoded YUYV payload: %s", line)
						break
					}
					got++
					hashes[hash] = true
				}
				if got != count {
					err = fmt.Errorf("consumer got %d frames, wanted %d", got, count)
				}
			}
			t.Logf("consumer %d framemd5:\n%s", i+1, out.String())
			results <- result{index: i, count: got, hashes: hashes, err: err, stderr: diagnostic.String(), elapsed: time.Since(started)}
		}(i, count, d)
	}
	var received [2]result
	for n := 0; n < 2; n++ {
		select {
		case r := <-results:
			received[r.index] = r
			t.Logf("consumer %d: frames=%d wall=%s err=%v stderr=%s", r.index+1, r.count, r.elapsed, r.err, r.stderr)
			if r.err != nil {
				t.Fatal(r.err)
			}
			if n == 0 {
				t.Logf("after first consumer closed, engine=%+v", engine.Snapshot())
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
	overlap := 0
	for hash := range received[0].hashes {
		if received[1].hashes[hash] {
			overlap++
		}
	}
	t.Logf("decoded-frame hash overlap=%d", overlap)
	if overlap == 0 {
		t.Error("consumers shared no identical decoded upstream frames")
	}
	before := engine.Snapshot()
	if before.State != "running" || before.InputFrames < 60 {
		t.Errorf("capture did not continue: %+v", before)
	}
	if img, seq := engine.PreviewLatest(); img == nil || seq == 0 {
		t.Error("real-frame preview was not generated")
	}
	stopStart := time.Now()
	if err = engine.Stop(); err != nil {
		t.Error(err)
	}
	t.Logf("Stop elapsed=%s, final status=%+v", time.Since(stopStart), engine.Snapshot())
	mu.Lock()
	defer mu.Unlock()
	if captureCommands != 1 {
		t.Errorf("physical capture commands=%d, wanted exactly one", captureCommands)
	}
	if len(children) != 3 {
		t.Errorf("backend FFmpeg children=%d, wanted capture+two outputs", len(children))
	}
	for _, cmd := range children {
		if cmd.ProcessState == nil {
			t.Errorf("child not reaped: %v", cmd.Args)
		} else {
			t.Logf("backend child pid=%d reaped: %v", cmd.Process.Pid, cmd.ProcessState)
		}
	}
}
