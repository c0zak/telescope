// Package linux implements the Linux V4L2 adapters using v4l-utils and FFmpeg.
package linux

import (
	"camera-split/internal/core"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

type capabilities struct {
	Driver, Card, Bus          string
	Capture, Output, Streaming bool
}

var hexValue = regexp.MustCompile(`0x[0-9a-fA-F]+`)

func parseCapabilities(text string) (capabilities, error) {
	var c capabilities
	var overall, device uint64
	var haveOverall, haveDevice bool
	for _, line := range strings.Split(text, "\n") {
		parts := strings.SplitN(strings.TrimSpace(line), ":", 2)
		if len(parts) != 2 {
			continue
		}
		key, value := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
		switch key {
		case "Driver name":
			if c.Driver == "" {
				c.Driver = value
			}
		case "Card type":
			if c.Card == "" {
				c.Card = value
			}
		case "Bus info":
			if c.Bus == "" {
				c.Bus = value
			}
		case "Capabilities", "Device Caps":
			h := hexValue.FindString(value)
			if h == "" {
				continue
			}
			n, err := strconv.ParseUint(h[2:], 16, 32)
			if err != nil {
				return c, err
			}
			if key == "Device Caps" {
				device, haveDevice = n, true
			} else if !haveOverall {
				overall, haveOverall = n, true
			}
		}
	}
	if c.Driver == "" || (!haveDevice && !haveOverall) {
		return c, fmt.Errorf("unrecognized v4l2-ctl capability output")
	}
	bits := overall
	if haveDevice {
		bits = device
	} else if overall&0x80000000 != 0 {
		return c, fmt.Errorf("V4L2_CAP_DEVICE_CAPS set but Device Caps missing")
	}
	c.Capture = bits&(0x1|0x1000) != 0
	c.Output = bits&(0x2|0x2000) != 0
	c.Streaming = bits&0x04000000 != 0
	return c, nil
}

func isLoopback(driver string) bool {
	n := strings.NewReplacer(" ", "", "-", "", "_", "").Replace(strings.ToLower(driver))
	return n == "v4l2loopback"
}

var formatLine = regexp.MustCompile(`^\s*\[\d+\]:\s*'([^']+)'`)
var sizeLine = regexp.MustCompile(`Size:\s*Discrete\s+(\d+)x(\d+)`)
var fpsLine = regexp.MustCompile(`Interval:\s*Discrete\s+[^\s]+\s+\(([0-9.]+)\s+fps\)`)

func parseModes(text string) ([]core.Mode, error) {
	var modes []core.Mode
	var format string
	var width, height int
	seen := map[string]bool{}
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, "Size: Stepwise") || strings.Contains(line, "Size: Continuous") || strings.Contains(line, "Interval: Stepwise") || strings.Contains(line, "Interval: Continuous") {
			return nil, fmt.Errorf("camera advertises non-discrete modes; this version supports discrete resolutions and frame intervals")
		}
		if m := formatLine.FindStringSubmatch(line); m != nil {
			format = m[1]
			width, height = 0, 0
			continue
		}
		if m := sizeLine.FindStringSubmatch(line); m != nil {
			width, _ = strconv.Atoi(m[1])
			height, _ = strconv.Atoi(m[2])
			continue
		}
		if m := fpsLine.FindStringSubmatch(line); m != nil && format != "" && width > 0 && height > 0 {
			fps, err := strconv.ParseFloat(m[1], 64)
			if err != nil || math.IsInf(fps, 0) || math.IsNaN(fps) || fps <= 0 {
				continue
			}
			mode := core.Mode{PixelFormat: format, Width: width, Height: height, FPS: fps}
			key := fmt.Sprintf("%s/%d/%d/%g", format, width, height, fps)
			if !seen[key] {
				modes = append(modes, mode)
				seen[key] = true
			}
		}
	}
	if len(modes) == 0 {
		return nil, fmt.Errorf("no discrete V4L2 modes found")
	}
	return modes, nil
}

var controlLine = regexp.MustCompile(`^\s*([a-zA-Z0-9_]+)\s+0x[0-9a-fA-F]+\s+\(([^)]+)\)\s*:\s*(.*)$`)
var controlNumber = regexp.MustCompile(`\b(min|max|step|default|value)=(-?\d+)`)
var menuLine = regexp.MustCompile(`^\s+(-?\d+):\s*(.*)$`)

func parseControls(text string) ([]core.Control, error) {
	var controls []core.Control
	for _, line := range strings.Split(text, "\n") {
		if m := controlLine.FindStringSubmatch(line); m != nil {
			c := core.Control{ID: m[1], Name: strings.ReplaceAll(m[1], "_", " "), Kind: m[2], Step: 1}
			switch c.Kind {
			case "int", "int64":
				c.Kind = "integer"
			case "bool":
				c.Kind = "boolean"
				c.Max = 1
			}
			for _, n := range controlNumber.FindAllStringSubmatch(m[3], -1) {
				v, err := strconv.ParseInt(n[2], 10, 64)
				if err != nil {
					return nil, fmt.Errorf("control %s: %w", c.ID, err)
				}
				switch n[1] {
				case "min":
					c.Min = v
				case "max":
					c.Max = v
				case "step":
					c.Step = v
				case "default":
					c.Default = v
				case "value":
					c.Value = v
				}
			}
			c.ReadOnly = strings.Contains(m[3], "read-only") || strings.Contains(m[3], "disabled") || (c.Kind != "integer" && c.Kind != "boolean" && c.Kind != "menu")
			c.Inactive = strings.Contains(m[3], "inactive") || strings.Contains(m[3], "grabbed")
			if c.Kind == "menu" {
				c.Menu = map[int64]string{}
			}
			controls = append(controls, c)
			continue
		}
		if m := menuLine.FindStringSubmatch(line); m != nil && len(controls) > 0 {
			c := &controls[len(controls)-1]
			if c.Kind == "menu" {
				value, err := strconv.ParseInt(m[1], 10, 64)
				if err != nil {
					return nil, err
				}
				c.Menu[value] = m[2]
			}
		}
	}
	// An empty control list is legitimate for cameras without user controls.
	return controls, nil
}

var negotiatedSize = regexp.MustCompile(`Width/Height\s*:\s*(\d+)/(\d+)`)
var negotiatedFormat = regexp.MustCompile(`Pixel Format\s*:\s*'([^']+)'`)
var negotiatedFPS = regexp.MustCompile(`Frames per second\s*:\s*([0-9.]+)`)

func parseNegotiated(text string) (core.Mode, error) {
	s, f, p := negotiatedSize.FindStringSubmatch(text), negotiatedFormat.FindStringSubmatch(text), negotiatedFPS.FindStringSubmatch(text)
	if s == nil || f == nil || p == nil {
		return core.Mode{}, fmt.Errorf("cannot verify negotiated capture format/FPS")
	}
	w, _ := strconv.Atoi(s[1])
	h, _ := strconv.Atoi(s[2])
	fps, err := strconv.ParseFloat(p[1], 64)
	if err != nil {
		return core.Mode{}, err
	}
	return core.Mode{PixelFormat: f[1], Width: w, Height: h, FPS: fps}, nil
}

func sameMode(a, b core.Mode) bool {
	return a.PixelFormat == b.PixelFormat && a.Width == b.Width && a.Height == b.Height && math.Abs(a.FPS-b.FPS) < 0.011
}
