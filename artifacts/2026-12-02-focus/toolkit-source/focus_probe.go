//go:build focusprobe

package ui

import (
	"encoding/json"
	"fyne.io/fyne/v2"
	"github.com/go-gl/glfw/v3.4/glfw"
	"io"
	pb "mount-service/gen/mount/v1"
	"sync"
	"time"
	"wasd/internal/config"
	"wasd/internal/control"
)

// RunFocusProbe is test-only: no client, socket or hardware transport is created.
func RunFocusProbe(a fyne.App, out io.Writer) {
	r := &focusProbe{out: out, state: control.State{Connected: true, Trusted: true, Simulated: true, FocusAvailable: true, ManualAllowed: true, RateFocus: 100000, RateRA: 100000, RateDEC: 50000, Pressed: map[control.Key]bool{}, Blocked: map[control.Key]bool{}, Axes: map[pb.Axis]control.AxisView{}, Service: &pb.StatusResponse{Armed: true, Linked: true, LinkState: "READY"}}}
	for _, axis := range []pb.Axis{pb.Axis_RA, pb.Axis_DEC, pb.Axis_FOCUS} {
		r.state.Axes[axis] = control.AxisView{Prepared: true, MaxRateMhz: 200000, State: &pb.AxisState{Axis: axis, Enabled: true, Mode: "IDLE", Ready: true, HoldMode: "AUTO_OFF", AutoOffDelayMs: 500, SettleMs: 20, MaxFiniteSteps: 20}}
	}
	u := buildWindow(a, r, config.Default(), fyne.Do)
	u.w.SetTitle("WASD FOCUS synthetic probe")
	u.w.Resize(fyne.NewSize(1100, 1000))
	a.Lifecycle().SetOnEnteredForeground(func() { u.input.windowFocus(true) })
	a.Lifecycle().SetOnExitedForeground(func() { u.input.windowFocus(false) })
	a.Lifecycle().SetOnStarted(func() {
		fyne.Do(func() {
			for k, g := range map[control.Key]glfw.Key{control.W: glfw.KeyW, control.A: glfw.KeyA, control.S: glfw.KeyS, control.D: glfw.KeyD, control.Key("Q"): glfw.KeyQ, control.Key("E"): glfw.KeyE} {
				u.input.bindings[glfw.GetKeyScancode(g)] = k
			}
			u.w.Canvas().Focus(u.pad)
			go func() {
				time.Sleep(400 * time.Millisecond)
				fyne.Do(func() {
					points := map[string]fyne.Position{}
					for name, o := range map[string]fyne.CanvasObject{"mount": u.stop, "focus": u.stopFocus, "all": u.stopAll, "finite": u.focus.finite[10], "allow": u.allow, "allowfocus": u.focus.allow, "entry": u.rates[pb.Axis_RA]} {
						p := a.Driver().AbsolutePositionForObject(o)
						points[name] = p.Add(fyne.NewPos(o.Size().Width/2, o.Size().Height/2))
					}
					r.mu.Lock()
					_ = json.NewEncoder(out).Encode(map[string]any{"kind": "ready", "points": points, "bindings": u.input.bindings})
					r.mu.Unlock()
				})
			}()
		})
	})
	go u.monitor()
	go func() { time.Sleep(25 * time.Second); fyne.Do(a.Quit) }()
	u.w.ShowAndRun()
}

type focusProbe struct {
	mu    sync.Mutex
	state control.State
	out   io.Writer
}

func (r *focusProbe) emit(kind string) {
	r.state.Revision++
	_ = json.NewEncoder(r.out).Encode(map[string]any{"kind": kind, "pressed": r.state.Pressed, "focused": r.state.Focused, "manual": r.state.ManualAllowed})
}
func (r *focusProbe) KeyDown(k control.Key, repeat bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !repeat {
		r.state.Pressed[k] = true
	}
	if k == control.Space {
		r.stop([]control.Key{control.W, control.A, control.S, control.D})
	}
	r.emit("down:" + string(k))
}
func (r *focusProbe) KeyUp(k control.Key) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.state.Pressed, k)
	r.emit("up:" + string(k))
}
func (r *focusProbe) SetFocused(v bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.state.Focused = v
	if !v {
		r.state.ManualAllowed = false
		r.state.Pressed = map[control.Key]bool{}
	}
	r.emit("focus")
}
func (r *focusProbe) SetTextEntry(v bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.state.TextEntry = v
	if v {
		r.state.Pressed = map[control.Key]bool{}
		r.state.ManualAllowed = false
	}
	r.emit("text")
}
func (r *focusProbe) SetDialogOpen(v bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.state.DialogOpen = v
	if v {
		r.state.ManualAllowed = false
		r.state.Pressed = map[control.Key]bool{}
	}
	r.emit("dialog")
}
func (r *focusProbe) AllowManual(...pb.Axis) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.state.ManualAllowed = true
	r.emit("allow")
}
func (r *focusProbe) Arm()    {}
func (r *focusProbe) Disarm() {}
func (r *focusProbe) stop(keys []control.Key) {
	for _, k := range keys {
		delete(r.state.Pressed, k)
	}
}
func (r *focusProbe) Stop() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stop([]control.Key{control.W, control.A, control.S, control.D})
	r.emit("stopmount")
}
func (r *focusProbe) StopFocus() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stop([]control.Key{control.Key("Q"), control.Key("E")})
	r.emit("stopfocus")
}
func (r *focusProbe) StopAll() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.state.Pressed = map[control.Key]bool{}
	r.emit("stopall")
}
func (r *focusProbe) Estop()                                        { r.StopAll() }
func (r *focusProbe) SetTracking(bool)                              {}
func (r *focusProbe) SetRates(int64, int64)                         {}
func (r *focusProbe) SetInversion(bool, bool)                       {}
func (r *focusProbe) SetFocusRate(int64)                            {}
func (r *focusProbe) SetFocusInversion(bool)                        {}
func (r *focusProbe) FocusNudge(int64)                              { r.mu.Lock(); defer r.mu.Unlock(); r.emit("finite") }
func (r *focusProbe) FocusMoveTo(int64)                             {}
func (r *focusProbe) FocusSetPosition(int64)                        {}
func (r *focusProbe) FocusInvalidateReference()                     {}
func (r *focusProbe) ConfigureFocus(string, uint32, uint32, uint32) {}
func (r *focusProbe) Snapshot() control.State {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := r.state
	s.Pressed = map[control.Key]bool{}
	for k, v := range r.state.Pressed {
		s.Pressed[k] = v
	}
	return s
}
func (r *focusProbe) Close() error { return nil }
