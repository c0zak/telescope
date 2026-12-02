// Package client is the typed, Unix-only Mount Service client. It never opens Serial.
package client

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	pb "mount-service/gen/mount/v1"
)

const MaxMessageBytes = 262144

type Client struct {
	conn    *grpc.ClientConn
	RPC     pb.MountClient
	Store   Store
	Timeout time.Duration
}
type EnvelopeOptions struct {
	ClientID          string
	RequestID         uint64
	ExpectedServiceID string
}
type Prepared struct {
	request *pb.Mutation
	info    *pb.InfoResponse
}

func (p *Prepared) Request() *pb.Mutation  { return proto.Clone(p.request).(*pb.Mutation) }
func (p *Prepared) Info() *pb.InfoResponse { return proto.Clone(p.info).(*pb.InfoResponse) }

func DefaultSocket() string {
	return fmt.Sprintf("/run/user/%d/mount-service/mount.sock", os.Geteuid())
}

func Dial(socket, statePath string, timeout time.Duration) (*Client, error) {
	if !filepath.IsAbs(socket) || filepath.Clean(socket) != socket {
		return nil, errors.New("--socket must be a clean absolute Unix socket path; TCP is unsupported")
	}
	parent, err := privateDirectory(filepath.Dir(socket), false)
	if err != nil {
		return nil, err
	}
	defer syscall.Close(parent)
	// The private, no-symlink parent prevents a foreign user replacing the endpoint.
	info, err := os.Lstat(socket)
	if err != nil {
		return nil, err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || info.Mode()&os.ModeSocket == 0 || info.Mode().Perm() != 0600 || stat.Uid != uint32(os.Geteuid()) {
		return nil, errors.New("RPC endpoint must be a Unix socket owned by this UID with mode 0600")
	}
	if timeout <= 0 || timeout > 10*time.Minute {
		return nil, errors.New("RPC timeout must be greater than zero and at most 10m")
	}
	conn, err := grpc.NewClient("passthrough:///mount-service", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", socket)
		}),
		grpc.WithDisableRetry(), grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(MaxMessageBytes), grpc.MaxCallSendMsgSize(65536)))
	if err != nil {
		return nil, err
	}
	return &Client{conn: conn, RPC: pb.NewMountClient(conn), Store: Store{Path: statePath}, Timeout: timeout}, nil
}
func (c *Client) Close() error { return c.conn.Close() }
func (c *Client) Context(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, c.Timeout)
}

// Prepare is used once per NEW logical command. Explicit retry envelopes must
// retain the original epoch; a new handshake can reject it but can never replace it.
func (c *Client) Prepare(ctx context.Context, body *pb.Mutation, opts EnvelopeOptions) (*Prepared, error) {
	if body == nil || body.Action == pb.Action_ACTION_UNSPECIFIED {
		return nil, errors.New("a typed action is required")
	}
	explicit := opts.ClientID != "" || opts.RequestID != 0
	if explicit && (opts.ClientID == "" || opts.RequestID == 0 || opts.ExpectedServiceID == "") {
		return nil, errors.New("explicit retry requires --client-id, nonzero --request-id and original --service-instance")
	}
	if len(opts.ClientID) > 128 {
		return nil, errors.New("client ID exceeds 128 bytes")
	}
	callCtx, cancel := c.Context(ctx)
	info, err := c.RPC.GetInfo(callCtx, &pb.Empty{})
	cancel()
	if err != nil {
		return nil, err
	}
	if info.ServiceInstanceId == "" {
		return nil, errors.New("service returned an empty instance ID")
	}
	if opts.ExpectedServiceID != "" && opts.ExpectedServiceID != info.ServiceInstanceId {
		return nil, status.Errorf(codes.FailedPrecondition, "SERVICE_INSTANCE_CHANGED: expected %s, current %s; reconcile the old operation, do not replay it as a new command", opts.ExpectedServiceID, info.ServiceInstanceId)
	}
	request := proto.Clone(body).(*pb.Mutation)
	request.ExpectedServiceInstanceId = info.ServiceInstanceId
	if explicit {
		request.ClientInstanceId = opts.ClientID
		request.ClientRequestId = opts.RequestID
	} else {
		id, n, err := c.Store.Next(ctx)
		if err != nil {
			return nil, err
		}
		request.ClientInstanceId = id
		request.ClientRequestId = n
	}
	return &Prepared{request: request, info: proto.Clone(info).(*pb.InfoResponse)}, nil
}

// Execute retries only transport failures, retaining exactly the original
// mutation and epoch. It never calls GetInfo, allocates a new ID, or changes body.
func (c *Client) Execute(ctx context.Context, p *Prepared, retries int) (*pb.Operation, error) {
	if p == nil || p.request == nil {
		return nil, errors.New("prepared envelope is required")
	}
	if retries < 0 || retries > 3 {
		return nil, errors.New("retries must be between 0 and 3")
	}
	var last error
	for attempt := 0; attempt <= retries; attempt++ {
		callCtx, cancel := c.Context(ctx)
		operation, err := c.RPC.Execute(callCtx, p.Request())
		cancel()
		if err == nil {
			if operation == nil || operation.Id == "" || operation.ServiceInstanceId != p.request.ExpectedServiceInstanceId || operation.ClientInstanceId != p.request.ClientInstanceId || operation.ClientRequestId != p.request.ClientRequestId {
				return nil, status.Error(codes.DataLoss, "operation receipt does not match the prepared service/client/request envelope; reconcile without replaying as a new command")
			}
			return operation, nil
		}
		last = err
		if status.Code(err) != codes.Unavailable && status.Code(err) != codes.DeadlineExceeded {
			return nil, err
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if attempt < retries {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(50 * time.Millisecond):
			}
		}
	}
	return nil, last
}

func (c *Client) Operation(ctx context.Context, epoch, id string, wait bool) (*pb.Operation, error) {
	if id == "" {
		return nil, errors.New("operation ID is required")
	}
	if epoch == "" {
		callCtx, cancel := c.Context(ctx)
		info, err := c.RPC.GetInfo(callCtx, &pb.Empty{})
		cancel()
		if err != nil {
			return nil, err
		}
		epoch = info.ServiceInstanceId
	}
	callCtx, cancel := c.Context(ctx)
	defer cancel()
	request := &pb.OperationRequest{ServiceInstanceId: epoch, OperationId: id}
	if wait {
		return c.RPC.WaitOperation(callCtx, request)
	}
	return c.RPC.GetOperation(callCtx, request)
}
