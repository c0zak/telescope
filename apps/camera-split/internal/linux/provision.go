package linux

import (
	"camera-split/internal/core"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const MaxOutputs = 10

// Only exact pool labels are owned. A similar prefix never grants ownership.
func poolLabelIndex(label string) int {
	for i := 1; i <= MaxOutputs; i++ {
		if label == fmt.Sprintf("camera-split-%d", i) {
			return i
		}
	}
	return 0
}

// OutputPool is read-only and includes owned devices with active producers
// (CAPTURE-only under exclusive_caps), unlike ListOutputs' available endpoints.
func (b *Backend) OutputPool(ctx context.Context) ([]core.Device, error) {
	entries, err := os.ReadDir(b.sysRoot)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	byLabel := map[int]core.Device{}
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if !strings.HasPrefix(entry.Name(), "video") {
			continue
		}
		label, err := os.ReadFile(filepath.Join(b.sysRoot, entry.Name(), "name"))
		if err != nil {
			return nil, fmt.Errorf("read video label: %w", err)
		}
		i := poolLabelIndex(strings.TrimSpace(string(label)))
		if i == 0 {
			continue
		}
		path := filepath.Join(b.devRoot, entry.Name())
		caps, err := b.probe(ctx, path)
		if err != nil {
			return nil, err
		}
		if !isLoopback(caps.Driver) || caps.Card != strings.TrimSpace(string(label)) || (!caps.Capture && !caps.Output) {
			return nil, fmt.Errorf("pool label %q belongs to an unexpected device", strings.TrimSpace(string(label)))
		}
		if _, exists := byLabel[i]; exists {
			return nil, fmt.Errorf("ambiguous duplicate pool label camera-split-%d", i)
		}
		byLabel[i] = core.Device{ID: path, Path: path, Name: caps.Card, Virtual: true}
	}
	return orderedPool(byLabel), nil
}

func orderedPool(pool map[int]core.Device) []core.Device {
	out := make([]core.Device, 0, len(pool))
	for i := 1; i <= MaxOutputs; i++ {
		if d, ok := pool[i]; ok {
			out = append(out, d)
		}
	}
	return out
}

type loopbackConfig struct {
	OutputNr                                       int32
	Unused                                         int32
	Label                                          [32]byte
	MinWidth, MaxWidth, MinHeight, MaxHeight       uint32
	MaxBuffers, MaxOpeners, Debug, AnnounceAllCaps int32
}

type loopbackControl interface {
	Lock(context.Context) error
	Version() (uint32, error)
	Query(int) (loopbackConfig, error)
	Add(loopbackConfig) (int, error)
	Close() error
}

// Hooks are private and exist solely for local, hardware-free fixture tests.
type provisionOps struct {
	uid          func() (int, int)
	open         func() (loopbackControl, error)
	moduleLoaded func() bool
	load         func(context.Context) error
}

func defaultProvisionOps() *provisionOps {
	return &provisionOps{
		uid:          func() (int, int) { return os.Getuid(), os.Geteuid() },
		open:         openLoopbackControl,
		moduleLoaded: func() bool { _, err := os.Stat("/sys/module/v4l2loopback"); return err == nil },
		load: func(ctx context.Context) error {
			// Fixed absolute executables and arguments. Never install, unload, or
			// reconfigure an existing module; devices=0 creates control interface only.
			for _, path := range []string{"/sbin/modprobe", "/usr/sbin/modprobe"} {
				if _, err := os.Stat(path); err != nil {
					continue
				}
				cmd := exec.CommandContext(ctx, path, "v4l2loopback", "devices=0")
				cmd.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LC_ALL=C"}
				cmd.WaitDelay = time.Second
				log := &tailBuffer{limit: 32 << 10}
				cmd.Stdout = log
				cmd.Stderr = log
				if err := cmd.Run(); err != nil {
					return fmt.Errorf("load installed v4l2loopback (no package installation): %w: %s", err, log.String())
				}
				return nil
			}
			return fmt.Errorf("modprobe is unavailable; install/load v4l2loopback separately")
		},
	}
}

// PrepareOutputs is the narrow root-helper operation used by
// `camera-split --prepare-outputs=N`. It never elevates itself, removes nodes,
// changes existing device settings, or opens a physical camera/serial port.
func (b *Backend) PrepareOutputs(ctx context.Context, count int) ([]core.Device, error) {
	if count < 0 || count > MaxOutputs {
		return nil, fmt.Errorf("output pool count must be between 0 and %d", MaxOutputs)
	}
	ops := b.provision
	if ops == nil {
		ops = defaultProvisionOps()
	}
	uid, euid := ops.uid()
	if uid != 0 || euid != 0 {
		return nil, fmt.Errorf("output preparation requires an explicitly authorized administrator helper (real and effective UID 0)")
	}
	if count == 0 {
		// A zero-sized preparation is a strict no-op, including no privileged
		// execution of discovery utilities inherited from the caller's PATH.
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	ctl, err := ops.open()
	if err != nil && errors.Is(err, os.ErrNotExist) && !ops.moduleLoaded() {
		if err = ops.load(ctx); err != nil {
			return nil, err
		}
		ctl, err = ops.open()
	}
	if err != nil {
		return nil, fmt.Errorf("open fixed /dev/v4l2loopback control interface: %w", err)
	}
	defer ctl.Close()
	if err = ctl.Lock(ctx); err != nil {
		return nil, fmt.Errorf("serialize output preparation: %w", err)
	}
	version, err := ctl.Version()
	if err != nil {
		return nil, fmt.Errorf("query loopback control ABI: %w", err)
	}
	if version != 0x000f03 {
		return nil, fmt.Errorf("unsupported loopback control version %d.%d.%d; verified ABI is 0.15.3", version>>16, (version>>8)&255, version&255)
	}
	pool, used, err := b.controlInventory(ctx, ctl)
	if err != nil {
		return nil, err
	}
	// Plan the complete batch first, so an unrelated occupied minor or duplicate
	// label cannot trigger an overwrite, mutation, or partial preflight failure.
	type addition struct{ label, nr int }
	var plan []addition
	for i := 1; i <= count; i++ {
		if _, ok := pool[i]; ok {
			continue
		}
		nr := -1
		for _, candidate := range preferredMinors() {
			if used[candidate] {
				continue
			}
			_, e := os.Lstat(filepath.Join(b.devRoot, "video"+strconv.Itoa(candidate)))
			if e == nil {
				used[candidate] = true
				continue
			}
			if !errors.Is(e, os.ErrNotExist) {
				return orderedPool(pool), e
			}
			nr = candidate
			used[nr] = true
			break
		}
		if nr < 0 {
			return orderedPool(pool), fmt.Errorf("no free video minor found; existing devices were preserved")
		}
		plan = append(plan, addition{i, nr})
	}
	for _, p := range plan {
		if err := ctx.Err(); err != nil {
			return orderedPool(pool), err
		}
		cfg := loopbackConfig{OutputNr: int32(p.nr), MinWidth: 2, MaxWidth: 8192, MinHeight: 1, MaxHeight: 8192, MaxBuffers: 2, MaxOpeners: 10, AnnounceAllCaps: 0}
		label := fmt.Sprintf("camera-split-%d", p.label)
		copy(cfg.Label[:], label)
		actual, err := ctl.Add(cfg)
		if err != nil {
			return orderedPool(pool), fmt.Errorf("create %s: %w; existing and already-created nodes were left intact", label, err)
		}
		verify, err := ctl.Query(actual)
		if err != nil {
			return orderedPool(pool), fmt.Errorf("created /dev/video%d but verification failed: %w", actual, err)
		}
		if configLabel(verify) != label || verify.AnnounceAllCaps != 0 {
			return orderedPool(pool), fmt.Errorf("new /dev/video%d has unexpected label/caps; no existing nodes changed", actual)
		}
		path := filepath.Join(b.devRoot, "video"+strconv.Itoa(actual))
		pool[p.label] = core.Device{ID: path, Path: path, Name: label, Virtual: true}
	}
	return orderedPool(pool), nil
}

func preferredMinors() []int {
	r := make([]int, 0, 256)
	for i := 40; i < 256; i++ {
		r = append(r, i)
	}
	for i := 0; i < 40; i++ {
		r = append(r, i)
	}
	return r
}

func configLabel(c loopbackConfig) string { return strings.TrimRight(string(c.Label[:]), "\x00") }

func (b *Backend) controlInventory(ctx context.Context, ctl loopbackControl) (map[int]core.Device, map[int]bool, error) {
	pool := map[int]core.Device{}
	used := map[int]bool{}
	entries, err := os.ReadDir(b.sysRoot)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, nil, err
	}
	// Deterministic order also makes fixture logs and returned mappings stable.
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		nr, err := strconv.Atoi(strings.TrimPrefix(entry.Name(), "video"))
		if err != nil || !strings.HasPrefix(entry.Name(), "video") {
			continue
		}
		used[nr] = true
		cfg, err := ctl.Query(nr)
		if errors.Is(err, syscall.ENODEV) {
			continue
		}
		if err != nil {
			return nil, nil, fmt.Errorf("query existing video%d: %w", nr, err)
		}
		i := poolLabelIndex(configLabel(cfg))
		if i == 0 {
			continue
		}
		if _, exists := pool[i]; exists {
			return nil, nil, fmt.Errorf("ambiguous duplicate pool label camera-split-%d; nothing was created", i)
		}
		if cfg.AnnounceAllCaps != 0 {
			return nil, nil, fmt.Errorf("existing camera-split-%d is not exclusive_caps; preserving it without reconfiguration", i)
		}
		path := filepath.Join(b.devRoot, entry.Name())
		pool[i] = core.Device{ID: path, Path: path, Name: configLabel(cfg), Virtual: true}
	}
	return pool, used, nil
}
