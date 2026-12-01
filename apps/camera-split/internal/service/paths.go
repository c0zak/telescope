package service

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

func secureDirectory(path string) error {
	if err := os.MkdirAll(path, 0700); err != nil {
		return err
	}
	s, err := os.Lstat(path)
	if err != nil {
		return err
	}
	st, ok := s.Sys().(*syscall.Stat_t)
	if !s.IsDir() || s.Mode()&os.ModeSymlink != 0 || !ok || int(st.Uid) != os.Getuid() || s.Mode().Perm()&0077 != 0 {
		return fmt.Errorf("unsafe worker directory %s: requires owned directory mode 0700", path)
	}
	return nil
}
func RuntimeDirectory() (string, error) {
	base := os.Getenv("XDG_RUNTIME_DIR")
	if base == "" {
		var err error
		base, err = os.UserCacheDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(base, "camera-split", "runtime")
	} else {
		s, err := os.Stat(base)
		if err != nil {
			return "", err
		}
		st, ok := s.Sys().(*syscall.Stat_t)
		if !s.IsDir() || !ok || int(st.Uid) != os.Getuid() || s.Mode().Perm()&0022 != 0 {
			return "", fmt.Errorf("unsafe XDG_RUNTIME_DIR")
		}
		base = filepath.Join(base, "camera-split")
	}
	if err := secureDirectory(base); err != nil {
		return "", err
	}
	return base, nil
}
func SocketPath(demo bool) (string, error) {
	dir, err := RuntimeDirectory()
	if err != nil {
		return "", err
	}
	name := "worker.sock"
	if demo {
		name = "demo-worker.sock"
	}
	p := filepath.Join(dir, name)
	if len(p) > 100 {
		return "", fmt.Errorf("worker socket path is too long")
	}
	return p, nil
}
func privateFile(path string) (*os.File, error) {
	fd, err := syscall.Open(path, syscall.O_RDWR|syscall.O_CREAT|syscall.O_CLOEXEC|syscall.O_NOFOLLOW, 0600)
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
	if !s.Mode().IsRegular() || !ok || int(st.Uid) != os.Getuid() || s.Mode().Perm()&0077 != 0 {
		f.Close()
		return nil, fmt.Errorf("unsafe worker file %s", path)
	}
	return f, nil
}
