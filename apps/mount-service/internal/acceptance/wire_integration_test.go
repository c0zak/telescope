package acceptance_test

// Production gRPC -> Controller -> production Serial Adapter -> synthetic
// byte transport. This catches adapter cancellation/result routing that a
// typed Adapter fake cannot expose. There is deliberately no real TTY here.
import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"
	pb "mount-service/gen/mount/v1"
	"mount-service/internal/config"
	"mount-service/internal/device"
	serialadapter "mount-service/internal/serial"
)

type byteCommand struct {
	session, request uint32
	body             string
}
type byteMCU struct {
	mu                  sync.Mutex
	readMu              sync.Mutex
	incoming            chan []byte
	done                chan struct{}
	closeOnce           sync.Once
	partial, readBuffer []byte
	commands            []byteCommand
	session             uint32
	armed               bool
	enabled             map[string]bool
	pulse               map[string]uint32
	held                *byteCommand
	holdPulse           bool
	pulseResult         string
	written             chan byteCommand
}

func newByteMCU() *byteMCU {
	return &byteMCU{incoming: make(chan []byte, 128), done: make(chan struct{}), enabled: make(map[string]bool), pulse: make(map[string]uint32), written: make(chan byteCommand, 1)}
}
func (m *byteMCU) emit(s string) {
	select {
	case m.incoming <- []byte(s):
	case <-m.done:
	}
}
func (m *byteMCU) Read(ctx context.Context, p []byte) (int, error) {
	m.readMu.Lock()
	defer m.readMu.Unlock()
	if len(m.readBuffer) == 0 {
		select {
		case m.readBuffer = <-m.incoming:
		case <-ctx.Done():
			return 0, ctx.Err()
		case <-m.done:
			return 0, io.EOF
		}
	}
	n := len(p)
	if n > len(m.readBuffer) {
		n = len(m.readBuffer)
	}
	if n > 7 {
		n = 7
	}
	copy(p, m.readBuffer[:n])
	m.readBuffer = m.readBuffer[n:]
	return n, nil
}
func (m *byteMCU) Write(ctx context.Context, p []byte) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	select {
	case <-m.done:
		return 0, io.ErrClosedPipe
	default:
	}
	m.mu.Lock()
	m.partial = append(m.partial, p...)
	var replies []string
	for {
		end := -1
		for i, c := range m.partial {
			if c == '\n' {
				end = i
				break
			}
		}
		if end < 0 {
			break
		}
		line := strings.TrimSpace(string(m.partial[:end]))
		m.partial = m.partial[end+1:]
		fields := strings.Fields(line)
		if len(fields) < 3 {
			m.mu.Unlock()
			return len(p), fmt.Errorf("synthetic MCU malformed frame %q", line)
		}
		s, e1 := strconv.ParseUint(fields[0], 10, 32)
		r, e2 := strconv.ParseUint(fields[1], 10, 32)
		if e1 != nil || e2 != nil {
			m.mu.Unlock()
			return len(p), fmt.Errorf("synthetic MCU IDs malformed")
		}
		c := byteCommand{uint32(s), uint32(r), strings.Join(fields[2:], " ")}
		m.commands = append(m.commands, c)
		prefix := fmt.Sprintf("%d %d", c.session, c.request)
		ack := "ACK " + prefix + "\n"
		done := "DONE " + prefix
		switch fields[2] {
		case "HELLO":
			m.session = c.session
			m.armed = false
			m.enabled = make(map[string]bool)
			replies = append(replies, ack+done+" HELLO proto=1 fw=1.0.0\n")
		case "INFO":
			replies = append(replies, ack+done+" INFO proto=1 fw=1.0.0 board=UNO\n")
		case "CAPS":
			replies = append(replies, ack+done+" CAPS axes=RA,DEC rate=1 move=1 move_to=1 pulse=1 ramp=1 stop=1 estop=1 focus=0 heaters=0 eeprom=0 hw_wdt=0 window=1\n")
		case "PING":
			replies = append(replies, ack+done+" PONG\n")
		case "CONFIG":
			replies = append(replies, ack+done+" CONFIG heartbeat_ms=1000 telemetry_ms=0\n")
		case "STATUS":
			if len(fields) == 3 {
				armed := 0
				if m.armed {
					armed = 1
				}
				outputs := uint32(0)
				if !m.enabled["RA"] {
					outputs |= 4
				}
				if !m.enabled["DEC"] {
					outputs |= 32
				}
				replies = append(replies, ack+fmt.Sprintf("STATUS %s SYSTEM armed=%d linked=1 fault=NONE outputs=%d ticks=1000 heartbeat_ms=1000 late_halfus=0\n", prefix, armed, outputs))
			} else {
				axis := fields[3]
				en := 0
				if m.enabled[axis] {
					en = 1
				}
				max := 625000
				if axis == "DEC" {
					max = 312500
				}
				replies = append(replies, ack+fmt.Sprintf("STATUS %s %s en=%d mode=IDLE pos=0 base=0 corr=0 rate=0 target=0 left=0 pulse_ms=%d max=%d acc=250000 limits=0\n", prefix, axis, en, m.pulse[axis], max))
			}
		case "ARM":
			m.armed = true
			replies = append(replies, ack+done+"\n")
		case "DISARM":
			m.armed = false
			m.enabled = make(map[string]bool)
			m.pulse = make(map[string]uint32)
			replies = append(replies, ack+done+"\n")
		case "ENABLE":
			m.enabled[fields[3]] = true
			replies = append(replies, ack+done+"\n")
		case "STOP":
			m.pulse = make(map[string]uint32)
			replies = append(replies, ack+done+"\n")
		case "PULSE":
			if m.pulseResult == "ERR" {
				replies = append(replies, "ERR "+prefix+" NOT_READY\n")
				break
			}
			m.pulse[fields[3]] = 500
			if m.holdPulse {
				copy := c
				m.held = &copy
				m.written <- c
			} else {
				replies = append(replies, "ACK "+prefix+" RUNNING\n")
			}
		default:
			replies = append(replies, ack+done+"\n")
		}
	}
	m.mu.Unlock()
	for _, r := range replies {
		m.emit(r)
	}
	return len(p), nil
}
func (m *byteMCU) Reset(context.Context) error {
	m.mu.Lock()
	m.partial = nil
	m.armed = false
	m.enabled = make(map[string]bool)
	m.mu.Unlock()
	m.emit("EVENT 0 0 BOOT EQ3Controller proto=1 fw=1.0.0\n")
	return nil
}
func (m *byteMCU) Close() error { m.closeOnce.Do(func() { close(m.done) }); return nil }
func (m *byteMCU) releaseACK() {
	m.mu.Lock()
	c := m.held
	m.held = nil
	m.holdPulse = false
	m.mu.Unlock()
	if c != nil {
		m.emit(fmt.Sprintf("ACK %d %d RUNNING\n", c.session, c.request))
	}
}
func (m *byteMCU) terminal(c byteCommand, kind string) {
	m.mu.Lock()
	m.pulse = make(map[string]uint32)
	m.mu.Unlock()
	m.emit(fmt.Sprintf("%s %d %d\n", kind, c.session, c.request))
}
func (m *byteMCU) pulses() []byteCommand {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []byteCommand
	for _, c := range m.commands {
		if strings.HasPrefix(c.body, "PULSE ") {
			out = append(out, c)
		}
	}
	return out
}

type markedSyntheticAdapter struct{ device.Adapter }

func (a markedSyntheticAdapter) Snapshot() device.Snapshot {
	s := a.Adapter.Snapshot()
	s.Identity.Simulated = true
	return s
}
func wireFixture(t *testing.T, m *byteMCU) *fixture {
	t.Helper()
	a, err := serialadapter.New(serialadapter.Config{ConfirmedFirmware: true, HeartbeatInterval: 200 * time.Millisecond, RequestTimeout: 500 * time.Millisecond, PollInterval: time.Hour, ReconnectDelay: time.Hour, StartupWait: 50 * time.Millisecond, Open: func(context.Context) (serialadapter.Transport, error) { return m, nil }})
	expectNoError(t, err)
	f := newAdapterFixture(t, config.Default(), markedSyntheticAdapter{a}, nil, nil)
	f.wait("production serial handshake", func() bool { return f.status().LinkState == string(device.Ready) })
	return f
}

func TestProductionSerialGRPCCancelAfterFullWriteBeforeACKRetainsOperation(t *testing.T) {
	m := newByteMCU()
	f := wireFixture(t, m)
	f.arm()
	f.success(f.mutation(pb.Action_ENABLE_AXIS, pb.Axis_RA))
	time.Sleep(3 * time.Millisecond)
	m.mu.Lock()
	m.holdPulse = true
	m.mu.Unlock()
	req := f.mutation(pb.Action_PULSE_GUIDE, pb.Axis_RA)
	req.RateMhz = 10000
	req.DurationMs = 500
	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan error, 1)
	go func() { _, err := f.client.Execute(ctx, req); result <- err }()
	var wire byteCommand
	select {
	case wire = <-m.written:
	case <-time.After(time.Second):
		t.Fatal("full PULSE line was not written")
	}
	cancel()
	select {
	case <-result:
	case <-time.After(time.Second):
		t.Fatal("cancelled client RPC did not return")
	}
	m.releaseACK()
	retry := f.execute(proto.Clone(req).(*pb.Mutation))
	f.wait("admission tracked after RPC cancellation", func() bool { return f.operation(retry.Id).State == pb.OperationState_RUNNING })
	tracked := f.operation(retry.Id)
	if tracked.WireRequest != wire.request || tracked.WireSession != wire.session {
		t.Fatalf("wire ID lost after cancelled RPC: %v", tracked)
	}
	m.terminal(wire, "DONE")
	f.wait("completion retained", func() bool { return f.operation(retry.Id).State == pb.OperationState_COMPLETED })
	again := f.execute(proto.Clone(req).(*pb.Mutation))
	if again.Id != retry.Id || again.State != pb.OperationState_COMPLETED || len(m.pulses()) != 1 {
		t.Fatal("lost RPC replayed PULSE or returned stale operation state")
	}
}

func TestProductionSerialFirmwareRejectionAndCancellationAreNotSuccess(t *testing.T) {
	t.Run("ERR_NOT_READY", func(t *testing.T) {
		m := newByteMCU()
		f := wireFixture(t, m)
		f.arm()
		f.success(f.mutation(pb.Action_ENABLE_AXIS, pb.Axis_RA))
		time.Sleep(3 * time.Millisecond)
		m.mu.Lock()
		m.pulseResult = "ERR"
		m.mu.Unlock()
		r := f.mutation(pb.Action_PULSE_GUIDE, pb.Axis_RA)
		r.RateMhz = 10000
		r.DurationMs = 20
		o := f.execute(r)
		if o.State != pb.OperationState_FAILED || !codeContains(o, "NOT_READY") {
			t.Fatalf("firmware ERR became success: %v", o)
		}
		retry := f.execute(proto.Clone(r).(*pb.Mutation))
		if retry.Id != o.Id || retry.State != pb.OperationState_FAILED || len(m.pulses()) != 1 {
			t.Fatal("rejected request was reexecuted")
		}
	})
	t.Run("CANCELLED", func(t *testing.T) {
		m := newByteMCU()
		f := wireFixture(t, m)
		f.arm()
		f.success(f.mutation(pb.Action_ENABLE_AXIS, pb.Axis_RA))
		time.Sleep(3 * time.Millisecond)
		r := f.mutation(pb.Action_PULSE_GUIDE, pb.Axis_RA)
		r.RateMhz = 10000
		r.DurationMs = 500
		o := f.success(r)
		commands := m.pulses()
		if len(commands) != 1 {
			t.Fatal("expected one PULSE")
		}
		m.terminal(commands[0], "CANCELLED")
		f.wait("firmware cancellation", func() bool { return f.operation(o.Id).State == pb.OperationState_CANCELLED })
		if f.status().LinkState == string(device.Uncertain) {
			t.Fatal("known CANCELLED became global UNCERTAIN")
		}
	})
}
