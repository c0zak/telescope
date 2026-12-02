package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"
	pb "mount-service/gen/mount/v1"
	"mount-service/internal/config"
	"mount-service/internal/control"
	"mount-service/internal/device"
	serialadapter "mount-service/internal/serial"
	"mount-service/internal/service"
)

var version = "1.2.1"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "mount-service:", err)
		os.Exit(1)
	}
}
func run() error {
	configFile := flag.String("config", "", "JSON configuration file")
	simulate := flag.Bool("simulate", false, "use only the in-process synthetic controller; never open a hardware port")
	socket := flag.String("socket", "", "private Unix socket override")
	port := flag.String("port", "", "explicit verified Uno by-id path")
	confirmed := flag.Bool("confirmed-firmware", false, "operator confirms this explicit device was flashed and verified with compatible EQ3Controller firmware")
	showVersion := flag.Bool("version", false, "print version and exit without opening any port")
	traceSerial := flag.Bool("trace-serial", false, "bounded nonblocking debug serial trace")
	flag.Parse()
	if *showVersion {
		fmt.Println("mount-service", version)
		return nil
	}
	if flag.NArg() != 0 {
		return fmt.Errorf("unexpected positional arguments")
	}
	cfg, err := config.Load(*configFile)
	if err != nil {
		return err
	}
	if *simulate {
		cfg.Simulate = true
	}
	if *socket != "" {
		cfg.Socket = *socket
	}
	if *port != "" {
		cfg.Port = *port
	}
	if *confirmed {
		cfg.ConfirmedFirmware = true
	}
	if err = cfg.Validate(); err != nil {
		return err
	}
	if os.Geteuid() == 0 || os.Getuid() == 0 {
		return fmt.Errorf("run as an unprivileged user with dialout access, not root")
	}
	if !cfg.Simulate && (cfg.Port == "" || !cfg.ConfirmedFirmware) {
		return fmt.Errorf("hardware is disabled: explicit --port and --confirmed-firmware (or explicit config equivalents) required; use --simulate for local testing")
	}
	if cfg.Socket == "" {
		cfg.Socket, err = service.DefaultSocket(cfg.Simulate)
		if err != nil {
			return err
		}
	}
	listener, cleanup, err := service.Listen(cfg.Socket)
	if err != nil {
		return err
	}
	defer cleanup()
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	actorCtx, actorCancel := context.WithCancel(context.Background())
	defer actorCancel()
	var adapter device.Adapter
	if cfg.Simulate {
		adapter = serialadapter.NewSimulator()
	} else {
		serialCfg := serialadapter.Config{Port: cfg.Port, ConfirmedFirmware: cfg.ConfirmedFirmware, HeartbeatInterval: time.Duration(cfg.HeartbeatIntervalMS) * time.Millisecond, RequestTimeout: time.Duration(cfg.RequestTimeoutMS) * time.Millisecond, PollInterval: time.Duration(cfg.PollIntervalMS) * time.Millisecond, ReconnectDelay: time.Second, StartupWait: 3 * time.Second, QueueSize: cfg.QueueSize}
		if *traceSerial {
			trace := make(chan string, 64)
			serialCfg.Trace = func(line string) {
				if len(line) > 512 {
					line = line[:512]
				}
				select {
				case trace <- line:
				default:
				}
			}
			go func() {
				for {
					select {
					case <-actorCtx.Done():
						return
					case line := <-trace:
						logger.Info("serial_trace", "line", line)
					}
				}
			}()
		}
		adapter, err = serialadapter.New(serialCfg)
		if err != nil {
			return err
		}
	}
	controller := control.New(adapter, cfg)
	if err = controller.Start(actorCtx); err != nil {
		return err
	}
	go func() {
		for {
			select {
			case <-actorCtx.Done():
				return
			case record := <-controller.Audit():
				logger.Info(record.Kind, "operation", record.Operation, "request", record.Request, "message", record.Message, "session", record.Session, "link_state", record.LinkState)
			}
		}
	}()
	server := grpc.NewServer(grpc.MaxRecvMsgSize(64<<10), grpc.MaxSendMsgSize(1<<20), grpc.MaxConcurrentStreams(32))
	pb.RegisterMountServer(server, service.NewServer(controller))
	serveErr := make(chan error, 1)
	go func() { serveErr <- server.Serve(listener) }()
	logger.Info("mount_service_started", "instance", controller.InstanceID(), "socket", cfg.Socket, "simulated", cfg.Simulate)
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)
	select {
	case <-signals:
	case err = <-serveErr:
	}
	server.Stop()
	closeErr := controller.Close()
	actorCancel()
	logger.Info("mount_service_stopped", "instance", controller.InstanceID(), "disarm_error", closeErr, "audit_dropped", controller.AuditDropped())
	if err != nil {
		return err
	}
	return closeErr
}
