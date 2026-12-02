//go:build focusprobe

// This executable is only a synthetic toolkit test. It has no Mount client.
package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"os"
	"wasd/internal/ui"
)

func main() {
	app.SetMetadata(fyne.AppMetadata{ID: "org.telescope.wasd.focus-probe", Name: "WASD FOCUS synthetic probe", Migrations: map[string]bool{"fyneDo": true}})
	ui.RunFocusProbe(app.NewWithID("org.telescope.wasd.focus-probe"), os.Stdout)
}
