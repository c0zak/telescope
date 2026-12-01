// firmware-probe is a deliberately restricted post-flash identity/status tool.
// It contains no motion, ARM, configuration or arbitrary-command CLI.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type options struct {
	port                       string
	confirmed                  bool
	bootWait, timeout, observe time.Duration
}

func (o options) validate() error {
	if !o.confirmed || o.port == "" {
		return errors.New("refusing to open any port: both --port and --confirmed-flash (successful write+verify) are required")
	}
	if o.bootWait < 0 || o.bootWait > 10*time.Second {
		return errors.New("boot-wait must be between 0 and 10s")
	}
	if o.timeout < 10*time.Millisecond || o.timeout > 750*time.Millisecond {
		return errors.New("timeout must be between 10ms and 750ms")
	}
	if o.observe < 0 || o.observe > 30*time.Second {
		return errors.New("observe must be between 0 and 30s")
	}
	return nil
}
func main() {
	var o options
	flag.StringVar(&o.port, "port", "", "explicit Arduino by-id path; never auto-detected")
	flag.BoolVar(&o.confirmed, "confirmed-flash", false, "operator confirms THIS controller has just been written AND verified with EQ3Controller 1.0.0")
	flag.DurationVar(&o.bootWait, "boot-wait", 3*time.Second, "receive-only Uno auto-reset boot wait (0..10s)")
	flag.DurationVar(&o.timeout, "timeout", 250*time.Millisecond, "request timeout (10..750ms; capped at150ms after identity)")
	flag.DurationVar(&o.observe, "observe", 2*time.Second, "stationary status observation (0..30s)")
	flag.Parse()
	if flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "arbitrary commands/arguments are not supported")
		os.Exit(2)
	}
	if err := o.validate(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := run(ctx, o, os.Stdout, openTTY); err != nil {
		fmt.Fprintln(os.Stderr, "firmware-probe:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, o options, out io.Writer, open func(string) (*tty, error)) (result error) {
	if err := o.validate(); err != nil {
		return err
	}
	r := &recorder{out: out, start: time.Now()}
	if err := r.emit("notice", "", "query-only post-flash verification; opening Uno may reset it; no ARM or movement commands"); err != nil {
		return err
	}
	defer func() {
		detail := "PASS: identity confirmed, both axes stationary/disarmed, drivers disabled (commanded state, not electrical measurement)"
		if result != nil {
			detail = "FAIL: " + result.Error()
		}
		if err := r.emit("summary", "", detail); result == nil {
			result = err
		}
	}()
	port, err := open(o.port)
	if err != nil {
		return err
	}
	defer func() {
		if err := port.Close(); err != nil && result == nil {
			result = fmt.Errorf("restore/close TTY: %w", err)
		}
	}()
	l := &lines{io: port, log: r}
	if err = bootDrain(ctx, l, o.bootWait); err != nil {
		return err
	}
	sid, err := nonce()
	if err != nil {
		return err
	}
	s := &session{lines: l, sid: sid, timeout: o.timeout, positions: make(map[string]int64), ctx: ctx}
	return observeSession(s, o.observe)
}
func observeSession(s *session, observe time.Duration) error {
	for _, command := range []string{"HELLO 1", "INFO", "PING", "CAPS", "STATUS", "STATUS RA", "STATUS DEC"} {
		if err := s.query(command); err != nil {
			return err
		}
	}
	end := time.Now().Add(observe)
	checks := []string{"STATUS", "STATUS RA", "STATUS DEC"}
	cycle := 0
	for time.Now().Before(end) {
		for _, command := range []string{"PING", checks[cycle%len(checks)]} {
			if err := s.query(command); err != nil {
				return err
			}
		}
		cycle++
		wait := time.Until(s.lastPing.Add(200 * time.Millisecond))
		if remaining := time.Until(end); remaining < wait {
			wait = remaining
		}
		if wait <= 0 {
			if time.Now().Before(end) {
				continue
			}
			break
		}
		select {
		case <-s.ctx.Done():
			return s.ctx.Err()
		case <-time.After(wait):
		}
	}
	if observe > 0 {
		for _, command := range []string{"PING", "STATUS", "STATUS RA", "STATUS DEC"} {
			if err := s.query(command); err != nil {
				return err
			}
		}
	}
	return nil
}
