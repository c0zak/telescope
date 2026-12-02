package operations

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	pb "mount-service/gen/mount/v1"
	"testing"
)

func request(epoch, client string, id uint64) *pb.Mutation {
	return &pb.Mutation{ExpectedServiceInstanceId: epoch, ClientInstanceId: client, ClientRequestId: id, Action: pb.Action_PULSE_GUIDE, Axis: pb.Axis_RA, RateMhz: 1000, DurationMs: 1}
}
func TestLedgerNeverEvictsClientHighwater(t *testing.T) {
	r := New("epoch", 1, 1)
	a := request("epoch", "a", 1)
	o, _, err := r.Begin(a)
	if err != nil {
		t.Fatal(err)
	}
	r.Update(o.Id, func(v *pb.Operation) { v.State = pb.OperationState_COMPLETED })
	if _, _, err = r.Begin(request("epoch", "a", 2)); err != nil {
		t.Fatal(err)
	}
	if _, _, err = r.Begin(a); status.Code(err) != codes.OutOfRange {
		t.Fatal("retired request reexecuted", err)
	}
	if _, _, err = r.Begin(request("epoch", "b", 1)); status.Code(err) != codes.ResourceExhausted {
		t.Fatal("client ledger was evicted", err)
	}
}
func TestDuplicateReturnsCurrentStateAndConflicts(t *testing.T) {
	r := New("epoch", 2, 4)
	req := request("epoch", "a", 1)
	o, fresh, err := r.Begin(req)
	if err != nil || !fresh {
		t.Fatal(err)
	}
	r.Update(o.Id, func(v *pb.Operation) { v.State = pb.OperationState_CANCELLED })
	again, fresh, err := r.Begin(req)
	if err != nil || fresh || again.Id != o.Id || again.State != pb.OperationState_CANCELLED {
		t.Fatal("duplicate did not get current same operation")
	}
	changed := proto.Clone(req).(*pb.Mutation)
	changed.DurationMs++
	if _, _, err = r.Begin(changed); status.Code(err) != codes.AlreadyExists {
		t.Fatal("changed body accepted", err)
	}
}
func TestRestartAndActiveCapacity(t *testing.T) {
	r := New("epoch", 4, 1)
	if _, _, err := r.Begin(request("old", "a", 1)); status.Code(err) != codes.FailedPrecondition {
		t.Fatal(err)
	}
	first, _, err := r.Begin(request("epoch", "a", 10))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = r.Begin(request("epoch", "a", 11)); status.Code(err) != codes.ResourceExhausted {
		t.Fatal("active record evicted", err)
	}
	if _, _, err = r.Begin(request("epoch", "a", 9)); status.Code(err) != codes.OutOfRange {
		t.Fatal("out of order executed", err)
	}
	if op, _ := r.Get(first.Id); op.State != pb.OperationState_PENDING {
		t.Fatal("active mutated")
	}
}
