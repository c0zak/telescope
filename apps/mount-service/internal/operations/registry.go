package operations

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	pb "mount-service/gen/mount/v1"
)

func UUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	b[6] = (b[6] & 15) | 64
	b[8] = (b[8] & 63) | 128
	s := hex.EncodeToString(b[:])
	return s[:8] + "-" + s[8:12] + "-" + s[12:16] + "-" + s[16:20] + "-" + s[20:]
}
func Terminal(s pb.OperationState) bool {
	return s == pb.OperationState_COMPLETED || s == pb.OperationState_CANCELLED || s == pb.OperationState_FAILED || s == pb.OperationState_UNKNOWN
}

type record struct {
	hash    [32]byte
	op      *pb.Operation
	changed chan struct{}
}
type ledger struct {
	high    uint64
	entries map[uint64]string
}
type Registry struct {
	mu                 sync.Mutex
	instance           string
	maxClients, maxOps int
	clients            map[string]*ledger
	records            map[string]*record
	order              []string
}

func New(instance string, maxClients, maxOps int) *Registry {
	return &Registry{instance: instance, maxClients: maxClients, maxOps: maxOps, clients: make(map[string]*ledger), records: make(map[string]*record)}
}
func (r *Registry) Begin(req *pb.Mutation) (*pb.Operation, bool, error) {
	if req == nil || req.ExpectedServiceInstanceId != r.instance {
		return nil, false, status.Error(codes.FailedPrecondition, "SERVICE_INSTANCE_CHANGED: read GetInfo and explicitly reconcile before resubmitting")
	}
	if req.ClientInstanceId == "" || len(req.ClientInstanceId) > 128 || req.ClientRequestId == 0 {
		return nil, false, status.Error(codes.InvalidArgument, "stable client_instance_id and nonzero monotonic client_request_id are required")
	}
	if len(req.ProtoReflect().GetUnknown()) > 0 || (req.AxisConfiguration != nil && len(req.AxisConfiguration.ProtoReflect().GetUnknown()) > 0) {
		return nil, false, status.Error(codes.InvalidArgument, "unknown mutation fields are unsupported in API v1")
	}
	data, err := (proto.MarshalOptions{Deterministic: true}).Marshal(req)
	if err != nil {
		return nil, false, err
	}
	hash := sha256.Sum256(data)
	r.mu.Lock()
	defer r.mu.Unlock()
	l := r.clients[req.ClientInstanceId]
	if l != nil {
		if id, ok := l.entries[req.ClientRequestId]; ok {
			rec := r.records[id]
			if rec.hash != hash {
				return nil, false, status.Error(codes.AlreadyExists, "ID_CONFLICT: same client request key has a different body")
			}
			return proto.Clone(rec.op).(*pb.Operation), false, nil
		}
		if req.ClientRequestId <= l.high {
			return nil, false, status.Error(codes.OutOfRange, "STALE: request is retired or out of order; it will never execute again")
		}
	}
	if l == nil && len(r.clients) >= r.maxClients {
		return nil, false, status.Error(codes.ResourceExhausted, "client ledger full; clients are never silently evicted within an instance")
	}
	if len(r.records) >= r.maxOps {
		if !r.evict() {
			return nil, false, status.Error(codes.ResourceExhausted, "operation capacity is pinned by active operations")
		}
	}
	if l == nil {
		l = &ledger{entries: make(map[uint64]string)}
		r.clients[req.ClientInstanceId] = l
	}
	now := time.Now().UnixNano()
	op := &pb.Operation{ServiceInstanceId: r.instance, Id: UUID(), ClientInstanceId: req.ClientInstanceId, ClientRequestId: req.ClientRequestId, Action: req.Action, Axis: req.Axis, State: pb.OperationState_PENDING, CreatedAtUnixNano: now, UpdatedAtUnixNano: now}
	l.high = req.ClientRequestId
	l.entries[req.ClientRequestId] = op.Id
	r.records[op.Id] = &record{hash: hash, op: op, changed: make(chan struct{})}
	r.order = append(r.order, op.Id)
	return proto.Clone(op).(*pb.Operation), true, nil
}
func (r *Registry) evict() bool {
	for i, id := range r.order {
		rec := r.records[id]
		if rec != nil && Terminal(rec.op.State) {
			delete(r.clients[rec.op.ClientInstanceId].entries, rec.op.ClientRequestId)
			delete(r.records, id)
			close(rec.changed)
			r.order = append(r.order[:i], r.order[i+1:]...)
			return true
		}
	}
	return false
}
func (r *Registry) Get(id string) (*pb.Operation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec := r.records[id]
	if rec == nil {
		return nil, status.Error(codes.NotFound, "operation not retained; retrying its retired client key returns STALE")
	}
	return proto.Clone(rec.op).(*pb.Operation), nil
}
func (r *Registry) Update(id string, fn func(*pb.Operation)) (*pb.Operation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec := r.records[id]
	if rec == nil {
		return nil, status.Error(codes.NotFound, "operation not retained")
	}
	fn(rec.op)
	rec.op.UpdatedAtUnixNano = time.Now().UnixNano()
	close(rec.changed)
	rec.changed = make(chan struct{})
	return proto.Clone(rec.op).(*pb.Operation), nil
}
func (r *Registry) Wait(ctx context.Context, id string) (*pb.Operation, error) {
	for {
		r.mu.Lock()
		rec := r.records[id]
		if rec == nil {
			r.mu.Unlock()
			return nil, status.Error(codes.NotFound, "operation not retained")
		}
		op := proto.Clone(rec.op).(*pb.Operation)
		changed := rec.changed
		r.mu.Unlock()
		if Terminal(op.State) {
			return op, nil
		}
		select {
		case <-ctx.Done():
			return nil, status.FromContextError(ctx.Err()).Err()
		case <-changed:
		}
	}
}
func (r *Registry) Active() []*pb.Operation {
	r.mu.Lock()
	defer r.mu.Unlock()
	var result []*pb.Operation
	for _, rec := range r.records {
		if !Terminal(rec.op.State) {
			result = append(result, proto.Clone(rec.op).(*pb.Operation))
		}
	}
	return result
}
func (r *Registry) Stats() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return fmt.Sprintf("clients=%d/%d operations=%d/%d", len(r.clients), r.maxClients, len(r.records), r.maxOps)
}
