package desktop

import (
	"fmt"
	"math"
	"sort"
	"strconv"

	"camera-split/internal/core"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// Controls are explicitly applied; changing a slider never floods the device.
// Definitions are fetched again after each write, including inactive dependencies.
func (u *windowUI) renderControls() {
	u.controls.Objects = nil
	for _, definition := range u.info.Controls {
		c := definition
		heading := widget.NewLabel(fmt.Sprintf("%s · сейчас %d", c.Name, c.Value))
		heading.Wrapping = fyne.TextWrapWord
		var editor fyne.CanvasObject
		var input fyne.Disableable
		var value func() (int64, error)
		switch c.Kind {
		case "integer":
			entry := widget.NewEntry()
			entry.SetText(strconv.FormatInt(c.Value, 10))
			value = func() (int64, error) { return validatedInteger(entry.Text, c) }
			input = entry
			if c.Step > 0 && c.Max > c.Min {
				slider := widget.NewSlider(float64(c.Min), float64(c.Max))
				slider.Step = float64(c.Step)
				slider.SetValue(float64(c.Value))
				slider.OnChanged = func(v float64) {
					aligned := c.Min + int64(math.Round((v-float64(c.Min))/float64(c.Step)))*c.Step
					if aligned > c.Max {
						aligned = c.Max
					}
					entry.SetText(strconv.FormatInt(aligned, 10))
				}
				editor = container.NewVBox(slider, entry, widget.NewLabel(fmt.Sprintf("%d…%d · шаг %d", c.Min, c.Max, c.Step)))
			} else {
				editor = entry
			}
		case "boolean":
			check := widget.NewCheck("Включено", nil)
			check.SetChecked(c.Value != 0)
			value = func() (int64, error) {
				if check.Checked {
					return 1, nil
				}
				return 0, nil
			}
			editor = check
			input = check
		case "menu":
			keys := make([]int64, 0, len(c.Menu))
			for k := range c.Menu {
				keys = append(keys, k)
			}
			sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
			options := make([]string, len(keys))
			selected := -1
			for i, k := range keys {
				options[i] = fmt.Sprintf("%s (%d)", c.Menu[k], k)
				if k == c.Value {
					selected = i
				}
			}
			selectMenu := widget.NewSelect(options, nil)
			if selected >= 0 {
				selectMenu.SetSelectedIndex(selected)
			}
			value = func() (int64, error) {
				i := selectMenu.SelectedIndex()
				if i < 0 || i >= len(keys) {
					return 0, fmt.Errorf("Выберите значение")
				}
				return keys[i], nil
			}
			editor = selectMenu
			input = selectMenu
		default:
			editor = widget.NewLabel("Настройка доступна только для чтения")
		}
		apply := widget.NewButton("Применить", nil)
		apply.OnTapped = func() {
			if value == nil || c.ReadOnly || c.Inactive {
				return
			}
			next, err := value()
			if err != nil {
				u.lastError = c.Name + ": " + err.Error()
				u.updateEnabled()
				return
			}
			u.applyControl(c, next)
		}
		row := container.NewVBox(heading, editor, apply)
		// Tagging the container's objects is unnecessary: enable state derives from definitions.
		if c.ReadOnly || c.Inactive || value == nil {
			apply.Disable()
			if input != nil {
				input.Disable()
			}
			if c.Inactive {
				row.Add(widget.NewLabel("Недоступно в текущем режиме"))
			}
		}
		u.controls.Add(row)
	}
	if len(u.info.Controls) == 0 {
		u.controls.Add(widget.NewLabel("Доступных настроек нет"))
	}
	u.controls.Refresh()
}

func (u *windowUI) setControlsEnabled(available bool) {
	for i, definition := range u.info.Controls {
		if i >= len(u.controls.Objects) {
			break
		}
		row, ok := u.controls.Objects[i].(*fyne.Container)
		if !ok {
			continue
		}
		writable := available && !definition.ReadOnly && !definition.Inactive && (definition.Kind == "integer" || definition.Kind == "boolean" || definition.Kind == "menu")
		setEditable(row.Objects, writable)
	}
}
func setEditable(objects []fyne.CanvasObject, writable bool) {
	for _, object := range objects {
		if child, ok := object.(*fyne.Container); ok {
			setEditable(child.Objects, writable)
		}
		if input, ok := object.(fyne.Disableable); ok {
			enabled(input, writable)
		}
	}
}
func validatedInteger(text string, c core.Control) (int64, error) {
	value, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("Введите целое число")
	}
	if value < c.Min || value > c.Max {
		return 0, fmt.Errorf("Допустимый диапазон: %d…%d", c.Min, c.Max)
	}
	if c.Step > 0 && (uint64(value)-uint64(c.Min))%uint64(c.Step) != 0 {
		return 0, fmt.Errorf("Допустимый шаг: %d", c.Step)
	}
	return value, nil
}
func (u *windowUI) applyControl(c core.Control, value int64) {
	device := u.selectedDevice()
	u.operation(func() (func(), error) {
		if err := u.engine.SetControl(u.ctx, device, c.ID, value); err != nil {
			return nil, fmt.Errorf("Не удалось изменить %s: %w", c.Name, err)
		}
		info, err := u.engine.Backend().Describe(u.ctx, device)
		return func() {
			if err == nil {
				u.setInfo(info, true)
			}
		}, err
	})
}
