package cpu

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	module "bar/components"
	"bar/components/shared"

	module_test "bar/components/testing"
)

const fakeStatData = "cpu  100 0 50 200 10 5 3 0 0 0\n"

func TestCPUModuleOutput(t *testing.T) {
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

func TestCPUModuleStartStop(t *testing.T) {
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

func TestCPUModuleStartStopsAndRestartsPolling(t *testing.T) {
	m := New().(*CPUModule)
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

func TestCPUModuleWithConfigOption(t *testing.T) {
	m := New(WithConfig(componentConfig{UpdateInterval: 5 * time.Second, Icon: "cpuX", ImageSrc: "cpuX.svg", Padding: [4]int{1, 2, 3, 4}})).(*CPUModule)

	if m.updateInterval != 5*time.Second {
		t.Fatalf("expected update interval to be set by option")
	}
	if m.icon != "cpuX" {
		t.Fatalf("expected icon to be set by option")
	}
	if m.iconSrc != "cpuX.svg" {
		t.Fatalf("expected image src to be set by option")
	}
}

// --- New with nil opt ---

func TestCPUModuleNewNilOpt(t *testing.T) {
	m := New(nil)
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}

func TestCPUModuleNewMultipleOpts(t *testing.T) {
	m := New(WithConfig(defaultConfig()), nil).(*CPUModule)
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}

// --- Configure ---

func TestCPUModuleConfigure(t *testing.T) {
	m := New().(*CPUModule)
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

func TestCPUModuleConfigureWrongType(t *testing.T) {
	m := New().(*CPUModule)
	err := m.Configure("not a config")
	if err == nil {
		t.Error("expected error for wrong config type")
	}
}

func TestCPUModuleConfigureNil(t *testing.T) {
	m := New().(*CPUModule)
	err := m.Configure(nil)
	if err == nil {
		t.Error("expected error for nil config")
	}
}

// --- ComponentName / NewComponent ---

func TestCPUComponentName(t *testing.T) {
	if CPU.ComponentName() != "cpu" {
		t.Errorf("expected 'cpu', got %q", CPU.ComponentName())
	}
}

func TestCPUNewComponent(t *testing.T) {
	c := CPU.NewComponent()
	if c == nil {
		t.Fatal("expected non-nil component")
	}
}

// --- refreshUsage ---

func TestRefreshUsage_Error(t *testing.T) {
	orig := cpuReadAllFn
	defer func() { cpuReadAllFn = orig }()
	cpuReadAllFn = func(string) (io.ReadCloser, error) {
		return nil, errors.New("no stat")
	}

	m := New().(*CPUModule)
	m.mu.Lock()
	m.hasUsage = true
	m.usage = 50.0
	m.mu.Unlock()
	m.refreshUsage()
	m.mu.RLock()
	if m.hasUsage {
		t.Error("expected hasUsage to be false after refresh error")
	}
	m.mu.RUnlock()
}

// --- Render ---

func TestRenderNoUsage(t *testing.T) {
	m := New().(*CPUModule)
	m.mu.Lock()
	m.hasUsage = false
	m.icon = defaultConfig().Icon
	m.iconSrc = defaultConfig().ImageSrc
	m.padding = defaultConfig().Padding
	m.segment = defaultConfig().Segment
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	hasErr := false
	for _, child := range tree.Root.Children {
		if child.Text == "ERR" {
			hasErr = true
			break
		}
	}
	if !hasErr {
		t.Error("expected ERR text when hasUsage=false")
	}
}

func TestRenderWithUsage(t *testing.T) {
	m := New().(*CPUModule)
	m.mu.Lock()
	m.hasUsage = true
	m.usage = 42.5
	m.icon = defaultConfig().Icon
	m.iconSrc = defaultConfig().ImageSrc
	m.padding = defaultConfig().Padding
	m.segment = defaultConfig().Segment
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	if len(tree.Root.Children) < 2 {
		t.Fatal("expected at least 2 children")
	}
	textNode := tree.Root.Children[1]
	if textNode.Text != "42%" {
		t.Errorf("expected '42%%', got %q", textNode.Text)
	}
}

func TestRenderNilForeground(t *testing.T) {
	m := New().(*CPUModule)
	m.mu.Lock()
	m.hasUsage = true
	m.usage = 30.0
	m.icon = defaultConfig().Icon
	m.iconSrc = defaultConfig().ImageSrc
	m.padding = defaultConfig().Padding
	m.segment = shared.SegmentConfig{}
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	if len(tree.Root.Children) < 2 {
		t.Fatal("expected at least 2 children")
	}
}

// --- HandleEvent ---

func TestCPUHandleEvent(t *testing.T) {
	m := New().(*CPUModule)
	for _, ev := range []module.UIEvent{
		{Type: module.UIEventButtonPress, Payload: "up"},
		{Type: module.UIEventMotion, Payload: ""},
	} {
		if m.HandleEvent(context.Background(), ev) {
			t.Error("HandleEvent should always return false")
		}
	}
}

// --- CPUTracker tests ---

func TestCPUTracker_OpenError(t *testing.T) {
	orig := cpuReadAllFn
	origPath := cpuStatPath
	defer func() {
		cpuReadAllFn = orig
		cpuStatPath = origPath
	}()
	cpuStatPath = "/nonexistent/stat"
	var tracker CPUTracker
	_, err := tracker.readCPUUsage()
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "failed to open") {
		t.Errorf("expected 'failed to open' in error, got: %v", err)
	}
}

func TestCPUTracker_SecondCall(t *testing.T) {
	orig := cpuReadAllFn
	defer func() { cpuReadAllFn = orig }()

	var callCount int
	cpuReadAllFn = func(string) (io.ReadCloser, error) {
		callCount++
		// First call: 100 total, 50 idle -> prevCPU = {idle:50, total:100}
		// Second call: 200 total, 80 idle -> deltaIdle=30, deltaTotal=100 -> usage=70%
		data := "cpu  10 20 30 50 0 0 0 0 0 0\n"
		if callCount == 1 {
			data = "cpu  10 20 30 50 0 0 0 0 0 0\n"
		} else {
			data = "cpu  20 30 40 80 0 0 0 0 0 0\n"
		}
		return io.NopCloser(strings.NewReader(data)), nil
	}

	var tracker CPUTracker
	// First call should return 0 (first sample)
	usage, err := tracker.readCPUUsage()
	if err != nil {
		t.Fatalf("first call error: %v", err)
	}
	if usage != 0 {
		t.Errorf("first call usage = %f, want 0", usage)
	}

	// Second call should compute delta
	usage, err = tracker.readCPUUsage()
	if err != nil {
		t.Fatalf("second call error: %v", err)
	}
	// deltaIdle=80-50=30, deltaTotal=170-110=60 (idle=80, total=170)
	// Actually: idle=80 because field 4, total=10+20+30+80+0+0+0+0=140
	// Wait let me recalc:
	// First: idle=50 (field 4), total=10+20+30+50=110
	// Second: idle=80 (field 4), total=20+30+40+80=170
	// deltaIdle=30, deltaTotal=60, usage=(60-30)/60*100=50%
	if usage <= 0 {
		t.Errorf("second call usage = %f, want > 0", usage)
	}
}

func TestCPUTracker_DeltaTotalZero(t *testing.T) {
	orig := cpuReadAllFn
	defer func() { cpuReadAllFn = orig }()

	var callCount int
	cpuReadAllFn = func(string) (io.ReadCloser, error) {
		callCount++
		// Both calls: same values
		return io.NopCloser(strings.NewReader("cpu  10 20 30 50 0 0 0 0 0 0\n")), nil
	}

	var tracker CPUTracker
	tracker.readCPUUsage() // first call -> sets prevCPU
	usage, err := tracker.readCPUUsage()
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if usage != 0 {
		t.Errorf("deltaTotal=0 should return 0, got %f", usage)
	}
}

func TestCPUTracker_ScannerError(t *testing.T) {
	orig := cpuReadAllFn
	defer func() { cpuReadAllFn = orig }()

	cpuReadAllFn = func(string) (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader("")), nil
	}

	var tracker CPUTracker
	_, err := tracker.readCPUUsage()
	if err == nil {
		t.Fatal("expected error for empty file")
	}
}

func TestCPUTracker_ShortLine(t *testing.T) {
	orig := cpuReadAllFn
	defer func() { cpuReadAllFn = orig }()

	cpuReadAllFn = func(string) (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader("cpu")), nil
	}

	var tracker CPUTracker
	_, err := tracker.readCPUUsage()
	if err == nil {
		t.Fatal("expected error for short cpu line")
	}
}

func TestCPUTracker_CloseError(t *testing.T) {
	orig := cpuReadAllFn
	defer func() { cpuReadAllFn = orig }()

	cpuReadAllFn = func(string) (io.ReadCloser, error) {
		return &closeErrorReader{Reader: strings.NewReader("cpu  100 0 50 200 0 0 0 0 0 0\n")}, nil
	}

	var tracker CPUTracker
	_, err := tracker.readCPUUsage()
	if err != nil {
		t.Fatalf("close error should not affect result: %v", err)
	}
}

type closeErrorReader struct {
	*strings.Reader
}

func (r *closeErrorReader) Close() error {
	return errors.New("close error")
}
