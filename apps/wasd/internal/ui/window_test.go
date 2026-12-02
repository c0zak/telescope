package ui

import (
	"context"
	"fmt"
	"image/png"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"google.golang.org/protobuf/proto"
	pb "mount-service/gen/mount/v1"
	"wasd/internal/client"
	"wasd/internal/config"
	"wasd/internal/control"
)

type recordingController struct {
	state                                                  control.State
	keys                                                   []control.Key
	repeats                                                []bool
	arms, allows, stops, estops                            int
	dialogTransitions                                      []bool
	focusStops, allStops, focusAllows, configs, references int
	nudges                                                 []int64
}

func recorder() *recordingController {
	return &recordingController{state: control.State{Connected: true, Trusted: true, Simulated: true, Focused: true, RateRA: 100000, RateDEC: 50000, PrecisionFactor: .2, Pressed: map[control.Key]bool{}, Blocked: map[control.Key]bool{}, Service: &pb.StatusResponse{Armed: true, Linked: true, LinkState: "READY", Tracking: &pb.TrackingState{}}, Axes: map[pb.Axis]control.AxisView{pb.Axis_RA: {MaxRateMhz: 625000, StepsPerDegree: 33280, State: &pb.AxisState{Axis: pb.Axis_RA, Enabled: true}}, pb.Axis_DEC: {MaxRateMhz: 312500, StepsPerDegree: 16640, State: &pb.AxisState{Axis: pb.Axis_DEC, Enabled: true}}}}}
}
func (r *recordingController) KeyDown(k control.Key, repeat bool) {
	r.keys = append(r.keys, k)
	r.repeats = append(r.repeats, repeat)
	if repeat {
		return
	}
	if k == control.Space {
		r.Stop()
	}
	r.state.Pressed[k] = true
}
func (r *recordingController) KeyUp(k control.Key) { delete(r.state.Pressed, k) }
func (r *recordingController) SetFocused(v bool) {
	r.state.Focused = v
	if !v {
		r.state.ManualAllowed = false
	}
	r.state.Revision++
}
func (r *recordingController) SetTextEntry(v bool) {
	r.state.TextEntry = v
	if v {
		r.state.ManualAllowed = false
	}
	r.state.Revision++
}
func (r *recordingController) SetDialogOpen(v bool) {
	r.state.DialogOpen = v
	if v {
		r.state.ManualAllowed = false
	}
	r.dialogTransitions = append(r.dialogTransitions, v)
	r.state.Revision++
}
func (r *recordingController) AllowManual(axes ...pb.Axis) {
	r.allows++
	for _, a := range axes {
		if a == pb.Axis_FOCUS {
			r.focusAllows++
		}
	}
}
func (r *recordingController) StopFocus()                                    { r.focusStops++ }
func (r *recordingController) StopAll()                                      { r.allStops++ }
func (r *recordingController) SetFocusRate(n int64)                          { r.state.RateFocus = n }
func (r *recordingController) SetFocusInversion(v bool)                      { r.state.InvertFocus = v }
func (r *recordingController) FocusNudge(n int64)                            { r.nudges = append(r.nudges, n) }
func (r *recordingController) FocusMoveTo(n int64)                           {}
func (r *recordingController) FocusSetPosition(n int64)                      { r.references++ }
func (r *recordingController) FocusInvalidateReference()                     { r.references++ }
func (r *recordingController) ConfigureFocus(string, uint32, uint32, uint32) { r.configs++ }
func (r *recordingController) Arm()                                          { r.arms++ }
func (r *recordingController) Disarm()                                       {}
func (r *recordingController) Stop()                                         { r.stops++; r.state.ManualAllowed = false }
func (r *recordingController) Estop()                                        { r.estops++ }
func (r *recordingController) SetTracking(bool)                              {}
func (r *recordingController) SetRates(ra, dec int64) {
	r.state.RateRA = ra
	r.state.RateDEC = dec
	r.state.Revision++
}
func (r *recordingController) SetInversion(ra, dec bool) {
	r.state.InvertRA = ra
	r.state.InvertDEC = dec
	r.state.Revision++
}
func (r *recordingController) Snapshot() control.State { return r.state }
func (r *recordingController) Close() error            { return nil }

func makeTestWindow(t *testing.T, c controller) *window {
	t.Helper()
	a := test.NewApp()
	u := buildWindow(a, c, config.Default(), func(fn func()) { fn() })
	u.input.bindings = map[int]control.Key{25: control.W, 38: control.A, 39: control.S, 40: control.D, 24: control.Key("Q"), 26: control.Key("E")}
	t.Cleanup(func() {
		u.cancel()
		_ = c.Close()
		u.w.SetOnClosed(nil)
		u.w.SetCloseIntercept(nil)
		u.w.Close()
		a.Quit()
	})
	return u
}
func key(name fyne.KeyName, scan int) *fyne.KeyEvent {
	return &fyne.KeyEvent{Name: name, Physical: fyne.HardwareKey{ScanCode: scan}}
}

func TestSpaceInEntryAndButtonStopsWithoutActivationOrDuplicate(t *testing.T) {
	c := recorder()
	u := makeTestWindow(t, c)
	u.input.windowFocus(true)
	space := key(fyne.KeySpace, 65)
	u.w.Canvas().Focus(u.arm)
	u.arm.KeyDown(space)
	u.arm.TypedKey(space)
	u.arm.TypedRune(' ')
	for i := 0; i < 5; i++ {
		u.arm.TypedKey(space)
	}
	u.arm.KeyUp(space)
	if c.stops != 1 || c.arms != 0 {
		t.Fatalf("Space activated ARM or duplicated STOP: stop%d arm%d", c.stops, c.arms)
	}
	entry := u.rates[pb.Axis_RA]
	u.w.Canvas().Focus(entry)
	before := entry.Text
	entry.KeyDown(space)
	entry.TypedKey(space)
	entry.TypedRune(' ')
	entry.KeyUp(space)
	if c.stops != 2 || entry.Text != before || !c.state.TextEntry {
		t.Fatal("Space lost in Entry or modified text")
	}
	if u.stop.Disabled() || u.estop.Disabled() {
		t.Fatal("safety buttons disabled during text entry")
	}
}

func TestExplicitDialogGuardPrecedesShowAndDoesNotReenable(t *testing.T) {
	c := recorder()
	c.state.ManualAllowed = true
	u := makeTestWindow(t, c)
	u.showHelp()
	if !c.state.DialogOpen || c.state.ManualAllowed || len(c.dialogTransitions) != 1 || !c.dialogTransitions[0] || u.popup == nil || u.w.Canvas().Overlays().Top() == nil {
		t.Fatal("dialog appeared without explicit manual suspension")
	}
	// Space while the dialog owns focus is also routed to Stop; it must not close
	// the dialog by activating the focused Close button.
	button := u.w.Canvas().Focused().(*safeButton)
	space := key(fyne.KeySpace, 65)
	button.KeyDown(space)
	button.TypedKey(space)
	button.TypedRune(' ')
	button.KeyUp(space)
	if c.stops != 1 || u.popup == nil {
		t.Fatal("Space safety lost or dialog Close additionally activated")
	}
	test.Tap(button)
	if c.state.DialogOpen || c.state.ManualAllowed || u.popup != nil || u.w.Canvas().Focused() != u.pad {
		t.Fatal("dialog closing automatically restored manual control")
	}
}

func TestUnknownLimitsBlockManualButNeverSafety(t *testing.T) {
	c := recorder()
	c.state.Axes[pb.Axis_RA] = control.AxisView{}
	u := makeTestWindow(t, c)
	if !u.allow.Disabled() || !u.sliders[pb.Axis_RA].Disabled() || u.stop.Disabled() || u.estop.Disabled() {
		t.Fatal("UNKNOWN admission or safety availability violated")
	}
	test.Tap(u.stop)
	test.Tap(u.estop)
	if c.stops != 1 || c.estops != 1 {
		t.Fatal("safety actions suppressed by UNKNOWN limits")
	}
	u.axisChecks[pb.Axis_RA].SetChecked(false)
	if u.allow.Disabled() {
		t.Fatal("known DEC cannot be explicitly selected without unknown RA")
	}
}

func TestPhysicalKeysShiftAndSyntheticReleaseQuarantine(t *testing.T) {
	c := recorder()
	u := makeTestWindow(t, c)
	u.input.windowFocus(true)
	u.w.Canvas().Focus(u.pad)
	unknownName := key(fyne.KeyUnknown, 25)
	u.pad.KeyDown(unknownName)
	u.pad.KeyDown(unknownName)
	if len(c.keys) != 2 || c.keys[0] != control.W || !c.repeats[1] {
		t.Fatal("physical binding or repeated press classification failed")
	}
	u.input.windowFocus(false)
	u.pad.KeyUp(unknownName) // GLFW's synthesized focus-loss release.
	u.input.windowFocus(true)
	before := len(c.keys)
	u.pad.KeyDown(unknownName)
	if len(c.keys) != before {
		t.Fatal("held key automatically restarted after synthetic release/focus return")
	}
	u.pad.KeyUp(unknownName)
	u.pad.KeyDown(unknownName)
	if len(c.keys) != before+1 || c.repeats[len(c.repeats)-1] {
		t.Fatal("fresh release/press did not clear quarantine")
	}
	u.pad.KeyUp(unknownName)
	u.pad.KeyDown(key(desktop.KeyShiftLeft, 50))
	u.pad.KeyDown(key(desktop.KeyShiftRight, 62))
	u.pad.KeyUp(key(desktop.KeyShiftLeft, 50))
	if c.state.Pressed[control.ShiftLeft] || !c.state.Pressed[control.ShiftRight] {
		t.Fatal("independent Shift states lost")
	}
}

func TestModifierReleaseOnOtherControlsDoesNotStickPrecision(t *testing.T) {
	for _, target := range []string{"entry", "button", "check", "slider"} {
		for _, shift := range []struct {
			name fyne.KeyName
			scan int
		}{{desktop.KeyShiftLeft, 50}, {desktop.KeyShiftRight, 62}} {
			t.Run(fmt.Sprintf("%s-%s", target, shift.name), func(t *testing.T) {
				c := recorder()
				c.state.ManualAllowed = true
				u := makeTestWindow(t, c)
				u.input.windowFocus(true)
				u.w.Canvas().Focus(u.pad)
				event := key(shift.name, shift.scan)
				u.pad.KeyDown(event)
				var focused desktop.Keyable
				switch target {
				case "entry":
					focused = u.rates[pb.Axis_RA]
				case "button":
					focused = u.arm
				case "check":
					focused = u.invertRA
				case "slider":
					focused = u.sliders[pb.Axis_RA]
				}
				u.w.Canvas().Focus(focused)
				focused.KeyUp(event)
				u.w.Canvas().Focus(u.pad)
				u.pad.KeyDown(event)
				if c.repeats[len(c.repeats)-1] {
					t.Fatal("fresh Shift press was classified as repeat after release in another control")
				}
				if c.state.ManualAllowed || c.allows != 0 {
					t.Fatal("modifier release automatically enabled manual control")
				}
			})
		}
	}
}

func TestSafetyRowStaysVisibleWhenSettingsScroll(t *testing.T) {
	c := recorder()
	u := makeTestWindow(t, c)
	u.w.Show()
	u.w.Resize(fyne.NewSize(640, 450))
	u.w.Content().Refresh()
	root, ok := u.w.Content().(*keyPad)
	if !ok {
		t.Fatal("window root must retain a fixed safety row")
	}
	found := false
	for _, object := range root.content.Objects {
		if object == u.safetyRow {
			found = true
		}
	}
	if !found {
		t.Fatal("safety row is inside scroll content")
	}
	before := fyne.CurrentApp().Driver().AbsolutePositionForObject(u.stop)
	u.scroll.ScrollToBottom()
	u.w.Content().Refresh()
	after := fyne.CurrentApp().Driver().AbsolutePositionForObject(u.stop)
	if before != after || after.Y < 0 || after.Y+u.stop.Size().Height > u.w.Canvas().Size().Height {
		t.Fatal("STOP moved outside the visible window on scroll")
	}
	if u.allow.Size().Width < u.allow.MinSize().Width {
		t.Fatal("manual permission button text is clipped")
	}
	test.Tap(u.stop)
	test.Tap(u.estop)
	if c.stops != 1 || c.estops != 1 || u.stop.Disabled() || u.estop.Disabled() {
		t.Fatal("fixed safety actions are unavailable after scrolling")
	}
}

type uiTransport struct {
	mu       sync.Mutex
	executed []*pb.Mutation
	enabled  map[pb.Axis]bool
	counter  uint64
	focus    bool
}

func (t *uiTransport) Read(context.Context) (client.Snapshot, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := time.Now()
	snapshot := client.Snapshot{Info: &pb.InfoResponse{ServiceInstanceId: "ui-test", Simulated: true}, Status: &pb.StatusResponse{ServiceInstanceId: "ui-test", Session: 7, Armed: true, Linked: true, LinkState: "READY", ReceivedAtUnixNano: now.UnixNano(), Tracking: &pb.TrackingState{Intent: true}}, Configuration: &pb.Configuration{ServiceInstanceId: "ui-test"}, ReceivedAt: now}
	axes := []pb.Axis{pb.Axis_RA, pb.Axis_DEC}
	if t.focus {
		axes = append(axes, pb.Axis_FOCUS)
		snapshot.Info.Axes = axes
		snapshot.Info.Capabilities = map[string]bool{"focus": true}
	}
	for _, axis := range axes {
		snapshot.Status.Axes = append(snapshot.Status.Axes, &pb.AxisState{Axis: axis, Enabled: t.enabled[axis], Mode: "IDLE", Ready: true, HoldMode: "AUTO_OFF", MaxFiniteSteps: 20, ReceivedAtUnixNano: now.UnixNano()})
		snapshot.Configuration.Axes = append(snapshot.Configuration.Axes, &pb.AxisConfigurationView{Axis: axis, MaxRateMhz: &pb.ObservedInteger{Value: 625000, Source: pb.Source_CONFIRMED, Session: 7}, StepsPerDegree: 33280})
	}
	return snapshot, nil
}
func (t *uiTransport) Prepare(_ context.Context, epoch string, body *pb.Mutation) (*pb.Mutation, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.counter++
	m := proto.Clone(body).(*pb.Mutation)
	m.ExpectedServiceInstanceId = epoch
	m.ClientInstanceId = "ui-client"
	m.ClientRequestId = t.counter
	return m, nil
}
func (t *uiTransport) Execute(_ context.Context, m *pb.Mutation) (*pb.Operation, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.executed = append(t.executed, proto.Clone(m).(*pb.Mutation))
	if m.Action == pb.Action_ENABLE_AXIS {
		t.enabled[m.Axis] = true
	}
	op := &pb.Operation{ServiceInstanceId: m.ExpectedServiceInstanceId, ClientInstanceId: m.ClientInstanceId, ClientRequestId: m.ClientRequestId, Id: fmt.Sprintf("op-%d", m.ClientRequestId), State: pb.OperationState_COMPLETED}
	if m.Action == pb.Action_ACQUIRE_LEASE || m.Action == pb.Action_RENEW_LEASE {
		op.Lease = &pb.Lease{Axis: m.Axis, OwnerClientInstanceId: m.ClientInstanceId, Token: "lease-" + m.Axis.String(), Generation: 1, ExpiresAtUnixNano: time.Now().Add(2 * time.Second).UnixNano()}
	}
	return op, nil
}
func (t *uiTransport) Close() error { return nil }
func (t *uiTransport) count(action pb.Action) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	n := 0
	for _, m := range t.executed {
		if m.Action == action {
			n++
		}
	}
	return n
}
func await(t *testing.T, condition func() bool) {
	t.Helper()
	until := time.Now().Add(3 * time.Second)
	for time.Now().Before(until) {
		if condition() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("condition did not become true")
}

func TestAllowClickRetainsPadFocusUntilReadyAndEntryReleases(t *testing.T) {
	transport := &uiTransport{enabled: map[pb.Axis]bool{}}
	cfg := config.Default()
	c := control.New(transport, cfg)
	if err := c.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	await(t, func() bool { return c.Snapshot().Trusted })
	u := makeTestWindow(t, c)
	u.input.windowFocus(true)
	if transport.count(pb.Action_ARM) != 0 || transport.count(pb.Action_ENABLE_AXIS) != 0 || transport.count(pb.Action_ACQUIRE_LEASE) != 0 {
		t.Fatal("UI startup issued executive RPC")
	}
	u.w.Canvas().Focus(u.allow)
	test.Tap(u.allow)
	await(t, func() bool { return c.Snapshot().ManualAllowed })
	u.present()
	if u.w.Canvas().Focused() != u.pad {
		t.Fatal("async manual readiness stole pad focus")
	}
	u.pad.KeyDown(key(fyne.KeyUnknown, 25))
	await(t, func() bool { return transport.count(pb.Action_SET_RATE) > 0 })
	u.w.Canvas().Focus(u.rates[pb.Axis_RA])
	await(t, func() bool { return transport.count(pb.Action_RELEASE_LEASE) > 0 })
	if c.Snapshot().ManualAllowed || c.Snapshot().Axes[pb.Axis_DEC].DesiredMhz != 0 {
		t.Fatal("text entry did not suspend manual motion")
	}
	u.w.Canvas().Focus(u.pad)
	if c.Snapshot().ManualAllowed {
		t.Fatal("returning pad focus automatically allowed motion")
	}
	if transport.count(pb.Action_STOP_MOUNT) != 0 || transport.count(pb.Action_STOP_TRACKING) != 0 {
		t.Fatal("normal focus/text release stopped tracking")
	}
}

func TestControllerFaultTakesPriorityOverStaleFocusMessage(t *testing.T) {
	c := recorder()
	c.state.Service.Fault = "ESTOP"
	c.state.Service.Armed = false
	c.state.Trusted = false
	c.state.Reason = "Окно потеряло фокус: требуется новое разрешение"
	u := makeTestWindow(t, c)
	if !strings.Contains(u.connection.Text, "ESTOP") || !strings.Contains(u.reason.Text, "ESTOP") {
		t.Fatalf("controller fault masked: header=%q reason=%q", u.connection.Text, u.reason.Text)
	}
	if strings.Contains(u.reason.Text, "Окно потеряло фокус") {
		t.Fatal("stale focus reason still hides ESTOP")
	}
	if !u.arm.Disabled() || !u.allow.Disabled() {
		t.Fatal("ARM/manual look available despite known ESTOP")
	}
	if u.stop.Disabled() || u.estop.Disabled() {
		t.Fatal("fault state suppressed safety buttons")
	}
	if c.arms != 0 || c.allows != 0 {
		t.Fatal("fault presentation emitted an operator action")
	}
}

func TestInitialPadBeforeForegroundDoesNotReportRealWindowLoss(t *testing.T) {
	transport := &uiTransport{enabled: map[pb.Axis]bool{}}
	c := control.New(transport, config.Default())
	if err := c.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	await(t, func() bool { return c.Snapshot().Trusted })
	u := makeTestWindow(t, c)
	u.w.Canvas().Focus(u.pad) // OnStarted may precede the native Foreground event.
	u.present()
	if strings.Contains(u.reason.Text, "Окно потеряло фокус") {
		t.Fatal("initial unknown focus is presented as an actual window loss")
	}
	u.input.windowFocus(true)
	u.present()
	if !c.Snapshot().Focused || strings.Contains(u.reason.Text, "Окно потеряло фокус") {
		t.Fatal("stale initial focus reason remains after real Foreground")
	}
	if c.Snapshot().ManualAllowed || transport.count(pb.Action_ARM) != 0 || transport.count(pb.Action_ACQUIRE_LEASE) != 0 {
		t.Fatal("focus presentation enabled executive control")
	}
	u.input.windowFocus(false)
	u.present()
	if !strings.Contains(u.reason.Text, "Окно потеряло фокус") {
		t.Fatal("real window focus loss was suppressed")
	}
}

func TestActualARMButtonWithPadFocusLostDispatchesExactlyOnce(t *testing.T) {
	transport := &uiTransport{enabled: map[pb.Axis]bool{}}
	c := control.New(transport, config.Default())
	if err := c.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	await(t, func() bool { return c.Snapshot().Trusted })
	u := makeTestWindow(t, c)
	u.input.windowFocus(true)
	u.w.Canvas().Focus(u.pad)
	// Real mouse dispatch removes pad focus before Tapped. Exercise this with the
	// actual controller, not the recording-only UI stub or an unfocused Tap.
	u.w.Canvas().Focus(u.arm)
	if c.Snapshot().Focused {
		t.Fatal("test failed to remove the pad focus")
	}
	test.Tap(u.arm)
	await(t, func() bool { return transport.count(pb.Action_ARM) == 1 })
	if c.Snapshot().ManualAllowed || transport.count(pb.Action_ENABLE_AXIS) != 0 || transport.count(pb.Action_ACQUIRE_LEASE) != 0 || transport.count(pb.Action_SET_RATE) != 0 {
		t.Fatal("ARM click started manual motion")
	}
}

func TestOptionalScreenshot(t *testing.T) {
	path := os.Getenv("WASD_TEST_SCREENSHOT")
	if path == "" {
		t.Skip("optional screenshot destination not set")
	}
	c := focusRecorder()
	c.state.Reason = "SIMULATED · ручное управление выключено"
	u := makeTestWindow(t, c)
	u.w.Show()
	u.w.Content().Refresh()
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, u.w.Canvas().Capture()); err != nil {
		_ = file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
