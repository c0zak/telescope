package acceptance_test

import (
	"context"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	pb "mount-service/gen/mount/v1"
	"mount-service/internal/config"
	"mount-service/internal/device"
)

func TestUnixRPCReplyLossRetriesSameOperationCurrentStateOnceOnWire(t *testing.T) {
	drop := &replyDropper{client: "stable-client", request: 101, accepted: make(chan *pb.Operation, 1)}
	f := newFixture(t, config.Default(), nil, drop)
	f.arm()
	f.success(f.mutation(pb.Action_ENABLE_AXIS, pb.Axis_RA))
	time.Sleep(3 * time.Millisecond)
	req := &pb.Mutation{ExpectedServiceInstanceId: f.epoch, ClientInstanceId: "stable-client", ClientRequestId: 101, Action: pb.Action_PULSE_GUIDE, Axis: pb.Axis_RA, RateMhz: 10000, DurationMs: 500}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
	defer cancel()
	_, err := f.client.Execute(ctx, req)
	if status.Code(err) != codes.DeadlineExceeded {
		t.Fatalf("lost reply code=%v", err)
	}
	accepted := <-drop.accepted
	if accepted.WireRequest == 0 || accepted.State != pb.OperationState_RUNNING {
		t.Fatalf("MCU admission not retained: %v", accepted)
	}
	retry := f.execute(proto.Clone(req).(*pb.Mutation))
	if retry.Id != accepted.Id || retry.WireRequest != accepted.WireRequest || retry.State != pb.OperationState_RUNNING {
		t.Fatalf("retry created/replaced operation: accepted=%v retry=%v", accepted, retry)
	}
	if count(f.fake.wire(), device.Pulse, device.RA) != 1 {
		t.Fatal("reply loss re-executed PULSE")
	}
	f.fake.complete(accepted.WireSession, accepted.WireRequest)
	f.wait("operation terminal", func() bool { return f.operation(accepted.Id).State == pb.OperationState_COMPLETED })
	completed := f.execute(proto.Clone(req).(*pb.Mutation))
	if completed.Id != accepted.Id || completed.State != pb.OperationState_COMPLETED {
		t.Fatalf("dedup returned original rather than current state: %v", completed)
	}
	changed := proto.Clone(req).(*pb.Mutation)
	changed.RateMhz++
	ctx2, c2 := context.WithTimeout(context.Background(), time.Second)
	defer c2()
	_, err = f.client.Execute(ctx2, changed)
	if status.Code(err) != codes.AlreadyExists {
		t.Fatalf("changed body must conflict: %v", err)
	}
	if count(f.fake.wire(), device.Pulse, device.RA) != 1 {
		t.Fatal("changed body/done retry caused another serial ID")
	}
	if f.status().LinkState == string(device.Uncertain) {
		t.Fatal("RPC deadline alone created UNCERTAIN")
	}
}

func TestRPCCancelAfterMCUAdmissionKeepsServerTracking(t *testing.T) {
	f := newFixture(t, config.Default(), nil, nil)
	f.arm()
	f.success(f.mutation(pb.Action_ENABLE_AXIS, pb.Axis_RA))
	time.Sleep(3 * time.Millisecond)
	gate := f.fake.gate(device.Pulse, device.RA, true)
	req := f.mutation(pb.Action_PULSE_GUIDE, pb.Axis_RA)
	req.RateMhz = 10000
	req.DurationMs = 500
	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan error, 1)
	go func() { _, err := f.client.Execute(ctx, req); result <- err }()
	var admitted wireRecord
	select {
	case admitted = <-gate.entered:
	case <-time.After(time.Second):
		t.Fatal("PULSE not admitted")
	}
	cancel()
	select {
	case <-result:
	case <-time.After(time.Second):
		t.Fatal("cancelled RPC did not return")
	}
	time.Sleep(20 * time.Millisecond) // Adapter keeps tracking an admitted request even if its caller context is cancelled.
	gate.unblock()
	retry := f.execute(proto.Clone(req).(*pb.Mutation))
	f.wait("running after cancel", func() bool { return f.operation(retry.Id).State == pb.OperationState_RUNNING })
	f.fake.complete(admitted.Session, admitted.Request)
	f.wait("done after cancel", func() bool { return f.operation(retry.Id).State == pb.OperationState_COMPLETED })
	if count(f.fake.wire(), device.Pulse, device.RA) != 1 || f.status().LinkState != string(device.Ready) {
		t.Fatal("RPC cancel altered serial outcome or replayed PULSE")
	}
}

func TestRetiredKeysAndBoundedClientLedgerNeverReexecute(t *testing.T) {
	cfg := config.Default()
	cfg.MaxOperations = 4
	cfg.MaxClients = 2
	f := newFixture(t, cfg, nil, nil)
	first := &pb.Mutation{ExpectedServiceInstanceId: f.epoch, ClientInstanceId: "client-A", ClientRequestId: 1, Action: pb.Action_ARM}
	f.success(first)
	for i := uint64(2); i < 10; i++ {
		f.success(&pb.Mutation{ExpectedServiceInstanceId: f.epoch, ClientInstanceId: "client-A", ClientRequestId: i, Action: pb.Action_DISARM})
	}
	before := len(f.fake.wire())
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_, err := f.client.Execute(ctx, first)
	if status.Code(err) != codes.OutOfRange {
		t.Fatalf("retired request must be STALE: %v", err)
	}
	f.success(&pb.Mutation{ExpectedServiceInstanceId: f.epoch, ClientInstanceId: "client-B", ClientRequestId: 1, Action: pb.Action_DISARM})
	for i := uint64(2); i < 8; i++ {
		f.success(&pb.Mutation{ExpectedServiceInstanceId: f.epoch, ClientInstanceId: "client-B", ClientRequestId: i, Action: pb.Action_DISARM})
	}
	afterB := len(f.fake.wire())
	_, err = f.client.Execute(ctx, &pb.Mutation{ExpectedServiceInstanceId: f.epoch, ClientInstanceId: "client-C", ClientRequestId: 1, Action: pb.Action_ARM})
	if status.Code(err) != codes.ResourceExhausted {
		t.Fatalf("new client bypassed bounded stable ledger: %v", err)
	}
	_, err = f.client.Execute(ctx, first)
	if status.Code(err) != codes.OutOfRange {
		t.Fatalf("old ledger was forgotten after all its operations evicted: %v", err)
	}
	if len(f.fake.wire()) != afterB || count(f.fake.wire(), device.Arm, "") != 1 || before < 1 {
		t.Fatal("rejected/retired keys reached wire")
	}
}

func TestServiceEpochChangesRejectOldMutationBeforeWire(t *testing.T) {
	a := newFixture(t, config.Default(), nil, nil)
	old := a.mutation(pb.Action_ARM, pb.Axis_AXIS_UNSPECIFIED)
	a.success(old)
	b := newFixture(t, config.Default(), nil, nil)
	if a.epoch == b.epoch {
		t.Fatal("service UUID did not change")
	}
	before := len(b.fake.wire())
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_, err := b.client.Execute(ctx, old)
	if status.Code(err) != codes.FailedPrecondition || len(b.fake.wire()) != before {
		t.Fatalf("old epoch executed: %v", err)
	}
	if b.status().Armed || b.status().Tracking.Intent {
		t.Fatal("new service restored arm/tracking")
	}
}

func TestRPCCancelBeforeFirstByteWithdrawsWithoutWire(t *testing.T) {
	f := newFixture(t, config.Default(), nil, nil)
	f.arm()
	f.success(f.mutation(pb.Action_ENABLE_AXIS, pb.Axis_RA))
	time.Sleep(3 * time.Millisecond)
	gate := f.fake.gate(device.Pulse, device.RA, false)
	req := f.mutation(pb.Action_PULSE_GUIDE, pb.Axis_RA)
	req.RateMhz = 10000
	req.DurationMs = 500
	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan error, 1)
	go func() { _, err := f.client.Execute(ctx, req); result <- err }()
	select {
	case <-gate.entered:
	case <-time.After(time.Second):
		t.Fatal("request not waiting before first byte")
	}
	cancel()
	select {
	case <-result:
	case <-time.After(time.Second):
		t.Fatal("cancelled RPC did not return")
	}
	select {
	case <-gate.cancelled:
	case <-time.After(time.Second):
		t.Fatal("unsent request did not withdraw")
	}
	gate.unblock()
	op := f.execute(proto.Clone(req).(*pb.Mutation))
	f.wait("unsent request cancelled", func() bool { return f.operation(op.Id).State == pb.OperationState_CANCELLED })
	if count(f.fake.wire(), device.Pulse, device.RA) != 0 {
		t.Fatal("cancelled pre-byte request reached wire")
	}
}
