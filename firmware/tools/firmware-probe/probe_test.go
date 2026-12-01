//go:build linux

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func pseudoTTY(t *testing.T) (int, string) {
	t.Helper()
	fd, err := syscall.Open("/dev/ptmx", syscall.O_RDWR|syscall.O_NOCTTY|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	var unlock int32
	if err = ioctl(fd, 0x40045431, unsafe.Pointer(&unlock)); err != nil {
		syscall.Close(fd)
		t.Fatal(err)
	}
	var number uint32
	if err = ioctl(fd, 0x80045430, unsafe.Pointer(&number)); err != nil {
		syscall.Close(fd)
		t.Fatal(err)
	}
	t.Cleanup(func() { syscall.Close(fd) })
	return fd, fmt.Sprintf("/dev/pts/%d", number)
}
func replies(request string) string {
	f := strings.Fields(request)
	if len(f) < 3 {
		return ""
	}
	prefix := f[0] + " " + f[1]
	command := strings.Join(f[2:], " ")
	ack := "ACK " + prefix + "\n"
	switch command {
	case "HELLO 1":
		return ack + "DONE " + prefix + " HELLO proto=1 fw=1.0.0\n"
	case "INFO":
		return ack + "DONE " + prefix + " INFO proto=1 fw=1.0.0 board=UNO\n"
	case "CAPS":
		return ack + "DONE " + prefix + " CAPS axes=RA,DEC rate=1 move=1 move_to=1 pulse=1 ramp=1 stop=1 estop=1 focus=0 heaters=0 eeprom=0 hw_wdt=0 window=1\n"
	case "PING":
		return ack + "DONE " + prefix + " PONG\n"
	case "STATUS":
		return ack + "STATUS " + prefix + " SYSTEM armed=0 linked=1 fault=NONE outputs=36 ticks=1000 heartbeat_ms=1000 late_halfus=0\n"
	case "STATUS RA", "STATUS DEC":
		axis := "RA"
		max := "625000"
		if command == "STATUS DEC" {
			axis = "DEC"
			max = "312500"
		}
		return ack + "STATUS " + prefix + " " + axis + " en=0 mode=IDLE pos=0 base=0 corr=0 rate=0 target=0 left=0 pulse_ms=0 max=" + max + " acc=250000 limits=0\n"
	}
	return "ERR " + prefix + " UNKNOWN\n"
}

type fakeFirmware struct {
	mu       sync.Mutex
	requests []string
	done     chan struct{}
}

func startFake(t *testing.T, fd int, respond func(string) string, partial bool) *fakeFirmware {
	t.Helper()
	f := &fakeFirmware{done: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(func() {
		cancel()
		select {
		case <-f.done:
		case <-time.After(time.Second):
			t.Error("fake firmware did not exit")
		}
	})
	go func() {
		defer close(f.done)
		master := &tty{fd: fd}
		var pending string
		for ctx.Err() == nil {
			var p [128]byte
			n, err := master.Read(p[:], time.Now().Add(20*time.Millisecond))
			if errors.Is(err, errTimeout) {
				continue
			}
			if err != nil {
				return
			}
			pending += string(p[:n])
			if len(pending) > 512 {
				return
			}
			for {
				at := strings.IndexByte(pending, '\n')
				if at < 0 {
					break
				}
				line := pending[:at]
				pending = pending[at+1:]
				f.mu.Lock()
				f.requests = append(f.requests, line)
				f.mu.Unlock()
				response := respond(line)
				if partial {
					response = strings.ReplaceAll(response, "\n", "\r\n")
					for len(response) > 0 {
						n := 3
						if n > len(response) {
							n = len(response)
						}
						if err := master.Write([]byte(response[:n]), time.Now().Add(100*time.Millisecond)); err != nil {
							return
						}
						response = response[n:]
					}
				} else {
					if err := master.Write([]byte(response), time.Now().Add(100*time.Millisecond)); err != nil {
						return
					}
				}
			}
		}
	}()
	return f
}
func (f *fakeFirmware) commands() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.requests...)
}
func setupProbe(t *testing.T, respond func(string) string, partial bool) (*session, *fakeFirmware) {
	t.Helper()
	fd, path := pseudoTTY(t)
	port, err := openTTY(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { port.Close() })
	f := startFake(t, fd, respond, partial)
	log, _ := newMemoryRecorder()
	var io transport = port
	if partial {
		io = smallReads{port}
	}
	return &session{lines: &lines{io: io, log: log}, sid: 12345, timeout: 250 * time.Millisecond, positions: make(map[string]int64), ctx: context.Background()}, f
}

type smallReads struct{ transport }

func (s smallReads) Read(p []byte, d time.Time) (int, error) {
	if len(p) > 3 {
		p = p[:3]
	}
	return s.transport.Read(p, d)
}
func assertNoPingOrMotion(t *testing.T, f *fakeFirmware) {
	t.Helper()
	for _, line := range f.commands() {
		if strings.ContainsAny(line, "GX") {
			t.Fatalf("unsafe byte sent before identity: %q", line)
		}
		fields := strings.Fields(line)
		if len(fields) < 3 || (fields[2] != "HELLO" && fields[2] != "INFO") {
			t.Fatalf("unexpected pre-identity command %q", line)
		}
	}
}

func TestMissingFlashGuardDoesNotOpenAnyPort(t *testing.T) {
	opens := 0
	err := run(context.Background(), options{port: "/dev/not-real", timeout: time.Millisecond}, os.Stdout, func(string) (*tty, error) { opens++; return nil, errors.New("must not open") })
	if err == nil || opens != 0 {
		t.Fatal("guard failed", err, opens)
	}
}
func TestOldSketchSilenceTimesOutWithoutGOrX(t *testing.T) {
	s, f := setupProbe(t, func(string) string { return "" }, false)
	s.timeout = 30 * time.Millisecond
	start := time.Now()
	if err := observeSession(s, 0); err == nil {
		t.Fatal("old sketch accepted")
	}
	if time.Since(start) > 500*time.Millisecond {
		t.Fatal("unbounded timeout")
	}
	assertNoPingOrMotion(t, f)
}
func TestWrongIdentityCannotReachPing(t *testing.T) {
	s, f := setupProbe(t, func(q string) string { return strings.ReplaceAll(replies(q), "board=UNO", "board=MEGA") }, false)
	if err := observeSession(s, 0); err == nil {
		t.Fatal("wrong board accepted")
	}
	assertNoPingOrMotion(t, f)
}
func TestPartialCRLFFullQueryAndStationaryObservations(t *testing.T) {
	s, f := setupProbe(t, replies, true)
	if err := observeSession(s, 250*time.Millisecond); err != nil {
		t.Fatalf("%v; requests=%v; transcript=%s", err, f.commands(), s.lines.log.out)
	}
	commands := f.commands()
	if len(commands) < 9 || !s.identified {
		t.Fatal("queries incomplete")
	}
	for i, line := range commands {
		parts := strings.Fields(line)
		id, err := strconv.Atoi(parts[1])
		if err != nil || id != i+1 {
			t.Fatal("request IDs not monotonic")
		}
		if strings.Contains(line, "PING") && i < 2 {
			t.Fatal("early PING")
		}
		verb := parts[2]
		switch verb {
		case "HELLO", "INFO", "CAPS", "STATUS", "PING":
		default:
			t.Fatal("motion/mutation verb", verb)
		}
	}
}
func TestSessionMismatchAndMissingACKFailClosed(t *testing.T) {
	for _, kind := range []string{"session", "ack"} {
		t.Run(kind, func(t *testing.T) {
			s, f := setupProbe(t, func(q string) string {
				r := replies(q)
				if kind == "session" {
					return strings.ReplaceAll(r, "12345", "999")
				}
				at := strings.IndexByte(r, '\n')
				return r[at+1:]
			}, false)
			if err := observeSession(s, 0); err == nil {
				t.Fatal("invalid response accepted")
			}
			assertNoPingOrMotion(t, f)
		})
	}
}
func TestUnexpectedArmedEnabledPositionAndResetFail(t *testing.T) {
	for _, kind := range []string{"armed", "enabled", "position", "reset"} {
		t.Run(kind, func(t *testing.T) {
			s, _ := setupProbe(t, func(q string) string {
				r := replies(q)
				switch kind {
				case "armed":
					return strings.ReplaceAll(r, "armed=0", "armed=1")
				case "enabled":
					return strings.ReplaceAll(r, "en=0", "en=1")
				case "position":
					return strings.ReplaceAll(r, "pos=0", "pos=1")
				case "reset":
					if strings.HasSuffix(q, " INFO") {
						return r + bootMarker + "\n"
					}
				}
				return r
			}, false)
			if err := observeSession(s, 0); err == nil {
				t.Fatal("unsafe state accepted", kind)
			}
		})
	}
}
func TestResetBetweenIdentityAndPingDoesNotSendG(t *testing.T) {
	s, f := setupProbe(t, func(q string) string {
		r := replies(q)
		if strings.HasSuffix(q, " INFO") {
			r += bootMarker + "\n"
		}
		return r
	}, false)
	if err := observeSession(s, 0); err == nil {
		t.Fatal("reset accepted")
	}
	assertNoPingOrMotion(t, f)
}
func TestOversizedResponseAndTranscriptAreBounded(t *testing.T) {
	s, _ := setupProbe(t, func(string) string { return strings.Repeat("z", maxLine+1) + "\n" }, false)
	if err := observeSession(s, 0); err == nil {
		t.Fatal("oversized response accepted")
	}
	r, b := newMemoryRecorder()
	for i := 0; i < maxEvents+1; i++ {
		if err := r.emit("rx", strings.Repeat("x", maxLine), ""); err != nil {
			if b.Len() > maxTranscriptBytes {
				t.Fatal("transcript exceeded global cap")
			}
			return
		}
	}
	t.Fatal("transcript was not bounded")
}
func TestTTYRawSettingsRestoredOnClose(t *testing.T) {
	_, path := pseudoTTY(t)
	fd, err := syscall.Open(path, syscall.O_RDWR|syscall.O_NOCTTY|syscall.O_NONBLOCK, 0)
	if err != nil {
		t.Fatal(err)
	}
	var before syscall.Termios
	if err = ioctl(fd, syscall.TCGETS, unsafe.Pointer(&before)); err != nil {
		t.Fatal(err)
	}
	syscall.Close(fd)
	port, err := openTTY(path)
	if err != nil {
		t.Fatal(err)
	}
	var raw syscall.Termios
	if err = ioctl(port.fd, syscall.TCGETS, unsafe.Pointer(&raw)); err != nil {
		t.Fatal(err)
	}
	if raw.Lflag != 0 || raw.Oflag != 0 || raw.Cflag&syscall.CS8 == 0 {
		t.Fatal("not raw8N1")
	}
	if err = port.Close(); err != nil {
		t.Fatal(err)
	}
	fd, err = syscall.Open(path, syscall.O_RDWR|syscall.O_NOCTTY|syscall.O_NONBLOCK, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.Close(fd)
	var after syscall.Termios
	if err = ioctl(fd, syscall.TCGETS, unsafe.Pointer(&after)); err != nil {
		t.Fatal(err)
	}
	if before != after {
		t.Fatal("termios not restored")
	}
}

func TestCompleteRunBootReadOnlyAndJSONLSummary(t *testing.T) {
	fd, path := pseudoTTY(t)
	port, err := openTTY(path)
	if err != nil {
		t.Fatal(err)
	}
	defer port.Close()
	f := startFake(t, fd, replies, false)
	master := &tty{fd: fd}
	if err = master.Write([]byte(bootMarker+"\n"), time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	var transcript bytes.Buffer
	o := options{port: path, confirmed: true, bootWait: 20 * time.Millisecond, timeout: 250 * time.Millisecond}
	if err = run(context.Background(), o, &transcript, func(p string) (*tty, error) {
		if p != path {
			t.Fatal("wrong port")
		}
		return port, nil
	}); err != nil {
		t.Fatal(err)
	}
	var firstTX int64
	var summary record
	decoder := json.NewDecoder(&transcript)
	for decoder.More() {
		var r record
		if err = decoder.Decode(&r); err != nil {
			t.Fatal(err)
		}
		if r.Type == "tx" && firstTX == 0 {
			firstTX = r.ElapsedUS
		}
		if r.Type == "summary" {
			summary = r
		}
	}
	if firstTX < o.bootWait.Microseconds() {
		t.Fatal("sent command during receive-only boot wait")
	}
	if summary.Type != "summary" || !strings.HasPrefix(summary.Detail, "PASS") || summary.TX < 7 || summary.RX < 14 {
		t.Fatalf("invalid final summary: %+v", summary)
	}
	for _, q := range f.commands() {
		p := strings.Fields(q)
		sid, err := unsigned(p[0], 32)
		if err != nil || sid == 0 {
			t.Fatal("invalid fresh session nonce")
		}
	}
}
