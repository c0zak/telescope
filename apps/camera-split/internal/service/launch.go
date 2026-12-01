package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

// ConnectOrStart launches a detached worker only if no worker is already alive.
// No service manager, login configuration, TCP listener or root daemon is used.
func ConnectOrStart(ctx context.Context, executable string, demo bool) (*Client, error) {
	path, err := SocketPath(demo)
	if err != nil {
		return nil, err
	}
	attach := func() (*Client, error) {
		c, err := Dial(ctx, path)
		if err == nil {
			c.executable = executable
			c.demo = demo
		}
		return c, err
	}
	if c, err := attach(); err == nil {
		return c, nil
	}
	lock, err := privateFile(path + ".launch.lock")
	if err != nil {
		return nil, err
	}
	defer lock.Close()
	for {
		err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			break
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
	if c, err := attach(); err == nil {
		return c, nil
	}
	if !filepath.IsAbs(executable) {
		return nil, errors.New("worker executable must be absolute")
	}
	executable, err = filepath.EvalSymlinks(executable)
	if err != nil {
		return nil, err
	}
	logBase := os.Getenv("XDG_STATE_HOME")
	if logBase == "" {
		logBase, err = os.UserCacheDir()
		if err != nil {
			return nil, err
		}
	}
	logDir := filepath.Join(logBase, "camera-split")
	if err = secureDirectory(logDir); err != nil {
		return nil, err
	}
	logName := "worker.log"
	if demo {
		logName = "demo-worker.log"
	}
	log, err := privateFile(filepath.Join(logDir, logName))
	if err != nil {
		return nil, err
	}
	defer log.Close()
	if _, err = log.Seek(0, 2); err != nil {
		return nil, err
	}
	null, err := os.Open(os.DevNull)
	if err != nil {
		return nil, err
	}
	defer null.Close()
	args := []string{"--worker"}
	if demo {
		args = append(args, "--demo")
	}
	cmd := exec.Command(executable, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Stdin = null
	cmd.Stdout = log
	cmd.Stderr = log
	cmd.Env = append(os.Environ(), "DISPLAY=", "WAYLAND_DISPLAY=")
	if err = cmd.Start(); err != nil {
		return nil, err
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	deadline := time.NewTimer(10 * time.Second)
	defer deadline.Stop()
	for {
		if c, err := attach(); err == nil {
			return c, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-exited:
			// Another manually launched worker can hold the worker lock while
			// still starting. Keep waiting for its socket instead of spawning again.
			exited = nil
		case <-deadline.C:
			return nil, fmt.Errorf("worker did not become ready; see %s", log.Name())
		case <-time.After(50 * time.Millisecond):
		}
	}
}
