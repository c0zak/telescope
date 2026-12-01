package service

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"camera-split/internal/core"
	"camera-split/internal/demo"
)

type countingBackend struct {
	*demo.Backend
	opens atomic.Uint64
}

func (b *countingBackend) OpenCapture(ctx context.Context, c core.Config) (core.FrameReader, error) {
	b.opens.Add(1)
	return b.Backend.OpenCapture(ctx, c)
}

func waitFor(t *testing.T, what string, p func() bool) {
	t.Helper()
	until := time.Now().Add(6 * time.Second)
	for time.Now().Before(until) {
		if p() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("timeout: " + what)
}
func testServer(t *testing.T) (string, *countingBackend) {
	t.Helper()
	dir, err := os.MkdirTemp("", "cs-service-")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "worker.sock")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	b := &countingBackend{Backend: demo.NewBackend()}
	go func() { done <- Serve(ctx, path, b) }()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(5 * time.Second):
			t.Error("worker shutdown timed out")
		}
		os.RemoveAll(dir)
	})
	waitFor(t, "worker ready", func() bool { _, err := call(context.Background(), path, request{Method: "ping"}); return err == nil })
	return path, b
}
func status(t *testing.T, path string) core.Status {
	t.Helper()
	r, err := call(context.Background(), path, request{Method: "status"})
	if err != nil {
		t.Fatal(err)
	}
	return r.Status
}
func startDemo(t *testing.T, c *Client, n int) {
	t.Helper()
	ctx := context.Background()
	devices, err := c.Backend().ListCameras(ctx)
	if err != nil {
		t.Fatal(err)
	}
	info, err := c.Backend().Describe(ctx, devices[0])
	if err != nil {
		t.Fatal(err)
	}
	outputs, err := c.Backend().ListOutputs(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(outputs) != 10 {
		t.Fatalf("demo outputs=%d", len(outputs))
	}
	if err = c.Start(ctx, core.Config{Device: devices[0], Mode: info.Modes[0], Outputs: outputs[:n]}); err != nil {
		t.Fatal(err)
	}
}

func TestDisconnectKeepsStreamsAndReconnectionUsesSameCapture(t *testing.T) {
	path, b := testServer(t)
	client, err := Dial(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	startDemo(t, client, 10)
	waitFor(t, "preview and frames", func() bool { img, _ := client.PreviewLatest(); return img != nil && client.Snapshot().InputFrames >= 3 })
	before := status(t, path)
	if err = client.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err = call(context.Background(), path, request{Method: "poll", ClientID: client.id}); err == nil {
		t.Fatal("late poll reactivated a detached GUI lease")
	}
	waitFor(t, "preview disabled", func() bool { return !status(t, path).PreviewEnabled })
	headless := status(t, path)
	time.Sleep(180 * time.Millisecond)
	after := status(t, path)
	if after.InputFrames <= headless.InputFrames || after.Outputs[0].Frames <= headless.Outputs[0].Frames {
		t.Fatal("closing GUI stopped frames")
	}
	if after.PreviewFrames != headless.PreviewFrames || after.PreviewEncodes != headless.PreviewEncodes {
		t.Fatal("headless worker kept converting/encoding previews")
	}
	reopened, err := Dial(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	waitFor(t, "reconnected preview", func() bool { img, _ := reopened.PreviewLatest(); return img != nil })
	if b.opens.Load() != 1 || reopened.Snapshot().CaptureStarts != 1 || reopened.Snapshot().WorkerPID != before.WorkerPID {
		t.Fatal("reconnection reopened camera or worker")
	}
	if err = reopened.Stop(); err != nil {
		t.Fatal(err)
	}
	stopped := status(t, path)
	time.Sleep(100 * time.Millisecond)
	if status(t, path).InputFrames != stopped.InputFrames {
		t.Fatal("Stop did not stop frames")
	}
	if _, err = call(context.Background(), path, request{Method: "ping"}); err != nil {
		t.Fatal("Stop shut down daemon", err)
	}
}

func TestHelperDiagnosticsAreBounded(t *testing.T) {
	b := &boundedDiagnostic{}
	large := make([]byte, 1<<20)
	for i := range large {
		large[i] = 'x'
	}
	if n, err := b.Write(large); n != len(large) || err != nil {
		t.Fatal(n, err)
	}
	if len(b.data) != 4096 {
		t.Fatalf("diagnostic retained %d bytes", len(b.data))
	}
	b.Write([]byte("tail"))
	if len(b.data) != 4096 || string(b.data[len(b.data)-4:]) != "tail" {
		t.Fatal("incorrect bounded tail")
	}
}

func TestPreviewLeaseExpiryAndOtherClientSurvivesDetach(t *testing.T) {
	path, _ := testServer(t)
	c1, err := Dial(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer c1.Close()
	startDemo(t, c1, 1)
	c2, err := Dial(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer c2.Close()
	waitFor(t, "preview active", func() bool { img, _ := c2.PreviewLatest(); return img != nil })
	c1.Close()
	if !status(t, path).PreviewEnabled {
		t.Fatal("one GUI detached another GUI's preview")
	}
	// Simulate a crashed client: stop polling without sending detach.
	c2.cancel()
	<-c2.done
	before := status(t, path)
	waitFor(t, "crash lease expires", func() bool { return !status(t, path).PreviewEnabled })
	after := status(t, path)
	if after.InputFrames <= before.InputFrames {
		t.Fatal("lease expiry stopped capture")
	}
}

func TestOversizedMessagesAndUnsafeSocketAreRejected(t *testing.T) {
	path, _ := testServer(t)
	conn, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	var h [4]byte
	binary.BigEndian.PutUint32(h[:], maxMessage+1)
	conn.Write(h[:])
	conn.SetReadDeadline(time.Now().Add(time.Second))
	var b [1]byte
	_, err = conn.Read(b[:])
	if err == nil {
		t.Fatal("oversized request was accepted")
	}
	regular := filepath.Join(filepath.Dir(path), "foreign")
	if err = os.WriteFile(regular, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = Serve(context.Background(), regular, demo.NewBackend()); err == nil {
		t.Fatal("regular file replaced as socket")
	}
	data, _ := os.ReadFile(regular)
	if string(data) != "keep" {
		t.Fatal("foreign file modified")
	}
	info, _ := os.Stat(path)
	if info.Mode().Perm() != 0600 {
		t.Fatal("socket is not private")
	}
}

func TestDetachedExecutableWorkerLifecycle(t *testing.T) {
	executable := os.Getenv("CAMERA_SPLIT_TEST_BINARY")
	if executable == "" {
		t.Skip("set CAMERA_SPLIT_TEST_BINARY to test the real detached CLI worker")
	}
	dir, err := os.MkdirTemp("", "cs-detached-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	t.Setenv("XDG_RUNTIME_DIR", dir)
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
	t.Setenv("DISPLAY", "")
	t.Setenv("WAYLAND_DISPLAY", "")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	c, err := ConnectOrStart(ctx, executable, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		c.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = Shutdown(ctx, true)
	})
	startDemo(t, c, 10)
	path, _ := SocketPath(true)
	waitFor(t, "real worker frames+preview", func() bool { return c.Snapshot().InputFrames >= 5 && c.Snapshot().PreviewFrames > 0 })
	pid := c.Snapshot().WorkerPID
	if pid == os.Getpid() {
		t.Fatal("worker is not a separate process")
	}
	c.Close()
	before := status(t, path)
	// More than the crash lease window: no GUI, preview work remains absent.
	time.Sleep(3200 * time.Millisecond)
	after := status(t, path)
	if after.State != "running" || after.InputFrames <= before.InputFrames || after.Outputs[9].Frames <= before.Outputs[9].Frames {
		t.Fatal("detached worker stopped splitting")
	}
	if after.PreviewEnabled || after.PreviewFrames != before.PreviewFrames || after.PreviewEncodes != before.PreviewEncodes {
		t.Fatal("headless worker continued preview work")
	}
	reopened, err := ConnectOrStart(context.Background(), executable, true)
	if err != nil {
		t.Fatal(err)
	}
	if reopened.Snapshot().WorkerPID != pid || reopened.Snapshot().CaptureStarts != 1 {
		t.Fatal("GUI reattach started another worker/capture")
	}
	if err = reopened.Stop(); err != nil {
		t.Fatal(err)
	}
	stopped := status(t, path)
	time.Sleep(100 * time.Millisecond)
	if status(t, path).InputFrames != stopped.InputFrames || stopped.State != "stopped" {
		t.Fatal("real worker stream Stop failed")
	}
	if pool, err := reopened.Backend().ListOutputs(context.Background()); err != nil || len(pool) != 10 {
		t.Fatal("Stop removed persistent demo output endpoints", err)
	}
	reopened.Close()
	if err = Shutdown(context.Background(), true); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "socket cleanup", func() bool { _, err := os.Stat(path); return errors.Is(err, os.ErrNotExist) })
	if _, err = call(context.Background(), path, request{Method: "ping"}); !errors.Is(err, io.EOF) && err == nil {
		t.Fatal("shutdown worker still accepts connections")
	}
}

func TestExecutableHelperFlagsNeverStartGUIOrWorker(t *testing.T) {
	executable := os.Getenv("CAMERA_SPLIT_TEST_BINARY")
	if executable == "" {
		t.Skip("requires built CLI")
	}
	for _, args := range [][]string{{"--prepare-outputs=0"}, {"--prepare-outputs=11"}, {"--prepare-outputs=-1"}, {"--prepare-outputs=1"}, {"--prepare-outputs=1", "--worker"}} {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		cmd := exec.CommandContext(ctx, executable, args...)
		cmd.Env = append(os.Environ(), "DISPLAY=", "WAYLAND_DISPLAY=")
		out, err := cmd.CombinedOutput()
		cancel()
		if err == nil {
			t.Fatalf("invalid/unprivileged helper succeeded: %v", args)
		}
		if ctx.Err() == context.DeadlineExceeded {
			t.Fatalf("helper flags entered GUI/worker instead of rejecting: %v: %s", args, out)
		}
	}
}
