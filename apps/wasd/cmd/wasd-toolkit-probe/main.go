// wasd-toolkit-probe records only its own native Fyne window events. It has no
// Mount Service, camera, Serial, executive RPC, or global keyboard-hook imports.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"sort"
	"sync"
	"syscall"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
	"github.com/go-gl/glfw/v3.4/glfw"
)

var outputMu sync.Mutex
var sequence uint64

func emit(kind string, values map[string]any) {
	outputMu.Lock()
	defer outputMu.Unlock()
	sequence++
	values["kind"], values["sequence"], values["time"] = kind, sequence, time.Now().Format(time.RFC3339Nano)
	data, _ := json.Marshal(values)
	fmt.Println(string(data))
}

type pad struct {
	widget.BaseWidget
	name                  string
	label                 *widget.Label
	focused, allow        bool
	down, blocked         map[int]bool
	bindings              map[int]string
	shiftLeft, shiftRight bool
	onDialog, onEntry     func()
}

func newPad(name string) *pad {
	p := &pad{name: name, label: widget.NewLabel("Probe: no equipment or RPC"), down: make(map[int]bool), blocked: make(map[int]bool), bindings: make(map[int]string)}
	p.label.Wrapping = fyne.TextWrapWord
	p.ExtendBaseWidget(p)
	return p
}
func (p *pad) CreateRenderer() fyne.WidgetRenderer { return widget.NewSimpleRenderer(p.label) }
func (p *pad) TypedRune(r rune)                    { p.record("typed_rune", map[string]any{"rune": string(r)}) }
func (p *pad) TypedKey(e *fyne.KeyEvent) {
	p.record("typed_key", map[string]any{"name": e.Name, "scancode": e.Physical.ScanCode})
}
func (p *pad) FocusGained() { p.focused = true; p.record("focus_gained", map[string]any{}); p.render() }
func (p *pad) FocusLost() {
	p.focused = false
	p.allow = false
	p.shiftLeft = false
	p.shiftRight = false
	for code := range p.bindings {
		p.blocked[code] = true
	}
	p.record("focus_lost", map[string]any{})
	p.render()
}
func (p *pad) KeyDown(e *fyne.KeyEvent) {
	code := e.Physical.ScanCode
	duplicate := p.down[code]
	p.down[code] = true
	switch e.Name {
	case desktop.KeyShiftLeft:
		p.shiftLeft = true
	case desktop.KeyShiftRight:
		p.shiftRight = true
	case fyne.KeySpace:
		for key := range p.down {
			if p.bindings[key] != "" {
				p.blocked[key] = true
			}
		}
		p.record("stop", map[string]any{"source": "space", "no_rpc": true})
	case fyne.KeyF2:
		p.allow = true
		p.record("manual_enable", map[string]any{"no_rpc": true})
	case fyne.KeyF3:
		if p.onDialog != nil {
			p.onDialog()
		}
	case fyne.KeyF4:
		if p.onEntry != nil {
			p.onEntry()
		}
	}
	p.record("key_down", map[string]any{"name": e.Name, "scancode": code, "duplicate": duplicate})
	p.render()
}
func (p *pad) KeyUp(e *fyne.KeyEvent) {
	delete(p.down, e.Physical.ScanCode)
	// Unfocused synthetic GLFW releases are not proof that a physical key was released.
	if p.focused {
		delete(p.blocked, e.Physical.ScanCode)
	}
	switch e.Name {
	case desktop.KeyShiftLeft:
		p.shiftLeft = false
	case desktop.KeyShiftRight:
		p.shiftRight = false
	}
	p.record("key_up", map[string]any{"name": e.Name, "scancode": e.Physical.ScanCode})
	p.render()
}
func (p *pad) direction(positive, negative string) int {
	if !p.allow || !p.focused {
		return 0
	}
	value := 0
	for code, key := range p.bindings {
		if p.down[code] && !p.blocked[code] {
			if key == positive {
				value++
			}
			if key == negative {
				value--
			}
		}
	}
	return value
}
func (p *pad) record(kind string, values map[string]any) {
	values["window"], values["focused"], values["manual_allow"] = p.name, p.focused, p.allow
	values["shift_left"], values["shift_right"], values["precision"] = p.shiftLeft, p.shiftRight, p.shiftLeft || p.shiftRight
	values["desired_ra"], values["desired_dec"] = p.direction("D", "A"), p.direction("W", "S")
	keys := []int{}
	for code := range p.down {
		keys = append(keys, code)
	}
	sort.Ints(keys)
	values["down"] = keys
	blocked := []int{}
	for code := range p.blocked {
		blocked = append(blocked, code)
	}
	sort.Ints(blocked)
	values["blocked"] = blocked
	emit(kind, values)
}
func (p *pad) render() {
	p.label.SetText(fmt.Sprintf("%s — NO RPC / NO HARDWARE\nFocus=%v Manual=%v Precision=%v (L=%v R=%v)\nDesired RA=%d DEC=%d\nF2 enable, F3 dialog, F4 text entry, Space STOP", p.name, p.focused, p.allow, p.shiftLeft || p.shiftRight, p.shiftLeft, p.shiftRight, p.direction("D", "A"), p.direction("W", "S")))
}

func main() {
	duration := flag.Duration("duration", 90*time.Second, "bounded probe lifetime")
	flag.Parse()
	if *duration <= 0 || *duration > 5*time.Minute {
		fmt.Fprintln(os.Stderr, "duration must be >0 and <=5m")
		os.Exit(2)
	}
	app.SetMetadata(fyne.AppMetadata{ID: "org.telescope.wasd-toolkit-probe", Name: "WASD Toolkit Probe", Migrations: map[string]bool{"fyneDo": true}})
	a := app.NewWithID("org.telescope.wasd-toolkit-probe")
	mainWindow := a.NewWindow("WASD Toolkit Probe MAIN — NO HARDWARE")
	helperWindow := a.NewWindow("WASD Toolkit Probe HELPER — NO HARDWARE")
	mainPad, helperPad := newPad("MAIN"), newPad("HELPER")
	entry := widget.NewEntry()
	entry.SetPlaceHolder("Text input: manual control suspended")
	mainPad.onDialog = func() {
		mainPad.allow = false
		mainPad.record("dialog_show", map[string]any{})
		var popup *widget.PopUp
		popup = widget.NewModalPopUp(container.NewVBox(widget.NewLabel("Probe dialog — no RPC or equipment"), widget.NewButton("Close dialog", func() { popup.Hide() })), mainWindow.Canvas())
		popup.Show()
		button := popup.Content.(*fyne.Container).Objects[1]
		position := a.Driver().AbsolutePositionForObject(button)
		emit("dialog_controls", map[string]any{"close_x": position.X + button.Size().Width/2, "close_y": position.Y + button.Size().Height/2})
	}
	mainPad.onEntry = func() {
		mainPad.allow = false
		mainPad.record("text_entry", map[string]any{})
		mainWindow.Canvas().Focus(entry)
	}
	mainWindow.SetContent(container.NewVBox(widget.NewLabel("REAL WINDOW EVENTS ONLY — no motor commands"), mainPad, entry,
		widget.NewButton("Focus control pad", func() { mainWindow.Canvas().Focus(mainPad) }),
		widget.NewButton("STOP (always enabled)", func() {
			mainPad.allow = false
			mainPad.record("stop", map[string]any{"source": "button", "no_rpc": true})
			mainPad.render()
		})))
	helperWindow.SetContent(container.NewVBox(widget.NewLabel("Own helper window for focus/Alt-Tab isolation"), helperPad))
	mainWindow.Resize(fyne.NewSize(620, 300))
	helperWindow.Resize(fyne.NewSize(460, 220))
	mainWindow.SetOnClosed(func() { mainPad.record("closed", map[string]any{}); a.Quit() })
	helperWindow.SetOnClosed(func() { helperPad.record("closed", map[string]any{}) })
	mainWindow.SetCloseIntercept(func() {
		mainPad.allow = false
		mainPad.record("close_requested", map[string]any{})
		mainWindow.SetCloseIntercept(nil)
		mainWindow.Close()
	})
	a.Lifecycle().SetOnExitedForeground(func() { emit("app_background", map[string]any{}) })
	a.Lifecycle().SetOnEnteredForeground(func() { emit("app_foreground", map[string]any{}) })
	a.Lifecycle().SetOnStarted(func() {
		fyne.Do(func() {
			bindings := make(map[string]int)
			for name, key := range map[string]glfw.Key{"W": glfw.KeyW, "A": glfw.KeyA, "S": glfw.KeyS, "D": glfw.KeyD} {
				code := glfw.GetKeyScancode(key)
				bindings[name] = code
				mainPad.bindings[code] = name
				helperPad.bindings[code] = name
			}
			mainWindow.Canvas().Focus(mainPad)
			helperWindow.Canvas().Focus(helperPad)
			for _, item := range []struct {
				name   string
				window fyne.Window
			}{{"MAIN", mainWindow}, {"HELPER", helperWindow}} {
				if native, ok := item.window.(driver.NativeWindow); ok {
					name := item.name
					native.RunNative(func(ctx any) {
						if x, ok := ctx.(driver.X11WindowContext); ok {
							emit("window", map[string]any{"window": name, "xid": x.WindowHandle, "bindings": bindings})
						}
					})
				}
			}
			emit("ready", map[string]any{"toolkit": "Fyne2.8.3", "no_mount_imports": true, "no_hardware": true})
		})
	})
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)
	go func() {
		select {
		case <-signals:
		case <-time.After(*duration):
		}
		fyne.Do(func() { emit("bounded_exit", map[string]any{}); a.Quit() })
	}()
	helperWindow.Show()
	mainWindow.ShowAndRun()
}
