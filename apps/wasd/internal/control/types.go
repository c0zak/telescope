package control

import (
	pb "mount-service/gen/mount/v1"
	"time"
)

type Key string

const (
	W          Key = "W"
	Q          Key = "Q"
	E          Key = "E"
	A          Key = "A"
	S          Key = "S"
	D          Key = "D"
	ShiftLeft  Key = "SHIFT_LEFT"
	ShiftRight Key = "SHIFT_RIGHT"
	Space      Key = "SPACE"
	Escape     Key = "ESCAPE"
	Plus       Key = "PLUS"
	Minus      Key = "MINUS"
)

type AxisView struct {
	Finite         bool
	FinitePending  bool
	DesiredMhz     int64
	LastSentMhz    int64
	Lease          *pb.Lease
	Acquiring      bool
	Releasing      bool
	Prepared       bool
	MaxRateMhz     int64
	StepsPerDegree float64
	State          *pb.AxisState
}
type State struct {
	FocusAvailable      bool
	RateFocus           int64
	InvertFocus         bool
	Connected           bool
	Trusted             bool
	Simulated           bool
	ManualAllowed       bool
	Preparing           bool
	Focused             bool
	Minimized           bool
	TextEntry           bool
	DialogOpen          bool
	Precision           bool
	Pressed             map[Key]bool
	Blocked             map[Key]bool
	Axes                map[pb.Axis]AxisView
	Service             *pb.StatusResponse
	Reason              string
	LastUpdate          time.Time
	Revision            uint64
	CloseRequested      bool
	RateRA, RateDEC     int64
	PrecisionFactor     float64
	InvertRA, InvertDEC bool
}
