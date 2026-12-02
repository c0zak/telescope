package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	pb "mount-service/gen/mount/v1"
)

type fakeService struct {
	pb.UnimplementedMountServer
	mu        sync.Mutex
	epoch     string
	infoCalls int
	firmware  string
	requests  []*pb.Mutation
	execute   func(*pb.Mutation, int) (*pb.Operation, error)
}

func (f *fakeService) GetInfo(context.Context, *pb.Empty) (*pb.InfoResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.infoCalls++
	return &pb.InfoResponse{ServiceInstanceId: f.epoch, Simulated: true, Firmware: f.firmware}, nil
}
func (f *fakeService) Execute(_ context.Context, m *pb.Mutation) (*pb.Operation, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = append(f.requests, proto.Clone(m).(*pb.Mutation))
	if f.execute != nil {
		return f.execute(m, len(f.requests))
	}
	return &pb.Operation{ServiceInstanceId: f.epoch, Id: "operation-one", ClientInstanceId: m.ClientInstanceId, ClientRequestId: m.ClientRequestId, State: pb.OperationState_COMPLETED}, nil
}
func testClient(t *testing.T, f *fakeService) *Client {
	t.Helper()
	directory, err := os.MkdirTemp("", "mount-client-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(directory) })
	path := filepath.Join(directory, "mount.sock")
	listener, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0600); err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	pb.RegisterMountServer(server, f)
	go server.Serve(listener)
	t.Cleanup(func() { server.Stop(); _ = listener.Close() })
	c, err := Dial(path, filepath.Join(directory, "state", "client.json"), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

func TestRetryUsesIdenticalPersistedEnvelopeAndCurrentOperation(t *testing.T) {
	f := &fakeService{epoch: "epoch-a"}
	c := testClient(t, f)
	physicalExecutions := 0
	f.execute = func(m *pb.Mutation, n int) (*pb.Operation, error) {
		data, err := os.ReadFile(c.Store.Path)
		if err != nil {
			t.Fatal(err)
		}
		var state identityState
		if err := json.Unmarshal(data, &state); err != nil {
			t.Fatal(err)
		}
		if state.HighWater < m.ClientRequestId {
			t.Error("request counter was not persisted before RPC")
		}
		if n == 1 {
			physicalExecutions++
			return nil, status.Error(codes.Unavailable, "response lost after acceptance")
		}
		if !proto.Equal(f.requests[0], m) {
			t.Error("retry changed the logical request")
		}
		return &pb.Operation{Id: "same-operation", State: pb.OperationState_RUNNING, ServiceInstanceId: f.epoch, ClientInstanceId: m.ClientInstanceId, ClientRequestId: m.ClientRequestId}, nil
	}
	p, err := c.Prepare(context.Background(), &pb.Mutation{Action: pb.Action_PULSE_GUIDE, Axis: pb.Axis_RA, RateMhz: -69523, DurationMs: 500}, EnvelopeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	copy := p.Request()
	copy.RateMhz = 123 // callers cannot mutate the retained retry body.
	op, err := c.Execute(context.Background(), p, 1)
	if err != nil {
		t.Fatal(err)
	}
	if op.Id != "same-operation" || op.State != pb.OperationState_RUNNING || physicalExecutions != 1 {
		t.Fatalf("unexpected operation/executions: %v / %d", op, physicalExecutions)
	}
	if f.infoCalls != 1 || len(f.requests) != 2 || f.requests[0].RateMhz != -69523 || f.requests[0].ClientRequestId == 0 {
		t.Fatal("handshake/identity/retry invariant failed")
	}
	other, err := c.Prepare(context.Background(), &pb.Mutation{Action: pb.Action_ARM}, EnvelopeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if other.Request().ClientInstanceId != p.Request().ClientInstanceId || other.Request().ClientRequestId != p.Request().ClientRequestId+1 {
		t.Fatal("new logical command did not retain identity/increase counter")
	}
}

func TestServiceRestartNeverRefreshesEpochOrReplaysWithNewID(t *testing.T) {
	f := &fakeService{epoch: "epoch-a"}
	c := testClient(t, f)
	f.execute = func(m *pb.Mutation, n int) (*pb.Operation, error) {
		if n == 1 {
			f.epoch = "epoch-b"
			return nil, status.Error(codes.Unavailable, "restart after acceptance")
		}
		if m.ExpectedServiceInstanceId != f.epoch {
			return nil, status.Error(codes.FailedPrecondition, "SERVICE_INSTANCE_CHANGED")
		}
		t.Error("old physical action replayed in the new epoch")
		return nil, nil
	}
	p, err := c.Prepare(context.Background(), &pb.Mutation{Action: pb.Action_MOVE_RELATIVE, Axis: pb.Axis_RA, DeltaSteps: 1000, RateMhz: 100000}, EnvelopeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Execute(context.Background(), p, 3)
	if status.Code(err) != codes.FailedPrecondition || f.infoCalls != 1 || len(f.requests) != 2 || !proto.Equal(f.requests[0], f.requests[1]) {
		t.Fatalf("restart was auto-reconciled/replayed: %v info=%d requests=%d", err, f.infoCalls, len(f.requests))
	}
	_, err = c.Prepare(context.Background(), p.Request(), EnvelopeOptions{ClientID: p.Request().ClientInstanceId, RequestID: p.Request().ClientRequestId, ExpectedServiceID: "epoch-a"})
	if status.Code(err) != codes.FailedPrecondition || len(f.requests) != 2 {
		t.Fatal("explicit old-epoch retry was sent after a fresh handshake")
	}
}

func TestExplicitRetryConflictIsNotConvertedToNewCommand(t *testing.T) {
	f := &fakeService{epoch: "epoch-a"}
	c := testClient(t, f)
	var first *pb.Mutation
	f.execute = func(m *pb.Mutation, n int) (*pb.Operation, error) {
		if n == 1 {
			first = proto.Clone(m).(*pb.Mutation)
		} else if !proto.Equal(first, m) {
			return nil, status.Error(codes.AlreadyExists, "ID_CONFLICT")
		}
		return &pb.Operation{Id: "same", State: pb.OperationState_COMPLETED, ServiceInstanceId: f.epoch, ClientInstanceId: m.ClientInstanceId, ClientRequestId: m.ClientRequestId}, nil
	}
	opts := EnvelopeOptions{ClientID: "automation", RequestID: 42, ExpectedServiceID: "epoch-a"}
	p, err := c.Prepare(context.Background(), &pb.Mutation{Action: pb.Action_PULSE_GUIDE, Axis: pb.Axis_RA, RateMhz: 50, DurationMs: 20}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = c.Execute(context.Background(), p, 0); err != nil {
		t.Fatal(err)
	}
	p, err = c.Prepare(context.Background(), &pb.Mutation{Action: pb.Action_PULSE_GUIDE, Axis: pb.Axis_RA, RateMhz: 51, DurationMs: 20}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = c.Execute(context.Background(), p, 3); status.Code(err) != codes.AlreadyExists || len(f.requests) != 2 {
		t.Fatalf("conflict was retried as new mutation: %v", err)
	}
}

func TestStorePermissionsSymlinksAndCounterExhaustion(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "private", "client.json")
	store := Store{Path: path}
	id, n, err := store.Next(context.Background())
	if err != nil || id == "" || n != 1 {
		t.Fatalf("first allocation: %s %d %v", id, n, err)
	}
	for name, want := range map[string]os.FileMode{filepath.Dir(path): 0700, path: 0600, path + ".lock": 0600} {
		info, err := os.Stat(name)
		if err != nil || info.Mode().Perm() != want {
			t.Fatalf("permissions %s: %v", name, err)
		}
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.Next(context.Background()); err == nil {
		t.Fatal("accepted public identity state")
	}
	_ = os.Chmod(path, 0600)
	if err := os.WriteFile(path, []byte(fmt.Sprintf(`{"version":1,"client_instance_id":%q,"high_water":18446744073709551615}`, id)), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.Next(context.Background()); err == nil {
		t.Fatal("request counter silently wrapped")
	}
	_ = os.Remove(path)
	if err := os.Symlink(filepath.Join(root, "outside"), path); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.Next(context.Background()); err == nil {
		t.Fatal("followed state symlink")
	}
	if _, err := os.Stat(filepath.Join(root, "outside")); !os.IsNotExist(err) {
		t.Fatal("wrote through symlink")
	}
	alias := filepath.Join(root, "alias")
	if err := os.Symlink(filepath.Dir(path), alias); err != nil {
		t.Fatal(err)
	}
	if _, _, err := (Store{Path: filepath.Join(alias, "other.json")}).Next(context.Background()); err == nil {
		t.Fatal("followed parent symlink")
	}
}

func TestConcurrentProcessesNeverReuseRequestIDs(t *testing.T) {
	if path := os.Getenv("MOUNT_CLIENT_ALLOC_CHILD"); path != "" {
		id, n, err := (Store{Path: path}).Next(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		fmt.Printf("ALLOC %s %d\n", id, n)
		return
	}
	path := filepath.Join(t.TempDir(), "private", "client.json")
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	const count = 8
	type result struct {
		data []byte
		err  error
	}
	results := make(chan result, count)
	for i := 0; i < count; i++ {
		go func() {
			cmd := exec.Command(binary, "-test.run=^TestConcurrentProcessesNeverReuseRequestIDs$")
			cmd.Env = append(os.Environ(), "MOUNT_CLIENT_ALLOC_CHILD="+path)
			data, err := cmd.CombinedOutput()
			results <- result{data, err}
		}()
	}
	ids := make([]int, 0, count)
	clientID := ""
	for i := 0; i < count; i++ {
		r := <-results
		if r.err != nil {
			t.Fatalf("allocation child: %v %s", r.err, r.data)
		}
		found := false
		for _, line := range strings.Split(string(r.data), "\n") {
			if strings.HasPrefix(line, "ALLOC ") {
				parts := strings.Fields(line)
				if len(parts) != 3 {
					t.Fatal(line)
				}
				if clientID == "" {
					clientID = parts[1]
				}
				if parts[1] != clientID {
					t.Fatal("concurrent processes created different identities")
				}
				n, err := strconv.Atoi(parts[2])
				if err != nil {
					t.Fatal(err)
				}
				ids = append(ids, n)
				found = true
			}
		}
		if !found {
			t.Fatal(string(r.data))
		}
	}
	sort.Ints(ids)
	for i, n := range ids {
		if n != i+1 {
			t.Fatalf("request IDs reused or skipped unexpectedly: %v", ids)
		}
	}
}

func TestRejectTCPAndNonPrivateSocket(t *testing.T) {
	if _, err := Dial("127.0.0.1:1234", "unused", time.Second); err == nil {
		t.Fatal("accepted TCP")
	}
	f := &fakeService{epoch: "epoch-a"}
	c := testClient(t, f)
	socket := filepath.Join(filepath.Dir(filepath.Dir(c.Store.Path)), "mount.sock")
	if err := os.Chmod(socket, 0666); err != nil {
		t.Fatal(err)
	}
	if _, err := Dial(socket, c.Store.Path, time.Second); err == nil {
		t.Fatal("accepted public socket")
	}
}

func TestBoundedGRPCResponseAndInvalidReceipt(t *testing.T) {
	f := &fakeService{epoch: "epoch-a", firmware: strings.Repeat("x", MaxMessageBytes+1)}
	c := testClient(t, f)
	if _, err := c.Prepare(context.Background(), &pb.Mutation{Action: pb.Action_ARM}, EnvelopeOptions{}); status.Code(err) != codes.ResourceExhausted {
		t.Fatalf("oversized response not bounded: %v", err)
	}
	f.mu.Lock()
	f.firmware = ""
	f.execute = func(m *pb.Mutation, _ int) (*pb.Operation, error) {
		return &pb.Operation{Id: "wrong-receipt", ServiceInstanceId: "old-epoch", ClientInstanceId: m.ClientInstanceId, ClientRequestId: m.ClientRequestId}, nil
	}
	f.mu.Unlock()
	p, err := c.Prepare(context.Background(), &pb.Mutation{Action: pb.Action_ARM}, EnvelopeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Execute(context.Background(), p, 3); status.Code(err) != codes.DataLoss || len(f.requests) != 1 {
		t.Fatal("wrong-epoch receipt was accepted or replayed", err)
	}
}
