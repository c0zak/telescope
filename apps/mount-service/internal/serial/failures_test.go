package serial

import (
	"context"
	"errors"
	"mount-service/internal/device"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

type badRead struct {
	Transport
	n int
}

func (p badRead) Read(context.Context, []byte) (int, error) { return p.n, syscall.EIO }
func TestInvalidReadCountsNeverPanic(t *testing.T) {
	for _, n := range []int{-1, 129} {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		out := make(chan received, 1)
		done := make(chan struct{})
		go readFrames(ctx, badRead{n: n}, out, done)
		select {
		case r := <-out:
			if r.err == nil {
				t.Fatal("invalid count accepted")
			}
		case <-ctx.Done():
			t.Fatal("reader did not fail")
		}
		<-done
		cancel()
	}
}

type negativeAfterPrefix struct {
	Transport
	armed  bool
	prefix bool
}

func (p *negativeAfterPrefix) Write(ctx context.Context, b []byte) (int, error) {
	if strings.Contains(string(b), " MOVE ") {
		p.armed = true
	}
	if p.armed {
		if !p.prefix {
			p.prefix = true
			return p.Transport.Write(ctx, b[:1])
		}
		return -1, syscall.EIO
	}
	return p.Transport.Write(ctx, b)
}
func TestNegativeWriteAfterPrefixRemainsIrreversiblyPartial(t *testing.T) {
	spy := &spyPort{Transport: newSimPort()}
	p := &negativeAfterPrefix{Transport: spy}
	a, e := New(testConfig(func(context.Context) (Transport, error) { return p, nil }))
	if e != nil {
		t.Fatal(e)
	}
	a.Start(context.Background())
	waitReady(t, a)
	defer a.Close()
	sendOK(t, a, device.Command{Kind: device.Arm})
	sendOK(t, a, device.Command{Kind: device.Enable, Axis: device.RA})
	_, e = a.Send(context.Background(), device.Command{Kind: device.Move, Axis: device.RA, Delta: 10, Rate: 100000})
	var f *Failure
	if !errors.As(e, &f) || f.Code != "PartialWrite" || f.BytesWritten != 1 || f.BoundaryKnown {
		t.Fatalf("negative write erased prefix %+v %v", f, e)
	}
	before, _ := spy.all()
	time.Sleep(50 * time.Millisecond)
	after, _ := spy.all()
	if string(before) != string(after) || after[len(after)-1] == '\n' {
		t.Fatal("TX followed unknown prefix")
	}
}

func TestFirmwareRejectionIsNotSuccessfulAdmissionOrUnknown(t *testing.T) {
	a := NewSimulator()
	if e := a.Start(context.Background()); e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	ad, e := a.Send(context.Background(), device.Command{Kind: device.Move, Axis: device.RA, Delta: 5, Rate: 100000})
	var rejected *device.RejectedError
	if !errors.As(e, &rejected) || rejected.Code != "NOT_ARMED" || errors.Is(e, device.ErrUncertain) || ad.Reply.Kind != device.EventError {
		t.Fatalf("explicit firmware rejection %+v %v", ad, e)
	}
	if a.Snapshot().State != device.Ready {
		t.Fatal("ordinary rejection corrupted transport")
	}
	sendOK(t, a, device.Command{Kind: device.Arm})
	_, e = a.Send(context.Background(), device.Command{Kind: device.SetAcceleration, Axis: device.RA, Value: 123})
	if !errors.As(e, &rejected) || rejected.Code != "BUSY" {
		t.Fatalf("CONFIG while armed: %v", e)
	}
	if a.Snapshot().Axes[device.RA].Acceleration != 250000 {
		t.Fatal("rejected configuration fabricated applied data")
	}
}
func TestUnsafeActualWatchdogBudgetNeverBecomesReady(t *testing.T) {
	p := newSimPort()
	cfg := testConfig(func(context.Context) (Transport, error) { return p, nil })
	cfg.RequestTimeout = 2 * time.Second
	a, e := New(cfg)
	if e != nil {
		t.Fatal(e)
	}
	a.Start(context.Background())
	defer a.Close()
	until := time.Now().Add(time.Second)
	for time.Now().Before(until) {
		s := a.Snapshot()
		if strings.Contains(s.LastError, "UnsafeTiming") {
			if s.State == device.Ready {
				t.Fatal("unsafe timing marked Ready")
			}
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("actual heartbeat not validated %+v", a.Snapshot())
}
func TestLostTerminalIsUnknownNotCompleted(t *testing.T) {
	var id atomic.Uint32
	open := func(context.Context) (Transport, error) {
		return &filteredPort{simPort: newSimPort(), filter: func(raw string) bool {
			f, e := parseFrame(strings.TrimSuffix(raw, "\n"))
			if e != nil {
				return true
			}
			if f.kind == "ACK" && f.running {
				id.Store(f.request)
			}
			return !(f.kind == "DONE" && f.request == id.Load())
		}}, nil
	}
	cfg := testConfig(open)
	cfg.RequestTimeout = 30 * time.Millisecond
	cfg.PollInterval = 20 * time.Millisecond
	a, e := New(cfg)
	if e != nil {
		t.Fatal(e)
	}
	a.Start(context.Background())
	waitReady(t, a)
	defer a.Close()
	sendOK(t, a, device.Command{Kind: device.Arm})
	sendOK(t, a, device.Command{Kind: device.Enable, Axis: device.RA})
	ad := sendOK(t, a, device.Command{Kind: device.Move, Axis: device.RA, Delta: 3, Rate: 100000})
	event := waitEvent(t, a, device.EventUncertain, ad.Request)
	if event.Code != "TerminalUnknown" {
		t.Fatalf("lost terminal classified %s", event.Code)
	}
}
func TestStaleRetryBecomesUnknownNeverNewRequestMove(t *testing.T) {
	var dropped atomic.Bool
	var target atomic.Uint32
	port := &filteredPort{simPort: newSimPort(), filter: func(raw string) bool {
		f, e := parseFrame(strings.TrimSuffix(raw, "\n"))
		if e != nil {
			return true
		}
		if f.kind == "ACK" && f.running && !dropped.Swap(true) {
			target.Store(f.request)
			return false
		}
		return true
	}}
	spy := &spyPort{Transport: port}
	// This controller wrapper replaces the same-ID retry response with STALE.
	wrapped := &stalePort{spyPort: spy, target: &target}
	a, e := New(testConfig(func(context.Context) (Transport, error) { return wrapped, nil }))
	if e != nil {
		t.Fatal(e)
	}
	a.Start(context.Background())
	waitReady(t, a)
	defer a.Close()
	sendOK(t, a, device.Command{Kind: device.Arm})
	sendOK(t, a, device.Command{Kind: device.Enable, Axis: device.RA})
	_, e = a.Send(context.Background(), device.Command{Kind: device.Move, Axis: device.RA, Delta: 100, Rate: 100000})
	var f *Failure
	if !errors.As(e, &f) || f.Code != "TerminalUnknown" || !errors.Is(e, device.ErrUncertain) {
		t.Fatalf("STALE outcome %v", e)
	}
	_, lines := spy.all()
	var moves []string
	for _, line := range lines {
		if strings.Contains(line, " MOVE RA ") {
			moves = append(moves, line)
		}
	}
	if len(moves) != 1 {
		t.Fatalf("new move replay or retry sent to wrong backend %q", moves)
	}
}

type stalePort struct {
	*spyPort
	target    *atomic.Uint32
	attempted bool
}

func (p *stalePort) Write(ctx context.Context, b []byte) (int, error) {
	if p.target.Load() != 0 && !p.attempted && strings.Contains(string(b), " MOVE RA ") {
		p.attempted = true
		parts := strings.Fields(string(b))
		if len(parts) >= 2 {
			raw := "ERR " + parts[0] + " " + parts[1] + " STALE\n"
			p.Transport.(*filteredPort).out <- []byte(raw)
		}
		return len(b), nil
	}
	return p.spyPort.Write(ctx, b)
}
func TestUrgentStopSupersedesUnsentMovementAtKnownBoundary(t *testing.T) {
	block := make(chan struct{})
	var first atomic.Bool
	p := &spyPort{Transport: &filteredPort{simPort: newSimPort(), filter: func(raw string) bool {
		if strings.Contains(raw, " RUNNING") && !first.Swap(true) {
			<-block
		}
		return true
	}}}
	cfg := testConfig(func(context.Context) (Transport, error) { return p, nil })
	cfg.RequestTimeout = 200 * time.Millisecond
	a, e := New(cfg)
	if e != nil {
		t.Fatal(e)
	}
	a.Start(context.Background())
	waitReady(t, a)
	defer a.Close()
	sendOK(t, a, device.Command{Kind: device.Arm})
	sendOK(t, a, device.Command{Kind: device.Enable, Axis: device.RA})
	results := make(chan error, 2)
	go func() {
		_, e := a.Send(context.Background(), device.Command{Kind: device.Move, Axis: device.RA, Delta: 1000, Rate: 100000})
		results <- e
	}()
	until := time.Now().Add(time.Second)
	for !first.Load() && time.Now().Before(until) {
		time.Sleep(time.Millisecond)
	}
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		_, e := a.Send(ctx, device.Command{Kind: device.Rate, Axis: device.RA, Rate: 100000})
		results <- e
	}()
	time.Sleep(time.Millisecond)
	cancel()
	stopped := make(chan error, 1)
	go func() {
		_, e := a.Send(context.Background(), device.Command{Kind: device.Stop, Scope: device.ScopeAxis, Axis: device.RA})
		stopped <- e
	}()
	time.Sleep(5 * time.Millisecond)
	close(block)
	select {
	case e := <-stopped:
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(time.Second):
		t.Fatal("STOP not admitted")
	}
	for i := 0; i < 2; i++ {
		select {
		case <-results:
		case <-time.After(time.Second):
			t.Fatal("superseded call stranded")
		}
	}
	_, lines := p.all()
	for _, line := range lines {
		if strings.Contains(line, " RATE RA ") {
			t.Fatalf("stale movement sent after stop: %q", line)
		}
	}
}
