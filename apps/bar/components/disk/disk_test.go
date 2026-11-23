package disk

import (
	"context"
	"errors"
	"testing"
	"time"

	module "bar/components"
	"bar/components/shared"

	module_test "bar/components/testing"
)

// --- readDiskUsageImpl tests ---

func TestReadDiskUsageImpl_BadMount(t *testing.T) {
	_, _, err := readDiskUsageImpl("/nonexistent_xyz_mount_point_12345")
	if err == nil {
		t.Fatal("expected error for bad mount point")
	}
}

func TestReadDiskUsageImpl_Success(t *testing.T) {
	used, total, err := readDiskUsageImpl("/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total == 0 {
		t.Error("expected non-zero total")
	}
	_ = used
}

// --- readDiskUsage wrapper ---

func TestReadDiskUsage_Wrapper(t *testing.T) {
	orig := readDiskUsageFn
	defer func() { readDiskUsageFn = orig }()
	readDiskUsageFn = func(mount string) (uint64, uint64, error) {
		return 100, 200, nil
	}
	used, total, err := readDiskUsage("/data")
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if used != 100 || total != 200 {
		t.Errorf("got used=%d total=%d, want 100/200", used, total)
	}
}

// --- Component tests ---

func TestDiskModuleOutput(t *testing.T) {
	m := New()
	ctx := context.Background()
	tree, err := m.Render(ctx)
	if err != nil {
		t.Fatalf("Output() error: %v", err)
	}
	if tree.Root == nil {
		t.Fatal("Output() returned nil root")
	}
	if tree.Root.Type != 0 {
		t.Errorf("expected container node type, got %v", tree.Root.Type)
	}
	if len(tree.Root.Children) < 2 {
		t.Fatal("Output() missing children nodes")
	}
}

func TestDiskModuleStartStop(t *testing.T) {
	m := New()
	ctx := context.Background()
	host := module_test.NewMockModuleHost()
	err := m.Start(ctx, host)
	if err != nil {
		t.Fatalf("Start() error: %v", err)
	}
	err = m.Stop()
	if err != nil {
		t.Fatalf("Stop() error: %v", err)
	}
}

func TestDiskModuleStartStopsAndRestartsPolling(t *testing.T) {
	m := New().(*Module)
	host := module_test.NewMockModuleHost()
	if err := m.Start(context.Background(), host); err != nil {
		t.Fatalf("Start() error: %v", err)
	}
	if err := m.Stop(); err != nil {
		t.Fatalf("Stop() error: %v", err)
	}
	if err := m.Start(context.Background(), host); err != nil {
		t.Fatalf("second Start() error: %v", err)
	}
	if err := m.Stop(); err != nil {
		t.Fatalf("final Stop() error: %v", err)
	}
}

func TestDiskModuleStartTwice(t *testing.T) {
	m := New().(*Module)
	host := module_test.NewMockModuleHost()
	if err := m.Start(context.Background(), host); err != nil {
		t.Fatalf("first Start() error: %v", err)
	}
	if err := m.Start(context.Background(), host); err != nil {
		t.Fatalf("second Start() error: %v", err)
	}
	m.Stop()
}

func TestDiskModuleConfigure(t *testing.T) {
	m := New().(*Module)
	cfg := defaultConfig()
	cfg.MountPoint = "/home"
	cfg.UpdateInterval = 60 * time.Second
	cfg.Padding = [4]int{1, 2, 3, 4}
	err := m.Configure(cfg)
	if err != nil {
		t.Fatalf("Configure() error: %v", err)
	}
	m.mu.RLock()
	mount := m.mountPoint
	interval := m.updateInterval
	padding := m.padding
	m.mu.RUnlock()
	if mount != "/home" {
		t.Errorf("expected mount /home, got %q", mount)
	}
	if interval != 60*time.Second {
		t.Errorf("expected 60s, got %v", interval)
	}
	if padding != [4]int{1, 2, 3, 4} {
		t.Errorf("expected [1,2,3,4], got %v", padding)
	}
}

func TestDiskModuleConfigureWrongType(t *testing.T) {
	m := New().(*Module)
	err := m.Configure("not a config")
	if err == nil {
		t.Error("expected error for wrong config type")
	}
}

func TestDiskModuleConfigureNil(t *testing.T) {
	m := New().(*Module)
	err := m.Configure(nil)
	if err == nil {
		t.Error("expected error for nil config")
	}
}

func TestDiskModuleNewNilOpt(t *testing.T) {
	m := New(nil)
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}

func TestDiskModuleNewWithOpts(t *testing.T) {
	cfg := defaultConfig()
	cfg.MountPoint = "/data"
	m := New(WithConfig(cfg)).(*Module)
	m.mu.RLock()
	mount := m.mountPoint
	m.mu.RUnlock()
	if mount != "/data" {
		t.Errorf("expected /data, got %q", mount)
	}
}

func TestDiskModuleNewMultipleOpts(t *testing.T) {
	m := New(WithConfig(defaultConfig()), nil).(*Module)
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}

func TestDiskComponentName(t *testing.T) {
	if Disk.ComponentName() != "disk" {
		t.Errorf("expected 'disk', got %q", Disk.ComponentName())
	}
}

func TestDiskNewComponent(t *testing.T) {
	c := Disk.NewComponent()
	if c == nil {
		t.Fatal("expected non-nil component")
	}
}

// --- refreshDiskUsage error ---

func TestRefreshDiskUsage_Error(t *testing.T) {
	orig := readDiskUsageFn
	defer func() { readDiskUsageFn = orig }()
	readDiskUsageFn = func(mount string) (uint64, uint64, error) {
		return 0, 0, errors.New("disk error")
	}
	m := New().(*Module)
	m.mu.Lock()
	m.hasMetrics = true
	m.used = 100
	m.total = 200
	m.mu.Unlock()
	m.refreshDiskUsage()
	m.mu.RLock()
	hm := m.hasMetrics
	m.mu.RUnlock()
	if hm {
		t.Error("expected hasMetrics to be false after refresh error")
	}
}

// --- Render tests ---

func setupDiskModule() *Module {
	m := New().(*Module)
	m.mu.Lock()
	m.mountPoint = "/"
	m.icon = defaultConfig().Icon
	m.iconSrc = defaultConfig().ImageSrc
	m.padding = defaultConfig().Padding
	m.segment = defaultConfig().Segment
	m.hasMetrics = true
	m.mu.Unlock()
	return m
}

func TestDiskModuleRenderNoMetrics(t *testing.T) {
	m := setupDiskModule()
	m.mu.Lock()
	m.hasMetrics = false
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	hasErr := false
	for _, child := range tree.Root.Children {
		if child.Text == "Unavailable" {
			hasErr = true
			break
		}
	}
	if !hasErr {
		t.Error("expected Unavailable text")
	}
}

func TestDiskModuleRenderTotalZero(t *testing.T) {
	m := setupDiskModule()
	m.mu.Lock()
	m.total = 0
	m.used = 0
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	if tree.Root.Children[1].Text != "Unavailable" {
		t.Errorf("expected Unavailable, got %q", tree.Root.Children[1].Text)
	}
}

func TestDiskModuleRenderInvalidUsage(t *testing.T) {
	m := setupDiskModule()
	m.total = 1
	m.used = 2
	tree, err := m.Render(context.Background())
	if err != nil || tree.Root.Children[1].Text != "Unavailable" {
		t.Fatalf("invalid disk usage must not exceed 100%%: tree=%v err=%v", tree, err)
	}
	m.used = 0
	tree, err = m.Render(context.Background())
	if err != nil || tree.Root.Children[1].Text == "Unavailable" {
		t.Fatalf("valid readings must recover: tree=%v err=%v", tree, err)
	}
}

func TestDiskModuleRenderNormal(t *testing.T) {
	m := setupDiskModule()
	total := uint64(100 * 1024 * 1024 * 1024)
	used := uint64(30 * 1024 * 1024 * 1024)
	m.mu.Lock()
	m.total = total
	m.used = used
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	if len(tree.Root.Children) < 2 {
		t.Fatal("expected at least 2 children")
	}
}

func TestDiskModuleRenderSmallDisk(t *testing.T) {
	m := setupDiskModule()
	total := uint64(1 * 1024 * 1024 * 1024)
	used := uint64(500 * 1024 * 1024)
	m.mu.Lock()
	m.total = total
	m.used = used
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	if len(tree.Root.Children) < 2 {
		t.Fatal("expected at least 2 children")
	}
}

func TestDiskModuleRenderLargeDisk(t *testing.T) {
	m := setupDiskModule()
	total := uint64(1024 * 1024 * 1024 * 1024)
	used := uint64(500 * 1024 * 1024 * 1024)
	m.mu.Lock()
	m.total = total
	m.used = used
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	if len(tree.Root.Children) < 2 {
		t.Fatal("expected at least 2 children")
	}
}

func TestDiskModuleRenderNearFull(t *testing.T) {
	m := setupDiskModule()
	total := uint64(100 * 1024 * 1024 * 1024)
	used := uint64(95 * 1024 * 1024 * 1024)
	m.mu.Lock()
	m.total = total
	m.used = used
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	if len(tree.Root.Children) < 2 {
		t.Fatal("expected at least 2 children")
	}
}

func TestDiskModuleHandleEvent(t *testing.T) {
	m := New().(*Module)
	for i, ev := range []module.UIEvent{
		{Type: module.UIEventButtonPress, Payload: "up"},
		{Type: module.UIEventMotion, Payload: ""},
	} {
		if m.HandleEvent(context.Background(), ev) {
			t.Errorf("HandleEvent(%d) expected false", i)
		}
	}
}

func TestDiskModuleRenderWithNilForeground(t *testing.T) {
	m := setupDiskModule()
	total := uint64(100 * 1024 * 1024 * 1024)
	used := uint64(30 * 1024 * 1024 * 1024)
	m.mu.Lock()
	m.total = total
	m.used = used
	m.segment = shared.SegmentConfig{}
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	if len(tree.Root.Children) < 2 {
		t.Fatal("expected at least 2 children")
	}
}

func TestDiskModuleWithConfig(t *testing.T) {
	cfg := defaultConfig()
	cfg.MountPoint = "/data"
	opt := WithConfig(cfg)
	m := setupDiskModule()
	opt(m)
	m.mu.RLock()
	mount := m.mountPoint
	m.mu.RUnlock()
	if mount != "/data" {
		t.Errorf("expected mount /data, got %q", mount)
	}
}

func init() {
}
