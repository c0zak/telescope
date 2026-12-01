//go:build linux && (amd64 || arm64)

package linux

import (
	"context"
	"fmt"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

// ABI source pinned to v4l2loopback 0.15.3:
// https://github.com/v4l2loopback/v4l2loopback/blob/v0.15.3/v4l2loopback.h
// Linux generic _IOC layout, config contains 72 bytes of 32-bit fields/label.
// Only VERSION, QUERY and ADD exist here. There is deliberately no REMOVE call.
const loopbackVersionIOCTL = 0x80047e00
const loopbackAddIOCTL = 0x40487e01
const loopbackQueryIOCTL = 0xc0487e03

type controlFD struct{ fd int }

func openLoopbackControl() (loopbackControl, error) {
	if unsafe.Sizeof(loopbackConfig{}) != 72 {
		return nil, fmt.Errorf("unexpected loopback ABI layout")
	}
	fd, err := syscall.Open("/dev/v4l2loopback", syscall.O_RDWR|syscall.O_CLOEXEC|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil, err
	}
	var st syscall.Stat_t
	if err = syscall.Fstat(fd, &st); err != nil {
		syscall.Close(fd)
		return nil, err
	}
	if st.Mode&syscall.S_IFMT != syscall.S_IFCHR || st.Uid != 0 {
		syscall.Close(fd)
		return nil, fmt.Errorf("/dev/v4l2loopback must be a root-owned character device")
	}
	return &controlFD{fd}, nil
}

func (c *controlFD) Lock(ctx context.Context) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := syscall.Flock(c.fd, syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return nil
		}
		if err != syscall.EWOULDBLOCK && err != syscall.EAGAIN {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(25 * time.Millisecond):
		}
	}
}
func (c *controlFD) Version() (uint32, error) {
	var v uint32
	_, _, e := syscall.Syscall(syscall.SYS_IOCTL, uintptr(c.fd), loopbackVersionIOCTL, uintptr(unsafe.Pointer(&v)))
	runtime.KeepAlive(&v)
	if e != 0 {
		return 0, e
	}
	return v, nil
}
func (c *controlFD) Query(nr int) (loopbackConfig, error) {
	cfg := loopbackConfig{OutputNr: int32(nr)}
	_, _, e := syscall.Syscall(syscall.SYS_IOCTL, uintptr(c.fd), loopbackQueryIOCTL, uintptr(unsafe.Pointer(&cfg)))
	runtime.KeepAlive(&cfg)
	if e != 0 {
		return cfg, e
	}
	return cfg, nil
}
func (c *controlFD) Add(cfg loopbackConfig) (int, error) {
	r, _, e := syscall.Syscall(syscall.SYS_IOCTL, uintptr(c.fd), loopbackAddIOCTL, uintptr(unsafe.Pointer(&cfg)))
	runtime.KeepAlive(&cfg)
	if e != 0 {
		return -1, e
	}
	return int(r), nil
}
func (c *controlFD) Close() error { return syscall.Close(c.fd) }
