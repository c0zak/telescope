package client

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

type identityState struct {
	Version int    `json:"version"`
	Client  string `json:"client_instance_id"`
	Counter uint64 `json:"counter"`
}

func uuid() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	b[6] = (b[6] & 15) | 64
	b[8] = (b[8] & 63) | 128
	s := hex.EncodeToString(b[:])
	return s[:8] + "-" + s[8:12] + "-" + s[12:16] + "-" + s[16:20] + "-" + s[20:]
}
func privateFile(path string, flags int) (*os.File, error) {
	fd, err := syscall.Open(path, flags|syscall.O_CLOEXEC|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(fd), path)
	s, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	st, ok := s.Sys().(*syscall.Stat_t)
	if !ok || !s.Mode().IsRegular() || int(st.Uid) != os.Getuid() || s.Mode().Perm() != 0600 || st.Nlink != 1 {
		f.Close()
		return nil, errors.New("identity/lock must be a private owned regular file")
	}
	return f, nil
}
func nextIdentity(ctx context.Context, path string) (string, uint64, error) {
	if !filepath.IsAbs(path) {
		return "", 0, errors.New("identity path must be absolute")
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", 0, err
	}
	s, err := os.Lstat(dir)
	if err != nil {
		return "", 0, err
	}
	st, ok := s.Sys().(*syscall.Stat_t)
	if !ok || !s.IsDir() || int(st.Uid) != os.Getuid() || s.Mode().Perm()&0077 != 0 {
		return "", 0, errors.New("identity directory must be private and owned")
	}
	lock, err := privateFile(path+".lock", syscall.O_RDWR|syscall.O_CREAT)
	if err != nil {
		return "", 0, err
	}
	defer lock.Close()
	for {
		err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			break
		}
		if err != syscall.EWOULDBLOCK && err != syscall.EAGAIN && err != syscall.EINTR {
			return "", 0, err
		}
		select {
		case <-ctx.Done():
			return "", 0, ctx.Err()
		case <-time.After(5 * time.Millisecond):
		}
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
	state := identityState{Version: 1}
	f, err := privateFile(path, syscall.O_RDONLY)
	if errors.Is(err, os.ErrNotExist) {
		state.Client = uuid()
	} else if err != nil {
		return "", 0, err
	} else {
		data, e := io.ReadAll(io.LimitReader(f, 4097))
		f.Close()
		if e != nil {
			return "", 0, e
		}
		if len(data) > 4096 {
			return "", 0, errors.New("identity file too large")
		}
		if e = json.Unmarshal(data, &state); e != nil {
			return "", 0, e
		}
		if state.Version != 1 || state.Client == "" || len(state.Client) > 120 {
			return "", 0, errors.New("invalid identity file; refusing key reuse")
		}
	}
	if state.Counter == math.MaxUint64 {
		return "", 0, errors.New("client request IDs exhausted")
	}
	state.Counter++
	data, err := json.Marshal(state)
	if err != nil {
		return "", 0, err
	}
	tmp, err := os.CreateTemp(dir, ".wasd-identity-")
	if err != nil {
		return "", 0, err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err = tmp.Write(data); err == nil {
		err = tmp.Sync()
	}
	closeErr := tmp.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return "", 0, err
	}
	if err = os.Rename(name, path); err != nil {
		return "", 0, fmt.Errorf("save request counter: %w", err)
	}
	if d, e := os.Open(dir); e == nil {
		err = d.Sync()
		d.Close()
	}
	if err != nil {
		return "", 0, err
	}
	return state.Client, state.Counter, nil
}

// One live dispatcher owns a persisted identity. Per-lane ordering must also
// hold across processes, so a second GUI using this identity fails explicitly.
func lockInstance(path string) (*os.File, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	s, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	st, ok := s.Sys().(*syscall.Stat_t)
	if !ok || !s.IsDir() || int(st.Uid) != os.Getuid() || s.Mode().Perm()&0077 != 0 {
		return nil, errors.New("identity directory must be private and owned")
	}
	f, err := privateFile(path+".instance.lock", syscall.O_RDWR|syscall.O_CREAT)
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, errors.New("another WASD dispatcher owns this identity")
	}
	return f, nil
}
