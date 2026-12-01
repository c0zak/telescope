package core

import (
	"context"
	"fmt"
	"image"
	"time"
)

type Device struct {
	ID      string
	Path    string
	Name    string
	Virtual bool
}

type Mode struct {
	PixelFormat string
	Width       int
	Height      int
	FPS         float64
}

func (m Mode) String() string {
	return fmt.Sprintf("%s %d×%d @ %g FPS", m.PixelFormat, m.Width, m.Height, m.FPS)
}

type Control struct {
	ID       string
	Name     string
	Kind     string // integer, boolean, menu, button; unknown kinds remain read-only in the UI.
	Min      int64
	Max      int64
	Step     int64
	Default  int64
	Value    int64
	Menu     map[int64]string
	ReadOnly bool
	Inactive bool
}

type CameraInfo struct {
	Device   Device
	Modes    []Mode
	Controls []Control
}

type Config struct {
	Device  Device
	Mode    Mode
	Outputs []Device
}

// Frame owns an immutable, tightly packed YUYV422 buffer. Readers must not reuse Data.
type Frame struct {
	Data     []byte
	Width    int
	Height   int
	Sequence uint64
	Time     time.Time
}

// Close must unblock an outstanding ReadFrame/WriteFrame. Implementations must also
// respect context cancellation, including when a subprocess or device is blocked.
type FrameReader interface {
	ReadFrame(context.Context) (Frame, error)
	Close() error
}

type FrameWriter interface {
	WriteFrame(context.Context, Frame) error
	Close() error
}

type Backend interface {
	ListCameras(context.Context) ([]Device, error)
	Describe(context.Context, Device) (CameraInfo, error)
	SetControl(context.Context, Device, string, int64) error
	ListOutputs(context.Context) ([]Device, error)
	OpenCapture(context.Context, Config) (FrameReader, error)
	// Output mode is always YUYV, even when the physical capture mode is MJPG.
	OpenOutput(context.Context, Device, Mode) (FrameWriter, error)
}

// Controller is implemented by the local engine and the background-worker client.
// Closing a controller client must never implicitly stop the worker's streams.
type Controller interface {
	Backend() Backend
	Start(context.Context, Config) error
	Stop() error
	Snapshot() Status
	PreviewLatest() (image.Image, uint64)
	Notifications() <-chan struct{}
	SetControl(context.Context, Device, string, int64) error
}

type OutputPoolController interface {
	EnsureOutputPool(context.Context, int) error
}

// OutputPool includes busy owned nodes, unlike ListOutputs (available nodes).
type OutputPool interface {
	OutputPool(context.Context) ([]Device, error)
}
