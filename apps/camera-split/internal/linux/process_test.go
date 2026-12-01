package linux

import (
	"camera-split/internal/core"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestProcessHelper(t *testing.T) {
	i := 0
	for i < len(os.Args) && os.Args[i] != "--" {
		i++
	}
	if i+1 >= len(os.Args) {
		return
	}
	mode := os.Args[i+1]
	switch mode {
	case "fixture":
		fmt.Print(os.Args[i+2])
		os.Exit(0)
	case "frames":
		os.Stdout.Write([]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16})
		os.Exit(0)
	case "partial":
		os.Stdout.Write([]byte{1, 2, 3})
		fmt.Fprint(os.Stderr, "truncated frame diagnostic")
		os.Exit(7)
	case "exit":
		fmt.Fprint(os.Stderr, "output device unavailable")
		os.Exit(7)
	case "blocked":
		time.Sleep(time.Hour)
		os.Exit(0)
	}
	os.Exit(8)
}

func helperBackend(mode string) *Backend {
	b := NewBackend()
	b.command = func(ctx context.Context, _ string, _ ...string) *exec.Cmd {
		return exec.CommandContext(ctx, os.Args[0], "-test.run=^TestProcessHelper$", "--", mode)
	}
	return b
}

func TestReadFramesOwnBuffersAndDrainBeforeWait(t *testing.T) {
	p, err := helperBackend("frames").startProcess(context.Background(), nil, true)
	if err != nil {
		t.Fatal(err)
	}
	r := &frameReader{process: p, width: 2, height: 2}
	defer r.Close()
	a, err := r.ReadFrame(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	b, err := r.ReadFrame(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if a.Sequence != 0 || b.Sequence != 1 || a.Data[0] != 1 || b.Data[0] != 9 {
		t.Fatalf("%+v %+v", a, b)
	}
	b.Data[0] = 0
	if a.Data[0] != 1 {
		t.Fatal("reader reused mutable buffer")
	}
	if err = r.Close(); err != nil {
		t.Fatal(err)
	}
	if err = r.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestTruncatedFrameIncludesStderr(t *testing.T) {
	p, err := helperBackend("partial").startProcess(context.Background(), nil, true)
	if err != nil {
		t.Fatal(err)
	}
	r := &frameReader{process: p, width: 2, height: 2}
	_, err = r.ReadFrame(context.Background())
	if err == nil || !strings.Contains(err.Error(), "truncated frame diagnostic") {
		t.Fatal(err)
	}
}

func TestCancelUnblocksReadAndWrite(t *testing.T) {
	for _, capture := range []bool{true, false} {
		p, err := helperBackend("blocked").startProcess(context.Background(), nil, capture)
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
		done := make(chan error, 1)
		if capture {
			r := &frameReader{process: p, width: 2, height: 2}
			go func() { _, e := r.ReadFrame(ctx); done <- e }()
		} else {
			w := &frameWriter{process: p, width: 1024, height: 512}
			go func() {
				done <- w.WriteFrame(ctx, core.Frame{Width: 1024, Height: 512, Data: make([]byte, 1024*512*2)})
			}()
		}
		select {
		case e := <-done:
			if e == nil {
				t.Fatal("cancel succeeded unexpectedly")
			}
		case <-time.After(3 * time.Second):
			p.Close()
			t.Fatal("cancellation did not unblock")
		}
		cancel()
		p.Close()
		select {
		case <-p.done:
		default:
			t.Fatal("child not reaped")
		}
	}
}

func TestCloseUnblocksConcurrentRead(t *testing.T) {
	p, err := helperBackend("blocked").startProcess(context.Background(), nil, true)
	if err != nil {
		t.Fatal(err)
	}
	r := &frameReader{process: p, width: 2, height: 2}
	done := make(chan error, 1)
	go func() { _, e := r.ReadFrame(context.Background()); done <- e }()
	if err = r.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Close did not unblock ReadFrame")
	}
}

func TestSubprocessStartFailureAndBoundedDiagnostics(t *testing.T) {
	b := NewBackend()
	b.command = func(ctx context.Context, _ string, _ ...string) *exec.Cmd {
		return exec.CommandContext(ctx, "/definitely/nonexistent-camera-split-command")
	}
	if _, err := b.startProcess(context.Background(), nil, true); err == nil {
		t.Fatal("start failure ignored")
	}
	d := &tailBuffer{limit: 8}
	d.Write([]byte("123456"))
	d.Write([]byte("789abc"))
	if d.String() != "56789abc" || !d.Truncated() {
		t.Fatal(d.String())
	}
	d.Write([]byte("0123456789"))
	if d.String() != "23456789" {
		t.Fatal(d.String())
	}
}
