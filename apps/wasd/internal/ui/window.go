// Package ui contains the native, application-local WASD interface.
package ui

import (
	"context"
	"fmt"
	"image/color"
	"math"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/go-gl/glfw/v3.4/glfw"
	pb "mount-service/gen/mount/v1"
	"wasd/internal/config"
	"wasd/internal/control"
)

type controller interface {
	KeyDown(control.Key, bool)
	KeyUp(control.Key)
	SetFocused(bool)
	SetTextEntry(bool)
	SetDialogOpen(bool)
	AllowManual(...pb.Axis)
	Arm()
	Disarm()
	Stop()
	StopFocus()
	StopAll()
	SetFocusRate(int64)
	SetFocusInversion(bool)
	FocusNudge(int64)
	FocusMoveTo(int64)
	FocusSetPosition(int64)
	FocusInvalidateReference()
	ConfigureFocus(string, uint32, uint32, uint32)
	Estop()
	SetTracking(bool)
	SetRates(int64, int64)
	SetInversion(bool, bool)
	Snapshot() control.State
	Close() error
}
type window struct {
	w                                       fyne.Window
	c                                       controller
	input                                   *input
	cfg                                     config.Config
	ctx                                     context.Context
	cancel                                  context.CancelFunc
	dispatch                                func(func())
	pending                                 atomic.Bool
	pad                                     *keyPad
	connection, reason, precision, tracking *widget.Label
	axisLabels                              map[pb.Axis]*widget.Label
	limits                                  map[pb.Axis]*widget.Label
	rates                                   map[pb.Axis]*safeEntry
	sliders                                 map[pb.Axis]*safeSlider
	axisChecks                              map[pb.Axis]*safeCheck
	arm, trackingOn, trackingOff, estop     *safeButton
	invertRA, invertDEC                     *safeCheck
	syncing, closing                        bool
	lastRevision                            uint64
	rendered                                bool
	popup                                   *widget.PopUp
	safetyRow                               *fyne.Container
	focus                                   *focusPanel
	allow, stop, stopFocus, stopAll         *padButton
	scroll                                  *container.Scroll
}

// NewWindow never starts the service or issues executive commands on creation.
func NewWindow(app fyne.App, c *control.Controller, cfg config.Config) fyne.Window {
	u := buildWindow(app, c, cfg, fyne.Do)
	app.Lifecycle().SetOnEnteredForeground(func() { u.input.windowFocus(true) })
	app.Lifecycle().SetOnExitedForeground(func() { u.input.windowFocus(false) })
	app.Lifecycle().SetOnStarted(func() {
		fyne.Do(func() {
			for key, code := range map[control.Key]glfw.Key{control.W: glfw.KeyW, control.A: glfw.KeyA, control.S: glfw.KeyS, control.D: glfw.KeyD, control.Key("Q"): glfw.KeyQ, control.Key("E"): glfw.KeyE, control.Plus: glfw.KeyEqual, control.Minus: glfw.KeyMinus} {
				scan := glfw.GetKeyScancode(code)
				if scan >= 0 {
					u.input.bindings[scan] = key
				}
			}
			u.w.Canvas().Focus(u.pad)
		})
	})
	go u.monitor()
	return u.w
}

func buildWindow(app fyne.App, c controller, cfg config.Config, dispatch func(func())) *window {
	ctx, cancel := context.WithCancel(context.Background())
	u := &window{w: app.NewWindow("EQ3 WASD"), c: c, cfg: cfg, ctx: ctx, cancel: cancel, dispatch: dispatch, axisLabels: map[pb.Axis]*widget.Label{}, limits: map[pb.Axis]*widget.Label{}, rates: map[pb.Axis]*safeEntry{}, sliders: map[pb.Axis]*safeSlider{}, axisChecks: map[pb.Axis]*safeCheck{}}
	u.input = newInput(c)
	u.connection = label("Mount Service: подключение…")
	u.reason = label("Ручное управление выключено")
	u.precision = label("Обычный режим")
	u.tracking = label("Ведение: UNKNOWN")
	u.pad = newKeyPad(u)
	u.arm = newButton(u.input, "ARM", func() { c.Arm() })
	disarm := newButton(u.input, "DISARM", c.Disarm)
	u.stop = newPadButton(u.input, "STOP MOUNT · Space", c.Stop)
	u.stopFocus = newPadButton(u.input, "STOP FOCUS", c.StopFocus)
	u.stopAll = newPadButton(u.input, "STOP ALL", c.StopAll)
	u.estop = newButton(u.input, "ESTOP", c.Estop)
	u.estop.Importance = widget.DangerImportance
	u.allow = newPadButton(u.input, "Разрешить управление", func() {
		axes := []pb.Axis{}
		for _, a := range []pb.Axis{pb.Axis_RA, pb.Axis_DEC} {
			if u.axisChecks[a].Checked {
				axes = append(axes, a)
			}
		}
		if len(axes) == 0 {
			u.reason.SetText("Выберите RA и/или DEC")
			return
		}
		u.w.Canvas().Focus(u.pad)
		c.AllowManual(axes...)
	})
	u.trackingOn = newButton(u.input, "Включить ведение", func() { c.SetTracking(true) })
	u.trackingOff = newButton(u.input, "Выключить ведение", func() { c.SetTracking(false) })
	axisBoxes := []fyne.CanvasObject{}
	for _, axis := range []pb.Axis{pb.Axis_RA, pb.Axis_DEC} {
		a := axis
		u.axisChecks[a] = newCheck(u.input, "Ручной "+a.String(), func(bool) {
			if u.allow != nil {
				u.updateAdmission(c.Snapshot())
			}
		})
		u.axisChecks[a].SetChecked(true)
		u.axisLabels[a] = label(a.String() + ": UNKNOWN")
		u.limits[a] = label("Предел: UNKNOWN · угловая скорость: UNKNOWN")
		entry := newEntry(u.input)
		u.rates[a] = entry
		value := cfg.RateRA
		if a == pb.Axis_DEC {
			value = cfg.RateDEC
		}
		entry.SetText(strconv.FormatInt(value, 10))
		apply := newButton(u.input, "Применить", func() { u.applyRates() })
		slider := newSlider(u.input)
		u.sliders[a] = slider
		slider.OnChanged = func(rate float64) {
			if u.syncing {
				return
			}
			state := c.Snapshot()
			ra, dec := state.RateRA, state.RateDEC
			if a == pb.Axis_RA {
				ra = int64(math.Round(rate))
			} else {
				dec = int64(math.Round(rate))
			}
			c.SetRates(ra, dec)
		}
		slider.wheel = func(delta float32) {
			state := c.Snapshot()
			rate := state.RateRA
			if a == pb.Axis_DEC {
				rate = state.RateDEC
			}
			factor := cfg.SpeedStep
			if delta < 0 {
				factor = 1 / factor
			}
			next := int64(math.Round(float64(rate) * factor))
			maximum := state.Axes[a].MaxRateMhz
			if maximum <= 0 {
				return
			}
			if next < 1 {
				next = 1
			}
			if next > maximum {
				next = maximum
			}
			ra, dec := state.RateRA, state.RateDEC
			if a == pb.Axis_RA {
				ra = next
			} else {
				dec = next
			}
			c.SetRates(ra, dec)
		}
		axisBoxes = append(axisBoxes, container.NewVBox(u.axisChecks[a], u.axisLabels[a], widget.NewLabel("Скорость STEP мГц"), container.NewBorder(nil, nil, nil, apply, entry), slider, u.limits[a]))
	}
	u.invertRA = newCheck(u.input, "Инверсия RA", func(value bool) {
		if !u.syncing {
			c.SetInversion(value, u.invertDEC.Checked)
		}
	})
	u.invertDEC = newCheck(u.input, "Инверсия DEC", func(value bool) {
		if !u.syncing {
			c.SetInversion(u.invertRA.Checked, value)
		}
	})
	u.syncing = true
	u.invertRA.SetChecked(cfg.InvertRA)
	u.invertDEC.SetChecked(cfg.InvertDEC)
	u.syncing = false
	help := newButton(u.input, "Клавиши и безопасность", u.showHelp)
	focusCompact, focusSettings := u.buildFocus()
	u.pad.content.Add(focusCompact)
	u.safetyRow = container.NewGridWithColumns(3, u.arm, disarm, u.estop, u.stop, u.stopFocus, u.stopAll)
	content := container.NewVBox(u.connection, u.reason,
		u.precision, u.allow, u.pad.content,
		container.NewGridWithColumns(2, axisBoxes...),
		container.NewGridWithColumns(2, u.invertRA, u.invertDEC), widget.NewSeparator(), u.tracking,
		container.NewGridWithColumns(2, u.trackingOn, u.trackingOff), focusSettings, help)
	u.scroll = container.NewVScroll(content)
	u.pad.content = container.NewBorder(u.safetyRow, nil, nil, nil, u.scroll)
	u.w.SetContent(u.pad)
	u.w.Resize(fyne.NewSize(cfg.Width, cfg.Height))
	u.w.SetCloseIntercept(u.close)
	u.w.SetOnClosed(func() { u.cancel(); go func() { _ = c.Close() }() })
	u.present()
	return u
}
func label(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.Wrapping = fyne.TextWrapWord
	return l
}
func setEnabled(widget fyne.Disableable, value bool) {
	if value {
		widget.Enable()
	} else {
		widget.Disable()
	}
}
func (u *window) applyRates() {
	ra, err := strconv.ParseInt(u.rates[pb.Axis_RA].Text, 10, 64)
	if err != nil || ra <= 0 {
		u.reason.SetText("RA: требуется положительная целая скорость STEP мГц")
		return
	}
	dec, err := strconv.ParseInt(u.rates[pb.Axis_DEC].Text, 10, 64)
	if err != nil || dec <= 0 {
		u.reason.SetText("DEC: требуется положительная целая скорость STEP мГц")
		return
	}
	u.c.SetRates(ra, dec)
}
func (u *window) showHelp() {
	if u.popup != nil {
		return
	}
	// This explicit guard must happen BEFORE Show: Fyne modal overlays do not
	// guarantee the original pad receives FocusLost.
	u.c.SetDialogOpen(true)
	closeHelp := newButton(u.input, "Закрыть", func() { u.popup.Hide(); u.popup = nil; u.c.SetDialogOpen(false); u.w.Canvas().Focus(u.pad) })
	stop := newButton(u.input, "STOP", u.c.Stop)
	estop := newButton(u.input, "ESTOP", u.c.Estop)
	estop.Importance = widget.DangerImportance
	u.popup = widget.NewModalPopUp(container.NewVBox(label("W/S: DEC · A/D: RA · Shift: точно · +/−: скорость\nQ/E: FOCUS · Space: STOP только RA/DEC · Escape: выход\nПосле потери фокуса отпустите/нажмите клавиши заново и явно разрешите управление.\nПозиции программные; фактическое движение не измеряется."), container.NewGridWithColumns(2, stop, estop), closeHelp), u.w.Canvas())
	u.popup.Show()
	u.w.Canvas().Focus(closeHelp)
}
func (u *window) close() {
	if u.closing {
		return
	}
	u.closing = true
	u.cancel()
	u.input.windowFocus(false)
	go func() { _ = u.c.Close(); u.dispatch(func() { u.w.SetCloseIntercept(nil); u.w.Close() }) }()
}
func (u *window) monitor() {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-u.ctx.Done():
			return
		case <-ticker.C:
			if u.pending.CompareAndSwap(false, true) {
				u.dispatch(func() {
					defer u.pending.Store(false)
					if u.ctx.Err() == nil {
						u.present()
					}
				})
			}
		}
	}
}
func (u *window) present() {
	s := u.c.Snapshot()
	if s.CloseRequested {
		u.close()
		return
	}
	if u.rendered && s.Revision == u.lastRevision {
		return
	}
	u.rendered = true
	u.lastRevision = s.Revision
	mode := "UNKNOWN"
	if s.Connected {
		mode = "PHYSICAL"
		if s.Simulated {
			mode = "SIMULATED"
		}
	}
	mount, arduino, arm, fault := "нет", "UNKNOWN", "UNKNOWN", "UNKNOWN"
	if s.Connected {
		mount = "есть"
	}
	if s.Service != nil {
		arduino = fmt.Sprintf("linked=%v · %s", s.Service.Linked, s.Service.LinkState)
		arm = fmt.Sprint(s.Service.Armed)
		fault = s.Service.Fault
		if fault == "" {
			fault = "NONE"
		}
	}
	u.connection.SetText(fmt.Sprintf("%s · Mount Service: %s · Arduino: %s · ARM: %s · FAULT: %s", mode, mount, arduino, arm, fault))
	u.reason.SetText(u.statusReason(s))
	precision := "Обычный режим"
	if s.Precision {
		precision = "Точное наведение · Shift"
	}
	u.precision.SetText(fmt.Sprintf("%s · manual=%v", precision, s.ManualAllowed))
	u.updateAdmission(s)
	setEnabled(u.trackingOn, s.Trusted && s.Service != nil && s.Service.Armed)
	setEnabled(u.trackingOff, s.Connected)
	// STOP/ESTOP remain available regardless of trust, ARM or manual allow.
	u.stop.Enable()
	u.estop.Enable()
	u.stopFocus.Enable()
	u.stopAll.Enable()
	u.syncing = true
	defer func() { u.syncing = false }()
	u.invertRA.SetChecked(s.InvertRA)
	u.invertDEC.SetChecked(s.InvertDEC)
	for _, a := range []pb.Axis{pb.Axis_RA, pb.Axis_DEC} {
		view := s.Axes[a]
		state := view.State
		lease := "нет"
		if view.Lease != nil {
			lease = "активна"
		}
		if view.Acquiring {
			lease = "запрашивается"
		}
		if view.Releasing {
			lease = "освобождается"
		}
		text := fmt.Sprintf("%s · lease: %s · запрос %d мГц", a, lease, view.DesiredMhz)
		if state == nil {
			text += "\nПозиция / ENABLE / скорости: UNKNOWN"
		} else {
			text += fmt.Sprintf("\nПозиция %d STEP · ENABLE=%v · %s\nbase=%d correction=%d rate=%d мГц · stale=%v", state.PositionSteps, state.Enabled, state.Mode, state.BaseMhz, state.CorrectionMhz, state.RateMhz, state.Stale)
		}
		u.axisLabels[a].SetText(text)
		rate := s.RateRA
		if a == pb.Axis_DEC {
			rate = s.RateDEC
		}
		if u.w.Canvas().Focused() != u.rates[a] {
			u.rates[a].SetText(strconv.FormatInt(rate, 10))
		}
		if view.MaxRateMhz <= 0 {
			u.sliders[a].Disable()
			u.limits[a].SetText("Предел: UNKNOWN · угловая скорость: UNKNOWN")
		} else {
			u.sliders[a].Min = 1
			u.sliders[a].Max = float64(view.MaxRateMhz)
			u.sliders[a].SetValue(float64(rate))
			setEnabled(u.sliders[a], s.Trusted)
			angular := "UNKNOWN"
			if view.StepsPerDegree > 0 {
				angular = fmt.Sprintf("%.3f″/с (расчёт)", float64(rate)/1000/view.StepsPerDegree*3600)
			}
			u.limits[a].SetText(fmt.Sprintf("Предел %d мГц · %s", view.MaxRateMhz, angular))
		}
	}
	if s.Service != nil && s.Service.Tracking != nil {
		t := s.Service.Tracking
		u.tracking.SetText(fmt.Sprintf("Ведение: intent=%v · manual pause=%v · target accepted=%v · reached=%v", t.Intent, t.PausedByManual, t.TargetRateAccepted, t.TargetRateReached))
	} else {
		u.tracking.SetText("Ведение: UNKNOWN")
	}
	u.presentFocus(s)
	u.pad.update(s)
}

func (u *window) updateAdmission(s control.State) {
	if u.arm == nil || u.allow == nil {
		return
	}
	healthy := s.Service != nil && (s.Service.Fault == "" || strings.EqualFold(s.Service.Fault, "NONE"))
	setEnabled(u.arm, s.Connected && s.Trusted && healthy)
	ready := s.Trusted && !s.Preparing && s.Service != nil && s.Service.Armed
	selected := false
	for axis, check := range u.axisChecks {
		if check.Checked {
			selected = true
			view := s.Axes[axis]
			if view.MaxRateMhz <= 0 || view.State == nil || view.State.Stale {
				ready = false
			}
		}
	}
	setEnabled(u.allow, ready && selected)
}

func (u *window) statusReason(s control.State) string {
	if s.Service != nil && s.Service.Fault != "" && !strings.EqualFold(s.Service.Fault, "NONE") {
		return fmt.Sprintf("Ошибка контроллера: %s. ARM и ручное управление заблокированы; сначала требуется явное устранение/очистка ошибки через Mount Service.", s.Service.Fault)
	}
	// This controller reason may have been produced by initial pad focus BEFORE
	// the first native Foreground callback, or by moving focus to an in-app button.
	// Neither means that the operating-system window has actually lost focus.
	if strings.HasPrefix(s.Reason, "Окно потеряло фокус") {
		if s.Connected && s.Service != nil && s.Service.LastError != "" {
			return "Mount Service: " + s.Service.LastError
		}
		if u.input.seenWindowFocus && !u.input.windowFocused {
			return s.Reason
		}
		if !s.Connected {
			return "Ожидается подключение к Mount Service; ручное управление выключено"
		}
		if !s.Trusted {
			return "Нет свежего подтверждённого состояния контроллера; ручное управление заблокировано"
		}
		if s.DialogOpen {
			return "Открыт диалог; ручное управление выключено"
		}
		if s.TextEntry {
			return "Ввод текста; ручное управление выключено"
		}
		if s.Service != nil && !s.Service.Armed {
			return "ARM не выдан. Выполните ARM, затем явно разрешите ручное управление"
		}
		return "Ручное управление выключено; нажмите «Разрешить управление» для нового ввода"
	}
	return s.Reason
}

type keyPad struct {
	widget.BaseWidget
	owner   *window
	chips   map[control.Key]*canvas.Rectangle
	caption *widget.Label
	content *fyne.Container
}

func newKeyPad(u *window) *keyPad {
	p := &keyPad{owner: u, chips: map[control.Key]*canvas.Rectangle{}, caption: label("Щёлкните здесь для ввода WASD + Q/E")}
	objects := []fyne.CanvasObject{}
	for _, key := range []control.Key{control.W, control.A, control.S, control.D, control.Key("Q"), control.Key("E")} {
		rectangle := canvas.NewRectangle(color.NRGBA{R: 48, G: 52, B: 58, A: 255})
		rectangle.SetMinSize(fyne.NewSize(48, 38))
		p.chips[key] = rectangle
		text := canvas.NewText(string(key), color.White)
		text.Alignment = fyne.TextAlignCenter
		objects = append(objects, container.NewStack(rectangle, container.NewCenter(text)))
	}
	p.content = container.NewVBox(p.caption, container.NewGridWithColumns(6, objects...))
	p.ExtendBaseWidget(p)
	return p
}
func (p *keyPad) CreateRenderer() fyne.WidgetRenderer { return widget.NewSimpleRenderer(p.content) }
func (p *keyPad) FocusGained()                        { p.owner.input.padFocus(true) }
func (p *keyPad) FocusLost()                          { p.owner.input.padFocus(false) }
func (p *keyPad) TypedRune(rune)                      {}
func (p *keyPad) TypedKey(*fyne.KeyEvent)             {}
func (p *keyPad) KeyDown(e *fyne.KeyEvent)            { p.owner.input.press(e, true) }
func (p *keyPad) KeyUp(e *fyne.KeyEvent)              { p.owner.input.release(e, true) }
func (p *keyPad) Tapped(*fyne.PointEvent)             { p.owner.w.Canvas().Focus(p) }
func (p *keyPad) update(s control.State) {
	for key, rectangle := range p.chips {
		fill := color.NRGBA{R: 48, G: 52, B: 58, A: 255}
		if s.Pressed[key] {
			fill = color.NRGBA{R: 35, G: 130, B: 85, A: 255}
		}
		blocked := s.Blocked[key]
		for scan, k := range p.owner.input.bindings {
			if k == key && p.owner.input.quarantine[scan] {
				blocked = true
			}
		}
		if blocked {
			fill = color.NRGBA{R: 155, G: 105, B: 25, A: 255}
		}
		rectangle.FillColor = fill
		rectangle.Refresh()
	}
	p.caption.SetText("W/S DEC · A/D RA · Q/E FOCUS · Space STOP MOUNT · жёлтый: отпустите/нажмите заново")
}
