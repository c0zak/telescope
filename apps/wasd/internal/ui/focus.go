package ui

import (
	"fmt"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	pb "mount-service/gen/mount/v1"
	"wasd/internal/control"
)

// padButton is inside the keyPad renderer. A pointer tap there retains the pad
// under the pointer in Fyne's hit test. Unlike Button.Tapped it never clears
// canvas focus. It is a finite action, never a mouse-down motion command.
type padButton struct{ safeButton }

func newPadButton(i *input, text string, tap func()) *padButton {
	b := &padButton{}
	b.input = i
	b.Text = text
	b.OnTapped = tap
	b.ExtendBaseWidget(b)
	return b
}
func (b *padButton) Tapped(*fyne.PointEvent) {
	if !b.Disabled() && b.OnTapped != nil {
		b.OnTapped()
	}
}

// padCheck changes only a client preference without stealing the shared input focus.
type padCheck struct{ safeCheck }

func newPadCheck(i *input, text string, changed func(bool)) *padCheck {
	c := &padCheck{}
	c.input = i
	c.Text = text
	c.OnChanged = changed
	c.ExtendBaseWidget(c)
	return c
}
func (c *padCheck) Tapped(*fyne.PointEvent) {
	if !c.Disabled() {
		c.SetChecked(!c.Checked)
	}
}

type focusPanel struct {
	status, actual                                  *widget.Label
	allow                                           *padButton
	finite                                          map[int64]*padButton
	rate, position, offDelay, settle, bound         *safeEntry
	invert                                          *padCheck
	authorize                                       *safeCheck
	hold                                            *safeSelect
	applyRate, setPosition, invalidate, applyConfig *safeButton
	moveTo                                          *padButton
}

// safeSelect guards the popup explicitly. A configuration dropdown is a dialog
// interaction, not a way to retain or restore manual motion permission.
type safeSelect struct {
	widget.Select
	input *input
	show  func()
}

func newSelect(i *input, options []string) *safeSelect {
	s := &safeSelect{input: i}
	s.Options = options
	s.PlaceHolder = "Выберите режим"
	s.ExtendBaseWidget(s)
	return s
}
func (s *safeSelect) Tapped(e *fyne.PointEvent) {
	if s.Disabled() {
		return
	}
	s.input.suspend(false)
	if s.show != nil {
		s.show()
	}
}
func (s *safeSelect) FocusGained()             { s.input.suspend(false); s.Select.FocusGained() }
func (s *safeSelect) KeyDown(e *fyne.KeyEvent) { s.input.press(e, false) }
func (s *safeSelect) KeyUp(e *fyne.KeyEvent)   { s.input.release(e, false) }
func (s *safeSelect) TypedKey(e *fyne.KeyEvent) {
	if !safety(e) {
		if e.Name == fyne.KeyReturn && s.show != nil {
			s.show()
		}
	}
}

func (u *window) buildFocus() (fyne.CanvasObject, fyne.CanvasObject) {
	p := &focusPanel{status: label("FOCUS: UNKNOWN"), actual: label("Фактические настройки: UNKNOWN"), finite: map[int64]*padButton{}}
	u.focus = p
	p.allow = newPadButton(u.input, "Разрешить FOCUS", func() { u.w.Canvas().Focus(u.pad); u.c.AllowManual(pb.Axis_FOCUS) })
	buttons := []fyne.CanvasObject{p.allow}
	for _, delta := range []int64{-100, -10, -1, 1, 10, 100} {
		n := delta
		b := newPadButton(u.input, fmt.Sprintf("%+d", n), func() { u.c.FocusNudge(n) })
		p.finite[n] = b
		buttons = append(buttons, b)
	}
	compact := container.NewVBox(widget.NewSeparator(), p.status, container.NewGridWithColumns(3, buttons...), label("Q/E: непрерывно · Shift: точно · кнопки: конечные полушаги"))
	p.rate = newEntry(u.input)
	p.rate.SetText(strconv.FormatInt(u.cfg.RateFocus, 10))
	p.applyRate = newButton(u.input, "Применить скорость", func() {
		n, e := strconv.ParseInt(p.rate.Text, 10, 64)
		if e != nil || n <= 0 {
			u.reason.SetText("FOCUS: требуется положительная скорость полушагов, мГц")
			return
		}
		u.c.SetFocusRate(n)
	})
	p.invert = newPadCheck(u.input, "Инверсия Q/E", func(v bool) {
		if !u.syncing {
			u.c.SetFocusInversion(v)
		}
	})
	p.position = newEntry(u.input)
	p.position.SetText("0")
	readPosition := func(fn func(int64)) {
		n, e := strconv.ParseInt(p.position.Text, 10, 64)
		if e != nil {
			u.reason.SetText("FOCUS: требуется целое signed64 значение полушагов")
			return
		}
		fn(n)
	}
	p.setPosition = newButton(u.input, "Задать координату", func() { readPosition(u.c.FocusSetPosition) })
	p.moveTo = newPadButton(u.input, "MOVE TO", func() { readPosition(u.c.FocusMoveTo) })
	p.invalidate = newButton(u.input, "Сбросить привязку", u.c.FocusInvalidateReference)
	p.hold = newSelect(u.input, []string{"AUTO_OFF", "HOLD"})
	p.hold.SetSelected("AUTO_OFF")
	p.hold.show = u.showFocusHold
	p.offDelay = newEntry(u.input)
	p.offDelay.SetText("500")
	p.settle = newEntry(u.input)
	p.settle.SetText("20")
	p.bound = newEntry(u.input)
	p.bound.SetText("20")
	p.authorize = newCheck(u.input, "Разрешаю изменение настроек FOCUS", func(bool) {
		if !u.syncing {
			u.updateFocusAdmission(u.c.Snapshot())
		}
	})
	p.applyConfig = newButton(u.input, "Применить настройки FOCUS", func() {
		if !p.authorize.Checked {
			return
		}
		values := []uint32{}
		for _, e := range []*safeEntry{p.offDelay, p.settle, p.bound} {
			n, err := strconv.ParseUint(e.Text, 10, 32)
			if err != nil {
				u.reason.SetText("FOCUS: задержки/предел должны быть uint32")
				return
			}
			values = append(values, uint32(n))
		}
		if values[2] == 0 {
			u.reason.SetText("FOCUS: предел конечного перемещения должен быть положительным")
			return
		}
		u.c.ConfigureFocus(p.hold.Selected, values[0], values[1], values[2])
		p.authorize.SetChecked(false)
	})
	settings := container.NewVBox(widget.NewSeparator(), label("FOCUS · настройки (желаемые → явное применение)"), container.NewBorder(nil, nil, label("Скорость, полушаги мГц"), p.applyRate, p.rate), p.invert,
		label("Условная software координата, полушаги; механическое положение не измеряется. После ввода заново разрешите FOCUS для MOVE_TO."), p.position, container.NewGridWithColumns(3, p.setPosition, p.moveTo, p.invalidate), p.actual,
		p.hold, label("Auto-off задержка, мс"), p.offDelay, label("Восстановление фазы/readiness, мс"), p.settle, label("Предел одного конечного перемещения, полушаги"), p.bound, label("Применение настроек требует DISARM и неподвижного FOCUS"), p.authorize, p.applyConfig)
	return compact, settings
}

func (u *window) updateFocusAdmission(s control.State) {
	p := u.focus
	if p == nil {
		return
	}
	v := s.Axes[pb.Axis_FOCUS]
	available := s.FocusAvailable
	healthy := s.Service != nil && (s.Service.Fault == "" || strings.EqualFold(s.Service.Fault, "NONE"))
	ready := available && s.Trusted && healthy && v.State != nil && !v.State.Stale
	armed := ready && s.Service.Armed
	idle := ready && v.State.RateMhz == 0 && strings.EqualFold(v.State.Mode, "IDLE") && !v.Acquiring && !v.Releasing && !v.Finite && !v.FinitePending && v.DesiredMhz == 0
	setEnabled(p.allow, armed && v.MaxRateMhz > 0 && !s.Preparing)
	for delta, b := range p.finite {
		n := delta
		if n < 0 {
			n = -n
		}
		setEnabled(b, armed && v.Prepared && idle && uint64(n) <= uint64(v.State.GetMaxFiniteSteps()))
	}
	setEnabled(p.rate, available)
	setEnabled(p.applyRate, ready)
	setEnabled(p.invert, available)
	setEnabled(p.position, available)
	setEnabled(p.setPosition, idle)
	setEnabled(p.invalidate, idle)
	setEnabled(p.moveTo, armed && idle && v.Prepared && v.State.GetPositionReferenced())
	setEnabled(p.hold, available)
	setEnabled(p.offDelay, available)
	setEnabled(p.settle, available)
	setEnabled(p.bound, available)
	setEnabled(p.authorize, available)
	setEnabled(p.applyConfig, idle && !s.Service.Armed && p.authorize.Checked)
}
func (u *window) presentFocus(s control.State) {
	p := u.focus
	if p == nil {
		return
	}
	v := s.Axes[pb.Axis_FOCUS]
	text := "FOCUS недоступен: CAPS focus=0 / нет подтверждённых возможностей"
	if s.FocusAvailable {
		text = fmt.Sprintf("FOCUS · разрешение=%v · запрос=%d мГц · lease=%v", v.Prepared, v.DesiredMhz, v.Lease != nil)
		text += fmt.Sprintf(" · finite=%v pending=%v · Shift=%d мГц", v.Finite, v.FinitePending, u.cfg.PrecisionFocusRate)
		if st := v.State; st != nil {
			text += fmt.Sprintf("\nENABLE=%v · обмотки=%v · фаза=%d · ready=%v · %s\nПозиция %d полушагов · software привязка=%v · rate=%d мГц · stale=%v", st.Enabled, st.Energized, st.Phase, st.Ready, st.Mode, st.PositionSteps, st.PositionReferenced, st.RateMhz, st.Stale)
			text += fmt.Sprintf("\nОсталось %d · limits=%v · operation=%s", st.RemainingSteps, st.LimitsEnabled, st.ActiveOperationId)
			p.actual.SetText(fmt.Sprintf("Фактически: %s · auto-off %d мс · readiness %d мс · max finite %d полушагов\nПредел скорости %d мГц; механические limits/мм UNKNOWN. При обесточивании механическая координата не гарантирована.", st.HoldMode, st.AutoOffDelayMs, st.SettleMs, st.MaxFiniteSteps, v.MaxRateMhz))
		} else {
			text += "\nСостояние: UNKNOWN"
			p.actual.SetText("Фактические настройки: UNKNOWN")
		}
	} else {
		p.actual.SetText("Фактические настройки: UNKNOWN")
	}
	p.status.SetText(text)
	if u.w.Canvas().Focused() != p.rate {
		p.rate.SetText(strconv.FormatInt(s.RateFocus, 10))
	}
	p.invert.SetChecked(s.InvertFocus)
	u.updateFocusAdmission(s)
}

// A guarded choice popup keeps application-local safety handling; the stock
// Select menu has its own focused key handler that would otherwise consume Space.
func (u *window) showFocusHold() {
	if u.popup != nil {
		return
	}
	u.c.SetDialogOpen(true)
	closeChoice := func() { u.popup.Hide(); u.popup = nil; u.c.SetDialogOpen(false); u.w.Canvas().Focus(u.pad) }
	choices := []fyne.CanvasObject{label("Желаемый режим питания FOCUS; применение — отдельной кнопкой")}
	for _, mode := range []string{"AUTO_OFF", "HOLD"} {
		m := mode
		choices = append(choices, newButton(u.input, m, func() { u.focus.hold.SetSelected(m); closeChoice() }))
	}
	choices = append(choices, container.NewGridWithColumns(2, newButton(u.input, "STOP ALL", u.c.StopAll), newButton(u.input, "ESTOP", u.c.Estop)), newButton(u.input, "Отмена", closeChoice))
	u.popup = widget.NewModalPopUp(container.NewVBox(choices...), u.w.Canvas())
	u.popup.Show()
	u.w.Canvas().Focus(choices[1].(fyne.Focusable))
}
