package acceptance

import (
	"context"
	pb "mount-service/gen/mount/v1"
	"sync"
	"testing"
	"time"
	"wasd/internal/client"
	"wasd/internal/config"
	"wasd/internal/control"
)

type preparedBarrier struct {
	client.Transport
	action  pb.Action
	axis    pb.Axis
	entered chan struct{}
	gate    chan struct{}
	once    sync.Once
}

func (b *preparedBarrier) Prepare(ctx context.Context, epoch string, m *pb.Mutation) (*pb.Mutation, error) {
	p, err := b.Transport.Prepare(ctx, epoch, m)
	if err != nil {
		return p, err
	}
	if m.Action == b.action && (b.axis == pb.Axis_AXIS_UNSPECIFIED || m.Axis == b.axis) {
		b.once.Do(func() {
			close(b.entered)
			select {
			case <-b.gate:
			case <-ctx.Done():
				err = ctx.Err()
			}
		})
	}
	return p, err
}

func TestDelayedPreparedMotionAndEnableAreRevalidatedBeforeExecute(t *testing.T) {
	for _, tc := range []struct {
		action pb.Action
		revoke string
	}{{pb.Action_SET_RATE, "focus"}, {pb.Action_SET_RATE, "keyup"}, {pb.Action_SET_RATE, "stop"}, {pb.Action_ENABLE_AXIS, "focus"}} {
		action := tc.action
		t.Run(action.String()+"/"+tc.revoke, func(t *testing.T) {
			b := &preparedBarrier{action: action, entered: make(chan struct{}), gate: make(chan struct{})}
			f := setupWith(t, nil, func(tr client.Transport) client.Transport { b.Transport = tr; return b })
			defer func() {
				select {
				case <-b.gate:
				default:
					close(b.gate)
				}
			}()
			if action == pb.Action_SET_RATE {
				f.manual()
				f.c.KeyDown(control.D, false)
			} else {
				f.c.Arm()
				f.until("armed", func() bool { return f.c.Snapshot().Service.Armed })
				f.c.AllowManual(pb.Axis_RA)
			}
			select {
			case <-b.entered:
			case <-time.After(time.Second):
				t.Fatal("identity preparation barrier not entered")
			}
			// Local identity work finished, but Execute has not been invoked. Revocation
			// here is fundamentally different from cancelling an accepted wire RPC.
			switch tc.revoke {
			case "focus":
				f.c.SetFocused(false)
			case "keyup":
				f.c.KeyUp(control.D)
			case "stop":
				f.c.Stop()
			}
			close(b.gate)
			time.Sleep(100 * time.Millisecond)
			if got := f.m.count(action, pb.Axis_RA); got != 0 {
				t.Fatalf("revoked prepared action reached gRPC Execute: %s (%d)", action, got)
			}
		})
	}
}

func TestCachedTelemetryExpiresWhileNextReadIsBlocked(t *testing.T) {
	f := setupWith(t, func(cfg *config.Config) { cfg.RPCDeadlineMS = 5000; cfg.StaleAfterMS = 1000 }, nil)
	f.manual()
	f.c.KeyDown(control.W, false)
	f.sent(pb.Axis_DEC, 50000)
	gate := make(chan struct{})
	entered := make(chan struct{}, 1)
	f.m.mu.Lock()
	f.m.readGate = gate
	f.m.readEntered = entered
	f.m.mu.Unlock()
	defer func() {
		select {
		case <-gate:
		default:
			close(gate)
		}
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("GetStatus read barrier not entered")
	}
	time.Sleep(1200 * time.Millisecond)
	// The read RPC is still inside its 5s deadline. Safety must follow the 1s
	// monotonic snapshot-age policy independently of a successful future apply.
	if f.c.Snapshot().ManualAllowed {
		t.Error("cached trusted state permits manual control beyond stale policy while Read blocks")
	}
	if f.m.count(pb.Action_RELEASE_LEASE, pb.Axis_DEC) == 0 {
		t.Error("expired cached state did not release existing lease while Read blocks")
	}
	renew := f.m.count(pb.Action_RENEW_LEASE, pb.Axis_DEC)
	rate := f.m.count(pb.Action_SET_RATE, pb.Axis_DEC)
	f.c.SetRates(80000, 40000)
	time.Sleep(220 * time.Millisecond)
	if f.m.count(pb.Action_RENEW_LEASE, pb.Axis_DEC) != renew {
		t.Error("renewals continue from expired cached state")
	}
	if f.m.count(pb.Action_SET_RATE, pb.Axis_DEC) != rate {
		t.Error("new motion dispatched from expired cached state")
	}
}

func TestDelayedRaPreparationDoesNotMakeDecOrRaRequestStale(t *testing.T) {
	b := &preparedBarrier{action: pb.Action_ACQUIRE_LEASE, axis: pb.Axis_RA, entered: make(chan struct{}), gate: make(chan struct{})}
	f := setupWith(t, nil, func(tr client.Transport) client.Transport { b.Transport = tr; return b })
	defer func() {
		select {
		case <-b.gate:
		default:
			close(b.gate)
		}
	}()
	f.manual()
	f.c.KeyDown(control.W, false)
	f.sent(pb.Axis_DEC, 50000)
	decBefore := f.m.count(pb.Action_RENEW_LEASE, pb.Axis_DEC)
	f.c.KeyDown(control.D, false)
	select {
	case <-b.entered:
	case <-time.After(time.Second):
		t.Fatal("RA prepared request not held")
	}
	f.until("DEC renewal admitted while RA lower-numbered Prepare is held", func() bool { return f.m.count(pb.Action_RENEW_LEASE, pb.Axis_DEC) > decBefore })
	close(b.gate)
	f.sent(pb.Axis_RA, 100000)
	var ra, dec *pb.Mutation
	for _, r := range f.m.audit() {
		if r.Action == pb.Action_ACQUIRE_LEASE && r.Axis == pb.Axis_RA {
			ra = r
		}
		if r.Action == pb.Action_RENEW_LEASE && r.Axis == pb.Axis_DEC {
			dec = r
		}
	}
	if ra == nil || dec == nil || ra.ClientInstanceId == dec.ClientInstanceId {
		t.Fatalf("independent reordered requests share high-water owner: RA=%v DEC=%v", ra, dec)
	}
	t.Logf("RA admitted request=%d owner=%s; independent DEC renewal request=%d owner=%s", ra.ClientRequestId, ra.ClientInstanceId, dec.ClientRequestId, dec.ClientInstanceId)
}

func TestDelayedRenewalSurvivesSpeedChangeOnSameLease(t *testing.T) {
	for _, change := range []string{"shift", "speed", "plus"} {
		t.Run(change, func(t *testing.T) {
			b := &preparedBarrier{action: pb.Action_RENEW_LEASE, axis: pb.Axis_RA, entered: make(chan struct{}), gate: make(chan struct{})}
			f := setupWith(t, nil, func(tr client.Transport) client.Transport { b.Transport = tr; return b })
			defer func() {
				select {
				case <-b.gate:
				default:
					close(b.gate)
				}
			}()
			f.manual()
			f.c.KeyDown(control.D, false)
			f.c.KeyDown(control.W, false)
			f.sent(pb.Axis_RA, 100000)
			f.sent(pb.Axis_DEC, 50000)
			select {
			case <-b.entered:
			case <-time.After(time.Second):
				t.Fatal("renew preparation not held")
			}
			before := f.c.Snapshot()
			raToken := before.Axes[pb.Axis_RA].Lease.Token
			decToken := before.Axes[pb.Axis_DEC].Lease.Token
			rateRA, rateDEC := int64(20000), int64(10000)
			switch change {
			case "shift":
				f.c.KeyDown(control.ShiftLeft, false)
			case "speed":
				f.c.SetRates(120000, 60000)
				rateRA, rateDEC = 120000, 60000
			case "plus":
				f.c.KeyDown(control.Plus, false)
				rateRA, rateDEC = 125000, 62500
			}
			close(b.gate)
			f.until("renewal admitted after harmless speed change", func() bool { return f.m.count(pb.Action_RENEW_LEASE, pb.Axis_RA) > 0 })
			f.sent(pb.Axis_RA, rateRA)
			f.sent(pb.Axis_DEC, rateDEC)
			after := f.c.Snapshot()
			if !after.ManualAllowed || after.Axes[pb.Axis_RA].Lease == nil || after.Axes[pb.Axis_DEC].Lease == nil {
				t.Fatalf("speed update revoked healthy leases: %+v", after)
			}
			if after.Axes[pb.Axis_RA].Lease.Token != raToken || after.Axes[pb.Axis_DEC].Lease.Token != decToken || f.m.count(pb.Action_RELEASE_LEASE, pb.Axis_AXIS_UNSPECIFIED) != 0 {
				t.Fatal("speed update replaced/released an existing healthy lease")
			}
		})
	}
}
