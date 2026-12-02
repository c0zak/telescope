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
	"strings"
	"syscall"
	"time"
)

// Store persists allocation before a request can be sent. A separate lock inode
// makes allocation safe across processes even when the state is atomically replaced.
type Store struct{ Path string }
type identityState struct {
	Version   int    `json:"version"`
	ClientID  string `json:"client_instance_id"`
	HighWater uint64 `json:"high_water"`
}

func DefaultStatePath() (string, error) {
	base := os.Getenv("XDG_STATE_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".local", "state")
	}
	if !filepath.IsAbs(base) {
		return "", errors.New("XDG_STATE_HOME must be absolute")
	}
	return filepath.Join(base, "mount-service", "mountctl.json"), nil
}

func newClientID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 15) | 64
	b[8] = (b[8] & 63) | 128
	s := hex.EncodeToString(b[:])
	return s[:8] + "-" + s[8:12] + "-" + s[12:16] + "-" + s[16:20] + "-" + s[20:], nil
}

// privateDirectory walks without following symlinks. Existing ancestors may be
// ordinary shared system directories, but the final parent must belong to this UID
// and be private. All newly created directories use 0700.
func privateDirectory(path string, create bool) (int, error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || path == "/" {
		return -1, errors.New("private directory must be a clean absolute path")
	}
	fd, err := syscall.Open("/", syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_CLOEXEC, 0)
	if err != nil {
		return -1, err
	}
	for _, part := range strings.Split(strings.TrimPrefix(path, "/"), "/") {
		next, openErr := syscall.Openat(fd, part, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
		if errors.Is(openErr, syscall.ENOENT) && create {
			if mkErr := syscall.Mkdirat(fd, part, 0700); mkErr != nil && !errors.Is(mkErr, syscall.EEXIST) {
				syscall.Close(fd)
				return -1, mkErr
			}
			next, openErr = syscall.Openat(fd, part, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
		}
		syscall.Close(fd)
		if openErr != nil {
			return -1, fmt.Errorf("private directory %s: %w", path, openErr)
		}
		fd = next
	}
	var stat syscall.Stat_t
	if err := syscall.Fstat(fd, &stat); err != nil {
		syscall.Close(fd)
		return -1, err
	}
	if stat.Uid != uint32(os.Geteuid()) || stat.Mode&0777 != 0700 {
		syscall.Close(fd)
		return -1, fmt.Errorf("directory %s must be owned by UID %d with mode 0700", path, os.Geteuid())
	}
	return fd, nil
}

func privateFile(parent int, name string, flags int) (*os.File, error) {
	fd, err := syscall.Openat(parent, name, flags|syscall.O_NOFOLLOW|syscall.O_CLOEXEC|syscall.O_NONBLOCK|syscall.O_NOCTTY, 0600)
	if err != nil {
		return nil, err
	}
	var stat syscall.Stat_t
	if err := syscall.Fstat(fd, &stat); err != nil {
		syscall.Close(fd)
		return nil, err
	}
	if stat.Mode&syscall.S_IFMT != syscall.S_IFREG || stat.Mode&0777 != 0600 || stat.Uid != uint32(os.Geteuid()) || stat.Nlink != 1 {
		syscall.Close(fd)
		return nil, fmt.Errorf("identity file %s must be a single-link regular file owned by UID %d, mode 0600", name, os.Geteuid())
	}
	return os.NewFile(uintptr(fd), name), nil
}

func (s Store) Next(ctx context.Context) (string, uint64, error) {
	if !filepath.IsAbs(s.Path) || filepath.Clean(s.Path) != s.Path {
		return "", 0, errors.New("identity state path must be clean and absolute")
	}
	parent, err := privateDirectory(filepath.Dir(s.Path), true)
	if err != nil {
		return "", 0, err
	}
	defer syscall.Close(parent)
	name := filepath.Base(s.Path)
	lock, err := privateFile(parent, name+".lock", syscall.O_RDWR|syscall.O_CREAT)
	if err != nil {
		return "", 0, err
	}
	defer lock.Close()
	for {
		err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			break
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EAGAIN) && !errors.Is(err, syscall.EINTR) {
			return "", 0, err
		}
		select {
		case <-ctx.Done():
			return "", 0, ctx.Err()
		case <-time.After(5 * time.Millisecond):
		}
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
	if err := ctx.Err(); err != nil {
		return "", 0, err
	}
	state := identityState{Version: 1}
	file, err := privateFile(parent, name, syscall.O_RDONLY)
	if errors.Is(err, syscall.ENOENT) {
		state.ClientID, err = newClientID()
		if err != nil {
			return "", 0, err
		}
	} else if err != nil {
		return "", 0, err
	} else {
		data, readErr := io.ReadAll(io.LimitReader(file, 4097))
		_ = file.Close()
		if readErr != nil {
			return "", 0, readErr
		}
		if len(data) > 4096 {
			return "", 0, errors.New("identity state exceeds 4096 bytes")
		}
		decoder := json.NewDecoder(strings.NewReader(string(data)))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&state); err != nil {
			return "", 0, fmt.Errorf("invalid identity state; refusing to reuse IDs: %w", err)
		}
		if err := decoder.Decode(new(any)); err != io.EOF {
			return "", 0, errors.New("identity state contains trailing data")
		}
		if state.Version != 1 || state.ClientID == "" || len(state.ClientID) > 128 {
			return "", 0, errors.New("invalid identity state version/client ID")
		}
	}
	if state.HighWater == math.MaxUint64 {
		return "", 0, errors.New("client request IDs exhausted; no wraparound is allowed")
	}
	state.HighWater++
	data, err := json.Marshal(state)
	if err != nil {
		return "", 0, err
	}
	var random [12]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", 0, err
	}
	tempName := "." + name + "." + hex.EncodeToString(random[:]) + ".tmp"
	temp, err := privateFile(parent, tempName, syscall.O_WRONLY|syscall.O_CREAT|syscall.O_EXCL)
	if err != nil {
		return "", 0, err
	}
	defer syscall.Unlinkat(parent, tempName)
	if _, err = temp.Write(data); err == nil {
		err = temp.Sync()
	}
	closeErr := temp.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return "", 0, err
	}
	if err := syscall.Renameat(parent, tempName, parent, name); err != nil {
		return "", 0, err
	}
	if err := syscall.Fsync(parent); err != nil {
		return "", 0, err
	}
	return state.ClientID, state.HighWater, nil
}
