package acceptance

import (
	"context"
	"crypto/sha256"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	pb "mount-service/gen/mount/v1"
	"wasd/internal/client"
	"wasd/internal/config"
	"wasd/internal/control"
)

func TestProductionClientAgainstStandaloneSimulatedMount(t *testing.T) {
	// The only daemon invocation in these tests has an explicit --simulate flag.
	// No real port is accepted, inferred, opened, or used as a fallback.
	bin, err := filepath.Abs("../../../mount-service/bin/mount-service")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(bin); err != nil {
		t.Skip("standalone synthetic Mount binary unavailable")
	}
	image, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("SIM daemon executable SHA256=%x", sha256.Sum256(image))
	dir, err := os.MkdirTemp("", "wasd-native-sim-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	// Execute the exact bytes whose hash was logged, isolated from parallel product builds.
	bin = filepath.Join(dir, "mount-service")
	if err = os.WriteFile(bin, image, 0700); err != nil {
		t.Fatal(err)
	}
	socket := filepath.Join(dir, "mount.sock")
	log, err := os.Create(filepath.Join(dir, "daemon.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	cmd := exec.Command(bin, "--simulate", "--socket", socket)
	cmd.Stdout = log
	cmd.Stderr = log
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	defer func() {
		_ = cmd.Process.Signal(syscall.SIGTERM)
		select {
		case err := <-exited:
			if err != nil {
				t.Errorf("synthetic daemon shutdown: %v", err)
			}
		case <-time.After(3 * time.Second):
			_ = cmd.Process.Kill()
			<-exited
			t.Error("synthetic daemon shutdown exceeded 3s")
		}
	}()
	cfg := config.Default()
	cfg.Socket = socket
	cfg.IdentityFile = filepath.Join(dir, "identity.json")
	cfg.PollIntervalMS = 50
	cfg.RPCDeadlineMS = 1000
	transport, err := client.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	c := control.New(transport, cfg)
	c.SetFocused(true)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err = c.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	until := func(label string, p func() bool) {
		t.Helper()
		d := time.Now().Add(4 * time.Second)
		for time.Now().Before(d) {
			if p() {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		raw, _ := os.ReadFile(filepath.Join(dir, "daemon.log"))
		t.Fatalf("%s timeout; state=%+v daemon=%s", label, c.Snapshot(), raw)
	}
	until("explicit SIMULATED Info before mutation", func() bool { s := c.Snapshot(); return s.Trusted && s.Simulated })
	if c.Snapshot().Service.Armed {
		t.Fatal("simulated daemon unexpectedly armed on startup")
	}
	c.Arm()
	until("explicit ARM", func() bool { return c.Snapshot().Service.Armed })
	c.SetTracking(true)
	until("service tracking", func() bool { return c.Snapshot().Service.Tracking.GetIntent() })
	c.AllowManual(pb.Axis_RA, pb.Axis_DEC)
	until("prepared manual control", func() bool { return c.Snapshot().ManualAllowed && !c.Snapshot().Preparing })
	c.KeyDown(control.W, false)
	until("DEC manual", func() bool {
		return c.Snapshot().Axes[pb.Axis_DEC].Lease != nil && c.Snapshot().Axes[pb.Axis_DEC].LastSentMhz == 50000
	})
	if !c.Snapshot().Service.Tracking.GetIntent() {
		t.Fatal("DEC-only input cancelled RA tracking")
	}
	c.KeyDown(control.D, false)
	until("simultaneous RA manual", func() bool {
		return c.Snapshot().Axes[pb.Axis_RA].Lease != nil && c.Snapshot().Axes[pb.Axis_RA].LastSentMhz == 100000
	})
	both := c.Snapshot()
	raExpires := both.Axes[pb.Axis_RA].Lease.ExpiresAtUnixNano
	decExpires := both.Axes[pb.Axis_DEC].Lease.ExpiresAtUnixNano
	until("both leases renew through real telemetry/operation interleaving", func() bool {
		s := c.Snapshot()
		ra, dec := s.Axes[pb.Axis_RA].Lease, s.Axes[pb.Axis_DEC].Lease
		return s.ManualAllowed && ra != nil && dec != nil && ra.ExpiresAtUnixNano > raExpires && dec.ExpiresAtUnixNano > decExpires
	})
	t.Log("Both live axis leases renewed while real Mount telemetry/operation streams were active; no false manual revocation")
	c.KeyUp(control.W)
	until("DEC independent release", func() bool { return c.Snapshot().Axes[pb.Axis_DEC].Lease == nil })
	if c.Snapshot().Axes[pb.Axis_RA].Lease == nil {
		t.Fatal("DEC release lost RA lease")
	}
	c.KeyUp(control.D)
	until("service restores tracking after RA release", func() bool {
		s := c.Snapshot()
		return s.Axes[pb.Axis_RA].Lease == nil && s.Service.Tracking.GetIntent() && !s.Service.Tracking.GetPausedByManual() && s.Service.Tracking.GetTargetRateReached()
	})
	if err = c.Close(); err != nil {
		t.Fatal(err)
	}
	observer, err := client.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer observer.Close()
	readctx, readcancel := context.WithTimeout(context.Background(), time.Second)
	defer readcancel()
	s, err := observer.Read(readctx)
	if err != nil {
		t.Fatal(err)
	}
	if !s.Info.Simulated || !s.Status.Tracking.GetIntent() {
		t.Fatal("WASD close stopped service-owned tracking")
	}
	t.Log("SIMULATED ONLY: production WASD backend/client -> private Unix gRPC -> standalone Mount daemon -> production serial actor/in-memory byte simulator; normal release and GUI-client close preserved service tracking")
}
