package ui

import (
	"context"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	pb "mount-service/gen/mount/v1"
	"strings"
	"testing"
	"wasd/internal/config"
	"wasd/internal/control"
)

func focusRecorder() *recordingController {
	r := recorder()
	r.state.FocusAvailable = true
	r.state.RateFocus = 100000
	r.state.Axes[pb.Axis_FOCUS] = control.AxisView{Prepared: true, MaxRateMhz: 200000, State: &pb.AxisState{Axis: pb.Axis_FOCUS, Enabled: true, Mode: "IDLE", Energized: false, Ready: true, HoldMode: "AUTO_OFF", AutoOffDelayMs: 500, SettleMs: 20, MaxFiniteSteps: 20}}
	return r
}
func TestFocusAvailabilityBoundsAndExplicitConfig(t *testing.T) {
	r := recorder()
	u := makeTestWindow(t, r)
	if !u.focus.allow.Disabled() || !u.focus.finite[1].Disabled() || u.allow.Disabled() {
		t.Fatal("legacy focus=0 must disable only FOCUS")
	}
	r.state = focusRecorder().state
	r.state.Revision++
	u.present()
	if u.focus.finite[10].Disabled() || !u.focus.finite[100].Disabled() || !u.focus.moveTo.Disabled() {
		t.Fatal("default bound20/reference admission wrong")
	}
	test.Tap(u.focus.finite[100])
	if len(r.nudges) != 0 {
		t.Fatal("disabled100 dispatched")
	}
	v := r.state.Axes[pb.Axis_FOCUS]
	v.State.MaxFiniteSteps = 100
	v.State.PositionReferenced = true
	r.state.Axes[pb.Axis_FOCUS] = v
	r.state.Revision++
	u.present()
	if u.focus.finite[100].Disabled() || u.focus.moveTo.Disabled() {
		t.Fatal("confirmed bound/reference not reflected")
	}
	v.FinitePending = true
	r.state.Axes[pb.Axis_FOCUS] = v
	r.state.Revision++
	u.present()
	if !u.focus.finite[1].Disabled() || !u.focus.setPosition.Disabled() {
		t.Fatal("pending finite allows queued/manual position action")
	}
	v.FinitePending = false
	r.state.Axes[pb.Axis_FOCUS] = v
	r.state.Service.Armed = false
	r.state.Revision++
	u.present()
	u.focus.hold.SetSelected("HOLD")
	u.focus.bound.SetText("100")
	if r.configs != 0 || !u.focus.applyConfig.Disabled() {
		t.Fatal("desired edits auto-applied or authorization omitted")
	}
	u.focus.authorize.SetChecked(true)
	test.Tap(u.focus.applyConfig)
	if r.configs != 1 || u.focus.authorize.Checked || !strings.Contains(u.focus.actual.Text, "AUTO_OFF") {
		t.Fatal("explicit config/readback separation violated")
	}
	if r.references != 0 {
		t.Fatal("UI created software reference automatically")
	}
}
func TestQEPhysicalKeysAndLossQuarantine(t *testing.T) {
	r := focusRecorder()
	u := makeTestWindow(t, r)
	u.input.windowFocus(true)
	u.w.Canvas().Focus(u.pad)
	q := key(fyne.KeyUnknown, 24)
	e := key(fyne.KeyUnknown, 26)
	u.pad.KeyDown(q)
	u.pad.KeyDown(e)
	if !r.state.Pressed[control.Key("Q")] || !r.state.Pressed[control.Key("E")] {
		t.Fatal("physical Q/E did not share dispatcher")
	}
	u.input.windowFocus(false)
	u.pad.KeyUp(q)
	u.input.windowFocus(true)
	n := len(r.keys)
	u.pad.KeyDown(q)
	if len(r.keys) != n {
		t.Fatal("synthesized release cleared held Q quarantine")
	}
	u.pad.KeyUp(q)
	u.pad.KeyDown(q)
	if len(r.keys) != n+1 {
		t.Fatal("fresh Q release/press failed")
	}
}
func TestScopedButtonsRetainCommonPadAndIndependentChannels(t *testing.T) {
	transport := &uiTransport{focus: true, enabled: map[pb.Axis]bool{}}
	c := control.New(transport, config.Default())
	if err := c.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	await(t, func() bool { return c.Snapshot().Trusted && c.Snapshot().FocusAvailable })
	u := makeTestWindow(t, c)
	u.w.Show()
	u.w.Resize(fyne.NewSize(1100, 1000))
	u.w.Content().Refresh()
	u.input.windowFocus(true)
	u.w.Canvas().Focus(u.pad)
	c.AllowManual(pb.Axis_RA, pb.Axis_DEC, pb.Axis_FOCUS)
	await(t, func() bool { s := c.Snapshot(); return s.Axes[pb.Axis_FOCUS].Prepared && s.Axes[pb.Axis_RA].Prepared })
	u.present()
	u.pad.KeyDown(key(fyne.KeyUnknown, 40))
	u.pad.KeyDown(key(fyne.KeyUnknown, 24))
	await(t, func() bool {
		s := c.Snapshot()
		return s.Axes[pb.Axis_RA].DesiredMhz != 0 && s.Axes[pb.Axis_FOCUS].DesiredMhz != 0
	})
	// The native driver preserves a focused widget when it contains the pointer.
	// Common root pad is therefore required for fixed scoped stop and finite rows;
	// actual GLFW hit-test dispatch is also checked by the Xvfb toolkit probe.
	for _, button := range []fyne.CanvasObject{u.stop, u.stopFocus, u.focus.finite[10]} {
		pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(button)
		if pos.X < 0 || pos.Y < 0 || pos.X+button.Size().Width > u.pad.Size().Width+fyne.CurrentApp().Driver().AbsolutePositionForObject(u.pad).X || pos.Y+button.Size().Height > u.pad.Size().Height+fyne.CurrentApp().Driver().AbsolutePositionForObject(u.pad).Y {
			t.Fatalf("scoped pointer control %T outside focused root pad: pos=%v size=%v pad=%v", button, pos, button.Size(), u.pad.Size())
		}
	}
	u.stop.Tapped(&fyne.PointEvent{}) // native pre-Tapped route retains the root pad under this pointer
	if u.w.Canvas().Focused() != u.pad || c.Snapshot().Axes[pb.Axis_FOCUS].DesiredMhz == 0 {
		t.Fatal("STOP MOUNT click cancelled independent Q")
	}
	u.pad.KeyUp(key(fyne.KeyUnknown, 24))
	u.pad.KeyUp(key(fyne.KeyUnknown, 40))
	c.AllowManual(pb.Axis_RA)
	await(t, func() bool { return c.Snapshot().Axes[pb.Axis_RA].Prepared })
	u.pad.KeyDown(key(fyne.KeyUnknown, 40))
	await(t, func() bool { return c.Snapshot().Axes[pb.Axis_RA].DesiredMhz != 0 })
	u.stopFocus.Tapped(&fyne.PointEvent{})
	if u.w.Canvas().Focused() != u.pad || c.Snapshot().Axes[pb.Axis_RA].DesiredMhz == 0 {
		t.Fatal("STOP FOCUS click cancelled independent D")
	}
	c.AllowManual(pb.Axis_FOCUS)
	await(t, func() bool { return c.Snapshot().Axes[pb.Axis_FOCUS].Prepared })
	u.present()
	u.focus.finite[10].Tapped(&fyne.PointEvent{})
	await(t, func() bool { return transport.count(pb.Action_MOVE_RELATIVE) > 0 })
	if c.Snapshot().Axes[pb.Axis_RA].DesiredMhz == 0 || u.w.Canvas().Focused() != u.pad {
		t.Fatal("finite focus click cancelled held D")
	}
	u.w.Canvas().Focus(u.focus.rate)
	await(t, func() bool { return !c.Snapshot().ManualAllowed })
	if c.Snapshot().Axes[pb.Axis_RA].DesiredMhz != 0 {
		t.Fatal("text entry did not suspend all owned manual input")
	}
}

func TestFocusConfigChoiceExplicitlySuspendsAndPreservesSpaceSafety(t *testing.T) {
	r := focusRecorder()
	r.state.ManualAllowed = true
	u := makeTestWindow(t, r)
	u.input.windowFocus(true)
	u.w.Canvas().Focus(u.pad)
	u.focus.hold.Tapped(&fyne.PointEvent{})
	if !r.state.DialogOpen || r.state.ManualAllowed || u.popup == nil {
		t.Fatal("hold choice appeared without manual suspension")
	}
	choice := u.w.Canvas().Focused().(*safeButton)
	space := key(fyne.KeySpace, 65)
	choice.KeyDown(space)
	choice.TypedKey(space)
	choice.TypedRune(' ')
	choice.KeyUp(space)
	if r.stops != 1 || u.popup == nil || r.configs != 0 {
		t.Fatal("configuration menu swallowed Space or applied settings")
	}
	test.Tap(choice)
	if r.state.DialogOpen || r.state.ManualAllowed || r.configs != 0 || u.popup != nil {
		t.Fatal("hold choice resumed motion/applied hardware config")
	}
}
