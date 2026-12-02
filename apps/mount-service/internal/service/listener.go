package service

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"syscall"
)

func DefaultSocket(simulate bool) (string, error) {
	base := os.Getenv("XDG_RUNTIME_DIR")
	if base == "" {
		var err error
		base, err = os.UserCacheDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(base, "mount-service-runtime")
	}
	name := "mount.sock"
	if simulate {
		name = "sim-mount.sock"
	}
	return filepath.Join(base, "mount-service", name), nil
}
func Listen(path string) (net.Listener, func(), error) {
	if !filepath.IsAbs(path) || len(path) > 100 {
		return nil, nil, fmt.Errorf("invalid absolute Unix socket path")
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, nil, err
	}
	s, err := os.Lstat(dir)
	if err != nil {
		return nil, nil, err
	}
	st, ok := s.Sys().(*syscall.Stat_t)
	if !s.IsDir() || s.Mode()&os.ModeSymlink != 0 || !ok || int(st.Uid) != os.Getuid() || s.Mode().Perm()&0077 != 0 {
		return nil, nil, fmt.Errorf("socket directory must be owned and0700")
	}
	fd, err := syscall.Open(path+".lock", syscall.O_CREAT|syscall.O_RDWR|syscall.O_CLOEXEC|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return nil, nil, err
	}
	lock := os.NewFile(uintptr(fd), path+".lock")
	fail := func(err error) (net.Listener, func(), error) { lock.Close(); return nil, nil, err }
	info, err := lock.Stat()
	if err != nil {
		return fail(err)
	}
	owner, ok := info.Sys().(*syscall.Stat_t)
	if !ok || int(owner.Uid) != os.Getuid() || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
		return fail(fmt.Errorf("unsafe service lock"))
	}
	if err = syscall.Flock(fd, syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return fail(fmt.Errorf("mount service already owns this instance: %w", err))
	}
	if old, err := os.Lstat(path); err == nil {
		owner, ok := old.Sys().(*syscall.Stat_t)
		if !ok || int(owner.Uid) != os.Getuid() || old.Mode()&os.ModeSocket == 0 {
			return fail(fmt.Errorf("refusing to remove foreign socket path"))
		}
		if conn, e := net.DialTimeout("unix", path, 100000000); e == nil {
			conn.Close()
			return fail(fmt.Errorf("refusing active socket replacement"))
		}
		if err = os.Remove(path); err != nil {
			return fail(err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return fail(err)
	}
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		return fail(err)
	}
	listener.SetUnlinkOnClose(false)
	if err = os.Chmod(path, 0600); err != nil {
		listener.Close()
		os.Remove(path)
		return fail(err)
	}
	cleanup := func() { listener.Close(); os.Remove(path); syscall.Flock(fd, syscall.LOCK_UN); lock.Close() }
	return listener, cleanup, nil
}
