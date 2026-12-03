package acceptance_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"mount-service/internal/device"
	serialadapter "mount-service/internal/serial"
)

// Deliberately literal retired electrical-profile marker: no profile helper,
// constructor default, or unknown-version fallback is used to generate it.
const retiredPinmapBoot = "EVENT 0 0 BOOT EQ3Controller proto=1 fw=1.2.0\n"

type retiredPinmapPort struct {
	*byteMCU
	resetSent chan struct{}
	boot      string
	once      sync.Once
	readBytes atomic.Int64
}

func (p *retiredPinmapPort) Reset(context.Context) error {
	boot := p.boot
	if boot == "" {
		boot = retiredPinmapBoot
	}
	p.emit(boot)
	p.once.Do(func() { close(p.resetSent) })
	return nil
}
func (p *retiredPinmapPort) Read(ctx context.Context, b []byte) (int, error) {
	n, err := p.byteMCU.Read(ctx, b)
	p.readBytes.Add(int64(n))
	return n, err
}

func TestRetiredMegaPinmapLiteralBootIsRejectedBeforeAnyTransmit(t *testing.T) {
	for _, boot := range []string{retiredPinmapBoot, "EVENT 0 0 BOOT EQ3Controller proto=1 fw=1.2.1\n"} {
		t.Run(boot, func(t *testing.T) { assertRetiredBootNoTransmit(t, boot) })
	}
}
func assertRetiredBootNoTransmit(t *testing.T, boot string) {

	p := &retiredPinmapPort{byteMCU: newByteMCU(), resetSent: make(chan struct{}), boot: boot}
	a, err := serialadapter.New(serialadapter.Config{ConfirmedFirmware: true, Open: func(context.Context) (serialadapter.Transport, error) { return p, nil }, HeartbeatInterval: 20 * time.Millisecond, RequestTimeout: 300 * time.Millisecond, StartupWait: 150 * time.Millisecond, ReconnectDelay: time.Second, PollInterval: 100 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	if err = a.Start(ctx); err != nil {
		cancel()
		t.Fatal(err)
	}
	defer func() { cancel(); a.Close() }()
	select {
	case <-p.resetSent:
	case <-time.After(time.Second):
		t.Fatal("synthetic literal BOOT was not injected")
	}
	focusEventually(t, "complete retired literal BOOT consumed", func() bool { return p.readBytes.Load() >= int64(len(boot)) })
	time.Sleep(180 * time.Millisecond)
	p.mu.Lock()
	bodies := append([]byteCommand(nil), p.commands...)
	p.mu.Unlock()
	if a.Snapshot().State == device.Ready || len(bodies) != 0 {
		t.Fatalf("retired electrical profile allowed Ready/HELLO/PING/config/actuator traffic: state=%s commands=%v", a.Snapshot().State, bodies)
	}
	t.Logf("Consumed exact retired BOOT %q; zero outgoing commands, including no HELLO or PING", boot)
}
