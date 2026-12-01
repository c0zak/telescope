package desktop

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/lang"
)

// Fyne 2.8.3's Select constructor translates its default placeholder before an
// application can set PlaceHolder. Its bundled Russian catalog lacks this key.
// Register the application supplement at package initialization, before creating
// any widgets, including dynamically rebuilt camera-control selectors.
func init() {
	if err := lang.AddTranslationsForLocale([]byte(`{"(Select one)":"(Выберите значение)"}`), fyne.Locale("ru")); err != nil {
		panic("camera-split: invalid Russian translation catalog: " + err.Error())
	}
}
