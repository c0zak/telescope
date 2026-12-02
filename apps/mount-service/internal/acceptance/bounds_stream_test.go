package acceptance_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	pb "mount-service/gen/mount/v1"
	"mount-service/internal/config"
	"mount-service/internal/device"
)

func TestActivePendingOperationsArePinnedAtBoundedCapacity(t *testing.T) {
	cfg := config.Default()
	cfg.MaxOperations = 4
	f := newFixture(t, cfg, nil, nil)
	f.arm()
	beforeWire := len(f.fake.wire())
	gate := f.fake.gate(device.Enable, device.DEC, false)
	blockedReq := f.mutation(pb.Action_ENABLE_AXIS, pb.Axis_DEC)
	blocked := asyncExecute(f, blockedReq)
	select {
	case <-gate.entered:
	case <-time.After(time.Second):
		t.Fatal("first active job did not block")
	}
	pinned := pendingForKey(f, blockedReq)
	var queued []<-chan rpcResult
	for i := 0; i < 3; i++ {
		r := f.mutation(pb.Action_SET_POSITION, pb.Axis_RA)
		r.PositionSteps = int64(i + 1)
		queued = append(queued, asyncExecute(f, r))
		pendingForKey(f, r)
	}
	over := f.mutation(pb.Action_SET_POSITION, pb.Axis_RA)
	over.PositionSteps = 99
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_, err := f.client.Execute(ctx, over)
	if status.Code(err) != codes.ResourceExhausted {
		t.Fatalf("active operation was evicted to admit another: %v", err)
	}
	retained := f.execute(proto.Clone(blockedReq).(*pb.Mutation))
	if retained.Id != pinned.Id || retained.State != pb.OperationState_PENDING {
		t.Fatal("active record was not pinned")
	}
	if len(f.fake.wire()) != beforeWire {
		t.Fatalf("capacity-rejected/queued mutation unexpectedly reached wire: %+v", f.fake.wire())
	}
	gate.unblock()
	awaitRPC(f, blocked)
	for _, r := range queued {
		awaitRPC(f, r)
	}
}

func TestAllMutationsRequireStableEnvelopeBeforeSerial(t *testing.T) {
	f := newFixture(t, config.Default(), nil, nil)
	for _, action := range []pb.Action{pb.Action_ARM, pb.Action_DISARM, pb.Action_EMERGENCY_STOP, pb.Action_SET_HEARTBEAT, pb.Action_ACQUIRE_LEASE} {
		for _, missing := range []string{"epoch", "client", "request"} {
			r := f.mutation(action, pb.Axis_AXIS_UNSPECIFIED)
			switch missing {
			case "epoch":
				r.ExpectedServiceInstanceId = ""
			case "client":
				r.ClientInstanceId = ""
			case "request":
				r.ClientRequestId = 0
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			_, err := f.client.Execute(ctx, r)
			cancel()
			if err == nil {
				t.Fatalf("%s accepted missing %s", action, missing)
			}
		}
	}
	if len(f.fake.wire()) != 0 {
		t.Fatal("mutation without stable identity reached serial")
	}
}

func TestSlowTelemetrySubscriberDoesNotBlockActorAndAdapterHeartbeat(t *testing.T) {
	f := newFixture(t, config.Default(), nil, nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stream, err := f.client.SubscribeTelemetry(ctx, &pb.SubscribeRequest{})
	expectNoError(t, err)
	initial, err := stream.Recv()
	expectNoError(t, err)
	beforeHB := f.fake.heartbeats.Load()
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 1024; i++ {
			f.fake.state(func(s *device.Snapshot) { s.LastError = strings.Repeat("synthetic telemetry payload ", 256) }, device.EventState)
		}
	}()
	// Never receive the remainder: the actual gRPC Send eventually hits stream
	// flow control. Controller publication must remain bounded/latest.
	f.wait("state events continue despite slow stream", func() bool { return f.status().EventSequence > initial.Sequence+20 })
	f.success(f.mutation(pb.Action_ARM, pb.Axis_AXIS_UNSPECIFIED))
	f.wait("adapter-owned heartbeat continues", func() bool { return f.fake.heartbeats.Load() > beforeHB })
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("slow subscriber blocked device event consumption")
	}
	cancel()
	if count(f.fake.wire(), device.Arm, "") != 1 {
		t.Fatal("actor command was lost/duplicated during telemetry backpressure")
	}
	if !f.status().Armed {
		t.Fatal("service stopped when subscriber cancelled")
	}
}

func TestFullOperationCacheStillForcesValidEmergencyStop(t *testing.T) {
	cfg := config.Default()
	cfg.MaxOperations = 4
	f := newFixture(t, cfg, nil, nil)
	f.arm()
	f.success(f.mutation(pb.Action_ENABLE_AXIS, pb.Axis_RA))
	l := acquireRA(f, 1000)
	f.success(manualRate(f, l, 250000))
	gate := f.fake.gate(device.Enable, device.DEC, false)
	blockedReq := f.mutation(pb.Action_ENABLE_AXIS, pb.Axis_DEC)
	blocked := asyncExecute(f, blockedReq)
	select {
	case <-gate.entered:
	case <-time.After(time.Second):
		t.Fatal("normal worker did not block")
	}
	pendingForKey(f, blockedReq)
	var queued []<-chan rpcResult
	for i := 0; i < 2; i++ {
		r := f.mutation(pb.Action_SET_POSITION, pb.Axis_RA)
		r.PositionSteps = int64(i + 1)
		queued = append(queued, asyncExecute(f, r))
		pendingForKey(f, r)
	}
	// The registry has one RUNNING manual rate plus three PENDING jobs. All are
	// pinned, so a new operation record cannot be allocated. A stale service epoch
	// must not be allowed to trigger the resource-exhaustion safety fallback.
	invalid := f.mutation(pb.Action_EMERGENCY_STOP, pb.Axis_AXIS_UNSPECIFIED)
	invalid.ExpectedServiceInstanceId = "old-service-epoch"
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_, err := f.client.Execute(ctx, invalid)
	if status.Code(err) != codes.FailedPrecondition || count(f.fake.wire(), device.Estop, "") != 0 {
		t.Fatal("wrong epoch triggered a safety side effect")
	}
	valid := f.mutation(pb.Action_EMERGENCY_STOP, pb.Axis_AXIS_UNSPECIFIED)
	_, err = f.client.Execute(ctx, valid)
	if status.Code(err) != codes.ResourceExhausted {
		t.Fatalf("fixture expected fully pinned record capacity: %v", err)
	}
	f.wait("valid current-epoch safety request forces global stop despite full cache", func() bool { return count(f.fake.wire(), device.Estop, "") > 0 })
	if f.status().Armed || len(f.status().Leases) != 0 {
		t.Fatal("cache exhaustion left manual motion armed")
	}
	gate.unblock()
	awaitRPC(f, blocked)
	for _, r := range queued {
		awaitRPC(f, r)
	}
}
