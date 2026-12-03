package serial

import (
	"context"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"

	"mount-service/internal/device"
)

// NewSimulator is a synthetic wire controller. It never opens a device and has
// no fallback to openTTY. It exercises transport/protocol, not motor physics.
func NewSimulator() device.Adapter { return NewMegaSimulator() }

// NewMegaSimulator models the confirmed Mega2560 Rev3 target identity only.
func NewMegaSimulator() device.Adapter { return newSimulatorIdentity(true, "1.3.0", "MEGA2560") }

// NewUnoFocusSimulator retains the baseline Uno firmware1.1.0 profile.
func NewUnoFocusSimulator() device.Adapter { return newSimulator(true) }

// NewLegacySimulator exercises the supported old firmware1.0.0/focus0 profile.
// Both profiles are synthetic only and never fall back to a real device.
func NewLegacySimulator() device.Adapter { return newSimulator(false) }
func newSimulator(focus bool) device.Adapter {
	version := "1.0.0"
	if focus {
		version = "1.1.0"
	}
	return newSimulatorIdentity(focus, version, "UNO")
}
func newSimulatorIdentity(focus bool, version, board string) device.Adapter {
	a, _ := New(Config{ConfirmedFirmware: true, Open: func(context.Context) (Transport, error) { return newSimPortIdentity(focus, version, board), nil }, StartupWait: time.Second})
	a.simulated = true
	a.snapshot.Identity.Simulated = true
	return a
}

type simPort struct {
	firmware, board string
	focus           bool
	in, out         chan []byte
	reset           chan chan error
	done            chan struct{}
	once            sync.Once
	readMu          sync.Mutex
	partial         []byte
}

func newSimPort() *simPort { return newSimPortProfile(false) }
func newSimPortProfile(focus bool) *simPort {
	version := "1.0.0"
	if focus {
		version = "1.1.0"
	}
	return newSimPortIdentity(focus, version, "UNO")
}
func newSimPortIdentity(focus bool, version, board string) *simPort {
	p := &simPort{firmware: version, board: board, focus: focus, in: make(chan []byte, 64), out: make(chan []byte, 64), reset: make(chan chan error), done: make(chan struct{})}
	go p.run()
	return p
}
func (p *simPort) Read(ctx context.Context, b []byte) (int, error) {
	p.readMu.Lock()
	defer p.readMu.Unlock()
	if len(p.partial) == 0 {
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		case <-p.done:
			return 0, io.EOF
		case p.partial = <-p.out:
		}
	}
	n := len(b)
	if n > 13 {
		n = 13
	}
	if n > len(p.partial) {
		n = len(p.partial)
	}
	copy(b, p.partial[:n])
	p.partial = p.partial[n:]
	return n, nil
}
func (p *simPort) Write(ctx context.Context, b []byte) (int, error) {
	n := len(b)
	if n > 7 {
		n = 7
	}
	copyBytes := append([]byte(nil), b[:n]...)
	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	case <-p.done:
		return 0, io.EOF
	case p.in <- copyBytes:
		return n, nil
	}
}
func (p *simPort) Reset(ctx context.Context) error {
	ack := make(chan error, 1)
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-p.done:
		return io.EOF
	case p.reset <- ack:
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case e := <-ack:
		p.readMu.Lock()
		p.partial = nil
		p.readMu.Unlock()
		return e
	}
}
func (p *simPort) Close() error { p.once.Do(func() { close(p.done) }); return nil }

type simAxis struct {
	energized, referenced, hold bool
	offMS, settleMS, maxMove    uint32
	offAt                       time.Time
	rate                        int64
	index                       uint32

	enabled, limits             bool
	mode                        string
	position, target, low, high int64
	base, correction            int64
	max, acc                    uint32
	phase                       uint64
	move, pulse                 uint32
	pulseEnd, ready             time.Time
}
type simRecord struct {
	id                uint32
	text, state, code string
}
type wireModel struct {
	p                        *simPort
	sid, high, hb, telemetry uint32
	armed, linked            bool
	fault                    string
	lastHB, lastTick         time.Time
	lastTelemetry            time.Time
	axes                     map[device.Axis]*simAxis
	cache                    []simRecord
}

func (p *simPort) run() {
	m := &wireModel{p: p}
	m.resetState()
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	line := make([]byte, 0, 96)
	discard := false
	for {
		select {
		case <-p.done:
			return
		case ack := <-p.reset:
			for {
				select {
				case <-p.in:
					continue
				default:
					goto inputDrained
				}
			}
		inputDrained:
			for {
				select {
				case <-p.out:
					continue
				default:
					goto outputDrained
				}
			}
		outputDrained:
			m.resetState()
			line = line[:0]
			discard = false
			ack <- nil
			marker := bootMarkerFor(p.firmware)
			m.send(marker + "\n")
		case chunk := <-p.in:
			for _, b := range chunk {
				if b == '\n' {
					if discard {
						m.fail("RX_OVERFLOW")
					} else {
						m.command(strings.TrimSuffix(string(line), "\r"))
					}
					line = line[:0]
					discard = false
					continue
				}
				if len(line) >= 95 {
					discard = true
				} else {
					line = append(line, b)
				}
			}
		case now := <-ticker.C:
			m.tick(now)
		}
	}
}
func (m *wireModel) resetState() {
	m.sid = 0
	m.high = 0
	m.hb = 1000
	m.telemetry = 0
	m.armed = false
	m.linked = false
	m.fault = "NONE"
	m.lastHB = time.Now()
	m.lastTick = m.lastHB
	m.lastTelemetry = m.lastHB
	m.cache = nil
	m.axes = map[device.Axis]*simAxis{device.RA: {mode: "IDLE", max: 625000, acc: 250000}, device.DEC: {mode: "IDLE", max: 312500, acc: 250000}}
	if m.p.focus {
		m.axes[device.FOCUS] = &simAxis{mode: "IDLE", max: 200000, acc: 200000, offMS: 500, settleMS: 20, maxMove: 20}
	}
}
func (m *wireModel) send(s string) {
	select {
	case m.p.out <- []byte(s):
	case <-m.p.done:
	default:
		// A stalled host cannot make the fake unbounded. No hardware fallback.
		m.armed = false
		m.linked = false
		m.fault = "TX_OVERFLOW"
		for _, a := range m.axes {
			a.energized = false
			a.enabled = false
			a.base = 0
			a.correction = 0
			a.mode = "IDLE"
		}
	}
}
func (m *wireModel) reply(kind string, id uint32, payload string) {
	s := fmt.Sprintf("%s %d %d", kind, m.sid, id)
	if payload != "" {
		s += " " + payload
	}
	m.send(s + "\n")
}
func (m *wireModel) recordResult(id uint32, state, code string) {
	for i := range m.cache {
		if m.cache[i].id == id {
			m.cache[i].state = state
			m.cache[i].code = code
			return
		}
	}
}
func (m *wireModel) cancelAxis(a *simAxis, disable bool) {
	for _, id := range []uint32{a.move, a.pulse} {
		if id != 0 {
			m.recordResult(id, "CANCELLED", "")
			m.reply("CANCELLED", id, "")
		}
	}
	a.move = 0
	a.pulse = 0
	a.base = 0
	a.correction = 0
	a.phase = 0
	a.mode = "IDLE"
	a.rate = 0
	if a.energized && !a.hold {
		a.offAt = time.Now().Add(time.Duration(a.offMS) * time.Millisecond)
	}
	if disable {
		a.energized = false
		a.offAt = time.Time{}
		a.enabled = false
	}
}
func (m *wireModel) fail(code string) {
	if m.fault == "NONE" {
		m.fault = code
	}
	m.armed = false
	for _, a := range m.axes {
		m.cancelAxis(a, true)
	}
	if code == "LINK_LOST" {
		for _, a := range m.axes {
			a.referenced = false
		}
		m.linked = false
	}
	if m.sid != 0 {
		m.reply("EVENT", 0, "FAULT "+m.fault)
	}
}
func (m *wireModel) tick(now time.Time) {
	dt := now.Sub(m.lastTick)
	m.lastTick = now
	if dt > 100*time.Millisecond {
		dt = 100 * time.Millisecond
	}
	if dt < 0 {
		return
	}
	if m.linked && now.Sub(m.lastHB) >= time.Duration(m.hb)*time.Millisecond {
		m.fail("LINK_LOST")
		return
	}
	for axis, a := range m.axes {
		if axis == device.FOCUS && a.energized && a.mode == "IDLE" && !a.hold && !a.offAt.IsZero() && !now.Before(a.offAt) {
			a.energized = false
			a.offAt = time.Time{}
		}
		if !m.armed || !a.enabled || now.Before(a.ready) {
			continue
		}
		if axis == device.FOCUS && !a.energized {
			continue
		}
		rate := a.base + a.correction
		if axis == device.FOCUS {
			wanted := a.base
			if a.mode == "MOVE" {
				left := math.Abs(float64(a.target - a.position))
				cap := int64(math.Sqrt(2 * float64(a.acc) * 1000 * left))
				if cap < int64(math.Abs(float64(wanted))) {
					if wanted < 0 {
						wanted = -cap
					} else {
						wanted = cap
					}
				}
			}
			goal := wanted
			if a.rate != 0 && wanted != 0 && (a.rate < 0) != (wanted < 0) {
				goal = 0
			}
			delta := int64(float64(a.acc) * dt.Seconds())
			if delta < 1 {
				delta = 1
			}
			old := a.rate
			if a.rate < goal {
				a.rate += delta
				if a.rate > goal {
					a.rate = goal
				}
			} else if a.rate > goal {
				a.rate -= delta
				if a.rate < goal {
					a.rate = goal
				}
			}
			if old != 0 && a.rate != 0 && (old < 0) != (a.rate < 0) {
				a.phase = 0
			}
			rate = a.rate
			if a.mode == "RATE" && rate == 0 && a.base == 0 {
				a.mode = "IDLE"
				if !a.hold {
					a.offAt = now.Add(time.Duration(a.offMS) * time.Millisecond)
				}
			}
		}
		sign := int64(1)
		if rate < 0 {
			rate = -rate
			sign = -1
		}
		a.phase += uint64(rate) * uint64(dt/time.Microsecond)
		steps := a.phase / 1000000000
		a.phase %= 1000000000
		for ; steps > 0; steps-- {
			if a.mode == "IDLE" {
				break
			}
			if (sign > 0 && a.position == math.MaxInt64) || (sign < 0 && a.position == math.MinInt64) {
				m.fail("OVERFLOW")
				return
			}
			if a.limits && ((sign > 0 && a.position >= a.high) || (sign < 0 && a.position <= a.low)) {
				m.fail("LIMIT")
				return
			}
			a.position += sign
			if axis == device.FOCUS {
				a.index = uint32((int64(a.index) + sign + 8) % 8)
			}
			if a.move != 0 && a.position == a.target {
				id := a.move
				a.move = 0
				a.base = 0
				a.mode = "IDLE"
				a.rate = 0
				a.phase = 0
				if axis == device.FOCUS && !a.hold {
					a.offAt = now.Add(time.Duration(a.offMS) * time.Millisecond)
				}
				m.recordResult(id, "DONE", "")
				m.reply("DONE", id, "")
				break
			}
		}
		if a.pulse != 0 && !now.Before(a.pulseEnd) {
			id := a.pulse
			a.pulse = 0
			a.correction = 0
			if a.base == 0 {
				a.mode = "IDLE"
			}
			m.recordResult(id, "DONE", "")
			m.reply("DONE", id, "")
		}
	}
	if m.linked && m.telemetry != 0 && now.Sub(m.lastTelemetry) >= time.Duration(m.telemetry)*time.Millisecond && len(m.p.out) == 0 {
		m.lastTelemetry = now
		m.reply("STATUS", 0, m.systemPayload())
	}
}
func (m *wireModel) systemPayload() string {
	outputs := uint32(0)
	if !m.axes[device.RA].enabled {
		outputs |= 4
	}
	if !m.axes[device.DEC].enabled {
		outputs |= 32
	}
	return fmt.Sprintf("SYSTEM armed=%d linked=%d fault=%s outputs=%d ticks=0 heartbeat_ms=%d late_halfus=0", bit(m.armed), bit(m.linked), m.fault, outputs, m.hb)
}
func (m *wireModel) command(line string) {
	w := strings.Fields(line)
	if len(w) < 3 {
		return
	}
	s, e := unsigned(w[0], 32)
	if e != nil || s == 0 {
		return
	}
	r, e := unsigned(w[1], 32)
	if e != nil || r == 0 {
		return
	}
	sid, id := uint32(s), uint32(r)
	if len(w) == 4 && w[2] == "HELLO" && w[3] == "1" && sid != m.sid {
		for _, a := range m.axes {
			m.cancelAxis(a, true)
		}
		m.sid = sid
		m.high = 0
		m.cache = nil
		m.linked = true
		m.armed = false
		m.lastHB = time.Now()
	}
	if sid != m.sid || !m.linked {
		m.send(fmt.Sprintf("ERR %d %d SESSION\n", sid, id))
		return
	}
	for _, c := range m.cache {
		if c.id == id {
			if c.text != line {
				m.reply("ERR", id, "ID_CONFLICT")
			} else {
				payload := c.code
				if c.state == "ACK" {
					payload = "RUNNING"
				}
				m.reply(c.state, id, payload)
			}
			return
		}
	}
	if id <= m.high {
		m.reply("ERR", id, "STALE")
		return
	}
	m.high = id
	if len(m.cache) == 4 {
		index := -1
		for i, c := range m.cache {
			if c.state != "ACK" {
				index = i
				break
			}
		}
		if index < 0 {
			m.reply("ERR", id, "BUSY")
			return
		}
		m.cache = append(m.cache[:index], m.cache[index+1:]...)
	}
	m.cache = append(m.cache, simRecord{id: id, text: line, state: "DONE"})
	err := m.execute(id, w[2:])
	if err != "" {
		m.recordResult(id, "ERR", err)
		m.reply("ERR", id, err)
	}
}
func (m *wireModel) execute(id uint32, w []string) string {
	verb := w[0]
	args := w[1:]
	done := func(payload string) { m.reply("ACK", id, ""); m.reply("DONE", id, payload) }
	if verb == "HELLO" && len(args) == 1 && args[0] == "1" {
		m.lastHB = time.Now()
		done("HELLO proto=1 fw=" + m.version())
		return ""
	}
	if verb == "INFO" && len(args) == 0 {
		done("INFO proto=1 fw=" + m.version() + " board=" + m.p.board)
		return ""
	}
	if verb == "CAPS" && len(args) == 0 {
		axes, focus := "RA,DEC", "0"
		if m.p.focus {
			axes, focus = "RA,DEC,FOCUS", "1"
		}
		done("CAPS axes=" + axes + " rate=1 move=1 move_to=1 pulse=1 ramp=1 stop=1 estop=1 focus=" + focus + " heaters=0 eeprom=0 hw_wdt=0 window=1")
		return ""
	}
	if verb == "PING" && len(args) == 0 {
		m.lastHB = time.Now()
		done("PONG")
		return ""
	}
	if verb == "STATUS" && len(args) <= 1 {
		m.reply("ACK", id, "")
		if len(args) == 0 {
			m.reply("STATUS", id, m.systemPayload())
			return ""
		}
		a := m.axes[device.Axis(args[0])]
		if a == nil {
			return "UNSUPPORTED"
		}
		left := uint64(0)
		if a.move != 0 {
			if a.target >= a.position {
				left = uint64(a.target) - uint64(a.position)
			} else {
				left = uint64(a.position) - uint64(a.target)
			}
		}
		ms := int64(0)
		if a.pulse != 0 {
			ms = time.Until(a.pulseEnd).Milliseconds()
			if ms < 0 {
				ms = 0
			}
		}
		if args[0] == "FOCUS" {
			m.reply("STATUS", id, fmt.Sprintf("FOCUS en=%d mode=%s pos=%d base=%d rate=%d target=%d left=%d max=%d acc=%d limits=%d energized=%d phase=%d ref=%d ready=%d", bit(a.enabled), a.mode, a.position, a.base, a.rate, a.target, left, a.max, a.acc, bit(a.limits), bit(a.energized), a.index, bit(a.referenced), bit(a.energized && !time.Now().Before(a.ready))))
			return ""
		}
		m.reply("STATUS", id, fmt.Sprintf("%s en=%d mode=%s pos=%d base=%d corr=%d rate=%d target=%d left=%d pulse_ms=%d max=%d acc=%d limits=%d", args[0], bit(a.enabled), a.mode, a.position, a.base, a.correction, a.base+a.correction, a.target, left, ms, a.max, a.acc, bit(a.limits)))
		return ""
	}
	if verb == "ARM" && len(args) == 0 {
		if m.fault != "NONE" {
			return "FAULT"
		}
		m.armed = true
		done("")
		return ""
	}
	if verb == "DISARM" && len(args) == 0 {
		m.armed = false
		for _, a := range m.axes {
			m.cancelAxis(a, true)
		}
		done("")
		return ""
	}
	if verb == "ESTOP" && len(args) == 0 {
		m.fail("ESTOP")
		done("")
		return ""
	}
	if verb == "FAULT" && len(args) == 1 && args[0] == "CLEAR" {
		if m.armed {
			return "BUSY"
		}
		m.fault = "NONE"
		done("")
		m.reply("EVENT", 0, "FAULT NONE")
		return ""
	}
	if verb == "CONFIG" {
		return m.config(id, args, done)
	}
	if len(args) < 1 {
		return "SYNTAX"
	}
	a := m.axes[device.Axis(args[0])]
	if verb == "STOP" && (args[0] == "MOUNT" || args[0] == "ALL") {
		for axis, a := range m.axes {
			if args[0] == "MOUNT" && axis == device.FOCUS {
				continue
			}
			m.cancelAxis(a, false)
		}
		done("")
		return ""
	}
	if a == nil {
		return "UNSUPPORTED"
	}
	if verb == "STOP" && len(args) == 1 {
		m.cancelAxis(a, false)
		done("")
		return ""
	}
	if verb == "DISABLE" && len(args) == 1 {
		m.cancelAxis(a, true)
		done("")
		return ""
	}
	if verb == "REFERENCE" && len(args) == 2 && args[0] == "FOCUS" && args[1] == "CLEAR" {
		if a.mode != "IDLE" {
			return "BUSY"
		}
		a.referenced = false
		done("")
		return ""
	}
	if verb == "ZERO" && (len(args) == 1 || len(args) == 2) {
		if a.mode != "IDLE" {
			return "BUSY"
		}
		v := int64(0)
		var e error
		if len(args) == 2 {
			v, e = signed(args[1])
			if e != nil {
				return "RANGE"
			}
		}
		if a.limits && (v < a.low || v > a.high) {
			return "LIMIT"
		}
		a.position = v
		a.target = v
		if args[0] == "FOCUS" {
			a.referenced = true
		}
		done("")
		return ""
	}
	if !m.armed {
		return "NOT_ARMED"
	}
	if verb == "ENABLE" && len(args) == 1 {
		a.enabled = true
		if args[0] != "FOCUS" {
			a.ready = time.Now().Add(2048 * time.Microsecond)
		}
		done("")
		return ""
	}
	if !a.enabled {
		return "DISABLED"
	}
	if verb == "RATE" && len(args) == 2 {
		v, e := signed(args[1])
		if e != nil || v < -int64(a.max) || v > int64(a.max) || v+a.correction < -int64(a.max) || v+a.correction > int64(a.max) {
			return "RANGE"
		}
		if a.move != 0 {
			return "BUSY"
		}
		a.base = v
		a.mode = "RATE"
		if args[0] == "FOCUS" && v != 0 {
			m.wakeFocus(a)
		}
		if v == 0 && a.pulse == 0 && (args[0] != "FOCUS" || a.rate == 0) {
			a.mode = "IDLE"
		}
		done("")
		return ""
	}
	if (verb == "MOVE" || verb == "MOVE_TO") && len(args) == 3 {
		if a.mode != "IDLE" || a.pulse != 0 {
			return "BUSY"
		}
		v, e := signed(args[1])
		if e != nil {
			return "RANGE"
		}
		speed, e := unsigned(args[2], 32)
		if e != nil || speed == 0 || speed > uint64(a.max) {
			return "RANGE"
		}
		if args[0] == "FOCUS" && verb == "MOVE_TO" && !a.referenced {
			return "NOT_CONFIGURED"
		}
		target := v
		if verb == "MOVE" {
			if (v > 0 && a.position > math.MaxInt64-v) || (v < 0 && a.position < math.MinInt64-v) {
				return "OVERFLOW"
			}
			target = a.position + v
		}
		if args[0] == "FOCUS" {
			var distance uint64
			if target >= a.position {
				distance = uint64(target) - uint64(a.position)
			} else {
				distance = uint64(a.position) - uint64(target)
			}
			if distance > uint64(a.maxMove) {
				return "RANGE"
			}
		}
		if a.limits && (target < a.low || target > a.high) {
			return "LIMIT"
		}
		if target == a.position {
			done("")
			return ""
		}
		a.target = target
		a.move = id
		a.mode = "MOVE"
		a.base = int64(speed)
		if target < a.position {
			a.base = -a.base
		}
		if args[0] == "FOCUS" {
			m.wakeFocus(a)
		}
		m.recordResult(id, "ACK", "")
		m.reply("ACK", id, "RUNNING")
		return ""
	}
	if verb == "PULSE" && len(args) == 3 {
		if args[0] == "FOCUS" {
			return "UNSUPPORTED"
		}
		if a.move != 0 || a.pulse != 0 {
			return "BUSY"
		}
		if time.Now().Before(a.ready) {
			return "NOT_READY"
		}
		rate, e := signed(args[1])
		if e != nil {
			return "RANGE"
		}
		ms, e := unsigned(args[2], 32)
		if e != nil || ms < 1 || ms > 60000 || a.base+rate < -int64(a.max) || a.base+rate > int64(a.max) {
			return "RANGE"
		}
		a.correction = rate
		a.pulse = id
		a.pulseEnd = time.Now().Add(time.Duration(ms) * time.Millisecond)
		a.mode = "RATE"
		m.recordResult(id, "ACK", "")
		m.reply("ACK", id, "RUNNING")
		return ""
	}
	return "SYNTAX"
}
func (m *wireModel) version() string { return m.p.firmware }
func (m *wireModel) wakeFocus(a *simAxis) {
	a.offAt = time.Time{}
	if !a.energized {
		a.energized = true
		a.ready = time.Now().Add(time.Duration(a.settleMS) * time.Millisecond)
	}
}
func bit(b bool) int {
	if b {
		return 1
	}
	return 0
}
func (m *wireModel) config(id uint32, args []string, done func(string)) string {
	if len(args) == 1 && args[0] == "GET" {
		done(fmt.Sprintf("CONFIG heartbeat_ms=%d telemetry_ms=%d", m.hb, m.telemetry))
		return ""
	}
	if len(args) == 2 && args[0] == "GET" && args[1] == "FOCUS" {
		a := m.axes[device.FOCUS]
		if a == nil {
			return "UNSUPPORTED"
		}
		hold := "AUTO_OFF"
		if a.hold {
			hold = "HOLD"
		}
		done(fmt.Sprintf("FOCUS_CONFIG hold=%s off_ms=%d settle_ms=%d max_move=%d", hold, a.offMS, a.settleMS, a.maxMove))
		return ""
	}
	if len(args) < 3 || args[0] != "SET" {
		return "SYNTAX"
	}
	name := args[1]
	if name == "TELEMETRY" && len(args) == 3 {
		v, e := strconv.ParseUint(args[2], 10, 32)
		if e != nil || (v != 0 && (v < 250 || v > 60000)) {
			return "RANGE"
		}
		m.telemetry = uint32(v)
		m.lastTelemetry = time.Now()
		done("")
		return ""
	}
	if m.armed {
		return "BUSY"
	}
	if name == "HEARTBEAT" && len(args) == 3 {
		v, e := unsigned(args[2], 32)
		if e != nil || v < 500 || v > 10000 {
			return "RANGE"
		}
		m.hb = uint32(v)
		m.lastHB = time.Now()
		done("")
		return ""
	}
	if len(args) < 4 {
		return "SYNTAX"
	}
	a := m.axes[device.Axis(args[2])]
	if a == nil {
		return "UNSUPPORTED"
	}
	switch name {
	case "HOLD":
		if args[2] != "FOCUS" || len(args) != 4 || (args[3] != "AUTO_OFF" && args[3] != "HOLD") {
			return "RANGE"
		}
		a.hold = args[3] == "HOLD"
	case "OFF_DELAY", "SETTLE", "MAX_MOVE":
		if args[2] != "FOCUS" || len(args) != 4 {
			return "SYNTAX"
		}
		v, e := unsigned(args[3], 32)
		if e != nil {
			return "RANGE"
		}
		if name == "OFF_DELAY" {
			if v > 60000 {
				return "RANGE"
			}
			a.offMS = uint32(v)
		} else if name == "SETTLE" {
			if v < 1 || v > 60000 {
				return "RANGE"
			}
			a.settleMS = uint32(v)
		} else {
			if v < 1 {
				return "RANGE"
			}
			a.maxMove = uint32(v)
		}
	case "MAX_RATE", "ACCEL":
		if len(args) != 4 {
			return "SYNTAX"
		}
		v, e := unsigned(args[3], 32)
		limit := uint64(1597444)
		if name == "ACCEL" {
			limit = 2000000
		}
		if e != nil || v == 0 || v > limit {
			return "RANGE"
		}
		if name == "ACCEL" {
			a.acc = uint32(v)
		} else {
			a.max = uint32(v)
		}
	case "LIMITS":
		if len(args) == 4 && args[3] == "OFF" {
			a.limits = false
			break
		}
		if len(args) != 5 {
			return "SYNTAX"
		}
		low, e := signed(args[3])
		if e != nil {
			return "RANGE"
		}
		high, e := signed(args[4])
		if e != nil || low >= high {
			return "RANGE"
		}
		if a.position < low || a.position > high {
			return "LIMIT"
		}
		a.low = low
		a.high = high
		a.limits = true
	default:
		return "UNSUPPORTED"
	}
	done("")
	return ""
}

var _ Transport = (*simPort)(nil)
