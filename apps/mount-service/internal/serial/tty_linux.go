//go:build linux

package serial

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// Transport reports actual byte counts. An error after a partial command is not
// a reason to append LF: recovery must reset the controller's parser.
type Transport interface {
	Read(context.Context, []byte) (int, error)
	Write(context.Context, []byte) (int, error)
	Reset(context.Context) error
	Close() error
}
type Opener func(context.Context) (Transport, error)

type tty struct {
	fd       int
	original syscall.Termios
	mu       sync.RWMutex
	closed   bool
}

func ioctl(fd int, request uintptr, p unsafe.Pointer) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), request, uintptr(p))
	if errno != 0 {
		return errno
	}
	return nil
}

// knownOwners is a pre-open check, so a known busy TTY is not reset by opening
// it. TIOCEXCL/flock below provide the actual exclusion against new owners.
// Other-UID/root descriptors may not be visible; no claim of an ACL against a
// privileged process bypassing TIOCEXCL is made.
func knownOwners(path string) error {
	st, e := os.Stat(path)
	if e != nil {
		return e
	}
	s, ok := st.Sys().(*syscall.Stat_t)
	if !ok || st.Mode()&os.ModeCharDevice == 0 {
		return errors.New("serial path is not a character device")
	}
	proc, e := os.ReadDir("/proc")
	if e != nil {
		return e
	}
	for _, p := range proc {
		pid, e := strconv.Atoi(p.Name())
		if e != nil {
			continue
		}
		fds, e := os.ReadDir(filepath.Join("/proc", p.Name(), "fd"))
		if e != nil {
			continue
		}
		for _, f := range fds {
			info, e := os.Stat(filepath.Join("/proc", p.Name(), "fd", f.Name()))
			if e != nil {
				continue
			}
			x, ok := info.Sys().(*syscall.Stat_t)
			if ok && info.Mode()&os.ModeCharDevice != 0 && x.Rdev == s.Rdev {
				return fmt.Errorf("TTY already open by pid%d", pid)
			}
		}
	}
	return nil
}
func openTTY(path string) (*tty, error) {
	if e := knownOwners(path); e != nil {
		return nil, e
	}
	fd, e := syscall.Open(path, syscall.O_RDWR|syscall.O_NOCTTY|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if e != nil {
		return nil, e
	}
	t := &tty{fd: fd}
	ok := false
	defer func() {
		if !ok {
			_ = syscall.Close(fd)
		}
	}()
	if e = ioctl(fd, syscall.TCGETS, unsafe.Pointer(&t.original)); e != nil {
		return nil, e
	}
	if e = syscall.Flock(fd, syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		return nil, e
	}
	if e = ioctl(fd, syscall.TIOCEXCL, nil); e != nil {
		return nil, e
	}
	raw := t.original
	raw.Iflag = 0
	raw.Oflag = 0
	raw.Lflag = 0
	raw.Cflag = syscall.B115200 | syscall.CS8 | syscall.CLOCAL | syscall.CREAD | (t.original.Cflag & syscall.HUPCL)
	raw.Cc[syscall.VMIN] = 1
	raw.Cc[syscall.VTIME] = 0
	if e = ioctl(fd, syscall.TCSETS, unsafe.Pointer(&raw)); e != nil {
		_ = ioctl(fd, syscall.TIOCNXCL, nil)
		return nil, e
	}
	ok = true
	return t, nil
}
func waitFD(ctx context.Context, fd int, read bool) error {
	if fd < 0 || fd >= 1024 {
		return errors.New("TTY descriptor exceeds FD_SETSIZE")
	}
	for {
		if e := ctx.Err(); e != nil {
			return e
		}
		wait := 20 * time.Millisecond
		if d, ok := ctx.Deadline(); ok && time.Until(d) < wait {
			wait = time.Until(d)
		}
		if wait <= 0 {
			return context.DeadlineExceeded
		}
		var set syscall.FdSet
		set.Bits[fd/64] |= int64(1) << uint(fd%64)
		tv := syscall.NsecToTimeval(wait.Nanoseconds())
		var r, w *syscall.FdSet
		if read {
			r = &set
		} else {
			w = &set
		}
		n, e := syscall.Select(fd+1, r, w, nil, &tv)
		if e == syscall.EINTR {
			continue
		}
		if e != nil {
			return e
		}
		if n != 0 {
			return nil
		}
	}
}
func (t *tty) Read(ctx context.Context, p []byte) (int, error) {
	for {
		if e := waitFD(ctx, t.fd, true); e != nil {
			return 0, e
		}
		t.mu.RLock()
		if t.closed {
			t.mu.RUnlock()
			return 0, os.ErrClosed
		}
		n, e := syscall.Read(t.fd, p)
		t.mu.RUnlock()
		if e == syscall.EAGAIN || e == syscall.EINTR {
			continue
		}
		if e != nil {
			if n < 0 {
				n = 0
			}
			return n, e
		}
		if n == 0 {
			return 0, errors.New("TTY disconnected")
		}
		return n, nil
	}
}
func (t *tty) Write(ctx context.Context, p []byte) (int, error) {
	for {
		if e := waitFD(ctx, t.fd, false); e != nil {
			return 0, e
		}
		t.mu.RLock()
		if t.closed {
			t.mu.RUnlock()
			return 0, os.ErrClosed
		}
		n, e := syscall.Write(t.fd, p)
		t.mu.RUnlock()
		if e == syscall.EAGAIN || e == syscall.EINTR {
			continue
		}
		if n < 0 {
			n = 0
		}
		return n, e
	}
}
func pause(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
func (t *tty) Reset(ctx context.Context) error {
	t.mu.RLock()
	defer t.mu.RUnlock()
	if t.closed {
		return os.ErrClosed
	}
	bits := int32(syscall.TIOCM_DTR)
	if e := ioctl(t.fd, syscall.TIOCMBIS, unsafe.Pointer(&bits)); e != nil {
		return fmt.Errorf("DTR assert: %w", e)
	}
	if e := pause(ctx, 10*time.Millisecond); e != nil {
		return e
	}
	// Drop host RX BEFORE the explicit modem-line edges. This flush alone is
	// never treated as proof that the MCU command parser has been reset.
	// Linux asm-generic/ioctls.h TCFLSH (not exported by Go's frozen syscall).
	const tcflsh = 0x540B
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(t.fd), uintptr(tcflsh), uintptr(syscall.TCIFLUSH)); errno != 0 {
		return errno
	}
	if e := ioctl(t.fd, syscall.TIOCMBIC, unsafe.Pointer(&bits)); e != nil {
		return fmt.Errorf("DTR deassert: %w", e)
	}
	e := pause(ctx, 50*time.Millisecond)
	raise := ioctl(t.fd, syscall.TIOCMBIS, unsafe.Pointer(&bits))
	if e != nil {
		return e
	}
	if raise != nil {
		return raise
	}
	return nil // caller still requires the fresh exact BOOT marker before HELLO
}
func (t *tty) Close() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return nil
	}
	t.closed = true
	e := ioctl(t.fd, syscall.TCSETS, unsafe.Pointer(&t.original))
	_ = ioctl(t.fd, syscall.TIOCNXCL, nil)
	_ = syscall.Flock(t.fd, syscall.LOCK_UN)
	closeErr := syscall.Close(t.fd)
	if e != nil {
		return e
	}
	return closeErr
}
