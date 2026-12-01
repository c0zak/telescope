package main

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const bootMarker = "EVENT 0 0 BOOT EQ3Controller proto=1 fw=1.0.0"

type session struct {
	lines      *lines
	sid        uint32
	next       uint32
	timeout    time.Duration
	identified bool
	helloOK    bool
	lastPing   time.Time
	positions  map[string]int64
	ctx        context.Context
}

func nonce() (uint32, error) {
	for {
		var b [4]byte
		if _, err := rand.Read(b[:]); err != nil {
			return 0, err
		}
		n := binary.LittleEndian.Uint32(b[:])
		if n != 0 {
			return n, nil
		}
	}
}

// query accepts only this compile-time allowlist, never arbitrary CLI input.
func (s *session) query(command string) error {
	switch command {
	case "HELLO 1", "INFO", "CAPS", "STATUS", "STATUS RA", "STATUS DEC", "PING":
	default:
		return errors.New("command is outside the query-only allowlist")
	}
	if command == "PING" && !s.identified {
		return errors.New("PING forbidden until HELLO and INFO prove new firmware identity")
	}
	if s.identified && command != "PING" && time.Since(s.lastPing) >= 75*time.Millisecond {
		if err := s.request("PING"); err != nil {
			return err
		}
	}
	return s.request(command)
}
func (s *session) request(command string) error {
	if err := s.ctx.Err(); err != nil {
		return err
	}
	if err := s.beforeRequest(); err != nil {
		return err
	}
	if s.next >= 512 {
		return errors.New("bounded request count exceeded")
	}
	s.next++
	timeout := s.timeout
	if s.identified && timeout > 150*time.Millisecond {
		timeout = 150 * time.Millisecond
	}
	deadline := time.Now().Add(timeout)
	if command == "PING" {
		if !s.identified {
			return errors.New("identity guard forbids PING")
		}
		s.lastPing = time.Now()
	}
	line := fmt.Sprintf("%d %d %s", s.sid, s.next, command)
	if err := s.lines.write(line, deadline); err != nil {
		return err
	}
	ack := false
	skipped := 0
	for {
		if err := s.ctx.Err(); err != nil {
			return err
		}
		line, err := s.lines.read(deadline)
		if err != nil {
			return fmt.Errorf("%s response: %w", command, err)
		}
		f := strings.Fields(line)
		if len(f) == 0 || !printable(line) {
			skipped++
			if skipped > 8 {
				return errors.New("too many malformed/stale lines")
			}
			continue
		}
		if f[0] == "EVENT" {
			if len(f) >= 4 && f[3] == "BOOT" {
				return errors.New("controller reset/BOOT during query session; refusing reuse")
			}
			return fmt.Errorf("unexpected asynchronous event: %.200s", line)
		}
		if len(f) < 3 || !knownReply(f[0]) {
			skipped++
			if skipped > 8 {
				return errors.New("too many malformed/stale lines")
			}
			continue
		}
		sid, err := unsigned(f[1], 32)
		if err != nil {
			return errors.New("malformed response session")
		}
		id, err := unsigned(f[2], 32)
		if err != nil {
			return errors.New("malformed response request")
		}
		if sid != uint64(s.sid) {
			return fmt.Errorf("response session mismatch: %d != %d", sid, s.sid)
		}
		if id == 0 && f[0] == "STATUS" {
			if len(f) < 5 || f[3] != "SYSTEM" {
				return errors.New("unknown unsolicited telemetry")
			}
			if err = s.validateSystem(f[4:]); err != nil {
				return err
			}
			skipped++
			if skipped > 8 {
				return errors.New("too many unsolicited messages")
			}
			continue
		}
		if id != uint64(s.next) {
			return fmt.Errorf("response request mismatch: %d != %d", id, s.next)
		}
		if f[0] == "ERR" {
			return fmt.Errorf("firmware rejected %s: %.200s", command, line)
		}
		if f[0] == "ACK" {
			if ack || len(f) != 3 {
				return errors.New("unexpected duplicate/non-query ACK")
			}
			ack = true
			continue
		}
		if !ack {
			return errors.New("terminal response arrived without its ACK")
		}
		if err = s.terminal(command, f); err != nil {
			return err
		}
		return nil
	}
}

func (s *session) beforeRequest() error {
	for i := 0; i < 8; i++ {
		line, err := s.lines.read(time.Now().Add(time.Millisecond))
		if errors.Is(err, errTimeout) {
			if len(s.lines.partial) > 0 {
				return errors.New("partial unsolicited data before request; aborting")
			}
			return nil
		}
		if err != nil {
			return err
		}
		if line == "" {
			continue
		}
		f := strings.Fields(line)
		if len(f) >= 4 && f[0] == "EVENT" && f[3] == "BOOT" {
			return errors.New("controller reset/BOOT before request; identity invalidated")
		}
		if len(f) >= 5 && f[0] == "STATUS" && f[2] == "0" && f[3] == "SYSTEM" {
			sid, err := unsigned(f[1], 32)
			if err != nil || sid != uint64(s.sid) {
				return errors.New("unsolicited telemetry session mismatch")
			}
			if err = s.validateSystem(f[4:]); err != nil {
				return err
			}
			continue
		}
		return fmt.Errorf("unexpected unsolicited data before request: %.200s", line)
	}
	return errors.New("too many unsolicited lines before request")
}
func knownReply(s string) bool {
	return s == "ACK" || s == "DONE" || s == "STATUS" || s == "ERR" || s == "CANCELLED"
}
func unsigned(s string, bits int) (uint64, error) {
	if s == "" {
		return 0, errors.New("empty integer")
	}
	for i := range s {
		if s[i] < '0' || s[i] > '9' {
			return 0, errors.New("invalid unsigned decimal")
		}
	}
	return strconv.ParseUint(s, 10, bits)
}
func signed(s string) (int64, error) {
	p := s
	if strings.HasPrefix(p, "-") {
		p = p[1:]
	}
	if _, err := unsigned(p, 64); err != nil {
		return 0, err
	}
	return strconv.ParseInt(s, 10, 64)
}
func values(fields []string) (map[string]string, error) {
	m := make(map[string]string, len(fields))
	for _, field := range fields {
		p := strings.Split(field, "=")
		if len(p) != 2 || p[0] == "" || p[1] == "" {
			return nil, errors.New("malformed key=value response")
		}
		if _, dup := m[p[0]]; dup {
			return nil, errors.New("duplicate response key")
		}
		m[p[0]] = p[1]
	}
	return m, nil
}
func exact(m map[string]string, want map[string]string) error {
	if len(m) != len(want) {
		return errors.New("missing or unexpected firmware identity/capability fields")
	}
	for key, val := range want {
		if m[key] != val {
			return fmt.Errorf("unexpected %s=%q (expected %q)", key, m[key], val)
		}
	}
	return nil
}

func (s *session) terminal(command string, f []string) error {
	if command == "PING" {
		if len(f) != 4 || f[0] != "DONE" || f[3] != "PONG" {
			return errors.New("invalid PING terminal response")
		}
		return nil
	}
	if command == "HELLO 1" || command == "INFO" || command == "CAPS" {
		verb := strings.Fields(command)[0]
		if len(f) < 4 || f[0] != "DONE" || f[3] != verb {
			return errors.New("unexpected query terminal type")
		}
		m, err := values(f[4:])
		if err != nil {
			return err
		}
		switch verb {
		case "HELLO":
			err = exact(m, map[string]string{"proto": "1", "fw": "1.0.0"})
			if err == nil {
				s.helloOK = true
			}
		case "INFO":
			if !s.helloOK {
				return errors.New("INFO before successful HELLO")
			}
			err = exact(m, map[string]string{"proto": "1", "fw": "1.0.0", "board": "UNO"})
			if err == nil {
				s.identified = true
			}
		case "CAPS":
			err = exact(m, map[string]string{"axes": "RA,DEC", "rate": "1", "move": "1", "move_to": "1", "pulse": "1", "ramp": "1", "stop": "1", "estop": "1", "focus": "0", "heaters": "0", "eeprom": "0", "hw_wdt": "0", "window": "1"})
		}
		return err
	}
	axis := "SYSTEM"
	if command == "STATUS RA" {
		axis = "RA"
	}
	if command == "STATUS DEC" {
		axis = "DEC"
	}
	if len(f) < 5 || f[0] != "STATUS" || f[3] != axis {
		return errors.New("invalid STATUS terminal")
	}
	if axis == "SYSTEM" {
		return s.validateSystem(f[4:])
	}
	return s.validateAxis(axis, f[4:])
}

func (s *session) validateSystem(fields []string) error {
	m, err := values(fields)
	if err != nil {
		return err
	}
	if len(m) != 7 {
		return errors.New("unexpected SYSTEM status fields")
	}
	if m["armed"] != "0" || m["linked"] != "1" || m["fault"] != "NONE" {
		return fmt.Errorf("unsafe SYSTEM state armed=%q linked=%q fault=%q", m["armed"], m["linked"], m["fault"])
	}
	outputs, err := unsigned(m["outputs"], 6)
	if err != nil {
		return err
	}
	if outputs&36 != 36 || outputs&9 != 0 {
		return fmt.Errorf("unsafe driver/STEP outputs mask %d", outputs)
	}
	if _, err = unsigned(m["ticks"], 32); err != nil {
		return err
	}
	if _, err = unsigned(m["late_halfus"], 16); err != nil {
		return err
	}
	hb, err := unsigned(m["heartbeat_ms"], 32)
	if err != nil || hb != 1000 {
		return errors.New("unexpected heartbeat interval; expected compiled 1000 ms")
	}
	return nil
}
func (s *session) validateAxis(axis string, fields []string) error {
	m, err := values(fields)
	if err != nil {
		return err
	}
	if len(m) != 12 {
		return errors.New("unexpected axis status fields")
	}
	for _, k := range []string{"en", "base", "corr", "rate", "target", "left", "pulse_ms", "limits"} {
		if m[k] != "0" {
			return fmt.Errorf("unsafe %s %s=%q", axis, k, m[k])
		}
	}
	if m["mode"] != "IDLE" || m["acc"] != "250000" {
		return fmt.Errorf("unexpected %s axis mode/acceleration", axis)
	}
	wantMax := "625000"
	if axis == "DEC" {
		wantMax = "312500"
	}
	if m["max"] != wantMax {
		return fmt.Errorf("unexpected %s max rate", axis)
	}
	pos, err := signed(m["pos"])
	if err != nil {
		return err
	}
	if pos != 0 {
		return fmt.Errorf("unexpected emitted STEP position %s=%d after confirmed flash", axis, pos)
	}
	if old, ok := s.positions[axis]; ok && old != pos {
		return fmt.Errorf("%s position changed unexpectedly", axis)
	}
	s.positions[axis] = pos
	return nil
}
