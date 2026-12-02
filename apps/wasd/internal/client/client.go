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
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/proto"
	pb "mount-service/gen/mount/v1"
	"wasd/internal/config"
)

type Client struct {
	conn     *grpc.ClientConn
	rpc      pb.MountClient
	identity string
	instance *os.File
}

func New(cfg config.Config) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	instance, err := lockInstance(cfg.IdentityFile)
	if err != nil {
		return nil, err
	}
	conn, err := grpc.NewClient("passthrough:///wasd-mount", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithDisableRetry(), grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(256<<10), grpc.MaxCallSendMsgSize(64<<10)), grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
		if err := checkSocket(cfg.Socket); err != nil {
			return nil, err
		}
		return (&net.Dialer{}).DialContext(ctx, "unix", cfg.Socket)
	}))
	if err != nil {
		instance.Close()
		return nil, err
	}
	return &Client{instance: instance, conn: conn, rpc: pb.NewMountClient(conn), identity: cfg.IdentityFile}, nil
}
func checkSocket(path string) error {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return errors.New("Mount endpoint must be a clean absolute Unix path")
	}
	d, err := os.Lstat(filepath.Dir(path))
	if err != nil {
		return err
	}
	owner, ok := d.Sys().(*syscall.Stat_t)
	if !ok || !d.IsDir() || int(owner.Uid) != os.Getuid() || d.Mode().Perm()&0077 != 0 {
		return errors.New("Mount socket parent must be private and owned (0700)")
	}
	s, err := os.Lstat(path)
	if err != nil {
		return err
	}
	owner, ok = s.Sys().(*syscall.Stat_t)
	if !ok || s.Mode()&os.ModeSocket == 0 || int(owner.Uid) != os.Getuid() || s.Mode().Perm() != 0600 {
		return errors.New("Mount socket must be owned and mode0600")
	}
	return nil
}
func (c *Client) Read(ctx context.Context) (Snapshot, error) {
	info, err := c.rpc.GetInfo(ctx, &pb.Empty{})
	if err != nil {
		return Snapshot{}, err
	}
	s, err := c.rpc.GetStatus(ctx, &pb.Empty{})
	if err != nil {
		return Snapshot{}, err
	}
	cfg, err := c.rpc.GetConfiguration(ctx, &pb.Empty{})
	if err != nil {
		return Snapshot{}, err
	}
	if info.ServiceInstanceId == "" || info.ServiceInstanceId != s.ServiceInstanceId || s.ServiceInstanceId != cfg.ServiceInstanceId {
		return Snapshot{}, errors.New("service instance changed during state read")
	}
	return Snapshot{Info: info, Status: s, Configuration: cfg, ReceivedAt: time.Now()}, nil
}
func (c *Client) Prepare(ctx context.Context, epoch string, body *pb.Mutation) (*pb.Mutation, error) {
	if epoch == "" || body == nil {
		return nil, errors.New("known service instance and typed mutation required")
	}
	id, n, err := nextIdentity(ctx, c.identity)
	if err != nil {
		return nil, err
	}
	r := proto.Clone(body).(*pb.Mutation)
	r.ExpectedServiceInstanceId = epoch
	r.ClientInstanceId = id + "/" + Lane(body)
	r.ClientRequestId = n
	return r, nil
}
func (c *Client) Execute(ctx context.Context, r *pb.Mutation) (*pb.Operation, error) {
	if r == nil || r.ExpectedServiceInstanceId == "" || r.ClientInstanceId == "" || r.ClientRequestId == 0 {
		return nil, errors.New("mutation has no prepared identity")
	}
	o, err := c.rpc.Execute(ctx, r)
	if err != nil {
		return nil, err
	}
	if o == nil || o.Id == "" || o.ServiceInstanceId != r.ExpectedServiceInstanceId || o.ClientInstanceId != r.ClientInstanceId || o.ClientRequestId != r.ClientRequestId {
		return nil, fmt.Errorf("operation receipt does not match the prepared request")
	}
	return o, nil
}
func (c *Client) Close() error {
	err := c.conn.Close()
	if c.instance != nil {
		c.instance.Close()
	}
	return err
}

// Lane is a bounded stable identity domain. Lease owner commands share their
// axis identity; emergency commands cannot be blocked by ordinary admission.
func Lane(m *pb.Mutation) string {
	switch m.Action {
	case pb.Action_STOP_AXIS, pb.Action_STOP_MOUNT, pb.Action_STOP_ALL, pb.Action_STOP_TRACKING, pb.Action_EMERGENCY_STOP, pb.Action_DISARM:
		return "safety"
	}
	if m.Axis == pb.Axis_FOCUS {
		return "focus"
	}
	if m.Axis == pb.Axis_RA {
		return "ra"
	}
	if m.Axis == pb.Axis_DEC {
		return "dec"
	}
	return "control"
}

func (c *Client) GetOperation(ctx context.Context, epoch, id string) (*pb.Operation, error) {
	return c.rpc.GetOperation(ctx, &pb.OperationRequest{ServiceInstanceId: epoch, OperationId: id})
}
