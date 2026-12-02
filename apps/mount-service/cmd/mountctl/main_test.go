package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	pb "mount-service/gen/mount/v1"
)

type cliService struct {
	pb.UnimplementedMountServer
	mu        sync.Mutex
	requests  []*pb.Mutation
	lost      bool
	onExecute func() error
}

func (s *cliService) GetInfo(context.Context, *pb.Empty) (*pb.InfoResponse, error) {
	return &pb.InfoResponse{ServiceInstanceId: "epoch-a", Simulated: true}, nil
}
func (s *cliService) GetAxisStatus(context.Context, *pb.AxisRequest) (*pb.AxisState, error) {
	return &pb.AxisState{Axis: pb.Axis_RA, Stale: true}, nil
}
func (s *cliService) Execute(_ context.Context, m *pb.Mutation) (*pb.Operation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests = append(s.requests, proto.Clone(m).(*pb.Mutation))
	if s.onExecute != nil {
		if err := s.onExecute(); err != nil {
			return nil, err
		}
	}
	if s.lost {
		return nil, status.Error(codes.Unavailable, "lost response")
	}
	return &pb.Operation{ServiceInstanceId: "epoch-a", Id: "operation-one", ClientInstanceId: m.ClientInstanceId, ClientRequestId: m.ClientRequestId, State: pb.OperationState_RUNNING}, nil
}
func (s *cliService) WaitOperation(ctx context.Context, _ *pb.OperationRequest) (*pb.Operation, error) {
	<-ctx.Done()
	return nil, status.FromContextError(ctx.Err()).Err()
}
func cliServer(t *testing.T, server *cliService) []string {
	t.Helper()
	directory, err := os.MkdirTemp("", "mountctl-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(directory) })
	socket := filepath.Join(directory, "mount.sock")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(socket, 0600); err != nil {
		t.Fatal(err)
	}
	g := grpc.NewServer()
	pb.RegisterMountServer(g, server)
	go g.Serve(listener)
	t.Cleanup(func() { g.Stop(); _ = listener.Close() })
	return []string{"--socket", socket, "--state-file", filepath.Join(directory, "state", "client.json")}
}

func TestHelpAndValidationDoNotRequireDeviceOrDaemon(t *testing.T) {
	for _, args := range [][]string{{"--version"}, {"--help"}, {"help"}, {"rate", "ra", "--help"}} {
		var out, errOut bytes.Buffer
		if code := run(context.Background(), args, &out, &errOut); code != 0 {
			t.Fatalf("help %v: code%d %s", args, code, errOut.String())
		}
	}
	for _, args := range [][]string{{"move", "ra", "--steps", "1"}, {"rate", "ra", "--mhz", "100"}, {"config", "set", "ra", "--max-rate-mhz", "625000"}, {"--request-id", "0", "arm"}, {"--client-id", "automation", "--request-id", "1", "pulse", "ra", "1", "100"}, {"status", "unknown"}} {
		var out, errOut bytes.Buffer
		if code := run(context.Background(), args, &out, &errOut); code != 2 {
			t.Fatalf("invalid args %v: code%d out%s err%s", args, code, out.String(), errOut.String())
		}
	}
}

func TestMutationReceiptBeforeRPCAndLostDeliveryIsNotPhysicalStop(t *testing.T) {
	s := &cliService{lost: true}
	args := cliServer(t, s)
	var out, errOut bytes.Buffer
	s.onExecute = func() error {
		if !strings.Contains(out.String(), `"kind":"request"`) || !strings.Contains(out.String(), `"simulated":true`) {
			return errors.New("receipt must be printed before Execute")
		}
		return nil
	}
	args = append(args, "pulse", "ra", "--mhz", "-69523", "--ms", "500")
	if code := run(context.Background(), args, &out, &errOut); code != 1 {
		t.Fatalf("lost response code%d", code)
	}
	if !strings.Contains(errOut.String(), "UNKNOWN to this client") || !strings.Contains(errOut.String(), "not physical STOP") || !strings.Contains(errOut.String(), "--service-instance") {
		t.Fatal(errOut.String())
	}
	if len(s.requests) != 1 || s.requests[0].Action != pb.Action_PULSE_GUIDE || s.requests[0].RateMhz != -69523 || s.requests[0].ExpectedServiceInstanceId != "epoch-a" {
		t.Fatal("wrong typed pulse request")
	}
}

type failedWriter struct{}

func (failedWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestReceiptOutputFailurePreventsMutation(t *testing.T) {
	s := &cliService{}
	args := append(cliServer(t, s), "arm")
	var errOut bytes.Buffer
	if code := run(context.Background(), args, failedWriter{}, &errOut); code != 1 || len(s.requests) != 0 {
		t.Fatal("sent mutation without a durable-visible request receipt")
	}
}

func TestWaitTimeoutPreservesOperationHandleAndDoesNotStop(t *testing.T) {
	s := &cliService{}
	args := append(cliServer(t, s), "--timeout", "200ms", "--wait", "move", "ra", "--steps", "1000", "--mhz", "100000")
	var out, errOut bytes.Buffer
	if code := run(context.Background(), args, &out, &errOut); code != 1 {
		t.Fatalf("waittimeout code%d", code)
	}
	if !strings.Contains(out.String(), "operation-one") || !strings.Contains(errOut.String(), "operation-one") || !strings.Contains(errOut.String(), "No STOP was sent") {
		t.Fatalf("handle lost: %s %s", out.String(), errOut.String())
	}
	if len(s.requests) != 1 || s.requests[0].Action != pb.Action_MOVE_RELATIVE {
		t.Fatal("wait timeout sent another mutation")
	}
}

func TestTypedConfigLeaseAndTrackingSemantics(t *testing.T) {
	cases := []struct {
		args   []string
		opts   options
		action pb.Action
		check  func(*pb.Mutation) bool
	}{
		{[]string{"config", "set", "ra", "--max-rate-mhz", "625000", "--limits=true", "--low-steps", "-1000", "--high-steps", "1000"}, options{authorize: true}, pb.Action_SET_AXIS_CONFIGURATION, func(m *pb.Mutation) bool {
			return m.OperatorAuthorized && m.AxisConfiguration.SetMaxRate && m.AxisConfiguration.SetLimits && m.AxisConfiguration.LowSteps == -1000
		}},
		{[]string{"lease", "renew", "ra", "--ttl-ms", "1000"}, options{leaseToken: "token", leaseGeneration: 4}, pb.Action_RENEW_LEASE, func(m *pb.Mutation) bool {
			return m.LeaseToken == "token" && m.LeaseGeneration == 4 && m.LeaseTtlMs == 1000
		}},
		{[]string{"stop", "ra"}, options{}, pb.Action_STOP_AXIS, func(m *pb.Mutation) bool { return m.Axis == pb.Axis_RA }},
		{[]string{"stop", "dec"}, options{}, pb.Action_STOP_AXIS, func(m *pb.Mutation) bool { return m.Axis == pb.Axis_DEC }},
		{[]string{"tracking", "stop"}, options{}, pb.Action_STOP_TRACKING, func(m *pb.Mutation) bool { return m.Axis == pb.Axis_AXIS_UNSPECIFIED }},
		{[]string{"tracking", "rate", "--mhz", "139046"}, options{}, pb.Action_SET_TRACKING_RATE, func(m *pb.Mutation) bool { return m.RateMhz == 139046 }},
	}
	for _, tc := range cases {
		cmd, err := parseCommand(tc.args, tc.opts)
		if err != nil || cmd.mutation.Action != tc.action || !tc.check(cmd.mutation) {
			t.Fatalf("parse %v: %v %v", tc.args, cmd.mutation, err)
		}
	}
}

func TestAxisQueryExplicitlyIdentifiesSimulation(t *testing.T) {
	s := &cliService{}
	args := append(cliServer(t, s), "status", "ra")
	var out, errOut bytes.Buffer
	if code := run(context.Background(), args, &out, &errOut); code != 0 {
		t.Fatal(code, errOut.String())
	}
	if !strings.Contains(out.String(), `"simulated":true`) || !strings.Contains(out.String(), `"kind":"axis"`) {
		t.Fatal("query silently omitted simulation context", out.String())
	}
}

func TestFocusTypedCommandsAndExplicitConfiguration(t *testing.T) {
	lease := options{leaseToken: "focus-token", leaseGeneration: 7}
	for _, args := range [][]string{{"status", "focus"}, {"enable", "focus"}, {"stop", "focus"}, {"move", "focus", "--steps", "-10", "--mhz", "20000"}, {"move-to", "focus", "--steps", "10", "--mhz", "20000"}, {"position", "focus", "--steps", "0"}, {"reference", "clear", "focus"}, {"lease", "acquire", "focus", "--ttl-ms", "2000"}} {
		cmd, err := parseCommand(args, lease)
		if err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		if cmd.mutation != nil && cmd.mutation.Axis != pb.Axis_FOCUS {
			t.Fatalf("wrong axis: %v", cmd.mutation)
		}
	}
	for _, args := range [][]string{{"move", "focus", "--steps", "10", "--mhz", "100000"}, {"move-to", "focus", "--steps", "1", "--mhz", "1000"}, {"pulse", "focus", "--mhz", "1000", "--ms", "10"}, {"reference", "clear", "ra"}, {"config", "set", "focus", "--hold-mode", "HOLD"}} {
		if _, err := parseCommand(args, options{}); err == nil {
			t.Fatalf("unsafe/missing authorization accepted: %v", args)
		}
	}
	args := []string{"config", "set", "focus", "--hold-mode", "AUTO_OFF", "--off-delay-ms", "500", "--settle-ms", "20", "--max-finite-steps", "20"}
	cmd, err := parseCommand(args, options{authorize: true})
	if err != nil {
		t.Fatal(err)
	}
	c := cmd.mutation.AxisConfiguration
	if !cmd.mutation.OperatorAuthorized || !c.SetFocusHoldMode || c.FocusHoldMode != "AUTO_OFF" || !c.SetFocusOffDelay || c.FocusOffDelayMs != 500 || !c.SetFocusSettle || c.FocusSettleMs != 20 || !c.SetFocusMaxFinite || c.FocusMaxFiniteSteps != 20 {
		t.Fatalf("bad typed config: %v", cmd.mutation)
	}
	for _, args := range [][]string{{"config", "set", "ra", "--hold-mode", "HOLD"}, {"config", "set", "focus", "--hold-mode", "GUESS"}, {"config", "set", "focus", "--off-delay-ms", "4294967296"}, {"config", "set", "focus", "--max-finite-steps", "0"}} {
		if _, err := parseCommand(args, options{authorize: true}); err == nil {
			t.Fatalf("invalid focus config accepted: %v", args)
		}
	}
}

func TestFocusFiniteUnixRPCPreservesLeaseAndHalfStepReceipt(t *testing.T) {
	server := &cliService{}
	args := append(cliServer(t, server), "--lease-token", "focus-test", "--lease-generation", "3", "move", "focus", "--steps", "-10", "--mhz", "20000")
	var out, errOut bytes.Buffer
	if code := run(context.Background(), args, &out, &errOut); code != 0 {
		t.Fatalf("code%d: %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "HALF STEP") {
		t.Fatal("focus receipt missing half-step units")
	}
	server.mu.Lock()
	defer server.mu.Unlock()
	if len(server.requests) != 1 || server.requests[0].Axis != pb.Axis_FOCUS || server.requests[0].LeaseToken != "focus-test" || server.requests[0].LeaseGeneration != 3 {
		t.Fatalf("wrong focus request: %v", server.requests)
	}
}
