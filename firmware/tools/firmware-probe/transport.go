package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

const maxLine = 255 // Bounded firmware TX frame, excluding CR/LF.
const maxRequest = 95
const maxEvents = 2048
const maxTranscriptBytes = 256 << 10

type transport interface {
	Read([]byte, time.Time) (int, error)
	Write([]byte, time.Time) error
	Close() error
}
type record struct {
	Time      string `json:"time"`
	ElapsedUS int64  `json:"elapsed_us"`
	Type      string `json:"type"`
	Line      string `json:"line,omitempty"`
	Detail    string `json:"detail,omitempty"`
	TX        int    `json:"tx"`
	RX        int    `json:"rx"`
}
type recorder struct {
	out                   io.Writer
	start                 time.Time
	events, bytes, tx, rx int
}

func (r *recorder) emit(kind, line, detail string) error {
	if r.events >= maxEvents {
		return errors.New("bounded transcript event limit exceeded")
	}
	if len(line) > maxLine+2 {
		return errors.New("refusing oversized transcript line")
	}
	v := record{Time: time.Now().UTC().Format(time.RFC3339Nano), ElapsedUS: time.Since(r.start).Microseconds(), Type: kind, Line: line, Detail: detail}
	if kind == "summary" {
		v.TX = r.tx
		v.RX = r.rx
	}
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if r.bytes+len(data) > maxTranscriptBytes {
		return errors.New("bounded transcript byte limit exceeded")
	}
	n, writeErr := r.out.Write(data)
	if writeErr != nil {
		return writeErr
	}
	if n != len(data) {
		return io.ErrShortWrite
	}
	r.events++
	r.bytes += len(data)
	if kind == "tx" {
		r.tx++
	}
	if kind == "rx" {
		r.rx++
	}
	return nil
}

type lines struct {
	io      transport
	log     *recorder
	pending []byte
	partial []byte
}

func (l *lines) read(deadline time.Time) (string, error) {
	for {
		if len(l.pending) == 0 {
			var p [128]byte
			n, err := l.io.Read(p[:], deadline)
			if err != nil {
				return "", err
			}
			if n <= 0 || n > len(p) {
				return "", errors.New("invalid transport read length")
			}
			l.pending = append(l.pending[:0], p[:n]...)
		}
		b := l.pending[0]
		l.pending = l.pending[1:]
		if b == '\n' {
			raw := append(append([]byte(nil), l.partial...), b)
			l.partial = l.partial[:0]
			if err := l.log.emit("rx", string(raw), ""); err != nil {
				return "", err
			}
			line := strings.TrimSuffix(string(raw[:len(raw)-1]), "\r")
			return line, nil
		}
		if len(l.partial) >= maxLine+1 {
			return "", errors.New("firmware line exceeds 255 characters; aborting")
		}
		l.partial = append(l.partial, b)
		if len(l.partial) > maxLine && b != '\r' {
			return "", errors.New("firmware line exceeds 255 characters; aborting")
		}
	}
}
func (l *lines) write(line string, deadline time.Time) error {
	if len(line) > maxRequest || strings.ContainsAny(line, "\r\n") {
		return errors.New("invalid outbound line")
	}
	if err := l.log.emit("tx", line+"\n", ""); err != nil {
		return err
	}
	return l.io.Write([]byte(line+"\n"), deadline)
}
func printable(s string) bool {
	for i := range s {
		if s[i] < 32 || s[i] > 126 {
			return false
		}
	}
	return true
}

func bootDrain(ctx context.Context, l *lines, wait time.Duration) error {
	deadline := time.Now().Add(wait)
	for time.Now().Before(deadline) {
		if err := ctx.Err(); err != nil {
			return err
		}
		chunk := time.Now().Add(100 * time.Millisecond)
		if chunk.After(deadline) {
			chunk = deadline
		}
		line, err := l.read(chunk)
		if errors.Is(err, errTimeout) {
			continue
		}
		if err != nil {
			return fmt.Errorf("boot receive: %w", err)
		}
		if len(line) > maxLine {
			return errors.New("oversized boot line")
		}
		if !printable(line) {
			if err = l.log.emit("skip", "", "non-ASCII boot noise"); err != nil {
				return err
			}
		}
	}
	if len(l.partial) > 0 {
		if err := l.log.emit("boot_partial", string(l.partial), "discarded before first request"); err != nil {
			return err
		}
	}
	l.partial = nil
	l.pending = nil
	return nil
}

// Used by bounded-output tests without any hardware access.
func newMemoryRecorder() (*recorder, *bytes.Buffer) {
	b := &bytes.Buffer{}
	return &recorder{out: b, start: time.Now()}, b
}
