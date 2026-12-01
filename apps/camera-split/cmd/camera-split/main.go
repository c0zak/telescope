package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"camera-split/internal/core"
	"camera-split/internal/demo"
	"camera-split/internal/desktop"
	linuxbackend "camera-split/internal/linux"
	"camera-split/internal/service"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

var version = "dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "camera-split:", err)
		os.Exit(1)
	}
}
func run() error {
	demoMode := flag.Bool("demo", false, "use synthetic camera and simulated sinks; no OS camera access")
	showVersion := flag.Bool("version", false, "print version and exit")
	worker := flag.Bool("worker", false, "run the independent headless background worker")
	stopWorker := flag.Bool("stop-worker", false, "explicitly stop the background worker and its streams")
	workerStatus := flag.Bool("worker-status", false, "print worker JSON status without activating preview")
	prepare := flag.Int("prepare-outputs", 0, "administrator helper: create/reuse 1..10 persistent owned virtual cameras")
	flag.Parse()
	helperRequested := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "prepare-outputs" {
			helperRequested = true
		}
	})
	if *showVersion {
		fmt.Println("camera-split", version)
		return nil
	}
	if flag.NArg() != 0 {
		return fmt.Errorf("unexpected arguments")
	}
	if helperRequested {
		if *prepare < 1 || *prepare > 10 || *worker || *stopWorker || *workerStatus || *demoMode {
			return fmt.Errorf("prepare-outputs requires a count of 1..10 and no other operating mode")
		}
		devices, err := linuxbackend.NewBackend().PrepareOutputs(context.Background(), *prepare)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(devices)
	}
	if os.Geteuid() == 0 || os.Getuid() == 0 {
		return fmt.Errorf("GUI and camera worker must run as an unprivileged user; only --prepare-outputs may run as administrator")
	}
	modes := 0
	for _, enabled := range []bool{*worker, *stopWorker, *workerStatus} {
		if enabled {
			modes++
		}
	}
	if modes > 1 {
		return fmt.Errorf("choose one of --worker, --stop-worker, or --worker-status")
	}
	if *workerStatus {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		status, err := service.WorkerStatus(ctx, *demoMode)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(status)
	}
	if *stopWorker {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		return service.Shutdown(ctx, *demoMode)
	}
	if *worker {
		ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer cancel()
		var backend core.Backend
		if *demoMode {
			backend = demo.NewBackend()
		} else {
			backend = linuxbackend.NewBackend()
		}
		path, err := service.SocketPath(*demoMode)
		if err != nil {
			return err
		}
		return service.Serve(ctx, path, backend)
	}
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	client, err := service.ConnectOrStart(ctx, executable, *demoMode)
	cancel()
	if err != nil {
		return err
	}
	defer client.Close()
	app.SetMetadata(fyne.AppMetadata{ID: "org.telescope.camera-split", Name: "Camera Split", Version: version, Migrations: map[string]bool{"fyneDo": true}})
	a := app.NewWithID("org.telescope.camera-split")
	w := desktop.NewWindow(a, client, *demoMode)
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)
	go func() { <-signals; _ = client.Close(); fyne.Do(a.Quit) }()
	w.ShowAndRun()
	return nil
}
