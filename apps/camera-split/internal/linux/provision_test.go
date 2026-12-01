package linux

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

type fakeControlState struct {
	mu       sync.Mutex
	gate     chan struct{}
	config   map[int]loopbackConfig
	adds     int
	failAdd  int
	version  uint32
	dev, sys string
}
type fakeControlHandle struct {
	s      *fakeControlState
	locked bool
}

func (f *fakeControlHandle) Lock(ctx context.Context) error {
	select {
	case f.s.gate <- struct{}{}:
		f.locked = true
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
func (f *fakeControlHandle) Close() error {
	if f.locked {
		<-f.s.gate
		f.locked = false
	}
	return nil
}
func (f *fakeControlHandle) Version() (uint32, error) { return f.s.version, nil }
func (f *fakeControlHandle) Query(n int) (loopbackConfig, error) {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	c, ok := f.s.config[n]
	if !ok {
		return c, syscall.ENODEV
	}
	return c, nil
}
func (f *fakeControlHandle) Add(c loopbackConfig) (int, error) {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	if f.s.failAdd > 0 && f.s.adds+1 == f.s.failAdd {
		return -1, syscall.ENOMEM
	}
	n := int(c.OutputNr)
	if _, exists := f.s.config[n]; exists {
		return -1, syscall.EEXIST
	}
	if _, err := os.Lstat(filepath.Join(f.s.dev, "video"+strconv.Itoa(n))); err == nil {
		return -1, syscall.EEXIST
	}
	f.s.adds++
	f.s.config[n] = c
	if err := fixtureNode(f.s, n, configLabel(c)); err != nil {
		return -1, err
	}
	return n, nil
}
func fixtureNode(s *fakeControlState, n int, label string) error {
	name := "video" + strconv.Itoa(n)
	if err := os.MkdirAll(filepath.Join(s.sys, name), 0700); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(s.sys, name, "name"), []byte(label+"\n"), 0600); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(s.dev, name), nil, 0600)
}
func provisionFixture(t *testing.T) (*Backend, *fakeControlState) {
	t.Helper()
	root := t.TempDir()
	s := &fakeControlState{gate: make(chan struct{}, 1), config: map[int]loopbackConfig{}, version: 0x000f03, dev: filepath.Join(root, "dev"), sys: filepath.Join(root, "sys")}
	if err := os.MkdirAll(s.dev, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(s.sys, 0700); err != nil {
		t.Fatal(err)
	}
	b := NewBackend()
	b.devRoot, b.sysRoot = s.dev, s.sys
	b.provision = &provisionOps{uid: func() (int, int) { return 0, 0 }, open: func() (loopbackControl, error) { return &fakeControlHandle{s: s}, nil }, moduleLoaded: func() bool { return true }, load: func(context.Context) error { t.Fatal("existing module must not be reloaded"); return nil }}
	return b, s
}
func addExisting(t *testing.T, s *fakeControlState, n, label int) {
	t.Helper()
	cfg := loopbackConfig{OutputNr: int32(n), AnnounceAllCaps: 0}
	copy(cfg.Label[:], fmt.Sprintf("camera-split-%d", label))
	s.config[n] = cfg
	if err := fixtureNode(s, n, configLabel(cfg)); err != nil {
		t.Fatal(err)
	}
}

func TestPrepareTenIdempotentlyPreservesExistingAndSkipsForeign(t *testing.T) {
	b, s := provisionFixture(t)
	addExisting(t, s, 40, 1)
	addExisting(t, s, 41, 2)
	before := s.config[40]
	if err := fixtureNode(s, 42, "foreign-virtual-camera"); err != nil {
		t.Fatal(err)
	}
	pool, err := b.PrepareOutputs(context.Background(), 10)
	if err != nil || len(pool) != 10 || s.adds != 8 {
		t.Fatalf("pool=%+v adds=%d err=%v", pool, s.adds, err)
	}
	if s.config[40] != before {
		t.Fatal("modified existing node")
	}
	if pool[2].Path != filepath.Join(s.dev, "video43") {
		t.Fatal("did not skip foreign video42", pool)
	}
	pool, err = b.PrepareOutputs(context.Background(), 10)
	if err != nil || len(pool) != 10 || s.adds != 8 {
		t.Fatalf("not idempotent: %d %v", s.adds, err)
	}
	for i, d := range pool {
		if d.Name != fmt.Sprintf("camera-split-%d", i+1) {
			t.Fatal(pool)
		}
	}
}

func TestConcurrentPreparationSerializesAndAddsOnlyTen(t *testing.T) {
	b, s := provisionFixture(t)
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, err := b.PrepareOutputs(context.Background(), 10); errs <- err }()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	if s.adds != 10 || len(s.config) != 10 {
		t.Fatalf("duplicate concurrent creation: %d %+v", s.adds, s.config)
	}
}

func TestPrepareGuardsAndPartialFailureNeverDeletes(t *testing.T) {
	b, s := provisionFixture(t)
	if pool, err := b.PrepareOutputs(context.Background(), 0); err != nil || len(pool) != 0 || s.adds != 0 {
		t.Fatalf("zero preparation was not a no-op: %+v %v", pool, err)
	}
	for _, count := range []int{-1, 11} {
		if _, err := b.PrepareOutputs(context.Background(), count); err == nil {
			t.Fatal("accepted invalid count")
		}
	}
	b.provision.uid = func() (int, int) { return 1000, 0 }
	if _, err := b.PrepareOutputs(context.Background(), 10); err == nil {
		t.Fatal("accepted setuid caller")
	}
	b.provision.uid = func() (int, int) { return 0, 0 }
	s.version = 0x000e00
	if _, err := b.PrepareOutputs(context.Background(), 10); err == nil {
		t.Fatal("accepted unsupported ABI")
	}
	s.version = 0x000f03
	s.failAdd = 3
	pool, err := b.PrepareOutputs(context.Background(), 10)
	if err == nil || len(pool) != 2 || len(s.config) != 2 {
		t.Fatalf("partial state not preserved: %+v %v", pool, err)
	}
}

func TestPrepareRejectsDuplicateLabelsBeforeMutation(t *testing.T) {
	b, s := provisionFixture(t)
	addExisting(t, s, 40, 1)
	addExisting(t, s, 41, 1)
	if _, err := b.PrepareOutputs(context.Background(), 10); err == nil || s.adds != 0 {
		t.Fatalf("ambiguous labels accepted: %v", err)
	}
}

func TestPreparationLockHonorsContext(t *testing.T) {
	b, s := provisionFixture(t)
	s.gate <- struct{}{}
	defer func() { <-s.gate }()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := b.PrepareOutputs(ctx, 10); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}

func TestAbsentModuleLoadsControlOnlyOnce(t *testing.T) {
	b, s := provisionFixture(t)
	opened, loaded := 0, 0
	b.provision.moduleLoaded = func() bool { return loaded > 0 }
	b.provision.open = func() (loopbackControl, error) {
		opened++
		if loaded == 0 {
			return nil, os.ErrNotExist
		}
		return &fakeControlHandle{s: s}, nil
	}
	b.provision.load = func(context.Context) error { loaded++; return nil }
	if _, err := b.PrepareOutputs(context.Background(), 1); err != nil || loaded != 1 || opened != 2 {
		t.Fatalf("loads=%d opens=%d %v", loaded, opened, err)
	}
}

func TestReadOnlyPoolIncludesBusyAndRejectsDuplicate(t *testing.T) {
	b, s := provisionFixture(t)
	addExisting(t, s, 40, 1)
	addExisting(t, s, 41, 2)
	b.command = func(ctx context.Context, _ string, args ...string) *exec.Cmd {
		n, _ := strconv.Atoi(filepath.Base(args[1])[5:])
		cfg := s.config[n]
		// CAPTURE-only is an active exclusive_caps producer and still belongs
		// to the persistent pool; no root control file is opened here.
		return fixtureCommand(ctx, fmt.Sprintf("Driver name : v4l2 loopback\nCard type : %s\nDevice Caps : 0x05200001", configLabel(cfg)))
	}
	b.provision.uid = func() (int, int) { return 1000, 1000 }
	pool, err := b.OutputPool(context.Background())
	if err != nil || len(pool) != 2 {
		t.Fatalf("%+v %v", pool, err)
	}
	addExisting(t, s, 42, 1)
	if _, err = b.OutputPool(context.Background()); err == nil {
		t.Fatal("accepted duplicate pool label")
	}
}

func TestLoopbackHeaderLayoutAndExactLabels(t *testing.T) {
	if unsafe.Sizeof(loopbackConfig{}) != 72 || unsafe.Offsetof(loopbackConfig{}.Label) != 8 || unsafe.Offsetof(loopbackConfig{}.AnnounceAllCaps) != 68 {
		t.Fatal("V4L2 loopback ABI layout mismatch")
	}
	for _, label := range []string{"camera-split", "camera-split-0", "camera-split-11", "camera-split-01", "camera-split-evil"} {
		if poolLabelIndex(label) != 0 {
			t.Fatal("unsafe ownership label", label)
		}
	}
	if poolLabelIndex("camera-split-10") != 10 {
		t.Fatal("missing tenth stream")
	}
}
