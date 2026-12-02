package serial

import (
	"context"
	"errors"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"mount-service/internal/device"
)

func waitReady(t *testing.T, a *Adapter) {
	t.Helper()
	until := time.Now().Add(2 * time.Second)
	for time.Now().Before(until) {
		if a.Snapshot().State == device.Ready {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("not ready: %+v", a.Snapshot())
}
func sendOK(t *testing.T, a device.Adapter, c device.Command) device.Admission {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	v, e := a.Send(ctx, c)
	if e != nil {
		t.Fatalf("%s: %v", c.Kind, e)
	}
	if v.Reply.Kind == device.EventError {
		t.Fatalf("%s rejected: %s", c.Kind, v.Reply.Code)
	}
	return v
}
func waitEvent(t *testing.T, a device.Adapter, kind device.EventKind, id uint32) device.Event {
	t.Helper()
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	for {
		select {
		case e := <-a.Events():
			if e.Kind == kind && (id == 0 || e.Request == id) {
				return e
			}
		case <-timer.C:
			t.Fatalf("missing %s %d: %+v", kind, id, a.Snapshot())
		}
	}
}

func TestSimulatorStartupMotionAndNoAutoArm(t *testing.T) {
	a := NewSimulator()
	if e := a.Start(context.Background()); e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	s := a.Snapshot()
	if !s.Identity.Simulated || s.State != device.Ready || s.System.Armed || s.System.Outputs != 36 || s.Identity.Firmware != "1.2.1" || s.Identity.Board != "MEGA2560" {
		t.Fatalf("startup %+v", s)
	}
	sendOK(t, a, device.Command{Kind: device.Arm})
	sendOK(t, a, device.Command{Kind: device.Enable, Axis: device.RA})
	sendOK(t, a, device.Command{Kind: device.Enable, Axis: device.DEC})
	r := sendOK(t, a, device.Command{Kind: device.Move, Axis: device.RA, Delta: 8, Rate: 100000})
	d := sendOK(t, a, device.Command{Kind: device.Move, Axis: device.DEC, Delta: -5, Rate: 100000})
	if !r.Running || !d.Running {
		t.Fatal("finite commands must release admission at ACK RUNNING")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := a.Send(ctx, device.Command{Kind: device.Rate, Axis: device.RA, Rate: 1000}); !errors.Is(e, context.Canceled) {
		t.Fatalf("cancelled unsent request: %v", e)
	}
	seen := map[uint32]bool{}
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	for len(seen) != 2 {
		select {
		case e := <-a.Events():
			if e.Kind == device.EventDone && (e.Request == r.Request || e.Request == d.Request) {
				seen[e.Request] = true
			}
		case <-timer.C:
			t.Fatal("parallel finite completion missing")
		}
	}
	sendOK(t, a, device.Command{Kind: device.AxisStatusQuery, Axis: device.RA})
	sendOK(t, a, device.Command{Kind: device.AxisStatusQuery, Axis: device.DEC})
	s = a.Snapshot()
	if s.Axes[device.RA].Position != 8 || s.Axes[device.DEC].Position != -5 {
		t.Fatalf("actual fake counters %+v", s.Axes)
	}
	if s.Bounds[device.RA].LowHighKnown {
		t.Fatal("STATUS boolean fabricated bounds")
	}
}

type spyPort struct {
	Transport
	mu          sync.Mutex
	bytes       []byte
	lines       []string
	partial     []byte
	delayMove   time.Duration
	partialMove bool
	onceMove    bool
}

func (p *spyPort) Write(ctx context.Context, b []byte) (int, error) {
	isMove := strings.Contains(string(b), " MOVE ")
	n, e := p.Transport.Write(ctx, b)
	p.mu.Lock()
	p.bytes = append(p.bytes, b[:n]...)
	for _, v := range b[:n] {
		p.partial = append(p.partial, v)
		if v == '\n' {
			p.lines = append(p.lines, string(p.partial))
			p.partial = nil
		}
	}
	first := isMove && !p.onceMove
	if first {
		p.onceMove = true
	}
	delay, partial := p.delayMove, p.partialMove
	p.mu.Unlock()
	if first && partial {
		return n, errors.New("injected partial command write")
	}
	if first && delay > 0 {
		if e := pause(ctx, delay); e != nil {
			return n, e
		}
	}
	return n, e
}
func (p *spyPort) all() ([]byte, []string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]byte(nil), p.bytes...), append([]string(nil), p.lines...)
}
func testConfig(open Opener) Config {
	return Config{ConfirmedFirmware: true, Open: open, HeartbeatInterval: 20 * time.Millisecond, RequestTimeout: 80 * time.Millisecond, PollInterval: 100 * time.Millisecond, ReconnectDelay: 5 * time.Millisecond, StartupWait: 100 * time.Millisecond}
}

func TestRPCCancelAfterFirstBytesDoesNotCancelAdmissionOrOperation(t *testing.T) {
	p := &spyPort{Transport: newSimPort(), delayMove: 30 * time.Millisecond}
	a, e := New(testConfig(func(context.Context) (Transport, error) { return p, nil }))
	if e != nil {
		t.Fatal(e)
	}
	a.Start(context.Background())
	waitReady(t, a)
	defer a.Close()
	sendOK(t, a, device.Command{Kind: device.Arm})
	sendOK(t, a, device.Command{Kind: device.Enable, Axis: device.RA})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()
	ad, e := a.Send(ctx, device.Command{Kind: device.Move, Axis: device.RA, Delta: 5, Rate: 100000})
	if e != nil || !ad.Running {
		t.Fatalf("post-first-byte cancellation lost admission: %+v %v", ad, e)
	}
	waitEvent(t, a, device.EventDone, ad.Request)
	sendOK(t, a, device.Command{Kind: device.AxisStatusQuery, Axis: device.RA})
	if a.Snapshot().Axes[device.RA].Position != 5 {
		t.Fatal("accepted operation was cancelled by client RPC lifetime")
	}
	_, lines := p.all()
	count := 0
	for _, line := range lines {
		if strings.Contains(line, " MOVE RA ") {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("movement replayed %d times", count)
	}
}

func TestPartialWriteStopsAllTXUntilGuaranteedParserReset(t *testing.T) {
	var opens atomic.Int32
	first := &spyPort{Transport: newSimPort(), partialMove: true}
	a, e := New(testConfig(func(context.Context) (Transport, error) {
		if opens.Add(1) == 1 {
			return first, nil
		}
		return newSimPort(), nil
	}))
	if e != nil {
		t.Fatal(e)
	}
	a.Start(context.Background())
	waitReady(t, a)
	defer a.Close()
	old := a.Snapshot().Session
	sendOK(t, a, device.Command{Kind: device.Arm})
	sendOK(t, a, device.Command{Kind: device.Enable, Axis: device.RA})
	_, e = a.Send(context.Background(), device.Command{Kind: device.Move, Axis: device.RA, Delta: 20, Rate: 100000})
	var f *Failure
	if !errors.As(e, &f) || f.Code != "PartialWrite" || !errors.Is(e, device.ErrUncertain) || f.BoundaryKnown || f.BytesWritten == 0 {
		t.Fatalf("partial classification: %v", e)
	}
	before, _ := first.all()
	time.Sleep(100 * time.Millisecond)
	after, _ := first.all()
	if string(before) != string(after) || len(after) == 0 || after[len(after)-1] == '\n' {
		t.Fatalf("appended data after unknown MCU parser prefix %q", after)
	}
	waitReady(t, a)
	if a.Snapshot().Session == old || a.Snapshot().System.Armed {
		t.Fatal("recovery reused session or auto-ARM")
	}
}

type filteredPort struct {
	*simPort
	filter  func(string) bool
	pending []byte
}

func (p *filteredPort) Read(ctx context.Context, b []byte) (int, error) {
	for len(p.pending) == 0 {
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		case <-p.done:
			return 0, io.EOF
		case raw := <-p.out:
			if p.filter == nil || p.filter(string(raw)) {
				p.pending = raw
			}
		}
	}
	n := len(b)
	if n > 13 {
		n = 13
	}
	if n > len(p.pending) {
		n = len(p.pending)
	}
	copy(b, p.pending[:n])
	p.pending = p.pending[n:]
	return n, nil
}
func TestRetryIdenticalIDAndBytesNeverRepeatsRelativeMove(t *testing.T) {
	var drop atomic.Bool
	p := &spyPort{Transport: &filteredPort{simPort: newSimPort(), filter: func(line string) bool {
		if strings.HasPrefix(line, "ACK ") && strings.Contains(line, " RUNNING") && !drop.Swap(true) {
			return false
		}
		return true
	}}}
	cfg := testConfig(func(context.Context) (Transport, error) { return p, nil })
	cfg.RequestTimeout = 40 * time.Millisecond
	a, e := New(cfg)
	if e != nil {
		t.Fatal(e)
	}
	a.Start(context.Background())
	waitReady(t, a)
	defer a.Close()
	sendOK(t, a, device.Command{Kind: device.Arm})
	sendOK(t, a, device.Command{Kind: device.Enable, Axis: device.RA})
	ad := sendOK(t, a, device.Command{Kind: device.Move, Axis: device.RA, Delta: 25, Rate: 100000})
	if !ad.Running {
		t.Fatal("retry lost running admission")
	}
	waitEvent(t, a, device.EventDone, ad.Request)
	sendOK(t, a, device.Command{Kind: device.AxisStatusQuery, Axis: device.RA})
	if a.Snapshot().Axes[device.RA].Position != 25 {
		t.Fatal("relative movement repeated")
	}
	_, lines := p.all()
	var moves []string
	for _, line := range lines {
		if strings.Contains(line, " MOVE RA ") {
			moves = append(moves, line)
		}
	}
	if len(moves) != 2 || moves[0] != moves[1] {
		t.Fatalf("retry changed request: %q", moves)
	}
}
func TestConfirmedFirmwareGuardAndIdentityNoPing(t *testing.T) {
	var called atomic.Int32
	if _, e := New(Config{Open: func(context.Context) (Transport, error) { called.Add(1); return newSimPort(), nil }}); e == nil || called.Load() != 0 {
		t.Fatal("missing operator acknowledgement opened a port")
	}
	p := &spyPort{Transport: &filteredPort{simPort: newSimPort(), filter: func(line string) bool { return !strings.Contains(line, " INFO ") }}}
	a, e := New(testConfig(func(context.Context) (Transport, error) { return p, nil }))
	if e != nil {
		t.Fatal(e)
	}
	a.Start(context.Background())
	time.Sleep(150 * time.Millisecond)
	_ = a.Close()
	_, lines := p.all()
	for _, line := range lines {
		if strings.Contains(line, "PING") || strings.Contains(line, "ARM") {
			t.Fatalf("command before identity: %q", line)
		}
	}
}
func TestSnapshotCopiesAndHeartbeatUnderPolling(t *testing.T) {
	a := NewSimulator().(*Adapter)
	if e := a.Start(context.Background()); e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	s := a.Snapshot()
	s.Axes[device.RA] = device.AxisStatus{Position: 999}
	s.Identity.Capabilities["fake"] = true
	if a.Snapshot().Axes[device.RA].Position == 999 || a.Snapshot().Identity.Capabilities["fake"] {
		t.Fatal("snapshot exposed internal maps")
	}
	var wg sync.WaitGroup
	initialHeartbeat := a.Snapshot().LastHeartbeat
	until := time.Now().Add(450 * time.Millisecond)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for time.Now().Before(until) {
				ctx, cancel := context.WithTimeout(context.Background(), time.Second)
				_, _ = a.Send(ctx, device.Command{Kind: device.Status})
				cancel()
				_ = a.Snapshot()
			}
		}()
	}
	wg.Wait()
	if a.Snapshot().State != device.Ready || !a.Snapshot().LastHeartbeat.After(initialHeartbeat) {
		t.Fatalf("heartbeat starved %+v", a.Snapshot())
	}
}
func TestCodecAndParserRejectMalformed(t *testing.T) {
	bad := []string{"", "ACK -1 1", "ACK 1 1 YES", "DONE 4294967296 1", "STATUS 1 1 SYSTEM armed=0 armed=1", "EVENT 0 0 BOOT old", strings.Repeat("a", 256), "ACK 1 1\x00"}
	for _, s := range bad {
		if _, e := parseFrame(s); e == nil && strings.Contains(s, "armed=") {
			f, _ := parseFrame(s)
			if _, e = systemFrom(f); e != nil {
				continue
			}
		} else if e != nil {
			continue
		}
		t.Fatalf("accepted malformed %q", s)
	}
	for _, c := range []device.Command{{Kind: device.Rate, Axis: "HEATER", Rate: 10}, {Kind: device.Pulse, Axis: device.RA, DurationMS: 0}, {Kind: device.SetHeartbeat, Value: 100}, {Kind: device.SetLimits, Axis: device.RA, LimitsEnabled: true, Low: 5, High: 4}} {
		if _, e := commandBody(c); e == nil {
			t.Fatalf("accepted unsupported command %+v", c)
		}
	}
	if _, e := encode(1, 1, strings.Repeat("A", 96)); e == nil {
		t.Fatal("accepted oversized command")
	}
}
func FuzzFrameBounded(f *testing.F) {
	for _, s := range []string{bootMarker, "ACK 1 2 RUNNING", "DONE 1 2", "ERR 1 3 STALE", "STATUS 1 0 SYSTEM armed=0 linked=1 fault=NONE outputs=36 ticks=0 heartbeat_ms=1000 late_halfus=0"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		v, e := parseFrame(s)
		if e == nil {
			if len(v.raw) > 255 {
				t.Fatal("unbounded frame")
			}
			if v.kind == "STATUS" {
				if v.tag == "SYSTEM" {
					_, _ = systemFrom(v)
				} else {
					_, _ = axisFrom(v)
				}
			}
		}
	})
}
