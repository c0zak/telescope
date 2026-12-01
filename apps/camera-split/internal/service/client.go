package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"camera-split/internal/core"
)

type Client struct {
	path, id, executable string
	demo                 bool
	ctx                  context.Context
	cancel               context.CancelFunc
	done                 chan struct{}
	once                 sync.Once
	mu                   sync.RWMutex
	status               core.Status
	preview              image.Image
	sequence             uint64
	notify               chan struct{}
}

// Dial starts only this GUI client's polling/preview lease. It never starts a stream.
func Dial(ctx context.Context, path string) (*Client, error) {
	if _, err := call(ctx, path, request{Method: "ping"}); err != nil {
		return nil, err
	}
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return nil, err
	}
	cctx, cancel := context.WithCancel(context.Background())
	c := &Client{path: path, id: hex.EncodeToString(id[:]), ctx: cctx, cancel: cancel, done: make(chan struct{}), notify: make(chan struct{}, 1)}
	if resp, err := call(ctx, path, request{Method: "status"}); err == nil {
		c.status = resp.Status
	} else {
		cancel()
		return nil, err
	}
	go c.poll()
	return c, nil
}
func (c *Client) poll() {
	defer close(c.done)
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-c.ctx.Done():
			return
		case <-ticker.C:
			c.mu.RLock()
			seq := c.sequence
			c.mu.RUnlock()
			ctx, cancel := context.WithTimeout(c.ctx, 2*time.Second)
			r, err := call(ctx, c.path, request{Method: "poll", ClientID: c.id, Sequence: seq})
			cancel()
			var img image.Image
			if err == nil && len(r.JPEG) > 0 {
				img, err = jpeg.Decode(bytes.NewReader(r.JPEG))
			}
			c.mu.Lock()
			if err != nil {
				c.status.LastError = "Worker connection: " + err.Error()
			} else {
				c.status = r.Status
				if img != nil {
					c.preview = img
					c.sequence = r.Sequence
				} else if r.Sequence == 0 {
					c.preview = nil
					c.sequence = 0
				}
			}
			c.mu.Unlock()
			select {
			case c.notify <- struct{}{}:
			default:
			}
		}
	}
}
func (c *Client) Close() error {
	c.once.Do(func() {
		c.cancel()
		<-c.done
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_, _ = call(ctx, c.path, request{Method: "detach", ClientID: c.id})
	})
	return nil
}
func (c *Client) Notifications() <-chan struct{} { return c.notify }
func (c *Client) Snapshot() core.Status {
	c.mu.RLock()
	defer c.mu.RUnlock()
	s := c.status
	s.Config.Outputs = append([]core.Device(nil), s.Config.Outputs...)
	s.Outputs = append([]core.OutputStatus(nil), s.Outputs...)
	return s
}
func (c *Client) PreviewLatest() (image.Image, uint64) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.preview, c.sequence
}
func (c *Client) Backend() core.Backend { return clientBackend{c} }
func (c *Client) Start(ctx context.Context, config core.Config) error {
	r, err := call(ctx, c.path, request{Method: "start", Config: config})
	if err == nil {
		c.mu.Lock()
		c.status = r.Status
		c.preview = nil
		c.sequence = 0
		c.mu.Unlock()
	}
	return err
}
func (c *Client) Stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	r, err := call(ctx, c.path, request{Method: "stop"})
	if err == nil {
		c.mu.Lock()
		c.status = r.Status
		c.mu.Unlock()
	}
	return err
}
func (c *Client) SetControl(ctx context.Context, d core.Device, id string, v int64) error {
	_, err := call(ctx, c.path, request{Method: "control", Device: d, Control: id, Value: v})
	return err
}

type clientBackend struct{ c *Client }

func (b clientBackend) ListCameras(ctx context.Context) ([]core.Device, error) {
	r, err := call(ctx, b.c.path, request{Method: "cameras"})
	return r.Devices, err
}
func (b clientBackend) ListOutputs(ctx context.Context) ([]core.Device, error) {
	r, err := call(ctx, b.c.path, request{Method: "outputs"})
	return r.Devices, err
}
func (b clientBackend) OutputPool(ctx context.Context) ([]core.Device, error) {
	r, err := call(ctx, b.c.path, request{Method: "pool"})
	return r.Devices, err
}
func (b clientBackend) Describe(ctx context.Context, d core.Device) (core.CameraInfo, error) {
	r, err := call(ctx, b.c.path, request{Method: "describe", Device: d})
	return r.Info, err
}
func (b clientBackend) SetControl(ctx context.Context, d core.Device, id string, v int64) error {
	return b.c.SetControl(ctx, d, id, v)
}
func (clientBackend) OpenCapture(context.Context, core.Config) (core.FrameReader, error) {
	return nil, errors.New("only the background worker can open the physical camera")
}
func (clientBackend) OpenOutput(context.Context, core.Device, core.Mode) (core.FrameWriter, error) {
	return nil, errors.New("only the background worker can open a virtual output")
}

// EnsureOutputPool uses existing OS authorization first, then the desktop's
// normal authentication dialog. It never captures passwords or changes policy.
func (c *Client) EnsureOutputPool(ctx context.Context, count int) error {
	if c.demo {
		return nil
	}
	if count < 1 || count > 10 {
		return errors.New("output pool count must be between 1 and 10")
	}
	devices, err := clientBackend{c}.OutputPool(ctx)
	if err != nil {
		return err
	}
	if len(devices) >= count {
		return nil
	}
	executable := c.executable
	if executable == "" {
		executable, err = os.Executable()
		if err != nil {
			return err
		}
	}
	executable, err = filepath.EvalSymlinks(executable)
	if err != nil {
		return err
	}
	if !filepath.IsAbs(executable) {
		return errors.New("helper executable must be absolute")
	}
	arg := fmt.Sprintf("--prepare-outputs=%d", count)
	if sudo, err := systemUtility("sudo"); err == nil {
		cmd := exec.CommandContext(ctx, sudo, "-n", "--", executable, arg)
		cmd.Env = helperEnvironment()
		out, runErr := runHelper(cmd)
		if runErr == nil {
			return c.checkPool(ctx, count)
		}
		if strings.Contains(out, "camera-split:") {
			return fmt.Errorf("administrator preparation failed: %w: %s", runErr, out)
		}
	}
	pkexec, err := systemUtility("pkexec")
	if err != nil {
		return errors.New("virtual camera creation needs administrator authorization; neither authorized sudo nor pkexec is available")
	}
	cmd := exec.CommandContext(ctx, pkexec, executable, arg)
	cmd.Env = helperEnvironment()
	out, err := runHelper(cmd)
	if err != nil {
		return fmt.Errorf("administrator preparation failed or was cancelled: %w: %.2000s", err, out)
	}
	return c.checkPool(ctx, count)
}

func systemUtility(name string) (string, error) {
	for _, base := range []string{"/usr/bin", "/bin"} {
		path := filepath.Join(base, name)
		s, err := os.Stat(path)
		if err != nil {
			continue
		}
		st, ok := s.Sys().(*syscall.Stat_t)
		if ok && st.Uid == 0 && s.Mode().IsRegular() && s.Mode().Perm()&0111 != 0 && s.Mode().Perm()&0022 == 0 {
			return path, nil
		}
	}
	return "", fmt.Errorf("trusted system utility %s is unavailable", name)
}

type boundedDiagnostic struct {
	mu   sync.Mutex
	data []byte
}

func (b *boundedDiagnostic) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	n := len(p)
	if len(p) >= 4096 {
		b.data = append(b.data[:0], p[len(p)-4096:]...)
	} else {
		if over := len(b.data) + len(p) - 4096; over > 0 {
			b.data = append(b.data[:0], b.data[over:]...)
		}
		b.data = append(b.data, p...)
	}
	return n, nil
}
func runHelper(cmd *exec.Cmd) (string, error) {
	b := &boundedDiagnostic{}
	cmd.Stdout = b
	cmd.Stderr = b
	err := cmd.Run()
	b.mu.Lock()
	defer b.mu.Unlock()
	return string(b.data), err
}
func (c *Client) checkPool(ctx context.Context, count int) error {
	devices, err := clientBackend{c}.OutputPool(ctx)
	if err != nil {
		return err
	}
	if len(devices) < count {
		return fmt.Errorf("only %d of %d owned virtual cameras are present", len(devices), count)
	}
	return nil
}
func helperEnvironment() []string {
	env := os.Environ()
	return append(env, "PATH=/usr/sbin:/usr/bin:/sbin:/bin")
}

func Shutdown(ctx context.Context, demo bool) error {
	path, err := SocketPath(demo)
	if err != nil {
		return err
	}
	_, err = call(ctx, path, request{Method: "shutdown"})
	return err
}

// WorkerStatus is a read-only probe and never activates a preview lease.
func WorkerStatus(ctx context.Context, demo bool) (core.Status, error) {
	path, err := SocketPath(demo)
	if err != nil {
		return core.Status{}, err
	}
	r, err := call(ctx, path, request{Method: "status"})
	return r.Status, err
}

var _ core.Controller = (*Client)(nil)
var _ core.OutputPoolController = (*Client)(nil)
