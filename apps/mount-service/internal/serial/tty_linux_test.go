//go:build linux

package serial

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"mount-service/internal/device"
)

func makePTY(t *testing.T) (int, string) {
	t.Helper()
	fd, e := syscall.Open("/dev/ptmx", syscall.O_RDWR|syscall.O_NOCTTY|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if e != nil {
		t.Fatal(e)
	}
	unlock := int32(0)
	if e = ioctl(fd, 0x40045431, unsafe.Pointer(&unlock)); e != nil {
		syscall.Close(fd)
		t.Fatal(e)
	}
	var n uint32
	if e = ioctl(fd, 0x80045430, unsafe.Pointer(&n)); e != nil {
		syscall.Close(fd)
		t.Fatal(e)
	}
	return fd, fmt.Sprintf("/dev/pts/%d", n)
}
func fdWrite(ctx context.Context, fd int, b []byte) error {
	for len(b) > 0 {
		if e := waitFD(ctx, fd, false); e != nil {
			return e
		}
		n, e := syscall.Write(fd, b)
		if e == syscall.EINTR || e == syscall.EAGAIN {
			continue
		}
		if e != nil {
			return e
		}
		b = b[n:]
	}
	return nil
}

func TestLinuxPTYExclusiveRawPartialReadWriteRestore(t *testing.T) {
	master, path := makePTY(t)
	defer syscall.Close(master)
	origFD, e := syscall.Open(path, syscall.O_RDWR|syscall.O_NOCTTY|syscall.O_NONBLOCK, 0)
	if e != nil {
		t.Fatal(e)
	}
	var original syscall.Termios
	if e = ioctl(origFD, syscall.TCGETS, unsafe.Pointer(&original)); e != nil {
		t.Fatal(e)
	}
	syscall.Close(origFD)
	p, e := openTTY(path)
	if e != nil {
		t.Fatal(e)
	}
	if second, e := openTTY(path); e == nil {
		second.Close()
		t.Fatal("second exclusive TTY owner accepted")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if e = fdWrite(ctx, master, []byte("ACK 1 ")); e != nil {
		t.Fatal(e)
	}
	b := make([]byte, 32)
	n, e := p.Read(ctx, b)
	if e != nil || string(b[:n]) != "ACK 1 " {
		t.Fatalf("partial read %q %v", b[:n], e)
	}
	if e = fdWrite(ctx, master, []byte("2\n")); e != nil {
		t.Fatal(e)
	}
	n, e = p.Read(ctx, b)
	if e != nil || string(b[:n]) != "2\n" {
		t.Fatalf("second read %q %v", b[:n], e)
	}
	wire := []byte("1 2 INFO\n")
	n, e = p.Write(ctx, wire)
	if e != nil || n != len(wire) {
		t.Fatalf("write %d %v", n, e)
	}
	if e = waitFD(ctx, master, true); e != nil {
		t.Fatal(e)
	}
	n, e = syscall.Read(master, b)
	if e != nil || string(b[:n]) != string(wire) {
		t.Fatalf("raw changed bytes %q %v", b[:n], e)
	}
	if e = p.Close(); e != nil {
		t.Fatal(e)
	}
	check, e := syscall.Open(path, syscall.O_RDWR|syscall.O_NOCTTY|syscall.O_NONBLOCK, 0)
	if e != nil {
		t.Fatal(e)
	}
	defer syscall.Close(check)
	var restored syscall.Termios
	if e = ioctl(check, syscall.TCGETS, unsafe.Pointer(&restored)); e != nil {
		t.Fatal(e)
	}
	if restored != original {
		t.Fatal("termios not restored")
	}
}
func TestLinuxPTYDisconnectNormalizesReadError(t *testing.T) {
	master, path := makePTY(t)
	p, e := openTTY(path)
	if e != nil {
		syscall.Close(master)
		t.Fatal(e)
	}
	syscall.Close(master)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	b := make([]byte, 16)
	n, e := p.Read(ctx, b)
	if e == nil || n < 0 || n > len(b) {
		t.Fatalf("disconnect read count%d err%v", n, e)
	}
	_ = p.Close()
}

type resetWrapper struct {
	Transport
	reset func(context.Context) error
}

func (p *resetWrapper) Reset(ctx context.Context) error { return p.reset(ctx) }

func TestRealPTYAdapterClientCancellationAfterWrittenFrame(t *testing.T) {
	master, path := makePTY(t)
	defer syscall.Close(master)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	model := newSimPort()
	defer model.Close()
	var bridges sync.WaitGroup
	var beginOutput sync.Once
	bridges.Add(1)
	go func() {
		defer bridges.Done()
		b := make([]byte, 128)
		for {
			if waitFD(ctx, master, true) != nil {
				return
			}
			n, e := syscall.Read(master, b)
			if e == syscall.EAGAIN || e == syscall.EINTR {
				continue
			}
			if e != nil {
				return
			}
			p := b[:n]
			for len(p) > 0 {
				v, e := model.Write(ctx, p)
				if e != nil {
					return
				}
				p = p[v:]
			}
		}
	}()
	var spy *spyPort
	open := func(context.Context) (Transport, error) {
		p, e := openTTY(path)
		if e != nil {
			return nil, e
		}
		wrapped := &resetWrapper{Transport: p, reset: func(c context.Context) error {
			if e := model.Reset(c); e != nil {
				return e
			}
			beginOutput.Do(func() {
				bridges.Add(1)
				go func() {
					defer bridges.Done()
					b := make([]byte, 128)
					for {
						n, e := model.Read(ctx, b)
						if e != nil {
							return
						}
						if fdWrite(ctx, master, b[:n]) != nil {
							return
						}
					}
				}()
			})
			return nil
		}}
		spy = &spyPort{Transport: wrapped, delayMove: 30 * time.Millisecond}
		return spy, nil
	}
	a, e := New(testConfig(open))
	if e != nil {
		t.Fatal(e)
	}
	a.Start(ctx)
	waitReady(t, a)
	sendOK(t, a, device.Command{Kind: device.Arm})
	sendOK(t, a, device.Command{Kind: device.Enable, Axis: device.RA})
	rpc, stop := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer stop()
	ad, e := a.Send(rpc, device.Command{Kind: device.Move, Axis: device.RA, Delta: 5, Rate: 100000})
	if e != nil || !ad.Running || !errors.Is(rpc.Err(), context.DeadlineExceeded) {
		t.Fatalf("lost fully-written admission %+v %v ctx=%v", ad, e, rpc.Err())
	}
	waitEvent(t, a, device.EventDone, ad.Request)
	sendOK(t, a, device.Command{Kind: device.AxisStatusQuery, Axis: device.RA})
	if a.Snapshot().Axes[device.RA].Position != 5 {
		t.Fatal("PTY operation did not complete exactly once")
	}
	if e = a.Close(); e != nil {
		t.Fatal(e)
	}
	cancel()
	model.Close()
	bridges.Wait()
	_, lines := spy.all()
	moves := 0
	for _, line := range lines {
		if len(line) > 0 && containsMove(line) {
			moves++
		}
	}
	if moves != 1 {
		t.Fatalf("PTY movement repeated %d", moves)
	}
}
func containsMove(s string) bool {
	for i := 0; i+6 <= len(s); i++ {
		if s[i:i+6] == " MOVE " {
			return true
		}
	}
	return false
}
