package linux

import (
	"camera-split/internal/core"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const cameraCaps = `Driver Info:
	Driver name : uvcvideo
	Card type : SVBONY SV105
	Bus info : usb-0000:00:14.0-5.1.1.4
	Capabilities : 0x84a00001
		Video Capture
		Metadata Capture
	Device Caps : 0x04200001
		Video Capture
`

func TestCapabilitiesUseNodeCapsNotGlobal(t *testing.T) {
	c, err := parseCapabilities(cameraCaps)
	if err != nil || !c.Capture || c.Output || c.Driver != "uvcvideo" {
		t.Fatalf("%+v %v", c, err)
	}
	c, err = parseCapabilities(strings.Replace(cameraCaps, "Device Caps : 0x04200001", "Device Caps : 0x04a00000", 1))
	if err != nil || c.Capture || c.Output {
		t.Fatalf("metadata treated as capture: %+v %v", c, err)
	}
	if _, err = parseCapabilities("Driver name : uvcvideo\nCapabilities : 0x84a00001"); err == nil {
		t.Fatal("accepted missing per-node caps")
	}
}

const formatsFixture = `ioctl: VIDIOC_ENUM_FMT
	Type: Video Capture
	[0]: 'MJPG' (Motion-JPEG, compressed)
		Size: Discrete 1920x1080
			Interval: Discrete 0.033s (30.000 fps)
			Interval: Discrete 0.033s (30.000 fps)
		Size: Discrete 480x640
			Interval: Discrete 0.033s (29.970 fps)
	[1]: 'YUYV' (YUYV 4:2:2)
		Size: Discrete 1920x1080
			Interval: Discrete 0.200s (5.000 fps)
`

func TestModesDeduplicateAndRetainPortraitFPS(t *testing.T) {
	m, err := parseModes(formatsFixture)
	if err != nil || len(m) != 3 {
		t.Fatalf("%+v %v", m, err)
	}
	if m[1].Width != 480 || m[1].Height != 640 || m[1].FPS != 29.97 || m[2].PixelFormat != "YUYV" || m[2].FPS != 5 {
		t.Fatal(m)
	}
	if _, err = parseModes("Size: Stepwise 32x32 - 1920x1080"); err == nil {
		t.Fatal("silently accepted ranges")
	}
	if _, err = parseModes("garbage"); err == nil {
		t.Fatal("accepted absent modes")
	}
}

const controlsFixture = `User Controls
	brightness 0x00980900 (int) : min=-64 max=64 step=1 default=0 value=-4 flags=0x00001000
	white_balance_automatic 0x0098090c (bool) : default=1 value=1
	white_balance_temperature 0x0098091a (int) : min=2800 max=6500 step=1 default=4600 value=4600 flags=inactive, 0x00001000
	auto_exposure 0x009a0901 (menu) : min=0 max=3 default=3 value=1 (Manual Mode)
		1: Manual Mode
		3: Aperture Priority Mode
	readable 0x009a0902 (int64) : min=1 max=5000000000 step=2 default=1 value=4999999999 flags=read-only
	trigger 0x009a0903 (button) : flags=write-only
`

func TestControlsPreserveSignedAnd64BitMenuFlags(t *testing.T) {
	c, err := parseControls(controlsFixture)
	if err != nil || len(c) != 6 {
		t.Fatalf("%+v %v", c, err)
	}
	if c[0].Min != -64 || c[0].Value != -4 || c[1].Kind != "boolean" || c[1].Max != 1 || !c[2].Inactive || c[3].Menu[3] != "Aperture Priority Mode" || c[4].Max != 5000000000 || !c[4].ReadOnly || !c[5].ReadOnly {
		t.Fatal(c)
	}
}

func TestNegotiatedAndArgumentCadence(t *testing.T) {
	m, err := parseNegotiated("Width/Height : 1920/1080\nPixel Format : 'MJPG' (Motion-JPEG)\nFrames per second: 30.000 (30/1)")
	if err != nil || m.Width != 1920 || m.FPS != 30 {
		t.Fatalf("%+v %v", m, err)
	}
	a := captureArgs(core.Config{Device: core.Device{Path: "/dev/v4l/by-id/a camera"}, Mode: m})
	joined := strings.Join(a, " ")
	if !strings.Contains(joined, "-fps_mode passthrough") || strings.Contains(joined, " -r ") || strings.Contains(joined, "-vsync cfr") {
		t.Fatal(joined)
	}
	for _, bad := range []core.Mode{{PixelFormat: "H264", Width: 2, Height: 2, FPS: 30}, {PixelFormat: "YUYV", Width: 3, Height: 2, FPS: 30}, {PixelFormat: "MJPG", Width: 2, Height: 2, FPS: 0}} {
		if validateMode(bad) == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
}

func fixtureCommand(ctx context.Context, text string) *exec.Cmd {
	return exec.CommandContext(ctx, os.Args[0], "-test.run=^TestProcessHelper$", "--", "fixture", text)
}

func TestProbeQueriesCapabilitiesOnly(t *testing.T) {
	b := NewBackend()
	b.command = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		if name != "v4l2-ctl" || len(args) != 3 || args[0] != "--device" || args[1] != "/dev/fake" || args[2] != "--info" {
			t.Fatalf("discovery must issue QUERYCAP only: %s %q", name, args)
		}
		return fixtureCommand(ctx, cameraCaps)
	}
	caps, err := b.probe(context.Background(), "/dev/fake")
	if err != nil || !caps.Capture {
		t.Fatalf("%+v %v", caps, err)
	}
}

func TestDiscoveryPrefersByIDAndExcludesMetadataAndOtherLoopbacks(t *testing.T) {
	root := t.TempDir()
	dev, sys := filepath.Join(root, "dev"), filepath.Join(root, "sys")
	for _, p := range []string{dev, sys, filepath.Join(dev, "v4l", "by-id")} {
		if err := os.MkdirAll(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, node := range []string{"video6", "video7", "video8", "video9"} {
		if err := os.WriteFile(filepath.Join(dev, node), nil, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(filepath.Join(sys, node), 0700); err != nil {
			t.Fatal(err)
		}
	}
	alias := filepath.Join(dev, "v4l", "by-id", "usb-camera-index0")
	if err := os.Symlink(filepath.Join(dev, "video6"), alias); err != nil {
		t.Fatal(err)
	}
	b := NewBackend()
	b.devRoot, b.sysRoot = dev, sys
	b.command = func(ctx context.Context, _ string, args ...string) *exec.Cmd {
		text := cameraCaps
		switch filepath.Base(args[1]) {
		case "video7":
			text = strings.Replace(text, "Device Caps : 0x04200001", "Device Caps : 0x04a00000", 1)
		case "video8":
			text = "Driver name : v4l2 loopback\nCard type : camera-split-1\nDevice Caps : 0x05000002"
		case "video9":
			text = "Driver name : v4l2loopback\nCard type : unrelated-meeting-camera\nDevice Caps : 0x05000002"
		}
		return fixtureCommand(ctx, text)
	}
	cameras, err := b.ListCameras(context.Background())
	if err != nil || len(cameras) != 1 || cameras[0].Path != alias {
		t.Fatalf("%+v %v", cameras, err)
	}
	outputs, err := b.ListOutputs(context.Background())
	if err != nil || len(outputs) != 1 || outputs[0].Name != "camera-split-1" {
		t.Fatalf("%+v %v", outputs, err)
	}
}

func TestSetControlRejectsInvalidOrInactiveWithoutSet(t *testing.T) {
	b := NewBackend()
	sets := 0
	b.command = func(ctx context.Context, _ string, args ...string) *exec.Cmd {
		text := cameraCaps
		if args[2] == "--list-ctrls-menus" {
			text = controlsFixture
		}
		if args[2] == "--set-ctrl" {
			sets++
		}
		if args[2] == "--get-ctrl" {
			text = "brightness: -4\n"
		}
		return fixtureCommand(ctx, text)
	}
	d := core.Device{Path: "/dev/fake"}
	for _, p := range []struct {
		id    string
		value int64
	}{{"brightness", 100}, {"white_balance_temperature", 5000}, {"auto_exposure", 2}, {"x,other=1", 1}, {"readable", 1}} {
		if b.SetControl(context.Background(), d, p.id, p.value) == nil {
			t.Fatalf("accepted %s", p.id)
		}
	}
	if sets != 0 {
		t.Fatal("invalid controls reached set")
	}
	if err := b.SetControl(context.Background(), d, "brightness", -4); err != nil {
		t.Fatal(err)
	}
	if sets != 1 {
		t.Fatal(sets)
	}
}

func TestOpenOutputRefusesPhysicalAndForeignBeforeFFmpeg(t *testing.T) {
	for _, caps := range []string{cameraCaps, "Driver name : v4l2loopback\nCard type : foreign\nDevice Caps : 0x05000002"} {
		b := NewBackend()
		b.command = func(ctx context.Context, name string, args ...string) *exec.Cmd {
			if name == "ffmpeg" {
				t.Fatal("spawned writer for unsafe target")
			}
			return fixtureCommand(ctx, caps)
		}
		_, err := b.OpenOutput(context.Background(), core.Device{Path: "/dev/fake"}, core.Mode{PixelFormat: "YUYV", Width: 2, Height: 2, FPS: 30})
		if err == nil {
			t.Fatal("accepted unsafe output")
		}
	}
}
