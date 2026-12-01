// Package desktop provides the native camera-split window and worker controls.
package desktop

import (
	"context"
	"fmt"
	"image/color"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"camera-split/internal/core"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

type windowUI struct {
	window                                            fyne.Window
	engine                                            core.Controller
	ctx                                               context.Context
	cancel                                            context.CancelFunc
	dispatch                                          func(func())
	pending                                           atomic.Bool
	cameras, outputs                                  []core.Device
	info                                              core.CameraInfo
	camera, mode, count                               *widget.Select
	stretch                                           *widget.Check
	refresh, prepare, start, stop, refreshControls    *widget.Button
	controls                                          *fyne.Container
	panel                                             *fyne.Container
	scroll                                            *container.Scroll
	preview                                           *canvas.Image
	placeholder, status, problem, targets, outputHint *widget.Label
	busy, rebuilding, closing, preparing              bool
	lastError                                         string
	previewSequence                                   uint64
	state                                             string
}

// NewWindow creates a native desktop window; the caller owns the application's run loop.
func NewWindow(app fyne.App, engine core.Controller, demo bool) fyne.Window {
	u := buildWindow(app, engine, demo, fyne.Do)
	u.reloadWithPreparation(true)
	go u.monitor()
	return u.window
}

// buildWindow is kept separate so headless tests do not start a live polling loop.
func buildWindow(app fyne.App, engine core.Controller, demo bool, dispatch func(func())) *windowUI {
	ctx, cancel := context.WithCancel(context.Background())
	u := &windowUI{engine: engine, ctx: ctx, cancel: cancel, dispatch: dispatch, state: "stopped"}
	title := "Camera Split"
	if demo {
		title += " — демонстрация"
	}
	u.window = app.NewWindow(title)
	u.preview = canvas.NewImageFromImage(nil)
	u.preview.FillMode = canvas.ImageFillContain
	u.preview.SetMinSize(fyne.NewSize(160, 120))
	u.placeholder = widget.NewLabel("Выберите камеру и нажмите «Запустить»")
	u.placeholder.Alignment = fyne.TextAlignCenter
	u.placeholder.Wrapping = fyne.TextWrapWord
	backdrop := canvas.NewRectangle(color.NRGBA{R: 18, G: 20, B: 24, A: 255})
	preview := container.NewStack(backdrop, u.preview, container.NewCenter(u.placeholder))
	stretch := widget.NewCheck("Растянуть изображение", func(value bool) {
		if value {
			u.preview.FillMode = canvas.ImageFillStretch
		} else {
			u.preview.FillMode = canvas.ImageFillContain
		}
		u.preview.Refresh()
	})
	u.stretch = stretch
	u.status = widget.NewLabel("Остановлено")
	u.status.Wrapping = fyne.TextWrapWord
	u.problem = widget.NewLabel("")
	u.problem.Wrapping = fyne.TextWrapWord
	u.camera = widget.NewSelect(nil, u.selectCamera)
	u.camera.PlaceHolder = "Выберите камеру"
	u.mode = widget.NewSelect(nil, func(string) { u.updateEnabled() })
	u.mode.PlaceHolder = "Режим камеры"
	u.count = widget.NewSelect(outputCounts(), func(string) { u.showTargets() })
	u.count.SetSelected("0")
	u.targets = widget.NewLabel("")
	u.targets.Truncation = fyne.TextTruncateEllipsis
	u.outputHint = widget.NewLabel("")
	u.outputHint.Wrapping = fyne.TextWrapWord
	u.refresh = widget.NewButton("Обновить список", u.reload)
	u.prepare = widget.NewButton("Подготовить 10 устройств", func() { u.reloadWithPreparation(true) })
	if _, ok := engine.(core.OutputPoolController); !ok {
		u.prepare.Hide()
	}
	u.refreshControls = widget.NewButton("Прочитать настройки", u.readControls)
	u.controls = container.NewVBox()
	u.start = widget.NewButton("Запустить", u.startCapture)
	u.start.Importance = widget.HighImportance
	u.stop = widget.NewButton("Остановить", u.stopCapture)
	panel := container.NewVBox(widget.NewLabelWithStyle("Камера", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		u.camera, u.refresh, widget.NewLabel("Формат · размер · частота"), u.mode,
		widget.NewLabel("Виртуальных камер: до 10 (0 — просмотр)"), u.count,
		container.NewGridWithColumns(2, u.start, u.stop), u.targets, u.outputHint, u.prepare, widget.NewSeparator(),
		widget.NewLabelWithStyle("Настройки камеры", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		u.refreshControls, u.controls, layout.NewSpacer())
	u.panel = panel
	scroll := container.NewVScroll(panel)
	u.scroll = scroll
	scroll.SetMinSize(fyne.NewSize(320, 100))
	split := container.NewHSplit(container.NewBorder(nil, stretch, nil, nil, preview), scroll)
	split.Offset = 0.70
	u.window.SetContent(container.NewBorder(nil, container.NewVBox(u.status, u.problem), nil, nil, split))
	u.window.Resize(fyne.NewSize(1100, 720))
	u.window.SetCloseIntercept(u.close)
	u.updateEnabled()
	return u
}

func (u *windowUI) close() {
	if u.closing {
		return
	}
	// The worker owns capture. Closing this window only detaches its client.
	u.closing = true
	u.cancel()
	u.updateEnabled()
	closeWindow := func() { u.window.SetCloseIntercept(nil); u.window.Close() }
	if client, ok := u.engine.(interface{ Close() error }); ok {
		go func() {
			if err := client.Close(); err != nil {
				fyne.LogError("Не удалось отключить клиент камеры", err)
			}
			u.dispatch(closeWindow)
		}()
	} else {
		closeWindow()
	}
}

func outputCounts() []string {
	options := make([]string, 11)
	for i := range options {
		options[i] = strconv.Itoa(i)
	}
	return options
}

func (u *windowUI) operation(work func() (func(), error)) {
	if u.busy || u.closing {
		return
	}
	u.busy = true
	u.lastError = ""
	u.updateEnabled()
	go func() {
		apply, err := work()
		u.dispatch(func() {
			if u.ctx.Err() != nil {
				return
			}
			u.busy = false
			if err != nil {
				u.lastError = err.Error()
			}
			if apply != nil {
				apply()
			}
			u.presentSnapshot()
		})
	}()
}

func (u *windowUI) reload() {
	u.reloadWithPreparation(false)
}

func (u *windowUI) reloadWithPreparation(prepare bool) {
	if u.busy || u.closing {
		return
	}
	selected := u.selectedDevice()
	selectedMode := u.mode.Selected
	selectedCount := u.count.Selected
	current := u.engine.Snapshot()
	if statusActive(current.State) {
		selected = current.Config.Device
		selectedMode = current.Config.Mode.String()
		selectedCount = strconv.Itoa(len(current.Config.Outputs))
	}
	u.preparing = prepare
	u.operation(func() (func(), error) {
		var preparationErr error
		if prepare {
			if preparer, ok := u.engine.(core.OutputPoolController); ok {
				preparationErr = preparer.EnsureOutputPool(u.ctx, 10)
			}
		}
		backend := u.engine.Backend()
		cameras, err := backend.ListCameras(u.ctx)
		if err != nil {
			return func() { u.preparing = false }, fmt.Errorf("Не удалось получить камеры: %w", err)
		}
		outputs, outputErr := backend.ListOutputs(u.ctx)
		// Busy outputs owned by this worker are not available for a new producer,
		// but must remain visible while reconnecting to its existing stream.
		if statusActive(current.State) {
			outputs = mergeOutputs(current.Config.Outputs, outputs)
		}
		if len(outputs) > 10 {
			outputs = outputs[:10]
		}
		poolCount := -1
		if pool, ok := backend.(core.OutputPool); ok {
			if devices, poolErr := pool.OutputPool(u.ctx); poolErr == nil {
				poolCount = len(devices)
			}
		}
		index := 0
		for i, device := range cameras {
			if device.ID == selected.ID && device.Path == selected.Path {
				index = i
				break
			}
		}
		var info core.CameraInfo
		var describeErr error
		if len(cameras) > 0 {
			info, describeErr = backend.Describe(u.ctx, cameras[index])
		}
		return func() {
			u.preparing = false
			u.rebuilding = true
			u.cameras, u.outputs = cameras, outputs
			labels := make([]string, len(cameras))
			for i, d := range cameras {
				labels[i] = deviceLabel(d)
			}
			u.camera.Options = labels
			u.camera.ClearSelected()
			if len(labels) > 0 {
				u.camera.SetSelectedIndex(index)
			}
			u.camera.Refresh()
			u.count.Options = outputCounts()
			u.count.SetSelected("0")
			u.count.SetSelected(selectedCount)
			u.count.Refresh()
			u.rebuilding = false
			u.setInfo(info, false)
			u.mode.SetSelected(selectedMode)
			u.showTargets()
			switch {
			case outputErr != nil:
				u.outputHint.SetText("Виртуальные камеры недоступны: " + outputErr.Error() + ". Просмотр доступен с 0 выходов.")
			case len(outputs) == 0:
				if poolCount >= 10 {
					u.outputHint.SetText("Устройства подготовлены, но свободных выходов нет. Освободите их в другом приложении и обновите список. Доступен просмотр с 0 выходов.")
				} else {
					u.outputHint.SetText("Нет доступных виртуальных камер. Для v4l2loopback подготовьте устройства. Доступен просмотр с 0 выходов.")
				}
			default:
				u.outputHint.SetText(fmt.Sprintf("Доступно выходов: %d из 10. Закрытие окна не останавливает поток.", len(outputs)))
			}
			if len(cameras) == 0 {
				u.lastError = "Камеры не найдены. Проверьте подключение и доступ к устройствам."
			}
			if describeErr != nil {
				u.lastError = "Не удалось прочитать режимы камеры: " + describeErr.Error()
			}
			if preparationErr != nil {
				u.lastError = "Не удалось подготовить 10 устройств: " + preparationErr.Error()
			}
			u.refreshPanel()
		}, nil
	})
}

func mergeOutputs(active, available []core.Device) []core.Device {
	result := append([]core.Device(nil), active...)
	for _, candidate := range available {
		found := false
		for _, device := range result {
			if candidate.ID == device.ID || candidate.Path == device.Path {
				found = true
				break
			}
		}
		if !found {
			result = append(result, candidate)
		}
	}
	return result
}

func deviceLabel(d core.Device) string { return d.Name + " — " + d.Path }
func (u *windowUI) selectedDevice() core.Device {
	i := u.camera.SelectedIndex()
	if i >= 0 && i < len(u.cameras) {
		return u.cameras[i]
	}
	return core.Device{}
}
func (u *windowUI) selectCamera(string) {
	if u.rebuilding || u.active() {
		return
	}
	device := u.selectedDevice()
	u.operation(func() (func(), error) {
		info, err := u.engine.Backend().Describe(u.ctx, device)
		return func() { u.setInfo(info, false) }, err
	})
}
func (u *windowUI) setInfo(info core.CameraInfo, preserve bool) {
	old := u.mode.Selected
	u.info = info
	options := make([]string, len(info.Modes))
	for i, m := range info.Modes {
		options[i] = m.String()
	}
	u.mode.Options = options
	u.mode.ClearSelected()
	if len(options) > 0 {
		u.mode.SetSelectedIndex(0)
	}
	if preserve {
		for _, option := range options {
			if option == old {
				u.mode.SetSelected(option)
				break
			}
		}
	}
	u.mode.Refresh()
	u.renderControls()
	u.refreshPanel()
}
func (u *windowUI) showTargets() {
	if u.targets == nil {
		return
	}
	n, _ := strconv.Atoi(u.count.Selected)
	if n < 0 || n > 10 {
		n = 0
	}
	available := n
	if available > len(u.outputs) {
		available = len(u.outputs)
	}
	paths := make([]string, available)
	for i := range paths {
		paths[i] = fmt.Sprintf("%d. %s", i+1, u.outputs[i].Path)
	}
	if n == 0 {
		u.targets.SetText("Только просмотр")
	} else if n > len(u.outputs) {
		u.targets.SetText(fmt.Sprintf("Выбрано: %d. Доступно: %d.\nПодготовьте или освободите ещё %d устройств.", n, len(u.outputs), n-len(u.outputs)))
	} else {
		u.targets.SetText(strings.Join(paths, "\n"))
	}
	u.updateEnabled()
	u.refreshPanel()
}

func (u *windowUI) refreshPanel() {
	if u.panel != nil {
		u.panel.Refresh()
	}
	if u.scroll != nil {
		u.scroll.Refresh()
	}
}
func (u *windowUI) startCapture() {
	if u.active() || u.busy || u.closing {
		return
	}
	i := u.mode.SelectedIndex()
	if i < 0 || i >= len(u.info.Modes) {
		return
	}
	n, err := strconv.Atoi(u.count.Selected)
	if err != nil || n < 0 || n > len(u.outputs) {
		u.lastError = "Недопустимое количество выходов"
		u.updateEnabled()
		return
	}
	config := core.Config{Device: u.selectedDevice(), Mode: u.info.Modes[i], Outputs: append([]core.Device(nil), u.outputs[:n]...)}
	u.preview.Image = nil
	u.previewSequence = 0
	u.preview.Refresh()
	u.placeholder.SetText("Ожидание кадра…")
	u.placeholder.Show()
	// Capture belongs to the worker, not to the window's cancellation scope.
	u.operation(func() (func(), error) { return nil, u.engine.Start(context.Background(), config) })
}
func (u *windowUI) stopCapture() {
	u.operation(func() (func(), error) { return nil, u.engine.Stop() })
}
func (u *windowUI) readControls() {
	device := u.selectedDevice()
	u.operation(func() (func(), error) {
		info, err := u.engine.Backend().Describe(u.ctx, device)
		return func() {
			if err == nil {
				u.setInfo(info, true)
			}
		}, err
	})
}
func (u *windowUI) active() bool {
	return statusActive(u.state)
}
func statusActive(state string) bool {
	return state == "running" || state == "starting" || state == "stopping"
}
func enabled(w fyne.Disableable, value bool) {
	if value {
		w.Enable()
	} else {
		w.Disable()
	}
}
func (u *windowUI) updateEnabled() {
	if u.camera == nil || u.refresh == nil || u.start == nil {
		return
	}
	available := !u.busy && !u.closing
	idle := available && !u.active()
	enabled(u.camera, idle)
	enabled(u.refresh, idle)
	enabled(u.mode, idle && len(u.info.Modes) > 0)
	enabled(u.count, idle)
	enabled(u.prepare, idle)
	n, countErr := strconv.Atoi(u.count.Selected)
	enabled(u.start, idle && u.camera.SelectedIndex() >= 0 && u.mode.SelectedIndex() >= 0 && countErr == nil && n >= 0 && n <= 10 && n <= len(u.outputs))
	enabled(u.stop, available && u.active())
	enabled(u.refreshControls, available && u.camera.SelectedIndex() >= 0)
	if u.controls != nil {
		u.setControlsEnabled(available)
	}
	if u.problem != nil {
		u.problem.SetText(u.lastError)
	}
}
func (u *windowUI) monitor() {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-u.ctx.Done():
			return
		case <-ticker.C:
			if !u.pending.CompareAndSwap(false, true) {
				continue
			}
			u.dispatch(func() {
				defer u.pending.Store(false)
				if u.ctx.Err() == nil {
					u.presentSnapshot()
				}
			})
		}
	}
}
func (u *windowUI) presentSnapshot() {
	snapshot := u.engine.Snapshot()
	u.state = snapshot.State
	state := map[string]string{"stopped": "Остановлено", "starting": "Запуск…", "running": "Захват идёт", "stopping": "Остановка…", "error": "Ошибка"}[snapshot.State]
	if state == "" {
		state = snapshot.State
	}
	if u.busy {
		if u.preparing {
			state += " · подготовка 10 устройств…"
		} else {
			state += " · выполняется команда…"
		}
	}
	text := fmt.Sprintf("%s · %.1f FPS · кадров: %d", state, snapshot.InputFPS, snapshot.InputFrames)
	if snapshot.Config.Mode.Width > 0 {
		text += " · " + snapshot.Config.Mode.String()
	}
	if len(snapshot.Outputs) > 3 {
		var sent, dropped uint64
		for _, output := range snapshot.Outputs {
			sent += output.Frames
			dropped += output.Dropped
		}
		text += fmt.Sprintf("\nВыходов: %d · отправлено кадров суммарно: %d · пропущено: %d", len(snapshot.Outputs), sent, dropped)
	} else {
		for _, output := range snapshot.Outputs {
			text += fmt.Sprintf("\n%s: кадров %d, пропущено %d", output.Device.Path, output.Frames, output.Dropped)
		}
	}
	u.status.SetText(text)
	if snapshot.LastError != "" {
		u.lastError = snapshot.LastError
	}
	frame, seq := u.engine.PreviewLatest()
	if frame != nil && (seq != u.previewSequence || u.preview.Image == nil) {
		u.preview.Image = frame
		u.previewSequence = seq
		u.preview.Refresh()
		u.placeholder.Hide()
	}
	u.updateEnabled()
}
