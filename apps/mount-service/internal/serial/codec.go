// Package serial implements the pinned EQ3Controller protocol and owns one TTY.
package serial

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"mount-service/internal/device"
)

const (
	maxCommand      = 95
	maxResponse     = 255
	bootMarker      = "EVENT 0 0 BOOT EQ3Controller proto=1 fw=1.0.0"
	bootMarkerFocus = "EVENT 0 0 BOOT EQ3Controller proto=1 fw=1.1.0"
	bootMarkerMega  = "EVENT 0 0 BOOT EQ3Controller proto=1 fw=1.3.0"
)

type frame struct {
	kind, tag, code  string
	session, request uint32
	running          bool
	fields           map[string]string
	raw              string
}

func unsigned(s string, bits int) (uint64, error) {
	if s == "" {
		return 0, errors.New("empty decimal")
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
	if _, e := unsigned(p, 64); e != nil {
		return 0, e
	}
	return strconv.ParseInt(s, 10, 64)
}
func fields(words []string) (map[string]string, error) {
	m := make(map[string]string, len(words))
	for _, w := range words {
		k, v, ok := strings.Cut(w, "=")
		if !ok || k == "" || v == "" || strings.Contains(v, "=") {
			return nil, errors.New("invalid key=value")
		}
		if _, ok = m[k]; ok {
			return nil, errors.New("duplicate field")
		}
		m[k] = v
	}
	return m, nil
}
func parseFrame(line string) (frame, error) {
	f := frame{raw: line}
	if len(line) == 0 || len(line) > maxResponse {
		return f, errors.New("response length")
	}
	for i := range line {
		if line[i] < 32 || line[i] > 126 {
			return f, errors.New("non-ASCII response")
		}
	}
	w := strings.Fields(line)
	if len(w) < 3 {
		return f, errors.New("response header")
	}
	s, e := unsigned(w[1], 32)
	if e != nil {
		return f, e
	}
	r, e := unsigned(w[2], 32)
	if e != nil {
		return f, e
	}
	f.kind = w[0]
	f.session = uint32(s)
	f.request = uint32(r)
	switch f.kind {
	case "ACK":
		if f.session == 0 || f.request == 0 || (len(w) != 3 && !(len(w) == 4 && w[3] == "RUNNING")) {
			return f, errors.New("invalid ACK")
		}
		f.running = len(w) == 4
	case "DONE":
		if f.session == 0 || f.request == 0 {
			return f, errors.New("invalid DONE header")
		}
		if len(w) > 3 {
			f.tag = w[3]
			f.fields, e = fields(w[4:])
			if e != nil {
				return f, e
			}
		}
	case "CANCELLED":
		if len(w) != 3 || f.session == 0 || f.request == 0 {
			return f, errors.New("invalid CANCELLED")
		}
	case "ERR":
		if len(w) != 4 {
			return f, errors.New("invalid ERR")
		}
		f.code = w[3]
	case "STATUS":
		if len(w) < 5 || f.session == 0 {
			return f, errors.New("invalid STATUS")
		}
		f.tag = w[3]
		f.fields, e = fields(w[4:])
		if e != nil {
			return f, e
		}
	case "EVENT":
		if len(w) < 4 || f.request != 0 {
			return f, errors.New("invalid EVENT")
		}
		f.tag = w[3]
		if f.tag == "BOOT" {
			if line != bootMarker && line != bootMarkerFocus && line != bootMarkerMega {
				return f, errors.New("unrecognized BOOT identity")
			}
		} else {
			if len(w) != 5 || f.session == 0 || (f.tag != "FAULT" && f.tag != "INPUT") {
				return f, errors.New("invalid EVENT payload")
			}
			f.code = w[4]
		}
	default:
		return f, errors.New("unknown response type")
	}
	return f, nil
}

func commandBody(c device.Command) (string, error) {
	a := string(c.Axis)
	axis := func() error {
		if !c.Axis.Valid() {
			return errors.New("unsupported axis")
		}
		return nil
	}
	var body string
	switch c.Kind {
	case device.Info, device.Caps, device.Status, device.Arm, device.Disarm, device.Estop:
		body = string(c.Kind)
	case device.AxisStatusQuery:
		if e := axis(); e != nil {
			return "", e
		}
		body = "STATUS " + a
	case device.Enable, device.Disable:
		if e := axis(); e != nil {
			return "", e
		}
		body = string(c.Kind) + " " + a
	case device.Rate, device.Pulse:
		if c.Kind == device.Pulse && c.Axis == device.FOCUS {
			return "", &device.RejectedError{Code: "UNSUPPORTED"}
		}
		if e := axis(); e != nil {
			return "", e
		}
		if c.Rate < math.MinInt32 || c.Rate > math.MaxInt32 {
			return "", errors.New("rate outside int32")
		}
		body = string(c.Kind) + " " + a + " " + strconv.FormatInt(c.Rate, 10)
		if c.Kind == device.Pulse {
			if c.DurationMS < 1 || c.DurationMS > 60000 {
				return "", errors.New("pulse duration range")
			}
			body += " " + strconv.FormatUint(uint64(c.DurationMS), 10)
		}
	case device.Move, device.MoveTo:
		if e := axis(); e != nil {
			return "", e
		}
		if c.Rate < 1 || c.Rate > 1597444 {
			return "", errors.New("move rate range")
		}
		v := c.Delta
		if c.Kind == device.MoveTo {
			v = c.Position
		}
		body = string(c.Kind) + " " + a + " " + strconv.FormatInt(v, 10) + " " + strconv.FormatInt(c.Rate, 10)
	case device.Stop:
		switch c.Scope {
		case device.ScopeAxis:
			if e := axis(); e != nil {
				return "", e
			}
			body = "STOP " + a
		case device.ScopeMount:
			body = "STOP MOUNT"
		case device.ScopeAll:
			body = "STOP ALL"
		default:
			return "", errors.New("invalid stop scope")
		}
	case device.Zero:
		if e := axis(); e != nil {
			return "", e
		}
		body = "ZERO " + a + " " + strconv.FormatInt(c.Position, 10)
	case device.ClearFault:
		body = "FAULT CLEAR"
	case device.ConfigGet:
		body = "CONFIG GET"
		if c.Axis == device.FOCUS {
			body += " FOCUS"
		}
	case device.SetHeartbeat:
		if c.Value < 500 || c.Value > 10000 {
			return "", errors.New("heartbeat range500..10000")
		}
		body = "CONFIG SET HEARTBEAT " + strconv.FormatUint(uint64(c.Value), 10)
	case device.SetTelemetry:
		if c.Value != 0 && (c.Value < 250 || c.Value > 60000) {
			return "", errors.New("telemetry range")
		}
		body = "CONFIG SET TELEMETRY " + strconv.FormatUint(uint64(c.Value), 10)
	case device.SetMaxRate, device.SetAcceleration:
		if e := axis(); e != nil {
			return "", e
		}
		limit := uint32(1597444)
		name := "MAX_RATE"
		if c.Kind == device.SetAcceleration {
			limit = 2000000
			name = "ACCEL"
		}
		if c.Value < 1 || c.Value > limit {
			return "", errors.New("configuration range")
		}
		body = "CONFIG SET " + name + " " + a + " " + strconv.FormatUint(uint64(c.Value), 10)
	case device.ClearFocusReference:
		if c.Axis != device.FOCUS {
			return "", errors.New("FOCUS only")
		}
		body = "REFERENCE FOCUS CLEAR"
	case device.SetFocusHoldMode:
		if c.Axis != device.FOCUS || (c.HoldMode != "AUTO_OFF" && c.HoldMode != "HOLD") {
			return "", errors.New("FOCUS hold mode")
		}
		body = "CONFIG SET HOLD FOCUS " + c.HoldMode
	case device.SetFocusOffDelay, device.SetFocusSettle, device.SetFocusMaxFinite:
		if c.Axis != device.FOCUS {
			return "", errors.New("FOCUS only")
		}
		name := "MAX_MOVE"
		if c.Kind == device.SetFocusOffDelay {
			name = "OFF_DELAY"
			if c.Value > 60000 {
				return "", errors.New("off delay range")
			}
		}
		if c.Kind == device.SetFocusSettle {
			name = "SETTLE"
			if c.Value < 1 || c.Value > 60000 {
				return "", errors.New("settle range")
			}
		}
		if c.Kind == device.SetFocusMaxFinite && c.Value == 0 {
			return "", errors.New("max finite range")
		}
		body = "CONFIG SET " + name + " FOCUS " + strconv.FormatUint(uint64(c.Value), 10)
	case device.SetLimits:
		if e := axis(); e != nil {
			return "", e
		}
		body = "CONFIG SET LIMITS " + a + " OFF"
		if c.LimitsEnabled {
			if c.Low >= c.High {
				return "", errors.New("low must be below high")
			}
			body = "CONFIG SET LIMITS " + a + " " + strconv.FormatInt(c.Low, 10) + " " + strconv.FormatInt(c.High, 10)
		}
	default:
		return "", errors.New("unsupported typed command")
	}
	return body, nil
}
func encode(session, request uint32, body string) ([]byte, error) {
	if session == 0 || request == 0 {
		return nil, errors.New("zero session/request")
	}
	line := strconv.FormatUint(uint64(session), 10) + " " + strconv.FormatUint(uint64(request), 10) + " " + body
	if len(line) > maxCommand {
		return nil, errors.New("command exceeds95-byte bound")
	}
	for i := range line {
		if line[i] < 32 || line[i] > 126 {
			return nil, errors.New("invalid command byte")
		}
	}
	return []byte(line + "\n"), nil
}
func exact(m map[string]string, want map[string]string) error {
	if len(m) != len(want) {
		return errors.New("unexpected identity/capability fields")
	}
	for k, v := range want {
		if m[k] != v {
			return fmt.Errorf("unexpected %s=%q", k, m[k])
		}
	}
	return nil
}
func boolField(m map[string]string, k string) (bool, error) {
	v, ok := m[k]
	if !ok || (v != "0" && v != "1") {
		return false, fmt.Errorf("invalid %s", k)
	}
	return v == "1", nil
}
func systemFrom(f frame) (device.SystemStatus, error) {
	s := device.SystemStatus{ReceivedAt: time.Now()}
	m := f.fields
	if f.tag != "SYSTEM" || len(m) != 7 {
		return s, errors.New("SYSTEM field schema")
	}
	var e error
	s.Armed, e = boolField(m, "armed")
	if e != nil {
		return s, e
	}
	s.Linked, e = boolField(m, "linked")
	if e != nil {
		return s, e
	}
	for k, out := range map[string]*uint32{"outputs": &s.Outputs, "ticks": &s.Ticks, "heartbeat_ms": &s.HeartbeatMS, "late_halfus": &s.TimerLateHalfUS} {
		v, e := unsigned(m[k], 32)
		if e != nil {
			return s, e
		}
		*out = uint32(v)
	}
	if s.Outputs > 63 || s.HeartbeatMS < 500 || s.HeartbeatMS > 10000 || s.TimerLateHalfUS > 65535 {
		return s, errors.New("SYSTEM range")
	}
	s.Fault = m["fault"]
	if s.Fault == "" {
		return s, errors.New("missing fault")
	}
	return s, nil
}
func axisFrom(f frame) (device.AxisStatus, error) {
	a := device.AxisStatus{Axis: device.Axis(f.tag), ReceivedAt: time.Now()}
	m := f.fields
	if !a.Axis.Valid() || (a.Axis != device.FOCUS && len(m) != 12) || (a.Axis == device.FOCUS && len(m) != 14) {
		return a, errors.New("axis field schema")
	}
	var e error
	a.Enabled, e = boolField(m, "en")
	if e != nil {
		return a, e
	}
	a.LimitsEnabled, e = boolField(m, "limits")
	if e != nil {
		return a, e
	}
	a.Mode = m["mode"]
	if a.Mode != "IDLE" && a.Mode != "RATE" && a.Mode != "MOVE" {
		return a, errors.New("axis mode")
	}
	signedFields := map[string]*int64{"pos": &a.Position, "base": &a.Base, "rate": &a.Rate, "target": &a.Target}
	if a.Axis != device.FOCUS {
		signedFields["corr"] = &a.Correction
	}
	for k, out := range signedFields {
		v, e := signed(m[k])
		if e != nil {
			return a, e
		}
		*out = v
	}
	v, e := unsigned(m["left"], 64)
	if e != nil {
		return a, e
	}
	a.Remaining = v
	unsignedFields := map[string]*uint32{"max": &a.MaxRate, "acc": &a.Acceleration}
	if a.Axis != device.FOCUS {
		unsignedFields["pulse_ms"] = &a.PulseMS
	}
	for k, out := range unsignedFields {
		v, e := unsigned(m[k], 32)
		if e != nil {
			return a, e
		}
		*out = uint32(v)
	}
	if a.Axis == device.FOCUS {
		a.Energized, e = boolField(m, "energized")
		if e != nil {
			return a, e
		}
		a.Ready, e = boolField(m, "ready")
		if e != nil {
			return a, e
		}
		a.PositionReferenced, e = boolField(m, "ref")
		if e != nil {
			return a, e
		}
		phase, e := unsigned(m["phase"], 3)
		if e != nil {
			return a, e
		}
		a.Phase = uint32(phase)
		if a.Ready && !a.Energized || a.Energized && !a.Enabled {
			return a, errors.New("FOCUS energy state")
		}
	}
	if a.MaxRate < 1 || a.MaxRate > 1597444 || a.Acceleration < 1 || a.Acceleration > 2000000 || a.PulseMS > 60000 || a.Base < -int64(a.MaxRate) || a.Base > int64(a.MaxRate) || a.Rate < -int64(a.MaxRate) || a.Rate > int64(a.MaxRate) || a.Correction < -3194888 || a.Correction > 3194888 {
		return a, errors.New("axis numeric range")
	}
	return a, nil
}
