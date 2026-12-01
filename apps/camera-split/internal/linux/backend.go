package linux

import (
	"camera-split/internal/core"
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Normal Backend discovery/capture never provisions devices. PrepareOutputs is
// an explicit, root-only helper entry point; closing streams never removes nodes.
// FFmpeg is the only process capturing video; v4l2-ctl performs discovery,
// capabilities/control queries, and explicit source-control changes.
type Backend struct {
	command          func(context.Context, string, ...string) *exec.Cmd
	devRoot, sysRoot string
	provision        *provisionOps
}

func NewBackend() *Backend {
	return &Backend{command: exec.CommandContext, devRoot: "/dev", sysRoot: "/sys/class/video4linux"}
}

var _ core.Backend = (*Backend)(nil)

func environment() []string {
	env := os.Environ()
	return append(env, "LC_ALL=C", "LANG=C")
}

func (b *Backend) run(ctx context.Context, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	cmd := b.command(ctx, "v4l2-ctl", args...)
	cmd.Env = environment()
	cmd.WaitDelay = time.Second
	out, diagnostic := &tailBuffer{limit: 2 << 20}, &tailBuffer{limit: 32 << 10}
	cmd.Stdout, cmd.Stderr = out, diagnostic
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return "", fmt.Errorf("v4l2-ctl %v: %w", args, ctx.Err())
		}
		return "", fmt.Errorf("v4l2-ctl %v: %w: %s", args, err, diagnostic.String())
	}
	if out.Truncated() {
		return "", fmt.Errorf("v4l2-ctl output exceeded 2 MiB; refusing incomplete discovery")
	}
	return out.String(), nil
}

func (b *Backend) probe(ctx context.Context, path string) (capabilities, error) {
	// Discovery needs QUERYCAP only. --all also reads unrelated cameras'
	// controls and formats; limit those queries to the explicitly selected source.
	text, err := b.run(ctx, "--device", path, "--info")
	if err != nil {
		return capabilities{}, err
	}
	return parseCapabilities(text)
}

func (b *Backend) physical(ctx context.Context, d core.Device) (capabilities, error) {
	if d.Path == "" {
		return capabilities{}, fmt.Errorf("no camera selected")
	}
	c, err := b.probe(ctx, d.Path)
	if err != nil {
		return c, err
	}
	if d.Virtual || isLoopback(c.Driver) || !c.Capture {
		return c, fmt.Errorf("%s is not a physical V4L2 capture device", d.Path)
	}
	return c, nil
}

func (b *Backend) list(ctx context.Context, virtual bool) ([]core.Device, error) {
	entries, err := os.ReadDir(b.sysRoot)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("enumerate V4L2 devices: %w", err)
	}
	// Prefer existing udev by-id links, then by-path links, and finally /dev/videoN.
	aliases := map[string]string{}
	for _, kind := range []string{"by-id", "by-path"} {
		links, _ := os.ReadDir(filepath.Join(b.devRoot, "v4l", kind))
		for _, link := range links {
			path := filepath.Join(b.devRoot, "v4l", kind, link.Name())
			actual, e := filepath.EvalSymlinks(path)
			if e == nil && aliases[actual] == "" {
				aliases[actual] = path
			}
		}
	}
	var devices []core.Device
	var failures []error
	for _, e := range entries {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if !strings.HasPrefix(e.Name(), "video") {
			continue
		}
		path := filepath.Join(b.devRoot, e.Name())
		actual, e := filepath.EvalSymlinks(path)
		if e != nil {
			failures = append(failures, e)
			continue
		}
		c, e := b.probe(ctx, actual)
		if e != nil {
			failures = append(failures, e)
			continue
		}
		loop := isLoopback(c.Driver)
		if virtual {
			if !loop || !c.Output || poolLabelIndex(c.Card) == 0 {
				continue
			}
		} else {
			if loop || !c.Capture {
				continue
			}
		}
		if alias := aliases[actual]; alias != "" {
			path = alias
		}
		name := c.Card
		if name == "" {
			name = eName(actual)
		}
		devices = append(devices, core.Device{ID: path, Path: path, Name: name, Virtual: loop})
	}
	sort.Slice(devices, func(i, j int) bool { return devices[i].Path < devices[j].Path })
	if len(devices) == 0 && len(failures) > 0 {
		return nil, fmt.Errorf("no accessible V4L2 devices: %w", errors.Join(failures...))
	}
	return devices, nil
}

func eName(path string) string                                            { return filepath.Base(path) }
func (b *Backend) ListCameras(ctx context.Context) ([]core.Device, error) { return b.list(ctx, false) }
func (b *Backend) ListOutputs(ctx context.Context) ([]core.Device, error) { return b.list(ctx, true) }

func (b *Backend) Describe(ctx context.Context, d core.Device) (core.CameraInfo, error) {
	info := core.CameraInfo{Device: d}
	if _, err := b.physical(ctx, d); err != nil {
		return info, err
	}
	text, err := b.run(ctx, "--device", d.Path, "--list-formats-ext")
	if err != nil {
		return info, err
	}
	info.Modes, err = parseModes(text)
	if err != nil {
		return info, err
	}
	text, err = b.run(ctx, "--device", d.Path, "--list-ctrls-menus")
	if err != nil {
		return info, err
	}
	info.Controls, err = parseControls(text)
	return info, err
}

func (b *Backend) SetControl(ctx context.Context, d core.Device, id string, value int64) error {
	if _, err := b.physical(ctx, d); err != nil {
		return err
	}
	text, err := b.run(ctx, "--device", d.Path, "--list-ctrls-menus")
	if err != nil {
		return err
	}
	controls, err := parseControls(text)
	if err != nil {
		return err
	}
	var selected *core.Control
	for i := range controls {
		if controls[i].ID == id {
			selected = &controls[i]
			break
		}
	}
	if selected == nil {
		return fmt.Errorf("unknown source control %q", id)
	}
	c := selected
	if c.ReadOnly || c.Inactive {
		return fmt.Errorf("control %s is read-only or inactive", id)
	}
	if value < c.Min || value > c.Max || (c.Step > 0 && (value-c.Min)%c.Step != 0) {
		return fmt.Errorf("control %s: %d is outside range [%d,%d], step %d", id, value, c.Min, c.Max, c.Step)
	}
	if c.Kind == "menu" {
		if _, ok := c.Menu[value]; !ok {
			return fmt.Errorf("unsupported %s menu value %d", id, value)
		}
	}
	if _, err = b.run(ctx, "--device", d.Path, "--set-ctrl", id+"="+strconv.FormatInt(value, 10)); err != nil {
		return err
	}
	text, err = b.run(ctx, "--device", d.Path, "--get-ctrl", id)
	if err != nil {
		return fmt.Errorf("control was submitted but readback failed: %w", err)
	}
	for _, line := range strings.Split(text, "\n") {
		parts := strings.SplitN(strings.TrimSpace(line), ":", 2)
		if len(parts) != 2 || parts[0] != id {
			continue
		}
		fields := strings.Fields(parts[1])
		if len(fields) == 0 {
			break
		}
		actual, e := strconv.ParseInt(fields[0], 10, 64)
		if e == nil && actual == value {
			return nil
		}
		return fmt.Errorf("control %s requested %d, readback %s", id, value, strings.TrimSpace(parts[1]))
	}
	return fmt.Errorf("control %s submitted but readback was unrecognized", id)
}

func validateMode(m core.Mode) error {
	if m.PixelFormat != "MJPG" && m.PixelFormat != "YUYV" {
		return fmt.Errorf("unsupported input format %q: choose MJPG or YUYV", m.PixelFormat)
	}
	if m.Width <= 0 || m.Height <= 0 || m.Width%2 != 0 || m.Width > 8192 || m.Height > 8192 || int64(m.Width)*int64(m.Height)*2 > 128<<20 {
		return fmt.Errorf("invalid YUYV frame dimensions %dx%d (positive even width, max 128 MiB)", m.Width, m.Height)
	}
	if math.IsNaN(m.FPS) || math.IsInf(m.FPS, 0) || m.FPS <= 0 || m.FPS > 1000 {
		return fmt.Errorf("invalid frame rate %g", m.FPS)
	}
	return nil
}

func captureArgs(c core.Config) []string {
	format := "mjpeg"
	if c.Mode.PixelFormat == "YUYV" {
		format = "yuyv422"
	}
	return []string{"-nostdin", "-hide_banner", "-loglevel", "warning", "-f", "v4l2", "-input_format", format, "-video_size", fmt.Sprintf("%dx%d", c.Mode.Width, c.Mode.Height), "-framerate", strconv.FormatFloat(c.Mode.FPS, 'f', -1, 64), "-i", c.Device.Path, "-map", "0:v:0", "-an", "-sn", "-dn", "-fps_mode", "passthrough", "-pix_fmt", "yuyv422", "-c:v", "rawvideo", "-threads", "1", "-f", "rawvideo", "pipe:1"}
}

func outputArgs(d core.Device, m core.Mode) []string {
	return []string{"-nostdin", "-hide_banner", "-loglevel", "warning", "-f", "rawvideo", "-pixel_format", "yuyv422", "-video_size", fmt.Sprintf("%dx%d", m.Width, m.Height), "-framerate", strconv.FormatFloat(m.FPS, 'f', -1, 64), "-i", "pipe:0", "-an", "-c:v", "rawvideo", "-threads", "1", "-pix_fmt", "yuyv422", "-fps_mode", "passthrough", "-f", "v4l2", d.Path}
}

func (b *Backend) OpenCapture(ctx context.Context, c core.Config) (core.FrameReader, error) {
	if err := validateMode(c.Mode); err != nil {
		return nil, err
	}
	info, err := b.Describe(ctx, c.Device)
	if err != nil {
		return nil, err
	}
	found := false
	for _, m := range info.Modes {
		if sameMode(m, c.Mode) {
			found = true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("requested mode is not advertised: %s", c.Mode.String())
	}
	p, err := b.startProcess(ctx, captureArgs(c), true)
	if err != nil {
		return nil, err
	}
	r := &frameReader{process: p, width: c.Mode.Width, height: c.Mode.Height}
	r.verify = func(ctx context.Context) error {
		text, err := b.run(ctx, "--device", c.Device.Path, "--get-fmt-video", "--get-parm")
		if err != nil {
			return err
		}
		actual, err := parseNegotiated(text)
		if err != nil {
			return err
		}
		if !sameMode(actual, c.Mode) {
			return fmt.Errorf("camera negotiated %s instead of %s", actual.String(), c.Mode.String())
		}
		return nil
	}
	return r, nil
}

func (b *Backend) OpenOutput(ctx context.Context, d core.Device, m core.Mode) (core.FrameWriter, error) {
	if m.PixelFormat != "YUYV" {
		return nil, fmt.Errorf("virtual outputs accept YUYV only")
	}
	if err := validateMode(m); err != nil {
		return nil, err
	}
	c, err := b.probe(ctx, d.Path)
	if err != nil {
		return nil, err
	}
	if !isLoopback(c.Driver) || !c.Output || poolLabelIndex(c.Card) == 0 {
		return nil, fmt.Errorf("refusing output %s: requires an available v4l2loopback OUTPUT node labelled camera-split; physical and unrelated virtual devices are never writable outputs", d.Path)
	}
	p, err := b.startProcess(ctx, outputArgs(d, m), false)
	if err != nil {
		return nil, err
	}
	return &frameWriter{process: p, width: m.Width, height: m.Height}, nil
}
