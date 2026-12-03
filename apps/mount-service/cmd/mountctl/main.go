// mountctl is a diagnostic frontend to the typed Mount Service Unix gRPC API.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	pb "mount-service/gen/mount/v1"
	"mount-service/internal/client"
)

var version = "1.3.0"

const usage = `Usage: mountctl [global flags] COMMAND [arguments]
Global flags (before COMMAND):
  --version              print version and exit without connecting
  --socket PATH          private Unix RPC socket (default /run/user/UID/mount-service/mount.sock)
  --timeout 2s           deadline per RPC, never a physical motion timeout
  --state-file PATH      private persistent client identity/counter (0600; parent 0700)
  --retries 0            transport retries, 0..3, SAME envelope and epoch
  --wait                 wait for the returned operation with a separate RPC deadline
  --service-instance ID  expected service epoch; preserve it when retrying
  --client-id ID --request-id N --service-instance ID
                        explicit retry/automation envelope; reuse the ORIGINAL body
  --lease-token TOKEN --lease-generation N  explicit manual-control lease
  --authorize-safety-config                explicit operator intent for config writes
Commands:
  info | caps | status [ra|dec|focus] | config get | tracking status
  arm | disarm | estop | fault clear
  enable|disable ra|dec|focus
  rate ra|dec|focus --mhz SIGNED
  move|move-to ra|dec|focus --steps SIGNED --mhz POSITIVE
  pulse ra|dec --mhz SIGNED --ms N
  position ra|dec|focus --steps SIGNED | zero ra|dec|focus
  reference clear focus
  stop ra|dec|focus|mount|all
  tracking start|stop | tracking rate --mhz SIGNED
  lease acquire|renew ra|dec|focus --ttl-ms N | lease release ra|dec|focus
  config set ra|dec|focus [--max-rate-mhz N] [--accel-mhz-per-s N]
                   [--limits=true|false --low-steps N --high-steps N]
  config set focus [--hold-mode AUTO_OFF|HOLD] [--off-delay-ms N]
                   [--settle-ms N] [--max-finite-steps N] (also max-rate/accel/limits)
  config set heartbeat|telemetry --ms N
  operations get|wait ID  (operation ID is an alias for operations get ID)
  watch [telemetry|events] [--after-sequence N]
RA/DEC positions are STEP; FOCUS positions are HALF STEPS. Rates use corresponding milli-Hz.
FOCUS move/move-to require a lease. MOVE_TO requires explicit software reference; no homing.
Durations are ms; no millimetres or physical in/out are assumed.
Legacy numeric arguments are accepted for rate/move/move-to/pulse/position.
No auto-ARM or direct Serial access. SIMULATED is reported from the service.
RPC timeout/cancellation does not prove that the controller or motion stopped.
Stop RA clears tracking intent; stop DEC does not. Stop tracking affects RA only.
`

type options struct {
	socket, state, epoch, clientID, leaseToken string
	requestID, leaseGeneration                 uint64
	timeout                                    time.Duration
	retries                                    int
	wait, authorize                            bool
	explicitRequest                            bool
}
type command struct {
	mutation    *pb.Mutation
	query       string
	axis        pb.Axis
	operationID string
	after       uint64
	wait        bool
}

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, out, errOut io.Writer) int {
	flags := flag.NewFlagSet("mountctl", flag.ContinueOnError)
	flags.SetOutput(errOut)
	o := options{}
	showVersion := flags.Bool("version", false, "print version and exit")
	flags.StringVar(&o.socket, "socket", client.DefaultSocket(), "Unix socket")
	flags.StringVar(&o.state, "state-file", "", "persistent client state")
	flags.StringVar(&o.epoch, "service-instance", "", "expected service instance")
	flags.StringVar(&o.clientID, "client-id", "", "explicit client instance")
	flags.Uint64Var(&o.requestID, "request-id", 0, "explicit request ID")
	flags.StringVar(&o.leaseToken, "lease-token", "", "manual lease token")
	flags.Uint64Var(&o.leaseGeneration, "lease-generation", 0, "manual lease generation")
	flags.DurationVar(&o.timeout, "timeout", 2*time.Second, "RPC deadline")
	flags.IntVar(&o.retries, "retries", 0, "same-envelope retries")
	flags.BoolVar(&o.wait, "wait", false, "wait for operation")
	flags.BoolVar(&o.authorize, "authorize-safety-config", false, "explicitly authorize config mutation")
	flags.Usage = func() { fmt.Fprint(errOut, usage) }
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *showVersion {
		fmt.Fprintln(out, "mountctl", version)
		return 0
	}
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "request-id" {
			o.explicitRequest = true
		}
	})
	if len(flags.Args()) == 0 {
		fmt.Fprint(errOut, usage)
		return 2
	}
	if flags.Args()[0] == "help" {
		fmt.Fprint(out, usage)
		return 0
	}
	cmd, err := parseCommand(flags.Args(), o)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(out, usage)
			return 0
		}
		fmt.Fprintln(errOut, "usage:", err)
		return 2
	}
	if o.retries < 0 || o.retries > 3 || o.timeout <= 0 || o.timeout > 10*time.Minute {
		fmt.Fprintln(errOut, "usage: retries must be 0..3; timeout must be >0 and <=10m")
		return 2
	}
	if cmd.mutation != nil && (o.clientID != "" || o.explicitRequest) && (o.clientID == "" || o.requestID == 0 || o.epoch == "") {
		fmt.Fprintln(errOut, "usage: explicit retry requires --client-id, nonzero --request-id and original --service-instance")
		return 2
	}
	if o.state == "" {
		o.state, err = client.DefaultStatePath()
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
	}
	c, err := client.Dial(o.socket, o.state, o.timeout)
	if err != nil {
		fmt.Fprintln(errOut, "connection:", err)
		return 1
	}
	defer c.Close()
	if cmd.mutation == nil {
		return query(ctx, c, cmd, o, out, errOut)
	}
	prepared, err := c.Prepare(ctx, cmd.mutation, client.EnvelopeOptions{ClientID: o.clientID, RequestID: o.requestID, ExpectedServiceID: o.epoch})
	if err != nil {
		printError(errOut, "prepare", err)
		return 1
	}
	request := prepared.Request()
	// This receipt is emitted before Execute; if writing it fails, do not send.
	if err := printReceipt(out, prepared); err != nil {
		fmt.Fprintln(errOut, "request receipt:", err)
		return 1
	}
	operation, err := c.Execute(ctx, prepared, o.retries)
	if err != nil {
		printError(errOut, "execute", err)
		fmt.Fprintf(errOut, "Outcome UNKNOWN to this client; an accepted operation may still be running. Do not send a new logical ID. Reconcile/retry the SAME body with --client-id %q --request-id %d --service-instance %q. RPC failure is not physical STOP confirmation.\n", request.ClientInstanceId, request.ClientRequestId, request.ExpectedServiceInstanceId)
		return 1
	}
	if err := printProto(out, "operation", operation); err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	if o.wait && !terminal(operation.State) {
		operationID := operation.Id
		operation, err = c.Operation(ctx, operation.ServiceInstanceId, operation.Id, true)
		if err != nil {
			printError(errOut, "wait", err)
			fmt.Fprintf(errOut, "Operation %s in service %s may continue; query operations get/wait using this service instance. No STOP was sent.\n", operationID, request.ExpectedServiceInstanceId)
			return 1
		}
		if err := printProto(out, "operation", operation); err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
	}
	if operation.State == pb.OperationState_FAILED || operation.State == pb.OperationState_UNKNOWN || operation.State == pb.OperationState_CANCELLED {
		return 1
	}
	return 0
}

func terminal(s pb.OperationState) bool {
	return s == pb.OperationState_COMPLETED || s == pb.OperationState_CANCELLED || s == pb.OperationState_FAILED || s == pb.OperationState_UNKNOWN
}
func printError(w io.Writer, stage string, err error) {
	code := status.Code(err)
	if errors.Is(err, context.DeadlineExceeded) {
		code = codes.DeadlineExceeded
	}
	if errors.Is(err, context.Canceled) {
		code = codes.Canceled
	}
	fmt.Fprintf(w, "%s: %s: %v\n", stage, code, err)
}
func printProto(w io.Writer, kind string, message proto.Message) error {
	data, err := (protojson.MarshalOptions{UseProtoNames: true, EmitUnpopulated: true}).Marshal(message)
	if err != nil {
		return err
	}
	line, err := json.Marshal(struct {
		Kind string          `json:"kind"`
		Data json.RawMessage `json:"data"`
	}{kind, data})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, string(line))
	return err
}
func printReceipt(w io.Writer, p *client.Prepared) error {
	request := p.Request()
	units := "position/displacement=STEP; rate=STEP mHz; duration=ms"
	if request.Axis == pb.Axis_FOCUS {
		units = "position/displacement=HALF STEP; rate=HALF STEP mHz; duration=ms"
	}
	body, err := (protojson.MarshalOptions{UseProtoNames: true, EmitUnpopulated: true}).Marshal(request)
	if err != nil {
		return err
	}
	line, err := json.Marshal(struct {
		Kind      string          `json:"kind"`
		Service   string          `json:"service_instance_id"`
		Client    string          `json:"client_instance_id"`
		Request   string          `json:"client_request_id"`
		Simulated bool            `json:"simulated"`
		Units     string          `json:"units"`
		Mutation  json.RawMessage `json:"mutation"`
	}{"request", request.ExpectedServiceInstanceId, request.ClientInstanceId, strconv.FormatUint(request.ClientRequestId, 10), p.Info().Simulated, units, body})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, string(line))
	return err
}

func query(ctx context.Context, c *client.Client, cmd command, o options, out, errOut io.Writer) int {
	// Some query messages (axis/config/operation/events) do not carry a simulation
	// flag, so always identify their service explicitly before presenting them.
	if cmd.query != "info" && cmd.query != "caps" && cmd.query != "status" {
		infoCtx, infoCancel := c.Context(ctx)
		info, err := c.RPC.GetInfo(infoCtx, &pb.Empty{})
		infoCancel()
		if err != nil {
			printError(errOut, "info", err)
			return 1
		}
		if err := printProto(out, "service", info); err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
	}
	if cmd.query == "watch-telemetry" || cmd.query == "watch-events" {
		return watch(ctx, c, cmd, out, errOut)
	}
	callCtx, cancel := c.Context(ctx)
	defer cancel()
	var message proto.Message
	var err error
	switch cmd.query {
	case "info":
		message, err = c.RPC.GetInfo(callCtx, &pb.Empty{})
	case "caps":
		message, err = c.RPC.GetCapabilities(callCtx, &pb.Empty{})
	case "status":
		message, err = c.RPC.GetStatus(callCtx, &pb.Empty{})
	case "axis":
		message, err = c.RPC.GetAxisStatus(callCtx, &pb.AxisRequest{Axis: cmd.axis})
	case "config":
		message, err = c.RPC.GetConfiguration(callCtx, &pb.Empty{})
	case "tracking":
		var response *pb.StatusResponse
		response, err = c.RPC.GetStatus(callCtx, &pb.Empty{})
		if err == nil {
			message = response.Tracking
			if message == nil {
				err = errors.New("service did not provide tracking state")
			}
		}
	case "operation":
		message, err = c.Operation(ctx, o.epoch, cmd.operationID, cmd.wait)
	default:
		err = errors.New("unsupported query")
	}
	if err != nil {
		printError(errOut, cmd.query, err)
		if cmd.wait {
			fmt.Fprintln(errOut, "RPC timeout/cancellation does not stop the operation; query it again using the same operation/service IDs.")
		}
		return 1
	}
	if err := printProto(out, cmd.query, message); err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	return 0
}

func watch(ctx context.Context, c *client.Client, cmd command, out, errOut io.Writer) int {
	var receive func() (*pb.Event, error)
	request := &pb.SubscribeRequest{AfterSequence: cmd.after}
	if cmd.query == "watch-events" {
		stream, err := c.RPC.SubscribeEvents(ctx, request)
		if err != nil {
			printError(errOut, "watch", err)
			return 1
		}
		receive = stream.Recv
	} else {
		stream, err := c.RPC.SubscribeTelemetry(ctx, request)
		if err != nil {
			printError(errOut, "watch", err)
			return 1
		}
		receive = stream.Recv
	}
	last := cmd.after
	epoch := ""
	for {
		event, err := receive()
		if err != nil {
			if errors.Is(err, io.EOF) || ctx.Err() != nil {
				return 0
			}
			printError(errOut, "watch", err)
			return 1
		}
		if epoch != "" && epoch != event.ServiceInstanceId {
			fmt.Fprintln(errOut, "Service epoch changed: resync GetStatus/GetOperation; do not replay old commands.")
			last = 0
		}
		if last != 0 && event.Sequence != last+1 {
			fmt.Fprintln(errOut, "Event sequence gap: resync GetStatus/GetOperation. A gap does not prove operation completion.")
		}
		last = event.Sequence
		epoch = event.ServiceInstanceId
		if err := printProto(out, "event", event); err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
	}
}

func axis(text string) (pb.Axis, error) {
	switch strings.ToLower(text) {
	case "ra":
		return pb.Axis_RA, nil
	case "dec":
		return pb.Axis_DEC, nil
	case "focus":
		return pb.Axis_FOCUS, nil
	default:
		return 0, fmt.Errorf("axis must be ra, dec or focus, got %q", text)
	}
}
func parseCommand(args []string, o options) (command, error) {
	var cmd command
	if len(args) == 0 {
		return cmd, errors.New("command required")
	}
	verb := args[0]
	rest := args[1:]
	if len(rest) == 1 && (rest[0] == "--help" || rest[0] == "-h") {
		return cmd, flag.ErrHelp
	}
	noArgs := func() error {
		if len(rest) != 0 {
			return errors.New("unexpected arguments")
		}
		return nil
	}
	makeAction := func(action pb.Action) {
		cmd.mutation = &pb.Mutation{Action: action, LeaseToken: o.leaseToken, LeaseGeneration: o.leaseGeneration}
	}
	switch verb {
	case "info", "caps":
		if err := noArgs(); err != nil {
			return cmd, err
		}
		cmd.query = verb
	case "status":
		if len(rest) == 0 {
			cmd.query = "status"
		} else if len(rest) == 1 {
			a, err := axis(rest[0])
			if err != nil {
				return cmd, err
			}
			cmd.query = "axis"
			cmd.axis = a
		} else {
			return cmd, errors.New("status [ra|dec|focus]")
		}
	case "arm", "disarm", "estop", "clearfault":
		if err := noArgs(); err != nil {
			return cmd, err
		}
		makeAction(map[string]pb.Action{"arm": pb.Action_ARM, "disarm": pb.Action_DISARM, "estop": pb.Action_EMERGENCY_STOP, "clearfault": pb.Action_CLEAR_FAULT}[verb])
	case "fault":
		if len(rest) != 1 || rest[0] != "clear" {
			return cmd, errors.New("fault clear")
		}
		makeAction(pb.Action_CLEAR_FAULT)
	case "tracking":
		if len(rest) > 1 && rest[0] == "rate" {
			makeAction(pb.Action_SET_TRACKING_RATE)
			if err := parseMotion("rate", rest[1:], cmd.mutation); err != nil {
				return cmd, err
			}
			break
		}
		if len(rest) != 1 {
			return cmd, errors.New("tracking start|stop|status")
		}
		switch rest[0] {
		case "status":
			cmd.query = "tracking"
		case "start":
			makeAction(pb.Action_START_TRACKING)
		case "stop":
			makeAction(pb.Action_STOP_TRACKING)
		default:
			return cmd, errors.New("tracking start|stop|status")
		}
	case "stop":
		if len(rest) != 1 {
			return cmd, errors.New("stop ra|dec|focus|mount|all")
		}
		switch rest[0] {
		case "mount":
			makeAction(pb.Action_STOP_MOUNT)
		case "all":
			makeAction(pb.Action_STOP_ALL)
		default:
			a, err := axis(rest[0])
			if err != nil {
				return cmd, err
			}
			makeAction(pb.Action_STOP_AXIS)
			cmd.mutation.Axis = a
		}
	case "reference":
		if len(rest) != 2 || rest[0] != "clear" || rest[1] != "focus" {
			return cmd, errors.New("reference clear focus")
		}
		makeAction(pb.Action_CLEAR_FOCUS_REFERENCE)
		cmd.mutation.Axis = pb.Axis_FOCUS
	case "enable", "disable", "rate", "move", "move-to", "pulse", "position", "zero":
		if len(rest) == 0 {
			return cmd, errors.New("axis required")
		}
		a, err := axis(rest[0])
		if err != nil {
			return cmd, err
		}
		makeAction(map[string]pb.Action{"enable": pb.Action_ENABLE_AXIS, "disable": pb.Action_DISABLE_AXIS, "rate": pb.Action_SET_RATE, "move": pb.Action_MOVE_RELATIVE, "move-to": pb.Action_MOVE_TO, "pulse": pb.Action_PULSE_GUIDE, "position": pb.Action_SET_POSITION, "zero": pb.Action_SET_POSITION}[verb])
		cmd.mutation.Axis = a
		if a == pb.Axis_FOCUS && verb == "pulse" {
			return cmd, errors.New("FOCUS has no guide pulse; use lease-bound rate or move")
		}
		if err := parseMotion(verb, rest[1:], cmd.mutation); err != nil {
			return cmd, err
		}
	case "lease":
		if len(rest) < 2 {
			return cmd, errors.New("lease acquire|renew|release ra|dec|focus [--ttl-ms N]")
		}
		a, err := axis(rest[1])
		if err != nil {
			return cmd, err
		}
		action, ok := map[string]pb.Action{"acquire": pb.Action_ACQUIRE_LEASE, "renew": pb.Action_RENEW_LEASE, "release": pb.Action_RELEASE_LEASE}[rest[0]]
		if !ok {
			return cmd, errors.New("lease acquire|renew|release")
		}
		makeAction(action)
		cmd.mutation.Axis = a
		if action == pb.Action_RELEASE_LEASE {
			if len(rest) != 2 {
				return cmd, errors.New("lease release has no duration")
			}
		} else {
			n, err := singleUintFlag("ttl-ms", rest[2:])
			if err != nil {
				return cmd, err
			}
			cmd.mutation.LeaseTtlMs = n
		}
		if action != pb.Action_ACQUIRE_LEASE && (o.leaseToken == "" || o.leaseGeneration == 0) {
			return cmd, errors.New("lease renew/release require global --lease-token and --lease-generation")
		}
	case "config":
		return parseConfig(rest, o)
	case "operations":
		if len(rest) != 2 || (rest[0] != "get" && rest[0] != "wait") {
			return cmd, errors.New("operations get|wait ID")
		}
		cmd.query = "operation"
		cmd.operationID = rest[1]
		cmd.wait = rest[0] == "wait"
	case "operation":
		if len(rest) != 1 {
			return cmd, errors.New("operation ID")
		}
		cmd.query = "operation"
		cmd.operationID = rest[0]
	case "watch":
		kind := "telemetry"
		if len(rest) > 0 && !strings.HasPrefix(rest[0], "-") {
			kind = rest[0]
			rest = rest[1:]
		}
		if kind != "telemetry" && kind != "events" {
			return cmd, errors.New("watch telemetry|events")
		}
		f := quietFlags("watch")
		f.Uint64Var(&cmd.after, "after-sequence", 0, "")
		if err := f.Parse(rest); err != nil {
			return cmd, err
		}
		if f.NArg() != 0 {
			return cmd, errors.New("unexpected watch arguments")
		}
		cmd.query = "watch-" + kind
	default:
		return cmd, fmt.Errorf("unknown command %q", verb)
	}
	if cmd.mutation != nil && (cmd.mutation.Action == pb.Action_SET_RATE) && (o.leaseToken == "" || o.leaseGeneration == 0) {
		return cmd, errors.New("rate requires global --lease-token and --lease-generation")
	}
	if cmd.mutation != nil && cmd.mutation.Axis == pb.Axis_FOCUS && (cmd.mutation.Action == pb.Action_MOVE_RELATIVE || cmd.mutation.Action == pb.Action_MOVE_TO) && (o.leaseToken == "" || o.leaseGeneration == 0) {
		return cmd, errors.New("FOCUS move/move-to require global --lease-token and --lease-generation")
	}
	return cmd, nil
}

func quietFlags(name string) *flag.FlagSet {
	f := flag.NewFlagSet(name, flag.ContinueOnError)
	f.SetOutput(io.Discard)
	return f
}
func singleUintFlag(name string, args []string) (uint32, error) {
	f := quietFlags(name)
	var value uint64
	f.Uint64Var(&value, name, 0, "")
	if err := f.Parse(args); err != nil {
		return 0, err
	}
	seen := false
	f.Visit(func(*flag.Flag) { seen = true })
	if !seen || f.NArg() != 0 || value > 1<<32-1 {
		return 0, fmt.Errorf("--%s must be an explicit uint32 value", name)
	}
	return uint32(value), nil
}

func parseMotion(verb string, args []string, m *pb.Mutation) error {
	if verb == "enable" || verb == "disable" || verb == "zero" {
		if len(args) != 0 {
			return errors.New("unexpected arguments")
		}
		return nil
	}
	var steps, rate, duration int64
	if len(args) > 0 && !strings.HasPrefix(args[0], "--") {
		want := 1
		if verb == "move" || verb == "move-to" || verb == "pulse" {
			want = 2
		}
		if len(args) != want {
			return errors.New("incorrect numeric argument count")
		}
		first, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return errors.New("signed decimal integer required")
		}
		switch verb {
		case "rate":
			rate = first
		case "position":
			steps = first
		case "pulse":
			rate = first
			duration, err = strconv.ParseInt(args[1], 10, 64)
		default:
			steps = first
			rate, err = strconv.ParseInt(args[1], 10, 64)
		}
		if err != nil {
			return err
		}
	} else {
		f := quietFlags(verb)
		if verb == "position" || verb == "move" || verb == "move-to" {
			f.Int64Var(&steps, "steps", 0, "")
		}
		if verb != "position" {
			f.Int64Var(&rate, "mhz", 0, "")
		}
		if verb == "pulse" {
			f.Int64Var(&duration, "ms", 0, "")
		}
		if err := f.Parse(args); err != nil {
			return err
		}
		provided := 0
		f.Visit(func(*flag.Flag) { provided++ })
		need := 1
		if verb == "move" || verb == "move-to" || verb == "pulse" {
			need = 2
		}
		if f.NArg() != 0 || provided != need {
			return errors.New("specify explicit --steps/--mhz/--ms values as applicable")
		}
	}
	if (verb == "move" || verb == "move-to") && rate <= 0 {
		return errors.New("move speed --mhz must be positive")
	}
	if verb == "pulse" && (duration <= 0 || duration > 1<<32-1) {
		return errors.New("pulse --ms must be positive uint32")
	}
	m.RateMhz = rate
	m.DurationMs = uint32(duration)
	if verb == "move" {
		m.DeltaSteps = steps
	} else {
		m.PositionSteps = steps
	}
	return nil
}

func parseConfig(args []string, o options) (command, error) {
	var cmd command
	if len(args) == 1 && args[0] == "get" {
		cmd.query = "config"
		return cmd, nil
	}
	if len(args) < 2 || args[0] != "set" {
		return cmd, errors.New("config get | config set ra|dec|focus|heartbeat|telemetry ...")
	}
	if !o.authorize {
		return cmd, errors.New("config writes require global --authorize-safety-config; no settings are auto-applied")
	}
	m := &pb.Mutation{OperatorAuthorized: true}
	cmd.mutation = m
	if args[1] == "heartbeat" || args[1] == "telemetry" {
		value, err := singleUintFlag("ms", args[2:])
		if err != nil {
			return cmd, err
		}
		m.Value = value
		if args[1] == "heartbeat" {
			m.Action = pb.Action_SET_HEARTBEAT
		} else {
			m.Action = pb.Action_SET_TELEMETRY
		}
		return cmd, nil
	}
	a, err := axis(args[1])
	if err != nil {
		return cmd, err
	}
	m.Axis = a
	m.Action = pb.Action_SET_AXIS_CONFIGURATION
	config := &pb.AxisConfiguration{}
	m.AxisConfiguration = config
	f := quietFlags("config set")
	var maxRate, acceleration, offDelay, settle, maxFinite uint64
	var hold string
	f.Uint64Var(&maxRate, "max-rate-mhz", 0, "")
	f.Uint64Var(&acceleration, "accel-mhz-per-s", 0, "")
	f.StringVar(&hold, "hold-mode", "", "")
	f.Uint64Var(&offDelay, "off-delay-ms", 0, "")
	f.Uint64Var(&settle, "settle-ms", 0, "")
	f.Uint64Var(&maxFinite, "max-finite-steps", 0, "")
	f.BoolVar(&config.LimitsEnabled, "limits", false, "")
	f.Int64Var(&config.LowSteps, "low-steps", 0, "")
	f.Int64Var(&config.HighSteps, "high-steps", 0, "")
	if err := f.Parse(args[2:]); err != nil {
		return cmd, err
	}
	seen := map[string]bool{}
	f.Visit(func(flag *flag.Flag) { seen[flag.Name] = true })
	if f.NArg() != 0 || len(seen) == 0 || maxRate > 1<<32-1 || acceleration > 1<<32-1 || offDelay > 1<<32-1 || settle > 1<<32-1 || maxFinite > 1<<32-1 {
		return cmd, errors.New("explicit uint32 rate/acceleration or limits settings required")
	}
	focusFields := seen["hold-mode"] || seen["off-delay-ms"] || seen["settle-ms"] || seen["max-finite-steps"]
	if focusFields && a != pb.Axis_FOCUS {
		return cmd, errors.New("hold/off-delay/settle/max-finite settings require FOCUS")
	}
	if seen["hold-mode"] && hold != "AUTO_OFF" && hold != "HOLD" {
		return cmd, errors.New("--hold-mode must be AUTO_OFF or HOLD")
	}
	if seen["max-finite-steps"] && maxFinite == 0 {
		return cmd, errors.New("--max-finite-steps must be positive")
	}
	config.SetFocusHoldMode = seen["hold-mode"]
	config.FocusHoldMode = hold
	config.SetFocusOffDelay = seen["off-delay-ms"]
	config.FocusOffDelayMs = uint32(offDelay)
	config.SetFocusSettle = seen["settle-ms"]
	config.FocusSettleMs = uint32(settle)
	config.SetFocusMaxFinite = seen["max-finite-steps"]
	config.FocusMaxFiniteSteps = uint32(maxFinite)
	config.SetMaxRate = seen["max-rate-mhz"]
	config.MaxRateMhz = uint32(maxRate)
	config.SetAcceleration = seen["accel-mhz-per-s"]
	config.AccelerationMhzPerS = uint32(acceleration)
	if seen["limits"] {
		config.SetLimits = true
		if !seen["low-steps"] || !seen["high-steps"] {
			return cmd, errors.New("--limits requires explicit --low-steps and --high-steps")
		}
	} else if seen["low-steps"] || seen["high-steps"] {
		return cmd, errors.New("bounds require explicit --limits=true|false")
	}
	return cmd, nil
}
