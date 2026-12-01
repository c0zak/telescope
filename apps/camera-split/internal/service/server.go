package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"net"
	"os"
	"sync"
	"syscall"
	"time"

	"camera-split/internal/core"
)

type Server struct {
	engine      *core.Engine
	ctx         context.Context
	cancel      context.CancelFunc
	mu          sync.Mutex
	leases      map[string]time.Time
	detached    map[string]time.Time
	jpegSeq     uint64
	jpeg        []byte
	jpegImage   image.Image
	jpegEncodes uint64
}

// Serve owns the worker engine until shutdown. Disconnecting an RPC never owns
// the lifetime of a stream. The caller must pass the worker's process context.
func Serve(ctx context.Context, path string, backend core.Backend) error {
	if os.Geteuid() == 0 || os.Getuid() == 0 {
		return errors.New("camera worker must run as an unprivileged user")
	}
	lock, err := privateFile(path + ".lock")
	if err != nil {
		return err
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return fmt.Errorf("worker already running: %w", err)
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
	if info, err := os.Lstat(path); err == nil {
		st, ok := info.Sys().(*syscall.Stat_t)
		if !ok || int(st.Uid) != os.Getuid() || info.Mode()&os.ModeSocket == 0 {
			return errors.New("refusing to replace unsafe worker socket")
		}
		if conn, e := net.DialTimeout("unix", path, 200*time.Millisecond); e == nil {
			conn.Close()
			return errors.New("refusing to replace an active Unix socket")
		}
		if err = os.Remove(path); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		return err
	}
	listener.SetUnlinkOnClose(false)
	defer func() { listener.Close(); os.Remove(path) }()
	if err = os.Chmod(path, 0600); err != nil {
		return err
	}
	wctx, cancel := context.WithCancel(ctx)
	defer cancel()
	s := &Server{engine: core.NewEngine(backend), ctx: wctx, cancel: cancel, leases: make(map[string]time.Time), detached: make(map[string]time.Time)}
	s.engine.SetPreviewEnabled(false)
	go func() { <-wctx.Done(); listener.Close() }()
	go s.expireLeases()
	var wg sync.WaitGroup
	defer func() { cancel(); s.engine.Stop(); wg.Wait() }()
	limit := make(chan struct{}, 16)
	for {
		conn, err := listener.AcceptUnix()
		if err != nil {
			if wctx.Err() != nil {
				return nil
			}
			return err
		}
		select {
		case limit <- struct{}{}:
		default:
			conn.Close()
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-limit }()
			defer conn.Close()
			_ = conn.SetDeadline(time.Now().Add(60 * time.Second))
			stop := context.AfterFunc(wctx, func() { conn.Close() })
			defer stop()
			var req request
			if err := readMessageLimit(conn, &req, 1<<20); err != nil {
				return
			}
			resp := s.handle(req)
			resp.Version = protocolVersion
			_ = writeMessage(conn, resp)
			if req.Method == "shutdown" {
				cancel()
			}
		}()
	}
}

func (s *Server) expireLeases() {
	t := time.NewTicker(250 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-s.ctx.Done():
			return
		case now := <-t.C:
			s.mu.Lock()
			for id, until := range s.leases {
				if now.After(until) {
					delete(s.leases, id)
				}
			}
			for id, until := range s.detached {
				if now.After(until) {
					delete(s.detached, id)
				}
			}
			s.engine.SetPreviewEnabled(len(s.leases) > 0)
			if len(s.leases) == 0 {
				s.jpeg = nil
				s.jpegImage = nil
				s.jpegSeq = 0
			}
			s.mu.Unlock()
		}
	}
}
func (s *Server) handle(r request) response {
	var out response
	var err error
	switch r.Method {
	case "ping":
	case "status":
		out.Status = s.engine.Snapshot()
	case "cameras":
		out.Devices, err = s.engine.Backend().ListCameras(s.ctx)
	case "outputs":
		out.Devices, err = s.engine.Backend().ListOutputs(s.ctx)
	case "pool":
		if b, ok := s.engine.Backend().(core.OutputPool); ok {
			out.Devices, err = b.OutputPool(s.ctx)
		} else {
			out.Devices, err = s.engine.Backend().ListOutputs(s.ctx)
		}
	case "describe":
		out.Info, err = s.engine.Backend().Describe(s.ctx, r.Device)
	case "control":
		err = s.engine.SetControl(s.ctx, r.Device, r.Control, r.Value)
	case "start":
		err = s.engine.Start(s.ctx, r.Config)
		out.Status = s.engine.Snapshot()
	case "stop":
		err = s.engine.Stop()
		out.Status = s.engine.Snapshot()
	case "shutdown":
		err = s.engine.Stop()
	case "detach":
		s.mu.Lock()
		delete(s.leases, r.ClientID)
		if r.ClientID != "" && len(r.ClientID) <= 128 {
			if len(s.detached) >= 1024 {
				for id := range s.detached {
					delete(s.detached, id)
					break
				}
			}
			s.detached[r.ClientID] = time.Now().Add(time.Minute)
		}
		s.engine.SetPreviewEnabled(len(s.leases) > 0)
		if len(s.leases) == 0 {
			s.jpeg = nil
			s.jpegImage = nil
			s.jpegSeq = 0
		}
		s.mu.Unlock()
	case "poll":
		if r.ClientID == "" || len(r.ClientID) > 128 {
			err = errors.New("invalid preview client identity")
			break
		}
		s.mu.Lock()
		if _, closed := s.detached[r.ClientID]; closed {
			s.mu.Unlock()
			err = errors.New("preview client is detached")
			break
		}
		if len(s.leases) >= 32 {
			if _, ok := s.leases[r.ClientID]; !ok {
				s.mu.Unlock()
				err = errors.New("too many preview clients")
				break
			}
		}
		s.leases[r.ClientID] = time.Now().Add(3 * time.Second)
		s.engine.SetPreviewEnabled(true)
		img, seq := s.engine.PreviewLatest()
		out.Sequence = seq
		if img != nil && seq != 0 && seq != r.Sequence {
			if seq != s.jpegSeq || img != s.jpegImage {
				var b bytes.Buffer
				err = jpeg.Encode(&b, img, &jpeg.Options{Quality: 75})
				if err == nil {
					s.jpeg = b.Bytes()
					s.jpegSeq = seq
					s.jpegImage = img
					s.jpegEncodes++
				}
			}
			if err == nil {
				out.JPEG = s.jpeg
			}
		}
		s.mu.Unlock()
		out.Status = s.engine.Snapshot()
	default:
		err = errors.New("unsupported worker method")
	}
	s.mu.Lock()
	out.Status.PreviewEncodes = s.jpegEncodes
	s.mu.Unlock()
	if err != nil {
		out.Error = err.Error()
	}
	return out
}
