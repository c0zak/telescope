// Package service connects the desktop to an independent per-user Unix worker.
package service

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"time"

	"camera-split/internal/core"
)

const maxMessage = 32 << 20
const protocolVersion = 1

type request struct {
	Method   string
	Device   core.Device
	Config   core.Config
	Control  string
	Value    int64
	ClientID string
	Sequence uint64
}
type response struct {
	Version  int
	Error    string
	Devices  []core.Device
	Info     core.CameraInfo
	Status   core.Status
	Sequence uint64
	JPEG     []byte
}

func readMessage(r io.Reader, v any) error {
	return readMessageLimit(r, v, maxMessage)
}
func readMessageLimit(r io.Reader, v any, limit uint32) error {
	var header [4]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return err
	}
	n := binary.BigEndian.Uint32(header[:])
	if n == 0 || n > limit {
		return errors.New("worker message exceeds size limit")
	}
	data := make([]byte, n)
	if _, err := io.ReadFull(r, data); err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}
func writeMessage(w io.Writer, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if len(data) > maxMessage {
		return errors.New("worker response exceeds size limit")
	}
	var header [4]byte
	binary.BigEndian.PutUint32(header[:], uint32(len(data)))
	for _, p := range [][]byte{header[:], data} {
		for len(p) > 0 {
			n, err := w.Write(p)
			if err != nil {
				return err
			}
			if n == 0 {
				return io.ErrShortWrite
			}
			p = p[n:]
		}
	}
	return nil
}
func call(ctx context.Context, path string, req request) (response, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "unix", path)
	if err != nil {
		return response{}, err
	}
	defer conn.Close()
	deadline, _ := ctx.Deadline()
	_ = conn.SetDeadline(deadline)
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	if err = writeMessage(conn, req); err != nil {
		return response{}, err
	}
	var resp response
	if err = readMessage(conn, &resp); err != nil {
		return resp, err
	}
	if resp.Version != protocolVersion {
		return resp, fmt.Errorf("unsupported worker protocol %d", resp.Version)
	}
	if resp.Error != "" {
		return resp, errors.New(resp.Error)
	}
	return resp, nil
}
