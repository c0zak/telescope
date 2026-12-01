package desktop

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"

	"camera-split/internal/core"
	"camera-split/internal/demo"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// Fyne initializes its localizer during package init; t.Setenv inside a normal
// in-process test is too late. A fresh test process exercises the real startup.
func TestRussianLocaleUIInitialization(t *testing.T) {
	if os.Getenv("CAMERA_SPLIT_RU_TEST_CHILD") == "1" {
		testRussianUI(t)
		return
	}
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(binary, "-test.run=^TestRussianLocaleUIInitialization$", "-test.v")
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		switch key {
		case "LANG", "LANGUAGE", "LC_ALL", "LC_MESSAGES", "CAMERA_SPLIT_RU_TEST_CHILD":
			continue
		}
		cmd.Env = append(cmd.Env, entry)
	}
	cmd.Env = append(cmd.Env, "LANG=ru_RU.UTF-8", "LANGUAGE=ru_RU:ru", "LC_ALL=ru_RU.UTF-8", "LC_MESSAGES=ru_RU.UTF-8", "CAMERA_SPLIT_RU_TEST_CHILD=1")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("fresh Russian UI process: %v\n%s", err, output)
	}
	if strings.Contains(string(output), "Translation failure") || strings.Contains(string(output), "not found in language") {
		t.Fatalf("translation diagnostics during complete UI creation/refresh:\n%s", output)
	}
	if !strings.Contains(string(output), "RUSSIAN_UI_INITIALIZATION_OK") {
		t.Fatalf("fresh-process checks did not execute:\n%s", output)
	}
	t.Logf("fresh Russian process output:\n%s", output)
}

func testRussianUI(t *testing.T) {
	t.Helper()
	if !strings.HasPrefix(lang.SystemLocale().String(), "ru") {
		t.Fatalf("process did not start in Russian: %s", lang.SystemLocale())
	}
	if got := lang.L("Copy"); got != "Копировать" {
		t.Fatalf("Russian locale was not preserved: Copy=%q", got)
	}
	if got := lang.L("(Select one)"); got != "(Выберите значение)" {
		t.Fatalf("Select placeholder translation missing: %q", got)
	}
	b := &uiBackend{Backend: demo.NewBackend(), controls: []core.Control{{
		ID: "auto_exposure", Name: "Экспозиция", Kind: "menu", Value: 1,
		Menu: map[int64]string{1: "Ручной режим", 3: "Автоматический режим"},
	}}}
	u, queue := newTestUI(t, b)
	u.reload()
	complete(t, queue)
	u.window.Show()
	// This rebuilds every supported control, including a new menu Select.
	test.Tap(u.refreshControls)
	complete(t, queue)
	row := u.controls.Objects[0].(*fyne.Container)
	menu := row.Objects[1].(*widget.Select)
	menu.ClearSelected()
	menu.Refresh()
	u.camera.Refresh()
	u.mode.Refresh()
	u.count.Refresh()
	_ = u.window.Canvas().Capture()
	fmt.Println("RUSSIAN_UI_INITIALIZATION_OK")
}
