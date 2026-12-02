package acceptance_test

import (
	"context"
	"strconv"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"
	pb "mount-service/gen/mount/v1"
	"mount-service/internal/config"
	"mount-service/internal/device"
)

type rpcResult struct {
	op  *pb.Operation
	err error
}

func rpcKey(r *pb.Mutation) string {
	return r.ClientInstanceId + ":" + strconv.FormatUint(r.ClientRequestId, 10)
}
func asyncExecute(f *fixture, r *pb.Mutation) <-chan rpcResult {
	result := make(chan rpcResult, 1)
	f.asyncMu.Lock()
	f.asyncCalls[rpcKey(r)] = result
	f.asyncMu.Unlock()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		o, err := f.client.Execute(ctx, proto.Clone(r).(*pb.Mutation))
		result <- rpcResult{o, err}
	}()
	return result
}
func awaitRPC(f *fixture, result <-chan rpcResult) *pb.Operation {
	f.t.Helper()
	select {
	case r := <-result:
		if r.err != nil {
			f.t.Fatal(r.err)
		}
		if r.op.State == pb.OperationState_PENDING {
			var current *pb.Operation
			f.wait("pending duplicate reaches current admission state", func() bool { current = f.operation(r.op.Id); return current.State != pb.OperationState_PENDING })
			return current
		}
		return r.op
	case <-time.After(2 * time.Second):
		f.t.Fatal("RPC did not finish")
		return nil
	}
}
func retainedForKey(f *fixture, r *pb.Mutation) *pb.Operation {
	f.t.Helper()
	f.asyncMu.Lock()
	original := f.asyncCalls[rpcKey(r)]
	f.asyncMu.Unlock()
	if original == nil {
		f.t.Fatal("retainedForKey requires a registered async fixture call")
	}
	duplicate := make(chan rpcResult, 1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		o, err := f.client.Execute(ctx, proto.Clone(r).(*pb.Mutation))
		duplicate <- rpcResult{o, err}
	}()
	// Either RPC may win registration. Both have long-lived contexts, and the
	// other returns the registry's current PENDING state. A short query deadline
	// could otherwise cancel the actual owner before first-byte dispatch.
	var got rpcResult
	select {
	case got = <-original:
		original <- got
	case got = <-duplicate:
	case <-time.After(2 * time.Second):
		f.t.Fatal("same-key RPC did not expose retained operation")
	}
	if got.err != nil {
		f.t.Fatal(got.err)
	}
	return got.op
}

func pendingForKey(f *fixture, r *pb.Mutation) *pb.Operation {
	f.t.Helper()
	op := retainedForKey(f, r)
	if op.State != pb.OperationState_PENDING {
		f.t.Fatalf("fixture expected queued pending operation, got %v", op)
	}
	return op
}

func acquireRA(f *fixture, ttl uint32) *pb.Lease {
	r := f.mutation(pb.Action_ACQUIRE_LEASE, pb.Axis_RA)
	r.LeaseTtlMs = ttl
	o := f.success(r)
	if o.Lease == nil {
		f.t.Fatal("missing lease")
	}
	return o.Lease
}
func manualRate(f *fixture, l *pb.Lease, rate int64) *pb.Mutation {
	r := f.mutation(pb.Action_SET_RATE, l.Axis)
	r.RateMhz = rate
	r.LeaseToken = l.Token
	r.LeaseGeneration = l.Generation
	return r
}
func releaseLease(f *fixture, l *pb.Lease) *pb.Mutation {
	r := f.mutation(pb.Action_RELEASE_LEASE, l.Axis)
	r.LeaseToken = l.Token
	r.LeaseGeneration = l.Generation
	return r
}
func trackingFixture(t *testing.T) *fixture {
	f := newFixture(t, config.Default(), nil, nil)
	f.arm()
	f.success(f.mutation(pb.Action_START_TRACKING, pb.Axis_AXIS_UNSPECIFIED))
	return f
}

func TestNormalLeaseReleaseStopsManualThenRestoresOnlyPriorHealthyRAIntent(t *testing.T) {
	f := trackingFixture(t)
	l := acquireRA(f, 1000)
	r := manualRate(f, l, 250000)
	rateOp := f.success(r)
	if !f.status().Tracking.Intent || !f.status().Tracking.PausedByManual {
		t.Fatal("manual lease lost retained RA intent")
	}
	before := len(f.fake.wire())
	f.success(releaseLease(f, l))
	calls := f.fake.wire()[before:]
	if len(calls) != 2 || calls[0].Command.Kind != device.Stop || calls[0].Command.Axis != device.RA || calls[1].Command.Kind != device.Rate || calls[1].Command.Axis != device.RA || calls[1].Command.Rate != 139046 {
		t.Fatalf("release must STOP manual before restoring RA: %v", calls)
	}
	if !f.status().Tracking.Intent || !f.status().Tracking.TargetRateAccepted || f.status().Tracking.PausedByManual {
		t.Fatal("healthy RA intent not restored")
	}
	f.wait("manual op cancelled", func() bool { return f.operation(rateOp.Id).State == pb.OperationState_CANCELLED })
	countBefore := len(f.fake.wire())
	retry := f.execute(proto.Clone(r).(*pb.Mutation))
	if retry.Id != rateOp.Id || retry.State != pb.OperationState_CANCELLED || len(f.fake.wire()) != countBefore {
		t.Fatal("old manual key was reexecuted after release")
	}
}

func TestLeaseExpiryAfterClientClosesRestoresTrackingAndDaemonHeartbeat(t *testing.T) {
	f := trackingFixture(t)
	l := acquireRA(f, 500)
	f.success(manualRate(f, l, 250000))
	before := f.fake.heartbeats.Load()
	f.conn.Close()
	newConn, newClient := dialUnix(t, f.socket)
	t.Cleanup(func() { newConn.Close() })
	f.client = newClient
	f.wait("manual expiry restores RA", func() bool {
		s := f.status()
		return len(s.Leases) == 0 && s.Tracking.Intent && s.Tracking.TargetRateAccepted
	})
	if f.fake.heartbeats.Load() <= before {
		t.Fatal("heartbeat stopped with client")
	}
	if got := f.fake.Snapshot().Axes[device.RA].Base; got != 139046 {
		t.Fatalf("expiry restored %d instead of tracking", got)
	}
}

func TestStopAxisRAClearsIntentAndOldReleaseCannotRestore(t *testing.T) {
	f := trackingFixture(t)
	l := acquireRA(f, 500)
	f.success(manualRate(f, l, 250000))
	f.success(f.mutation(pb.Action_STOP_AXIS, pb.Axis_RA))
	before := len(f.fake.wire())
	oldRelease := f.execute(releaseLease(f, l))
	if oldRelease.State != pb.OperationState_FAILED {
		t.Fatalf("stale release accepted: %v", oldRelease)
	}
	time.Sleep(600 * time.Millisecond)
	if f.status().Tracking.Intent || f.fake.Snapshot().Axes[device.RA].Base != 0 {
		t.Fatal("STOP RA intent was restored by stale release/expiry")
	}
	for _, r := range f.fake.wire()[before:] {
		if r.Command.Kind == device.Rate && r.Command.Axis == device.RA {
			t.Fatal("old lease callback sent a rate after STOP RA")
		}
	}
}

func TestQueuedManualMutationIsInvalidatedBeforeSerialDispatch(t *testing.T) {
	f := trackingFixture(t)
	l := acquireRA(f, 1000)
	blocker := f.fake.gate(device.Enable, device.DEC, false)
	enable := asyncExecute(f, f.mutation(pb.Action_ENABLE_AXIS, pb.Axis_DEC))
	select {
	case <-blocker.entered:
	case <-time.After(time.Second):
		t.Fatal("normal worker did not block")
	}
	rate := manualRate(f, l, 250000)
	queued := asyncExecute(f, rate)
	pendingForKey(f, rate)
	release := asyncExecute(f, releaseLease(f, l))
	f.wait("lease invalidated before STOP dispatch", func() bool { return len(f.status().Leases) == 0 })
	blocker.unblock()
	awaitRPC(f, enable)
	awaitRPC(f, release)
	old := awaitRPC(f, queued)
	if old.State != pb.OperationState_CANCELLED {
		t.Fatalf("stale queued manual command was not cancelled: %v", old)
	}
	for _, r := range f.fake.wire() {
		if r.Command.Kind == device.Rate && r.Command.Axis == device.RA && r.Command.Rate == 250000 {
			t.Fatal("stale queued manual command reached serial")
		}
	}
}

func TestQueuedRestoreCannotReachWireAfterStopAxisRARevokesIntent(t *testing.T) {
	f := trackingFixture(t)
	l := acquireRA(f, 1000)
	f.success(manualRate(f, l, 250000))
	before := len(f.fake.wire())
	restoreGate := f.fake.gate(device.Rate, device.RA, false)
	release := asyncExecute(f, releaseLease(f, l))
	select {
	case <-restoreGate.entered:
	case <-time.After(time.Second):
		t.Fatal("release did not reach queued restore")
	}
	stop := asyncExecute(f, f.mutation(pb.Action_STOP_AXIS, pb.Axis_RA))
	f.wait("STOP RA revoked intent", func() bool { return !f.status().Tracking.Intent })
	restoreGate.unblock()
	awaitRPC(f, release)
	awaitRPC(f, stop)
	for _, r := range f.fake.wire()[before:] {
		if r.Command.Kind == device.Rate && r.Command.Axis == device.RA {
			t.Fatalf("restore was dispatched after intent invalidation: %+v", r)
		}
	}
	if f.status().Tracking.Intent {
		t.Fatal("tracking intent resurrected")
	}
}

func TestReleaseRevokesQueuedManualRateWhileUrgentWorkerIsBlocked(t *testing.T) {
	f := trackingFixture(t)
	l := acquireRA(f, 1000)
	f.success(manualRate(f, l, 250000))
	urgentGate := f.fake.gate(device.Stop, device.DEC, false)
	blockedStop := asyncExecute(f, f.mutation(pb.Action_STOP_AXIS, pb.Axis_DEC))
	select {
	case <-urgentGate.entered:
	case <-time.After(time.Second):
		t.Fatal("urgent worker did not block")
	}
	queuedMutation := manualRate(f, l, 300000)
	queued := asyncExecute(f, queuedMutation)
	pending := pendingForKey(f, queuedMutation)
	release := asyncExecute(f, releaseLease(f, l))
	f.wait("release invalidated lease despite blocked urgent worker", func() bool { return len(f.status().Leases) == 0 })
	f.wait("old in-flight-to-adapter rate cancelled before any bytes", func() bool { return f.operation(pending.Id).State == pb.OperationState_CANCELLED })
	urgentGate.unblock()
	awaitRPC(f, blockedStop)
	awaitRPC(f, release)
	awaitRPC(f, queued)
	for _, r := range f.fake.wire() {
		if r.Command.Kind == device.Rate && r.Command.Axis == device.RA && r.Command.Rate == 300000 {
			t.Fatal("queued old keypress escaped while release waited behind another urgent command")
		}
	}
}

func TestLateRestoreCannotReachWireAfterStopTracking(t *testing.T) {
	f := trackingFixture(t)
	l := acquireRA(f, 1000)
	f.success(manualRate(f, l, 250000))
	before := len(f.fake.wire())
	restore := f.fake.gate(device.Rate, device.RA, false)
	release := asyncExecute(f, releaseLease(f, l))
	select {
	case <-restore.entered:
	case <-time.After(time.Second):
		t.Fatal("restore not waiting")
	}
	stop := asyncExecute(f, f.mutation(pb.Action_STOP_TRACKING, pb.Axis_AXIS_UNSPECIFIED))
	f.wait("StopTracking revoked intent", func() bool { return !f.status().Tracking.Intent })
	restore.unblock()
	awaitRPC(f, release)
	awaitRPC(f, stop)
	for _, r := range f.fake.wire()[before:] {
		if r.Command.Kind == device.Rate && r.Command.Axis == device.RA {
			t.Fatal("late restore sent rate after StopTracking")
		}
	}
}

func TestUnconfirmedManualStopCannotGrantFreshLease(t *testing.T) {
	f := newFixture(t, config.Default(), nil, nil)
	f.arm()
	f.success(f.mutation(pb.Action_ENABLE_AXIS, pb.Axis_RA))
	old := acquireRA(f, 1000)
	f.success(manualRate(f, old, 250000))
	gate := f.fake.gate(device.Stop, device.RA, false)
	release := asyncExecute(f, releaseLease(f, old))
	select {
	case <-gate.entered:
	case <-time.After(time.Second):
		t.Fatal("manual STOP not pending")
	}
	req := f.mutation(pb.Action_ACQUIRE_LEASE, pb.Axis_RA)
	req.LeaseTtlMs = 1000
	acquiring := asyncExecute(f, req)
	pending := retainedForKey(f, req)
	if pending.Lease != nil || len(f.status().Leases) != 0 {
		t.Fatal("fresh manual ownership granted before old stop was confirmed")
	}
	gate.unblock()
	awaitRPC(f, release)
	out := awaitRPC(f, acquiring)
	if out.State == pb.OperationState_FAILED || out.State == pb.OperationState_CANCELLED {
		next := f.mutation(pb.Action_ACQUIRE_LEASE, pb.Axis_RA)
		next.LeaseTtlMs = 1000
		out = f.success(next)
	}
	if out.Lease == nil || out.Lease.Generation <= old.Generation {
		t.Fatalf("fresh lease not granted after safe cleanup: %v", out)
	}
	f.success(manualRate(f, out.Lease, 350000))
	time.Sleep(10 * time.Millisecond)
	if got := f.fake.Snapshot().Axes[device.RA].Base; got != 350000 {
		t.Fatalf("old cleanup stopped new lease: rate=%d", got)
	}
}
