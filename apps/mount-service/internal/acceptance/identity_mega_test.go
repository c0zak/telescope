package acceptance_test

import (
	"bytes"
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"mount-service/internal/device"
	serialadapter "mount-service/internal/serial"
)

// This adapter decorates only startup response text of the existing synthetic
// byte MCU. It does not emulate motors or open a serial/device endpoint.
type megaIdentityPort struct {
	*byteMCU
	readMu                           sync.Mutex
	pending, output                  []byte
	bootFW, helloFW, infoFW, board   string
	bootProto, helloProto, infoProto string
	probeStage                       string
	probeSeen                        chan struct{}
	probeOnce                        sync.Once
	holdInfo                         <-chan struct{}
	infoDelivered                    atomic.Bool
	deliveringInfo                   bool
	pingBeforeInfo                   atomic.Bool
}

func newMegaIdentityPort() *megaIdentityPort {
	return &megaIdentityPort{byteMCU: newByteMCU(), bootFW: "1.0.0", helloFW: "1.0.0", infoFW: "1.0.0", board: "UNO", bootProto: "1", helloProto: "1", infoProto: "1", probeStage: "INFO", probeSeen: make(chan struct{})}
}
func (p *megaIdentityPort) Read(ctx context.Context, b []byte) (int, error) {
	p.readMu.Lock()
	defer p.readMu.Unlock()
	for len(p.output) == 0 {
		for bytes.IndexByte(p.pending, '\n') < 0 {
			var scratch [31]byte
			n, err := p.byteMCU.Read(ctx, scratch[:])
			if n > 0 {
				p.pending = append(p.pending, scratch[:n]...)
			}
			if err != nil {
				return 0, err
			}
		}
		end := bytes.IndexByte(p.pending, '\n') + 1
		line := string(p.pending[:end])
		p.pending = p.pending[end:]
		stage, version, proto := "", p.bootFW, p.bootProto
		switch {
		case strings.Contains(line, " BOOT "):
			stage = "BOOT"
		case strings.Contains(line, " HELLO "):
			stage = "HELLO"
			version, proto = p.helloFW, p.helloProto
		case strings.Contains(line, " INFO "):
			stage = "INFO"
			version, proto = p.infoFW, p.infoProto
		}
		if stage != "" {
			line = strings.ReplaceAll(line, "fw=1.0.0", "fw="+version)
			line = strings.ReplaceAll(line, "proto=1", "proto="+proto)
			if stage == "INFO" {
				line = strings.ReplaceAll(line, "board=UNO", "board="+p.board)
			}
		}
		if stage == p.probeStage {
			p.probeOnce.Do(func() { close(p.probeSeen) })
		}
		if stage == "INFO" && p.holdInfo != nil {
			select {
			case <-p.holdInfo:
			case <-ctx.Done():
				return 0, ctx.Err()
			}
		}
		p.deliveringInfo = stage == "INFO"
		p.output = []byte(line)
	}
	n := copy(b, p.output)
	p.output = p.output[n:]
	if len(p.output) == 0 && p.deliveringInfo {
		p.infoDelivered.Store(true)
	}
	return n, nil
}
func (p *megaIdentityPort) Write(ctx context.Context, b []byte) (int, error) {
	if strings.Contains(string(b), " PING\n") && !p.infoDelivered.Load() {
		p.pingBeforeInfo.Store(true)
	}
	return p.byteMCU.Write(ctx, b)
}
func (p *megaIdentityPort) bodies() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]string, len(p.commands))
	for i, c := range p.commands {
		out[i] = c.body
	}
	return out
}
func newIdentityAdapter(t *testing.T, p *megaIdentityPort) *serialadapter.Adapter {
	t.Helper()
	a, err := serialadapter.New(serialadapter.Config{ConfirmedFirmware: true, Open: func(context.Context) (serialadapter.Transport, error) { return p, nil }, HeartbeatInterval: 20 * time.Millisecond, RequestTimeout: 300 * time.Millisecond, StartupWait: 150 * time.Millisecond, ReconnectDelay: time.Second, PollInterval: 100 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	if err = a.Start(ctx); err != nil {
		cancel()
		t.Fatal(err)
	}
	t.Cleanup(func() { cancel(); a.Close() })
	return a
}

func TestMegaUnknownAndMixedIdentityCannotHeartbeatOrBecomeReady(t *testing.T) {
	cases := []struct{ name, boot, hello, info, board, stage string }{
		{"mega-on-uno-board", "1.3.0", "1.3.0", "1.3.0", "UNO", "INFO"},
		{"mega1280-not-approved", "1.3.0", "1.3.0", "1.3.0", "MEGA1280", "INFO"},
		{"unknown-board", "1.3.0", "1.3.0", "1.3.0", "NANO", "INFO"},
		{"case-mismatched-board", "1.3.0", "1.3.0", "1.3.0", "mega2560", "INFO"},
		{"uno-fw-on-mega-board", "1.1.0", "1.1.0", "1.1.0", "MEGA2560", "INFO"},
		{"boot-hello-mixed", "1.3.0", "1.1.0", "1.3.0", "MEGA2560", "HELLO"},
		{"hello-info-mixed", "1.3.0", "1.3.0", "1.1.0", "MEGA2560", "INFO"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := newMegaIdentityPort()
			p.bootFW, p.helloFW, p.infoFW, p.board, p.probeStage = c.boot, c.hello, c.info, c.board, c.stage
			a := newIdentityAdapter(t, p)
			select {
			case <-p.probeSeen:
			case <-time.After(time.Second):
				t.Fatal("identity probe never reached scripted response")
			}
			time.Sleep(70 * time.Millisecond)
			if a.Snapshot().State == device.Ready {
				t.Fatal("unapproved/mixed board identity became Ready")
			}
			for _, body := range p.bodies() {
				if body != "HELLO 1" && body != "INFO" {
					t.Fatalf("unverified identity caused heartbeat/config/actuator traffic: %q", body)
				}
			}
		})
	}
}

func TestHeartbeatWaitsUntilCompleteVerifiedInfo(t *testing.T) {
	p := newMegaIdentityPort()
	gate := make(chan struct{})
	p.holdInfo = gate
	a := newIdentityAdapter(t, p)
	defer func() {
		select {
		case <-gate:
		default:
			close(gate)
		}
	}()
	select {
	case <-p.probeSeen:
	case <-time.After(time.Second):
		t.Fatal("INFO response not held")
	}
	time.Sleep(70 * time.Millisecond)
	for _, body := range p.bodies() {
		if body == "PING" {
			t.Fatal("heartbeat sent before INFO terminal verification")
		}
	}
	if a.Snapshot().State == device.Ready {
		t.Fatal("adapter Ready while INFO response withheld")
	}
	close(gate)
	focusEventually(t, "verified legacy profile reaches Ready", func() bool { return a.Snapshot().State == device.Ready })
	found := false
	for _, body := range p.bodies() {
		if body == "PING" {
			found = true
		}
	}
	if !found || p.pingBeforeInfo.Load() {
		t.Fatal("heartbeat gate did not follow complete identity")
	}
}

func TestUnknownBootVersionSendsNoWireCommands(t *testing.T) {
	p := newMegaIdentityPort()
	p.bootFW = "9.9.9"
	p.probeStage = "BOOT"
	a := newIdentityAdapter(t, p)
	select {
	case <-p.probeSeen:
	case <-time.After(time.Second):
		t.Fatal("unknown BOOT not observed")
	}
	time.Sleep(180 * time.Millisecond)
	if a.Snapshot().State == device.Ready || len(p.bodies()) != 0 {
		t.Fatalf("unknown BOOT permitted wire traffic: %v", p.bodies())
	}
}
