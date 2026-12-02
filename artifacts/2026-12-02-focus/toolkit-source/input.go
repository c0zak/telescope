package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
	"wasd/internal/control"
)

// input owns only events delivered to this application's widgets. It never uses
// a global hook. Native repeat reaches TypedKey, not KeyDown, in Fyne's driver.
type input struct {
	c                         controller
	bindings                  map[int]control.Key
	down                      map[int]control.Key
	quarantine                map[int]bool
	windowFocused, padFocused bool
	seenWindowFocus           bool
}

func newInput(c controller) *input {
	return &input{c: c, bindings: map[int]control.Key{}, down: map[int]control.Key{}, quarantine: map[int]bool{}}
}
func direction(k control.Key) bool {
	return k == control.W || k == control.A || k == control.S || k == control.D || k == control.Key("Q") || k == control.Key("E")
}
func (i *input) key(e *fyne.KeyEvent) control.Key {
	if key := i.bindings[e.Physical.ScanCode]; key != "" {
		return key
	}
	switch e.Name {
	case desktop.KeyShiftLeft:
		return control.ShiftLeft
	case desktop.KeyShiftRight:
		return control.ShiftRight
	case fyne.KeySpace:
		return control.Space
	case fyne.KeyEscape:
		return control.Escape
	}
	return ""
}
func (i *input) press(e *fyne.KeyEvent, motion bool) {
	k := i.key(e)
	if k == "" {
		return
	}
	if !motion && k != control.Space && k != control.Escape {
		return
	}
	_, repeat := i.down[e.Physical.ScanCode]
	i.down[e.Physical.ScanCode] = k
	if direction(k) && i.quarantine[e.Physical.ScanCode] {
		return
	}
	i.c.KeyDown(k, repeat)
}
func (i *input) release(e *fyne.KeyEvent, motion bool) {
	k := i.key(e)
	if k == "" {
		return
	}
	if !motion && k != control.Space && k != control.Escape && k != control.ShiftLeft && k != control.ShiftRight {
		return
	}
	if direction(k) && (!i.windowFocused || !i.padFocused) {
		i.quarantine[e.Physical.ScanCode] = true
		return
	}
	delete(i.down, e.Physical.ScanCode)
	delete(i.quarantine, e.Physical.ScanCode)
	i.c.KeyUp(k)
}
func (i *input) suspend(all bool) {
	for code, key := range i.bindings {
		if direction(key) && (all || i.down[code] != "") {
			i.quarantine[code] = true
		}
	}
	i.c.SetFocused(false)
}
func (i *input) windowFocus(value bool) {
	i.windowFocused = value
	if value {
		i.seenWindowFocus = true
	}
	if !value {
		i.suspend(true)
	} else {
		i.c.SetFocused(i.padFocused)
	}
}
func (i *input) padFocus(value bool) {
	i.padFocused = value
	if !value {
		i.suspend(false)
	} else {
		i.c.SetFocused(i.windowFocused)
	}
}
func safety(e *fyne.KeyEvent) bool { return e.Name == fyne.KeySpace || e.Name == fyne.KeyEscape }

// Every focusable control forwards safety Down/Up, and consumes TypedKey/Rune.
// Otherwise Space would additionally activate a focused ARM/Allow button.
type safeButton struct {
	widget.Button
	input *input
}

func newButton(i *input, text string, tap func()) *safeButton {
	b := &safeButton{input: i}
	b.Text = text
	b.OnTapped = tap
	b.ExtendBaseWidget(b)
	return b
}
func (b *safeButton) KeyDown(e *fyne.KeyEvent) { b.input.press(e, false) }
func (b *safeButton) KeyUp(e *fyne.KeyEvent)   { b.input.release(e, false) }
func (b *safeButton) TypedKey(e *fyne.KeyEvent) {
	if !safety(e) {
		b.Button.TypedKey(e)
	}
}
func (b *safeButton) TypedRune(r rune) {
	if r != ' ' {
		b.Button.TypedRune(r)
	}
}

type safeCheck struct {
	widget.Check
	input *input
}

func newCheck(i *input, text string, changed func(bool)) *safeCheck {
	c := &safeCheck{input: i}
	c.Text = text
	c.OnChanged = changed
	c.ExtendBaseWidget(c)
	return c
}
func (c *safeCheck) KeyDown(e *fyne.KeyEvent) { c.input.press(e, false) }
func (c *safeCheck) KeyUp(e *fyne.KeyEvent)   { c.input.release(e, false) }
func (c *safeCheck) TypedKey(e *fyne.KeyEvent) {
	if !safety(e) {
		c.Check.TypedKey(e)
	}
}
func (c *safeCheck) TypedRune(r rune) {
	if r != ' ' {
		c.Check.TypedRune(r)
	}
}

type safeEntry struct {
	widget.Entry
	input *input
}

func newEntry(i *input) *safeEntry { e := &safeEntry{input: i}; e.ExtendBaseWidget(e); return e }
func (e *safeEntry) FocusGained() {
	e.input.suspend(false)
	e.input.c.SetTextEntry(true)
	e.Entry.FocusGained()
}
func (e *safeEntry) FocusLost() { e.Entry.FocusLost(); e.input.c.SetTextEntry(false) }
func (e *safeEntry) KeyDown(k *fyne.KeyEvent) {
	if safety(k) {
		e.input.press(k, false)
	} else {
		e.Entry.KeyDown(k)
	}
}
func (e *safeEntry) KeyUp(k *fyne.KeyEvent) {
	if safety(k) {
		e.input.release(k, false)
	} else {
		if k.Name == desktop.KeyShiftLeft || k.Name == desktop.KeyShiftRight {
			e.input.release(k, false)
		}
		e.Entry.KeyUp(k)
	}
}
func (e *safeEntry) TypedKey(k *fyne.KeyEvent) {
	if !safety(k) {
		e.Entry.TypedKey(k)
	}
}
func (e *safeEntry) TypedRune(r rune) {
	if r != ' ' {
		e.Entry.TypedRune(r)
	}
}

type safeSlider struct {
	widget.Slider
	input *input
	wheel func(float32)
}

func newSlider(i *input) *safeSlider {
	s := &safeSlider{input: i}
	s.Min = 1
	s.Max = 1
	s.Step = 1
	s.ExtendBaseWidget(s)
	return s
}
func (s *safeSlider) KeyDown(e *fyne.KeyEvent) { s.input.press(e, false) }
func (s *safeSlider) KeyUp(e *fyne.KeyEvent)   { s.input.release(e, false) }
func (s *safeSlider) TypedKey(e *fyne.KeyEvent) {
	if !safety(e) {
		s.Slider.TypedKey(e)
	}
}
func (s *safeSlider) Scrolled(e *fyne.ScrollEvent) {
	if s.wheel != nil && e.Scrolled.DY != 0 {
		s.wheel(e.Scrolled.DY)
	}
}
