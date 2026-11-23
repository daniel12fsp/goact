package ram

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	module "bar/components"
	"bar/components/shared"

	module_test "bar/components/testing"
)

// --- readMemInfoImpl tests ---

func TestReadMemInfoImpl_OpenError(t *testing.T) {
	orig := meminfoPath
	defer func() { meminfoPath = orig }()
	meminfoPath = "/nonexistent/path/meminfo"
	_, _, _, err := readMemInfoImpl()
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "failed to open") {
		t.Errorf("expected 'failed to open' in error, got: %v", err)
	}
}

func TestReadMemInfoImpl_Success(t *testing.T) {
	orig := meminfoPath
	defer func() { meminfoPath = orig }()
	meminfoPath = "/proc/meminfo"
	total, _, _, err := readMemInfoImpl()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total == 0 {
		t.Error("expected non-zero total")
	}
}

func TestReadMemInfoImpl_ScannerError(t *testing.T) {
	orig := meminfoPath
	defer func() { meminfoPath = orig }()
	tmpDir := t.TempDir()
	tmpPath := tmpDir + "/meminfo"
	meminfoPath = tmpPath

	// Create a file with a line longer than scanner buffer (default 64KB)
	// to trigger scanner.Err()
	longLine := make([]byte, 100*1024)
	for i := range longLine {
		longLine[i] = 'x'
	}
	if err := os.WriteFile(tmpPath, longLine, 0600); err != nil {
		t.Skipf("unable to create temp file: %v", err)
	}
	_, _, _, err := readMemInfoImpl()
	if err == nil {
		t.Fatal("expected error for oversized line")
	}
}

// closeErrFile implements memFile and returns an error on Close.
type closeErrFile struct {
	*strings.Reader
}

func (f *closeErrFile) Close() error {
	return errors.New("close failed")
}

func TestReadMemInfoImpl_CloseError(t *testing.T) {
	origFn := meminfoOpenFn
	defer func() { meminfoOpenFn = origFn }()

	// Inject an opener that returns a file whose Close() fails.
	meminfoOpenFn = func() (memFile, error) {
		content := "MemTotal:       16384000 kB\nMemFree:        8000000 kB\nMemAvailable:  12000000 kB\n"
		return &closeErrFile{Reader: strings.NewReader(content)}, nil
	}

	total, free, available, err := readMemInfoImpl()
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if total == 0 || free == 0 || available == 0 {
		t.Error("expected non-zero values")
	}
}

func TestReadMemInfoImpl_PartialLines(t *testing.T) {
	orig := meminfoPath
	defer func() { meminfoPath = orig }()
	tmpDir := t.TempDir()
	tmpPath := tmpDir + "/meminfo"
	meminfoPath = tmpPath

	content := []byte("MemTotal:       16384000 kB\nMemFree:        8000000 kB\nMemAvailable:  12000000 kB\n\n")
	if err := os.WriteFile(tmpPath, content, 0600); err != nil {
		t.Skipf("unable to create temp file: %v", err)
	}
	total, free, available, err := readMemInfoImpl()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total == 0 || free == 0 || available == 0 {
		t.Error("expected non-zero values")
	}
}

func TestReadMemInfoImpl_ShortLines(t *testing.T) {
	// Create temp file with short-line content
	orig := meminfoPath
	defer func() { meminfoPath = orig }()
	tmpDir := t.TempDir()
	tmpPath := tmpDir + "/meminfo"
	meminfoPath = tmpPath

	// Use os.WriteFile directly to create a test file
	content := []byte("MemTotal:       16384000 kB\nMemFree:         8000000 kB\nMemAvailable:   12000000 kB\n")
	if err := os.WriteFile(tmpPath, content, 0600); err != nil {
		t.Skipf("unable to create temp file: %v", err)
	}
	total, free, available, err := readMemInfoImpl()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	_ = free
	_ = available
	if total == 0 {
		t.Error("expected non-zero total")
	}
}

// --- readMemInfo wrapper ---

func TestReadMemInfo_Wrapper(t *testing.T) {
	orig := readMemInfoFn
	defer func() { readMemInfoFn = orig }()
	readMemInfoFn = func() (uint64, uint64, uint64, error) {
		return 100, 50, 80, nil
	}
	total, free, available, err := readMemInfo()
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if total != 100 || free != 50 || available != 80 {
		t.Errorf("got %d/%d/%d", total, free, available)
	}
}

// mustRAM is a test helper that type-asserts a module.Component to *Module.
func mustRAM(t *testing.T, c module.Component) *Module {
	t.Helper()
	m, ok := c.(*Module)
	if !ok {
		t.Fatal("type assertion to *Module failed")
	}
	return m
}

// --- WithConfig ---

func TestRamModuleWithConfig(t *testing.T) {
	cfg := defaultConfig()
	cfg.UpdateInterval = 7 * time.Second
	opt := WithConfig(cfg)
	m := &Module{}
	opt(m)
	if m.updateInterval != 7*time.Second {
		t.Errorf("expected 7s, got %v", m.updateInterval)
	}
}

// --- New with opts ---

func TestRamModuleNewWithOpts(t *testing.T) {
	cfg := defaultConfig()
	cfg.Padding = [4]int{9, 9, 9, 9}
	m := mustRAM(t, New(WithConfig(cfg)))
	m.mu.RLock()
	pad := m.padding
	m.mu.RUnlock()
	if pad != [4]int{9, 9, 9, 9} {
		t.Errorf("expected [9,9,9,9], got %v", pad)
	}
}

func TestRamModuleNewNilOpt(t *testing.T) {
	m := New(nil)
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}

func TestRamModuleNewMultipleOpts(t *testing.T) {
	m := mustRAM(t, New(WithConfig(defaultConfig()), nil))
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}

// --- ComponentName / NewComponent ---

func TestRamComponentName(t *testing.T) {
	if RAM.ComponentName() != "ram" {
		t.Errorf("expected 'ram', got %q", RAM.ComponentName())
	}
}

func TestRamNewComponent(t *testing.T) {
	c := RAM.NewComponent()
	if c == nil {
		t.Fatal("expected non-nil component")
	}
}

// --- refreshMemInfo error path ---

func TestRefreshMemInfo_Error(t *testing.T) {
	orig := readMemInfoFn
	defer func() { readMemInfoFn = orig }()
	readMemInfoFn = func() (uint64, uint64, uint64, error) {
		return 0, 0, 0, errors.New("no mem")
	}
	m := mustRAM(t, New())
	m.mu.Lock()
	m.hasMetrics = true
	m.total = 1024
	m.available = 512
	m.mu.Unlock()
	m.refreshMemInfo()
	m.mu.RLock()
	hm := m.hasMetrics
	m.mu.RUnlock()
	if hm {
		t.Error("expected hasMetrics to be false after refresh error")
	}
}

// --- Component tests ---

func TestRamModuleOutput(t *testing.T) {
	m := New()
	ctx := context.Background()
	tree, err := m.Render(ctx)
	if err != nil {
		t.Fatalf("Output() error: %v", err)
	}
	if tree.Root == nil {
		t.Fatal("Output() returned nil root")
	}
}

func TestRamModuleStartStop(t *testing.T) {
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

func TestRamModuleStartStopsAndRestartsPolling(t *testing.T) {
	m := mustRAM(t, New())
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

func TestRamModuleStartTwice(t *testing.T) {
	m := mustRAM(t, New())
	host := module_test.NewMockModuleHost()
	if err := m.Start(context.Background(), host); err != nil {
		t.Fatalf("first Start() error: %v", err)
	}
	if err := m.Start(context.Background(), host); err != nil {
		t.Fatalf("second Start() error: %v", err)
	}
	if err := m.Stop(); err != nil {
		t.Fatalf("Stop() error: %v", err)
	}
}

func TestRamModuleConfigure(t *testing.T) {
	m := mustRAM(t, New())
	cfg := defaultConfig()
	cfg.UpdateInterval = 5 * time.Second
	cfg.Padding = [4]int{1, 2, 3, 4}
	err := m.Configure(cfg)
	if err != nil {
		t.Fatalf("Configure() error: %v", err)
	}
	m.mu.RLock()
	interval := m.updateInterval
	padding := m.padding
	m.mu.RUnlock()
	if interval != 5*time.Second {
		t.Errorf("expected 5s, got %v", interval)
	}
	if padding != [4]int{1, 2, 3, 4} {
		t.Errorf("expected [1,2,3,4], got %v", padding)
	}
}

func TestRamModuleConfigureWrongType(t *testing.T) {
	m := mustRAM(t, New())
	err := m.Configure("not a config")
	if err == nil {
		t.Error("expected error for wrong config type")
	}
}

func TestRamModuleConfigureNil(t *testing.T) {
	m := mustRAM(t, New())
	err := m.Configure(nil)
	if err == nil {
		t.Error("expected error for nil config")
	}
}

func setupRAMModule(t *testing.T) *Module {
	m := mustRAM(t, New())
	m.mu.Lock()
	m.icon = defaultConfig().Icon
	m.iconSrc = defaultConfig().ImageSrc
	m.padding = defaultConfig().Padding
	m.segment = defaultConfig().Segment
	m.hasMetrics = true
	m.mu.Unlock()
	return m
}

func TestRamModuleRenderNoMetrics(t *testing.T) {
	m := setupRAMModule(t)
	m.mu.Lock()
	m.hasMetrics = false
	m.mu.Unlock()
	tree, err := m.Render(context.Background())
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}
	hasErr := false
	for _, child := range tree.Root.Children {
		if child.Text == "Unavailable" {
			hasErr = true
			break
		}
	}
	if !hasErr {
		t.Error("expected Unavailable text in error row")
	}
}

func TestRamModuleRenderTotalZero(t *testing.T) {
	m := setupRAMModule(t)
	m.mu.Lock()
	m.total = 0
	m.available = 0
	m.mu.Unlock()
	tree, err := m.Render(context.Background())
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}
	if tree.Root.Children[1].Text != "Unavailable" {
		t.Errorf("expected Unavailable, got %q", tree.Root.Children[1].Text)
	}
}

func TestRamModuleRenderInvalidAvailable(t *testing.T) {
	m := setupRAMModule(t)
	m.total = 1
	m.available = 2
	tree, err := m.Render(context.Background())
	if err != nil || tree.Root.Children[1].Text != "Unavailable" {
		t.Fatalf("invalid available memory must not underflow: tree=%v err=%v", tree, err)
	}
	m.available = 0
	tree, err = m.Render(context.Background())
	if err != nil || tree.Root.Children[1].Text == "Unavailable" {
		t.Fatalf("valid readings must recover: tree=%v err=%v", tree, err)
	}
}

func TestRamModuleRenderNormal(t *testing.T) {
	m := setupRAMModule(t)
	total := uint64(16 * 1024 * 1024 * 1024)
	available := uint64(8 * 1024 * 1024 * 1024)
	m.mu.Lock()
	m.total = total
	m.available = available
	m.mu.Unlock()
	tree, err := m.Render(context.Background())
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}
	if len(tree.Root.Children) < 2 {
		t.Fatal("expected at least 2 children")
	}
}

func TestRamModuleRenderHighUsageBlinkOn(t *testing.T) {
	m := setupRAMModule(t)
	total := uint64(10 * 1024 * 1024 * 1024)
	available := uint64(1 * 1024 * 1024 * 1024)
	m.mu.Lock()
	m.total = total
	m.available = available
	m.lastBlink = time.Now().Add(-blinkInterval - time.Millisecond)
	m.blinkState = false
	m.mu.Unlock()
	tree, err := m.Render(context.Background())
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}
	if tree.Root == nil {
		t.Fatal("expected non-nil root")
	}
}

func TestRamModuleRenderHighUsageBlinkOff(t *testing.T) {
	m := setupRAMModule(t)
	total := uint64(10 * 1024 * 1024 * 1024)
	available := uint64(1 * 1024 * 1024 * 1024)
	m.mu.Lock()
	m.total = total
	m.available = available
	m.lastBlink = time.Now()
	m.blinkState = true
	m.mu.Unlock()
	tree, err := m.Render(context.Background())
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}
	if tree.Root == nil {
		t.Fatal("expected non-nil root")
	}
}

func TestRamModuleRenderNormalUsageResetsBlink(t *testing.T) {
	m := setupRAMModule(t)
	total := uint64(16 * 1024 * 1024 * 1024)
	available := uint64(14 * 1024 * 1024 * 1024)
	m.mu.Lock()
	m.total = total
	m.available = available
	m.blinkState = true
	m.mu.Unlock()
	_, err := m.Render(context.Background())
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}
	m.mu.RLock()
	if m.blinkState {
		t.Error("expected blinkState to reset")
	}
	m.mu.RUnlock()
}

func TestRamModuleRenderAt80pctBoundary(t *testing.T) {
	m := setupRAMModule(t)
	total := uint64(10 * 1024 * 1024 * 1024)
	available := uint64(2 * 1024 * 1024 * 1024)
	m.mu.Lock()
	m.total = total
	m.available = available
	m.lastBlink = time.Now().Add(-blinkInterval - time.Millisecond)
	m.blinkState = false
	m.mu.Unlock()
	_, err := m.Render(context.Background())
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}
}

func TestRamModuleRenderHighUsageColor(t *testing.T) {
	m := setupRAMModule(t)
	total := uint64(10 * 1024 * 1024 * 1024)
	available := uint64(1 * 1024 * 1024 * 1024)
	m.mu.Lock()
	m.total = total
	m.available = available
	m.lastBlink = time.Now()
	m.blinkState = false
	m.mu.Unlock()
	tree, err := m.Render(context.Background())
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}
	if len(tree.Root.Children) >= 2 && tree.Root.Children[0].Style.Color == nil {
		t.Error("expected icon color for high usage")
	}
}

func TestRamModuleHandleEvent(t *testing.T) {
	m := mustRAM(t, New())
	for i, ev := range []module.UIEvent{
		{Type: module.UIEventButtonPress, Payload: "up"},
		{Type: module.UIEventMotion, Payload: ""},
	} {
		if m.HandleEvent(context.Background(), ev) {
			t.Errorf("HandleEvent(%d) expected false", i)
		}
	}
}

func TestRamModuleDefaultForegroundFallback(t *testing.T) {
	m := setupRAMModule(t)
	m.mu.Lock()
	m.total = 16 * 1024 * 1024 * 1024
	m.available = 8 * 1024 * 1024 * 1024
	m.segment = shared.SegmentConfig{}
	m.mu.Unlock()
	tree, err := m.Render(context.Background())
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}
	if len(tree.Root.Children) < 2 {
		t.Fatal("expected at least 2 children")
	}
}

func TestRamModuleHighUsageForegroundColor(t *testing.T) {
	m := setupRAMModule(t)
	total := uint64(10 * 1024 * 1024 * 1024)
	available := uint64(1 * 1024 * 1024 * 1024)
	m.mu.Lock()
	m.total = total
	m.available = available
	m.lastBlink = time.Now()
	m.blinkState = false
	m.mu.Unlock()
	tree, err := m.Render(context.Background())
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}
	if len(tree.Root.Children) >= 2 && tree.Root.Children[0].Style.Color == nil {
		t.Error("expected icon color")
	}
}

func init() {
}
