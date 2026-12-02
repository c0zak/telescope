// Package device is the typed boundary between the mount actor and one serial
// controller. Positions are conditional emitted-STEP counters (FOCUS: halfstep phase transitions), never encoder measurements.
package device

import (
	"context"
	"errors"
	"time"
)

type Axis string

const (
	RA    Axis = "RA"
	DEC   Axis = "DEC"
	FOCUS Axis = "FOCUS"
)

func (a Axis) Valid() bool { return a == RA || a == DEC || a == FOCUS }

type Kind string

const (
	Info                Kind = "INFO"
	Caps                Kind = "CAPS"
	Status              Kind = "STATUS"
	AxisStatusQuery     Kind = "AXIS_STATUS"
	Arm                 Kind = "ARM"
	Disarm              Kind = "DISARM"
	Enable              Kind = "ENABLE"
	Disable             Kind = "DISABLE"
	Rate                Kind = "RATE"
	Move                Kind = "MOVE"
	MoveTo              Kind = "MOVE_TO"
	Pulse               Kind = "PULSE"
	Stop                Kind = "STOP"
	Estop               Kind = "ESTOP"
	Zero                Kind = "ZERO"
	ClearFault          Kind = "FAULT_CLEAR"
	ConfigGet           Kind = "CONFIG_GET"
	SetHeartbeat        Kind = "SET_HEARTBEAT"
	SetTelemetry        Kind = "SET_TELEMETRY"
	SetMaxRate          Kind = "SET_MAX_RATE"
	SetAcceleration     Kind = "SET_ACCEL"
	SetLimits           Kind = "SET_LIMITS"
	ClearFocusReference Kind = "CLEAR_FOCUS_REFERENCE"
	SetFocusHoldMode    Kind = "SET_FOCUS_HOLD"
	SetFocusOffDelay    Kind = "SET_FOCUS_OFF_DELAY"
	SetFocusSettle      Kind = "SET_FOCUS_SETTLE"
	SetFocusMaxFinite   Kind = "SET_FOCUS_MAX_FINITE"
)

type Scope string

const (
	ScopeAxis  Scope = "AXIS"
	ScopeMount Scope = "MOUNT"
	ScopeAll   Scope = "ALL"
)

type Command struct {
	Kind          Kind
	Axis          Axis
	Scope         Scope
	Rate          int64 // STEP mHz (FOCUS: halfstep mHz); MOVE/MOVE_TO uses positive maximum rate.
	Delta         int64
	Position      int64
	DurationMS    uint32
	Value         uint32 // Configuration heartbeat/telemetry/max-rate/acceleration value.
	LimitsEnabled bool
	Low           int64
	High          int64
	HoldMode      string
}
type Identity struct {
	Firmware     string
	Protocol     uint32
	Board        string
	Axes         []Axis
	Capabilities map[string]bool
	Simulated    bool
}
type SystemStatus struct {
	Armed, Linked   bool
	Fault           string
	Outputs         uint32
	Ticks           uint32
	HeartbeatMS     uint32
	TimerLateHalfUS uint32
	ReceivedAt      time.Time
}
type AxisStatus struct {
	Energized                                bool
	Ready                                    bool
	Phase                                    uint32
	PositionReferenced                       bool
	HoldMode                                 string
	AutoOffDelayMS, SettleMS, MaxFiniteSteps uint32
	FocusConfigAt                            time.Time
	Axis                                     Axis
	Enabled                                  bool
	Mode                                     string
	Position                                 int64
	Base, Correction, Rate                   int64
	Target                                   int64
	Remaining                                uint64
	PulseMS                                  uint32
	MaxRate, Acceleration                    uint32
	LimitsEnabled                            bool
	ReceivedAt                               time.Time
}
type LinkState string

const (
	Disconnected LinkState = "DISCONNECTED"
	Connecting   LinkState = "CONNECTING"
	Ready        LinkState = "READY"
	Uncertain    LinkState = "UNCERTAIN"
)

type Snapshot struct {
	State         LinkState
	Session       uint32
	Identity      Identity
	System        SystemStatus
	Axes          map[Axis]AxisStatus
	Bounds        map[Axis]Bounds
	TelemetryMS   uint32
	LastHeartbeat time.Time
	LastError     string
	UpdatedAt     time.Time
}
type Bounds struct {
	Enabled      bool
	LowHighKnown bool
	Low, High    int64
	Source       string
	ConfirmedAt  time.Time
}
type EventKind string

const (
	EventDone      EventKind = "DONE"
	EventCancelled EventKind = "CANCELLED"
	EventError     EventKind = "ERROR"
	EventFault     EventKind = "FAULT"
	EventBoot      EventKind = "BOOT"
	EventState     EventKind = "STATE"
	EventUncertain EventKind = "UNCERTAIN"
)

type Event struct {
	Kind             EventKind
	Session, Request uint32
	Code             string
	At               time.Time
	Snapshot         Snapshot
}
type Admission struct {
	Session, Request uint32
	Running          bool
	Reply            Event
}

var ErrUncertain = errors.New("serial outcome uncertain")

type RejectedError struct{ Code string }

func (e *RejectedError) Error() string { return "firmware rejected: " + e.Code }

type Adapter interface {
	// Start owns opening, verified HELLO/INFO, CAPS, PING and initial readback.
	// It may subsequently reconnect, but never ARM, clear faults or resume motion.
	Start(context.Context) error
	// Send serializes initial admission only, with full window=1 semantics.
	// Adapter owns heartbeat and asynchronous DONE/EVENT delivery. Caller RPC
	// cancellation must not be used as the lifetime of an accepted operation.
	Send(context.Context, Command) (Admission, error)
	Events() <-chan Event
	Snapshot() Snapshot
	Close() error
}
