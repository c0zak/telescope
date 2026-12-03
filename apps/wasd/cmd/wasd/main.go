package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"wasd/internal/client"
	"wasd/internal/config"
	"wasd/internal/control"
	"wasd/internal/ui"
)

var version = "0.2.3"

func main() {
	path := flag.String("config", "", "local preferences JSON (default: user config/eq3-wasd/preferences.json)")
	socket := flag.String("socket", "", "private Mount Service Unix socket override")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()
	if *showVersion {
		fmt.Println("eq3-wasd", version)
		return
	}
	if flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "unexpected arguments")
		os.Exit(2)
	}
	defaultPath := ""
	if *path == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defaultPath = filepath.Join(base, "eq3-wasd", "preferences.json")
		*path = defaultPath
	}
	cfg, err := config.Load(*path)
	if os.IsNotExist(err) && *path == defaultPath {
		cfg = config.Default()
		err = nil
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "preferences:", err)
		os.Exit(1)
	}
	if *socket != "" {
		cfg.Socket = *socket
	}
	if err := cfg.Validate(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	transport, err := client.New(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	controller := control.New(transport, cfg)
	if err := controller.Start(context.Background()); err != nil {
		_ = transport.Close()
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer controller.Close()
	app.SetMetadata(fyne.AppMetadata{ID: "org.telescope.eq3-wasd", Name: "EQ3 WASD", Version: version, Migrations: map[string]bool{"fyneDo": true}})
	a := app.NewWithID("org.telescope.eq3-wasd")
	window := ui.NewWindow(a, controller, cfg)
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)
	go func() { <-signals; _ = controller.Close(); fyne.Do(a.Quit) }()
	window.ShowAndRun()
	state := controller.Snapshot()
	cfg.RateRA = state.RateRA
	cfg.RateDEC = state.RateDEC
	cfg.InvertRA = state.InvertRA
	cfg.InvertDEC = state.InvertDEC
	cfg.RateFocus = state.RateFocus
	cfg.InvertFocus = state.InvertFocus
	size := window.Canvas().Size()
	cfg.Width = size.Width
	cfg.Height = size.Height
	if err := config.Save(*path, cfg); err != nil {
		fmt.Fprintln(os.Stderr, "save client preferences:", err)
	}
}
