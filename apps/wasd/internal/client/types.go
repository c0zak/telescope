package client

import (
	"context"
	pb "mount-service/gen/mount/v1"
	"time"
)

type Snapshot struct {
	Info          *pb.InfoResponse
	Status        *pb.StatusResponse
	Configuration *pb.Configuration
	ReceivedAt    time.Time // Local monotonic receipt time, not a sensor timestamp.
}

// Transport uses only the existing generated API. Prepare persists a new key
// once; retry/reconciliation must retain that exact body and service epoch.
type Transport interface {
	Read(context.Context) (Snapshot, error)
	Prepare(context.Context, string, *pb.Mutation) (*pb.Mutation, error)
	Execute(context.Context, *pb.Mutation) (*pb.Operation, error)
	Close() error
}
