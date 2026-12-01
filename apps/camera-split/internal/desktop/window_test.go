package desktop

import (
	"context"
	"errors"
	"fmt"
	"image/png"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"camera-split/internal/core"
	"camera-split/internal/demo"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

type uiBackend struct {
	*demo.Backend
	controls           []core.Control
	writes             int
	lastValue          int64
	outputsUnavailable bool
	captureError       error
}

func (b *uiBackend) Describe(ctx context.Context, d core.Device) (core.CameraInfo, error) {
	info, err := b.Backend.Describe(ctx, d)
	info.Controls = append([]core.Control(nil), b.controls...)
	return info, err
}
func (b *uiBackend) SetControl(_ context.Context, _ core.Device, id string, value int64) error {
	b.writes++
	b.lastValue = value
	for i := range b.controls {
		if b.controls[i].ID == id {
			b.controls[i].Value = value
		}
	}
	return nil
}
func (b *uiBackend) ListOutputs(ctx context.Context) ([]core.Device, error) {
	if b.outputsUnavailable {
		return nil, errors.New("v4l2loopback not provisioned")
	}
	return b.Backend.ListOutputs(ctx)
}

func (b *uiBackend) OpenCapture(ctx context.Context, config core.Config) (core.FrameReader, error) {
	if b.captureError != nil {
		return nil, b.captureError
	}
	return b.Backend.OpenCapture(ctx, config)
}
func newTestUI(t *testing.T, b core.Backend) (*windowUI, chan func()) {
	return newTestControllerUI(t, core.NewEngine(b))
}
func newTestControllerUI(t *testing.T, controller core.Controller) (*windowUI, chan func()) {
	t.Helper()
	a := test.NewApp()
	queue := make(chan func(), 4)
	u := buildWindow(a, controller, true, func(fn func()) { queue <- fn })
	t.Cleanup(func() {
		u.cancel()
		_ = u.engine.Stop()
		if !u.closing {
			u.window.SetCloseIntercept(nil)
			u.window.Close()
		}
		a.Quit()
	})
	return u, queue
}
func complete(t *testing.T, queue chan func()) {
	t.Helper()
	select {
	case fn := <-queue:
		fn()
	case <-time.After(5 * time.Second):
		t.Fatal("UI operation did not complete")
	}
}
func awaitPreview(t *testing.T, u *windowUI) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		frame, _ := u.engine.PreviewLatest()
		if frame != nil {
			u.presentSnapshot()
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("demo did not produce preview")
}

func TestPreviewOnlyLifecycleAndResponsiveImage(t *testing.T) {
	b := &uiBackend{Backend: demo.NewBackend(), outputsUnavailable: true}
	u, queue := newTestUI(t, b)
	u.reload()
	complete(t, queue)
	if u.camera.SelectedIndex() != 0 || u.mode.SelectedIndex() != 0 {
		t.Fatal("source and supported mode were not selected")
	}
	if len(u.count.Options) != 11 || u.count.Selected != "0" {
		t.Fatal("count selector must offer 0 through 10, with preview-only available")
	}
	u.count.SetSelected("10")
	if !u.start.Disabled() || !strings.Contains(u.targets.Text, "Подготовьте") {
		t.Fatal("insufficient outputs must be explained before starting")
	}
	u.count.SetSelected("0")
	if !strings.Contains(u.outputHint.Text, "v4l2loopback") {
		t.Fatal("missing output prerequisite diagnosis")
	}
	if u.preview.FillMode != canvas.ImageFillContain {
		t.Fatal("preview distorts aspect ratio by default")
	}
	test.Tap(u.start)
	if !u.camera.Disabled() || !u.mode.Disabled() || !u.start.Disabled() {
		t.Fatal("configuration remained editable during startup")
	}
	complete(t, queue)
	awaitPreview(t, u)
	if u.engine.Snapshot().State != "running" || !u.camera.Disabled() || u.stop.Disabled() {
		t.Fatal("running controls do not match engine state")
	}
	if !u.placeholder.Hidden {
		t.Fatal("placeholder obscures captured frame")
	}
	u.window.Resize(fyne.NewSize(640, 420))
	if u.preview.MinSize().Width >= 640 || u.preview.MinSize().Height >= 480 {
		t.Fatal("original frame size prevents window shrinking")
	}
	test.Tap(u.stretch)
	if u.preview.FillMode != canvas.ImageFillStretch {
		t.Fatal("stretch selection ignored")
	}
	test.Tap(u.stretch)
	if u.preview.FillMode != canvas.ImageFillContain {
		t.Fatal("aspect ratio mode cannot be restored")
	}
	test.Tap(u.stop)
	complete(t, queue)
	if u.engine.Snapshot().State != "stopped" || u.camera.Disabled() || !u.stop.Disabled() {
		t.Fatal("stop did not restore source selection")
	}
}

type uiPoolBackend struct {
	*demo.Backend
	available int
	busy      bool
}

func poolDevices(n int) []core.Device {
	devices := make([]core.Device, n)
	for i := range devices {
		devices[i] = core.Device{ID: fmt.Sprintf("pool-%d", i+1), Path: fmt.Sprintf("test://pool/%d", i+1), Name: fmt.Sprintf("Test output %d", i+1), Virtual: true}
	}
	return devices
}
func (b *uiPoolBackend) ListOutputs(context.Context) ([]core.Device, error) {
	if b.busy {
		return nil, nil
	}
	return poolDevices(b.available), nil
}
func (b *uiPoolBackend) OutputPool(context.Context) ([]core.Device, error) {
	return poolDevices(10), nil
}
func (b *uiPoolBackend) OpenOutput(context.Context, core.Device, core.Mode) (core.FrameWriter, error) {
	return uiDiscardWriter{}, nil
}

type uiDiscardWriter struct{}

func (uiDiscardWriter) WriteFrame(ctx context.Context, _ core.Frame) error { return ctx.Err() }
func (uiDiscardWriter) Close() error                                       { return nil }

type uiController struct {
	core.Controller
	ensure      func(context.Context, int) error
	ensureCalls int
	closes      atomic.Int32
}

func (c *uiController) EnsureOutputPool(ctx context.Context, n int) error {
	c.ensureCalls++
	if n != 10 {
		return fmt.Errorf("requested %d instead of 10", n)
	}
	if c.ensure != nil {
		return c.ensure(ctx, n)
	}
	return nil
}
func (c *uiController) Close() error { c.closes.Add(1); return nil }

func TestStartupPreparationTenOutputsAndCancellationFallback(t *testing.T) {
	b := &uiPoolBackend{Backend: demo.NewBackend(), available: 2}
	c := &uiController{Controller: core.NewEngine(b)}
	c.ensure = func(context.Context, int) error { return errors.New("administrative authorization cancelled") }
	u, queue := newTestControllerUI(t, c)
	u.reloadWithPreparation(true)
	complete(t, queue)
	if c.ensureCalls != 1 || !strings.Contains(u.problem.Text, "authorization cancelled") {
		t.Fatal("startup preparation failure was hidden")
	}
	u.count.SetSelected("10")
	if !u.start.Disabled() {
		t.Fatal("ten streams offered without ten available outputs")
	}
	u.count.SetSelected("2")
	if u.start.Disabled() {
		t.Fatal("authorization cancellation blocks existing outputs")
	}
	c.ensure = func(context.Context, int) error { b.available = 10; return nil }
	test.Tap(u.prepare)
	complete(t, queue)
	u.count.SetSelected("10")
	if u.start.Disabled() || c.ensureCalls != 2 {
		t.Fatal("explicit preparation retry did not enable ten outputs")
	}
	test.Tap(u.start)
	complete(t, queue)
	awaitPreview(t, u)
	if len(c.Snapshot().Outputs) != 10 {
		t.Fatal("ten selected outputs were not started")
	}
}

func TestCloseDetachesClientAndReconnectRestoresBusyOutputs(t *testing.T) {
	b := &uiPoolBackend{Backend: demo.NewBackend(), available: 10}
	c := &uiController{Controller: core.NewEngine(b)}
	u, queue := newTestControllerUI(t, c)
	u.reloadWithPreparation(true)
	complete(t, queue)
	u.count.SetSelected("10")
	test.Tap(u.start)
	complete(t, queue)
	awaitPreview(t, u)
	before := c.Snapshot().InputFrames
	u.close()
	complete(t, queue)
	if c.closes.Load() != 1 || c.Snapshot().State != "running" {
		t.Fatal("closing a client stopped the shared stream")
	}
	deadline := time.Now().Add(time.Second)
	for c.Snapshot().InputFrames <= before && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if c.Snapshot().InputFrames <= before {
		t.Fatal("frames stopped when the window detached")
	}
	b.busy = true // Exclusive-caps nodes are CAPTURE-only while this worker owns them.
	reconnected := &uiController{Controller: c.Controller}
	v, reconnectQueue := newTestControllerUI(t, reconnected)
	v.reloadWithPreparation(true)
	complete(t, reconnectQueue)
	if v.count.Selected != "10" || v.mode.Selected != c.Snapshot().Config.Mode.String() || v.selectedDevice() != c.Snapshot().Config.Device {
		t.Fatal("reconnected window lost the running configuration")
	}
	if !v.camera.Disabled() || v.stop.Disabled() || len(v.outputs) != 10 {
		t.Fatal("busy active outputs not restored from the worker snapshot")
	}
	if c.Snapshot().State != "running" {
		t.Fatal("reconnect reconfigured or stopped the stream")
	}
}

func TestControlsRequireExplicitApplyAndRespectFlags(t *testing.T) {
	b := &uiBackend{Backend: demo.NewBackend(), controls: []core.Control{
		{ID: "gain", Name: "Gain", Kind: "integer", Min: 2, Max: 20, Step: 2, Value: 4},
		{ID: "temperature", Name: "Temperature", Kind: "integer", Min: 0, Max: 100, Step: 1, Value: 10, Inactive: true},
		{ID: "mode", Name: "Sparse mode", Kind: "menu", Value: 7, Menu: map[int64]string{1: "Manual", 7: "Auto"}},
		{ID: "unknown", Name: "Unknown", Kind: "vendor-secret", Value: 42},
	}}
	u, queue := newTestUI(t, b)
	u.reload()
	complete(t, queue)
	row := u.controls.Objects[0].(*fyne.Container)
	editor := row.Objects[1].(*fyne.Container)
	slider := editor.Objects[0].(*widget.Slider)
	entry := editor.Objects[1].(*widget.Entry)
	slider.SetValue(8)
	if b.writes != 0 {
		t.Fatal("slider sent a device command before Apply")
	}
	entry.SetText("9")
	test.Tap(row.Objects[2].(*widget.Button))
	if b.writes != 0 || !strings.Contains(u.problem.Text, "шаг") {
		t.Fatal("misaligned integer accepted")
	}
	entry.SetText("8")
	test.Tap(row.Objects[2].(*widget.Button))
	complete(t, queue)
	if b.writes != 1 || b.lastValue != 8 || u.info.Controls[0].Value != 8 {
		t.Fatal("explicit apply/readback failed")
	}
	inactive := u.controls.Objects[1].(*fyne.Container)
	if !inactive.Objects[2].(*widget.Button).Disabled() {
		t.Fatal("inactive control can be written")
	}
	unknown := u.controls.Objects[3].(*fyne.Container)
	if !unknown.Objects[2].(*widget.Button).Disabled() {
		t.Fatal("unknown vendor control can be written")
	}
	menuRow := u.controls.Objects[2].(*fyne.Container)
	menu := menuRow.Objects[1].(*widget.Select)
	menu.SetSelectedIndex(0)
	test.Tap(menuRow.Objects[2].(*widget.Button))
	complete(t, queue)
	if b.lastValue != 1 {
		t.Fatal("menu used ordinal rather than actual sparse menu value")
	}
}

func TestStartupFailureIsVisibleAndRestoresSelection(t *testing.T) {
	b := &uiBackend{Backend: demo.NewBackend(), captureError: errors.New("camera disconnected")}
	u, queue := newTestUI(t, b)
	u.reload()
	complete(t, queue)
	test.Tap(u.start)
	complete(t, queue)
	if !strings.Contains(u.problem.Text, "camera disconnected") {
		t.Fatal("startup failure is hidden from the user")
	}
	if u.camera.Disabled() || u.start.Disabled() || !u.stop.Disabled() {
		t.Fatal("startup failure leaves the UI locked or stop enabled")
	}
}

func TestOutputCountAndDemoScreenshot(t *testing.T) {
	u, queue := newTestUI(t, demo.NewBackend())
	u.reload()
	complete(t, queue)
	u.count.SetSelected("10")
	if !strings.Contains(u.targets.Text, "demo://discard/10") || strings.Contains(u.targets.Text, "demo://discard/11") {
		t.Fatal("target names do not reflect selected count")
	}
	test.Tap(u.start)
	complete(t, queue)
	awaitPreview(t, u)
	if len(u.engine.Snapshot().Outputs) != 10 {
		t.Fatal("selected outputs not passed to engine")
	}
	u.window.Show()
	u.window.Resize(fyne.NewSize(1100, 720))
	if path := os.Getenv("CAMERA_SPLIT_TEST_SCREENSHOT"); path != "" {
		deadline := time.Now().Add(3 * time.Second)
		for u.engine.Snapshot().InputFrames < 30 && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
		}
		u.presentSnapshot()
		u.window.Content().Refresh()
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(file, u.window.Canvas().Capture()); err != nil {
			_ = file.Close()
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
