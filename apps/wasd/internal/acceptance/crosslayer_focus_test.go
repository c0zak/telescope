package acceptance

import (
	"context"
	"crypto/sha256"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
	"time"

	pb "mount-service/gen/mount/v1"
	"wasd/internal/client"
	"wasd/internal/config"
	"wasd/internal/control"
)

type focusRuntime struct {
	t        *testing.T
	c        *control.Controller
	observer *client.Client
	epoch    string
	log      string
}

func focusTestWait(t *testing.T, label string, p func() bool) {
	t.Helper()
	d := time.Now().Add(8 * time.Second)
	for time.Now().Before(d) {
		if p() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("timeout: " + label)
}
func (r *focusRuntime) wait(label string, p func() bool) { r.t.Helper(); focusTestWait(r.t, label, p) }
func (r *focusRuntime) read() client.Snapshot {
	r.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	s, err := r.observer.Read(ctx)
	if err != nil {
		r.t.Fatal(err)
	}
	return s
}
func (r *focusRuntime) operation(id string) *pb.Operation {
	r.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	o, err := r.observer.GetOperation(ctx, r.epoch, id)
	if err != nil {
		r.t.Fatal(err)
	}
	return o
}
func (r *focusRuntime) mutate(body *pb.Mutation) *pb.Operation {
	r.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	p, err := r.observer.Prepare(ctx, r.epoch, body)
	if err != nil {
		r.t.Fatal(err)
	}
	o, err := r.observer.Execute(ctx, p)
	if err != nil {
		r.t.Fatal(err)
	}
	if o.State == pb.OperationState_FAILED || o.State == pb.OperationState_UNKNOWN || o.State == pb.OperationState_CANCELLED {
		r.t.Fatalf("unexpected synthetic mutation result: %v", o)
	}
	return o
}
func (r *focusRuntime) armAllow(tracking bool) {
	r.t.Helper()
	r.c.Arm()
	r.wait("explicit ARM", func() bool { return r.c.Snapshot().Service.Armed })
	if tracking {
		r.c.SetTracking(true)
		r.wait("tracking intent", func() bool { return r.c.Snapshot().Service.Tracking.GetIntent() })
	}
	r.c.AllowManual(pb.Axis_RA, pb.Axis_DEC, pb.Axis_FOCUS)
	r.wait("all three explicitly prepared", func() bool {
		s := r.c.Snapshot()
		return s.ManualAllowed && !s.Preparing && s.Axes[pb.Axis_RA].Prepared && s.Axes[pb.Axis_DEC].Prepared && s.Axes[pb.Axis_FOCUS].Prepared
	})
}
func (r *focusRuntime) finiteID() string {
	r.t.Helper()
	var id string
	r.wait("own Focus finite operation visible", func() bool {
		s := r.c.Snapshot()
		a := s.Axes[pb.Axis_FOCUS]
		if a.State != nil {
			id = a.State.ActiveOperationId
		}
		return a.Finite && id != ""
	})
	return id
}
func newFocusRuntime(t *testing.T, bin string, wrap func(*client.Client) client.Transport) *focusRuntime {
	t.Helper()
	dir, err := os.MkdirTemp("", "wasd-focus-crosslayer-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	socket := filepath.Join(dir, "mount.sock")
	path := filepath.Join(dir, "daemon.log")
	log, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, "--simulate", "--socket", socket)
	cmd.Stdout = log
	cmd.Stderr = log
	if err = cmd.Start(); err != nil {
		log.Close()
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	t.Cleanup(func() {
		_ = cmd.Process.Signal(syscall.SIGTERM)
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("synthetic daemon shutdown: %v", err)
			}
		case <-time.After(3 * time.Second):
			_ = cmd.Process.Kill()
			<-done
			t.Error("synthetic daemon did not stop in 3s")
		}
		log.Close()
	})
	cfg := config.Default()
	cfg.Socket = socket
	cfg.IdentityFile = filepath.Join(dir, "wasd-identity.json")
	cfg.PollIntervalMS = 50
	cfg.RPCDeadlineMS = 1500
	base, err := client.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	var tr client.Transport = base
	if wrap != nil {
		tr = wrap(base)
	}
	c := control.New(tr, cfg)
	c.SetFocused(true)
	ctx, cancel := context.WithCancel(context.Background())
	if err = c.Start(ctx); err != nil {
		cancel()
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close(); cancel() })
	r := &focusRuntime{t: t, c: c, log: path}
	r.wait("SIMULATED new Focus profile before any mutation", func() bool { s := c.Snapshot(); return s.Trusted && s.Simulated && s.FocusAvailable })
	if c.Snapshot().Service.Armed {
		t.Fatal("synthetic controller unexpectedly armed on startup")
	}
	r.epoch = c.Snapshot().Service.ServiceInstanceId
	cfg.IdentityFile = filepath.Join(dir, "independent-client.json")
	r.observer, err = client.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.observer.Close() })
	// Mega port acceptance: exact current identity must be read before any mutation.
	info := r.read().Info
	if info == nil || !info.Simulated || info.Board != "MEGA2560" || info.Firmware != "1.2.1" || info.Protocol != 1 {
		t.Fatalf("current synthetic service identity is not the approved Mega profile: %v", info)
	}
	return r
}

type focusReleaseReplyHold struct {
	*client.Client
	entered chan struct{}
	gate    chan struct{}
	once    sync.Once
}

func (h *focusReleaseReplyHold) Execute(ctx context.Context, m *pb.Mutation) (*pb.Operation, error) {
	o, err := h.Client.Execute(ctx, m)
	if err == nil && m.Action == pb.Action_RELEASE_LEASE && m.Axis == pb.Axis_FOCUS {
		h.once.Do(func() {
			close(h.entered)
			select {
			case <-h.gate:
			case <-ctx.Done():
				err = ctx.Err()
			}
		})
	}
	return o, err
}

type focusMoveReplyHold struct {
	*client.Client
	entered chan *pb.Operation
	gate    chan struct{}
	once    sync.Once
}

func (h *focusMoveReplyHold) Execute(ctx context.Context, m *pb.Mutation) (*pb.Operation, error) {
	o, err := h.Client.Execute(ctx, m)
	if err == nil && m.Action == pb.Action_MOVE_RELATIVE && m.Axis == pb.Axis_FOCUS {
		h.once.Do(func() {
			h.entered <- o
			select {
			case <-h.gate:
			case <-ctx.Done():
				err = ctx.Err()
			}
		})
	}
	return o, err
}

func TestFocusWASDAgainstCurrentSyntheticMount(t *testing.T) {
	// One test-only build from CURRENT local source, not a released/target binary.
	// Explicit --simulate is mandatory on every launch; there is no real port.
	buildDir := t.TempDir()
	bin := filepath.Join(buildDir, "synthetic-mount")
	source, err := filepath.Abs("../../../mount-service")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	build := exec.CommandContext(ctx, "go", "build", "-mod=readonly", "-o", bin, "./cmd/mount-service")
	build.Dir = source
	build.Env = append(os.Environ(), "CGO_ENABLED=0", "GOTOOLCHAIN=local", "GOPROXY=off", "GOWORK=off", "GOSUMDB=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("current synthetic test service build: %v %s", err, out)
	}
	image, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("test-only current-source CGO0 Mount SHA256=%x; every launch explicitly --simulate", sha256.Sum256(image))
	t.Run("SpaceStopsOnlyMountWhileFocusHeld", func(t *testing.T) {
		r := newFocusRuntime(t, bin, nil)
		r.armAllow(true)
		r.c.KeyDown(control.E, false)
		r.c.KeyDown(control.W, false)
		r.c.KeyDown(control.D, false)
		r.wait("all independent manual channels running", func() bool {
			s := r.c.Snapshot()
			return s.Axes[pb.Axis_FOCUS].LastSentMhz == 100000 && s.Axes[pb.Axis_DEC].LastSentMhz == 50000 && s.Axes[pb.Axis_RA].LastSentMhz == 100000
		})
		token := r.c.Snapshot().Axes[pb.Axis_FOCUS].Lease.Token
		r.c.KeyDown(control.Space, false)
		r.wait("mount stop clears tracking/mount leases", func() bool {
			s := r.c.Snapshot()
			return !s.Service.Tracking.GetIntent() && s.Axes[pb.Axis_RA].Lease == nil && s.Axes[pb.Axis_DEC].Lease == nil
		})
		s := r.c.Snapshot()
		if s.Axes[pb.Axis_FOCUS].Lease == nil || s.Axes[pb.Axis_FOCUS].Lease.Token != token || s.Axes[pb.Axis_FOCUS].DesiredMhz != 100000 || s.Axes[pb.Axis_FOCUS].LastSentMhz != 100000 {
			t.Fatalf("Space cancelled held Focus: %+v", s)
		}
	})
	t.Run("StopFocusPreservesHeldMountAndTracking", func(t *testing.T) {
		r := newFocusRuntime(t, bin, nil)
		r.armAllow(true)
		r.c.KeyDown(control.W, false)
		r.c.KeyDown(control.Q, false)
		r.wait("DEC and Focus active", func() bool {
			s := r.c.Snapshot()
			return s.Axes[pb.Axis_DEC].LastSentMhz == 50000 && s.Axes[pb.Axis_FOCUS].LastSentMhz == -100000
		})
		token := r.c.Snapshot().Axes[pb.Axis_DEC].Lease.Token
		r.c.StopFocus()
		r.wait("Focus-only stop", func() bool { return r.c.Snapshot().Axes[pb.Axis_FOCUS].Lease == nil })
		s := r.c.Snapshot()
		if s.Axes[pb.Axis_DEC].Lease == nil || s.Axes[pb.Axis_DEC].Lease.Token != token || s.Axes[pb.Axis_DEC].LastSentMhz != 50000 || !s.Service.Tracking.GetIntent() {
			t.Fatalf("STOP FOCUS disturbed mount: %+v", s)
		}
	})
	t.Run("FiniteDoneReleasesLeaseAndQEPreemptsOwnedFinite", func(t *testing.T) {
		r := newFocusRuntime(t, bin, nil)
		r.armAllow(true)
		r.c.FocusNudge(1)
		r.wait("finite1 exact and idle lease release", func() bool {
			s := r.c.Snapshot()
			a := s.Axes[pb.Axis_FOCUS]
			return a.State != nil && a.State.PositionSteps == 1 && !a.Finite && !a.FinitePending && a.Lease == nil
		})
		r.c.SetFocusRate(20000)
		r.c.FocusNudge(20)
		id := r.finiteID()
		r.c.KeyDown(control.E, false)
		r.wait("fresh QE after finite stop", func() bool { return r.c.Snapshot().Axes[pb.Axis_FOCUS].LastSentMhz == 20000 })
		if r.operation(id).State != pb.OperationState_CANCELLED {
			t.Fatal("QE RATE began before own finite was cancelled")
		}
		if !r.c.Snapshot().Service.Tracking.GetIntent() {
			t.Fatal("Focus preemption cancelled tracking")
		}
	})
	t.Run("KeyUpBeforeStopReplyNeverQueuesRate", func(t *testing.T) {
		hold := &focusReleaseReplyHold{entered: make(chan struct{}), gate: make(chan struct{})}
		r := newFocusRuntime(t, bin, func(c *client.Client) client.Transport { hold.Client = c; return hold })
		defer func() {
			select {
			case <-hold.gate:
			default:
				close(hold.gate)
			}
		}()
		r.armAllow(false)
		r.c.SetFocusRate(20000)
		r.c.FocusNudge(20)
		id := r.finiteID()
		r.c.KeyDown(control.E, false)
		select {
		case <-hold.entered:
		case <-time.After(2 * time.Second):
			t.Fatal("preemption stop reply not held")
		}
		r.c.KeyUp(control.E)
		close(hold.gate)
		r.wait("preempted finite terminal", func() bool { return r.operation(id).State == pb.OperationState_CANCELLED })
		time.Sleep(150 * time.Millisecond)
		s := r.c.Snapshot()
		if s.Axes[pb.Axis_FOCUS].DesiredMhz != 0 || s.Axes[pb.Axis_FOCUS].LastSentMhz != 0 {
			t.Fatal("released QE resumed after late stop response")
		}
	})
	for _, cause := range []string{"focus-loss", "close"} {
		t.Run("OwnedFiniteCancelledOn_"+cause, func(t *testing.T) {
			r := newFocusRuntime(t, bin, nil)
			r.armAllow(true)
			r.c.SetFocusRate(20000)
			r.c.FocusNudge(20)
			id := r.finiteID()
			if cause == "close" {
				r.c.Close()
			} else {
				r.c.SetFocused(false)
			}
			r.wait("own finite cancellation", func() bool { return r.operation(id).State == pb.OperationState_CANCELLED })
			if !r.read().Status.Tracking.GetIntent() {
				t.Fatal("own Focus cancellation stopped mount tracking")
			}
		})
	}
	t.Run("FocusLossAndCloseDoNotCancelAnotherOwner", func(t *testing.T) {
		r := newFocusRuntime(t, bin, nil)
		r.armAllow(true)
		lease := r.mutate(&pb.Mutation{Action: pb.Action_ACQUIRE_LEASE, Axis: pb.Axis_FOCUS, LeaseTtlMs: 10000}).Lease
		if lease == nil {
			t.Fatal("independent owner got no lease")
		}
		o := r.mutate(&pb.Mutation{Action: pb.Action_MOVE_RELATIVE, Axis: pb.Axis_FOCUS, DeltaSteps: 20, RateMhz: 10000, LeaseToken: lease.Token, LeaseGeneration: lease.Generation})
		r.c.SetFocused(false)
		r.c.Close()
		if r.operation(o.Id).State != pb.OperationState_RUNNING || !r.read().Status.Tracking.GetIntent() {
			t.Fatal("client close cancelled another owner or tracking")
		}
		r.mutate(&pb.Mutation{Action: pb.Action_RELEASE_LEASE, Axis: pb.Axis_FOCUS, LeaseToken: lease.Token, LeaseGeneration: lease.Generation})
	})
	t.Run("PriorityStopFocusBeforeOrdinaryMoveReply", func(t *testing.T) {
		hold := &focusMoveReplyHold{entered: make(chan *pb.Operation, 1), gate: make(chan struct{})}
		r := newFocusRuntime(t, bin, func(c *client.Client) client.Transport { hold.Client = c; return hold })
		defer func() {
			select {
			case <-hold.gate:
			default:
				close(hold.gate)
			}
		}()
		r.armAllow(true)
		r.c.SetFocusRate(20000)
		r.c.FocusNudge(20)
		var admitted *pb.Operation
		select {
		case admitted = <-hold.entered:
		case <-time.After(2 * time.Second):
			t.Fatal("ordinary Move response not held after admission")
		}
		r.c.StopFocus()
		r.wait("explicit Focus stop bypasses outstanding ordinary RPC response", func() bool { return r.operation(admitted.Id).State == pb.OperationState_CANCELLED })
		if !r.read().Status.Tracking.GetIntent() {
			t.Fatal("Focus-only priority stop cancelled tracking")
		}
		close(hold.gate)
		time.Sleep(100 * time.Millisecond)
		s := r.c.Snapshot()
		if s.Axes[pb.Axis_FOCUS].Finite || s.Axes[pb.Axis_FOCUS].FinitePending || s.Axes[pb.Axis_FOCUS].Lease != nil {
			t.Fatal("late ordinary reply resurrected stopped Focus operation")
		}
	})
	t.Run("PriorityOwnedReleaseBeforeOrdinaryReplyPreservesNewOwner", func(t *testing.T) {
		hold := &focusMoveReplyHold{entered: make(chan *pb.Operation, 1), gate: make(chan struct{})}
		r := newFocusRuntime(t, bin, func(c *client.Client) client.Transport { hold.Client = c; return hold })
		defer func() {
			select {
			case <-hold.gate:
			default:
				close(hold.gate)
			}
		}()
		r.armAllow(true)
		r.c.SetFocusRate(20000)
		r.c.FocusNudge(20)
		var admitted *pb.Operation
		select {
		case admitted = <-hold.entered:
		case <-time.After(2 * time.Second):
			t.Fatal("ordinary Move response not held after admission")
		}
		r.c.SetFocused(false)
		r.wait("owned release cancels finite before ordinary response returns", func() bool { return r.operation(admitted.Id).State == pb.OperationState_CANCELLED })
		lease := r.mutate(&pb.Mutation{Action: pb.Action_ACQUIRE_LEASE, Axis: pb.Axis_FOCUS, LeaseTtlMs: 10000}).Lease
		future := r.mutate(&pb.Mutation{Action: pb.Action_MOVE_RELATIVE, Axis: pb.Axis_FOCUS, DeltaSteps: 20, RateMhz: 10000, LeaseToken: lease.Token, LeaseGeneration: lease.Generation})
		close(hold.gate)
		time.Sleep(100 * time.Millisecond)
		r.c.Close()
		if r.operation(future.Id).State != pb.OperationState_RUNNING || !r.read().Status.Tracking.GetIntent() {
			t.Fatal("late old admission/cleanup or Close cancelled new foreign owner/tracking")
		}
		r.mutate(&pb.Mutation{Action: pb.Action_RELEASE_LEASE, Axis: pb.Axis_FOCUS, LeaseToken: lease.Token, LeaseGeneration: lease.Generation})
	})

}

func TestLegacyFocusControlsCannotAffectWorkingMountInput(t *testing.T) {
	f := setup(t)
	f.manual()
	if f.c.Snapshot().FocusAvailable {
		t.Fatal("legacy fixture fabricated Focus capability")
	}
	f.c.KeyDown(control.W, false)
	f.sent(pb.Axis_DEC, 50000)
	f.c.KeyDown(control.Q, false)
	f.c.KeyDown(control.E, false)
	f.c.FocusNudge(1)
	time.Sleep(80 * time.Millisecond)
	for _, m := range f.m.audit() {
		if m.Axis == pb.Axis_FOCUS {
			t.Fatalf("legacy Focus input sent a mutation: %v", m)
		}
	}
	if f.c.Snapshot().Axes[pb.Axis_DEC].LastSentMhz != 50000 {
		t.Fatal("unavailable Focus interrupted mount input")
	}
}
