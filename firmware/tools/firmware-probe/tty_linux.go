//go:build linux

package main

import (
	"errors"
	"fmt"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// tty uses nonblocking syscalls directly: os.File's poller is deliberately not
// involved, so every read/write has the deadline enforced by select below.
type tty struct {
	fd       int
	original syscall.Termios
	once     sync.Once
	closeErr error
}

func ioctl(fd int, request uintptr, value unsafe.Pointer) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), request, uintptr(value))
	if errno != 0 {
		return errno
	}
	return nil
}

func openTTY(path string) (*tty, error) {
	fd, err := syscall.Open(path, syscall.O_RDWR|syscall.O_NOCTTY|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	t := &tty{fd: fd}
	ok := false
	defer func() {
		if !ok {
			syscall.Close(fd)
		}
	}()
	if err = ioctl(fd, syscall.TCGETS, unsafe.Pointer(&t.original)); err != nil {
		return nil, fmt.Errorf("get TTY settings: %w", err)
	}
	if err = ioctl(fd, syscall.TIOCEXCL, nil); err != nil {
		return nil, fmt.Errorf("exclusive TTY: %w", err)
	}
	raw := t.original
	raw.Iflag = 0
	raw.Oflag = 0
	raw.Lflag = 0
	raw.Cflag = syscall.B115200 | syscall.CS8 | syscall.CLOCAL | syscall.CREAD | (t.original.Cflag & syscall.HUPCL)
	raw.Cc[syscall.VMIN] = 1
	raw.Cc[syscall.VTIME] = 0
	if err = ioctl(fd, syscall.TCSETS, unsafe.Pointer(&raw)); err != nil {
		_ = ioctl(fd, syscall.TIOCNXCL, nil)
		return nil, fmt.Errorf("set raw 115200 8N1: %w", err)
	}
	ok = true
	return t, nil
}
func (t *tty) Close() error {
	t.once.Do(func() {
		if err := ioctl(t.fd, syscall.TCSETS, unsafe.Pointer(&t.original)); err != nil {
			t.closeErr = err
		}
		_ = ioctl(t.fd, syscall.TIOCNXCL, nil)
		if err := syscall.Close(t.fd); t.closeErr == nil {
			t.closeErr = err
		}
	})
	return t.closeErr
}

func waitFD(fd int, read bool, deadline time.Time) error {
	if fd < 0 || fd >= 1024 {
		return errors.New("TTY descriptor exceeds select FD_SETSIZE")
	}
	for {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return errTimeout
		}
		var set syscall.FdSet
		set.Bits[fd/64] |= int64(1) << uint(fd%64)
		tv := syscall.NsecToTimeval(remaining.Nanoseconds())
		var r, w *syscall.FdSet
		if read {
			r = &set
		} else {
			w = &set
		}
		n, err := syscall.Select(fd+1, r, w, nil, &tv)
		if err == syscall.EINTR {
			continue
		}
		if err != nil {
			return err
		}
		if n == 0 {
			return errTimeout
		}
		return nil
	}
}

var errTimeout = errors.New("TTY deadline exceeded")

func (t *tty) Read(p []byte, deadline time.Time) (int, error) {
	for {
		if err := waitFD(t.fd, true, deadline); err != nil {
			return 0, err
		}
		n, err := syscall.Read(t.fd, p)
		if err == syscall.EINTR || err == syscall.EAGAIN {
			continue
		}
		if err != nil {
			return 0, err
		}
		if n == 0 {
			return 0, errors.New("TTY closed or disconnected")
		}
		return n, nil
	}
}
func (t *tty) Write(p []byte, deadline time.Time) error {
	for len(p) > 0 {
		if err := waitFD(t.fd, false, deadline); err != nil {
			return err
		}
		n, err := syscall.Write(t.fd, p)
		if err == syscall.EINTR || err == syscall.EAGAIN {
			continue
		}
		if err != nil {
			return err
		}
		if n == 0 {
			return errors.New("TTY short write")
		}
		p = p[n:]
	}
	return nil
}
