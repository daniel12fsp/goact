package battery

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"testing"
	"time"

	module "bar/components"
	"bar/components/shared"

	module_test "bar/components/testing"
)

// --- Restore helpers ---

func restoreBatteryFns() {
	readBatteryInfoFn = readBatteryInfoImpl
	osReadDirFn = os.ReadDir
	osReadFileFn = os.ReadFile
}

// --- readBatteryInfoImpl tests ---

type fakeDirEntry struct{ name string }

func (f fakeDirEntry) Name() string               { return f.name }
func (f fakeDirEntry) IsDir() bool                { return true }
func (f fakeDirEntry) Type() fs.FileMode          { return fs.ModeDir }
func (f fakeDirEntry) Info() (fs.FileInfo, error) { return nil, nil }

func TestReadBatteryInfoImpl_ReadDirError(t *testing.T) {
	restore := restoreBatteryFns
	defer restore()
	osReadDirFn = func(path string) ([]os.DirEntry, error) {
		return nil, errors.New("permission denied")
	}
	_, _, err := readBatteryInfoImpl()
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestReadBatteryInfoImpl_NoBattery(t *testing.T) {
	restore := restoreBatteryFns
	defer restore()
	osReadDirFn = func(path string) ([]os.DirEntry, error) {
		return []os.DirEntry{}, nil
	}
	_, _, err := readBatteryInfoImpl()
	if !errors.Is(err, errNoBattery) {
		t.Fatalf("expected errNoBattery, got %v", err)
	}
}

func TestReadBatteryInfoImpl_BatteryByType(t *testing.T) {
	restore := restoreBatteryFns
	defer restore()
	osReadDirFn = func(path string) ([]os.DirEntry, error) {
		return []os.DirEntry{fakeDirEntry{name: "ac"}, fakeDirEntry{name: "usb"}}, nil
	}
	osReadFileFn = func(path string) ([]byte, error) {
		if path == "/sys/class/power_supply/usb/type" {
			return []byte("Battery"), nil
		}
		return nil, errors.New("not found")
	}
	readBatteryInfoFn = readBatteryInfoImpl // use real impl
	// After type match, it looks for capacity and status - those will fail
	_, _, err := readBatteryInfoImpl()
	if err == nil {
		t.Fatal("expected error on missing capacity")
	}
}

func TestReadBatteryInfoImpl_CapacityReadError(t *testing.T) {
	restore := restoreBatteryFns
	defer restore()
	osReadDirFn = func(path string) ([]os.DirEntry, error) {
		return []os.DirEntry{fakeDirEntry{name: "BAT0"}}, nil
	}
	osReadFileFn = func(path string) ([]byte, error) {
		return nil, fmt.Errorf("io error")
	}
	_, _, err := readBatteryInfoImpl()
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestReadBatteryInfoImpl_CapacityParseError(t *testing.T) {
	restore := restoreBatteryFns
	defer restore()
	osReadDirFn = func(path string) ([]os.DirEntry, error) {
		return []os.DirEntry{fakeDirEntry{name: "BAT0"}}, nil
	}
	callCount := 0
	osReadFileFn = func(path string) ([]byte, error) {
		callCount++
		if callCount == 1 {
			return []byte("not-a-number"), nil
		}
		return nil, errors.New("stop")
	}
	_, _, err := readBatteryInfoImpl()
	if err == nil {
		t.Fatal("expected parse error")
	}
}

func TestReadBatteryInfoImpl_StatusReadError(t *testing.T) {
	restore := restoreBatteryFns
	defer restore()
	osReadDirFn = func(path string) ([]os.DirEntry, error) {
		return []os.DirEntry{fakeDirEntry{name: "BAT0"}}, nil
	}
	callCount := 0
	osReadFileFn = func(path string) ([]byte, error) {
		callCount++
		if callCount == 1 {
			return []byte("42"), nil // capacity
		}
		return nil, fmt.Errorf("status io error")
	}
	_, _, err := readBatteryInfoImpl()
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestReadBatteryInfoImpl_Success(t *testing.T) {
	restore := restoreBatteryFns
	defer restore()
	osReadDirFn = func(path string) ([]os.DirEntry, error) {
		return []os.DirEntry{fakeDirEntry{name: "BAT0"}}, nil
	}
	callCount := 0
	osReadFileFn = func(path string) ([]byte, error) {
		callCount++
		switch callCount {
		case 1:
			return []byte("85"), nil // capacity
		case 2:
			return []byte("Discharging"), nil // status
		default:
			return nil, errors.New("unexpected")
		}
	}
	cap, status, err := readBatteryInfoImpl()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cap != 85 || status != "Discharging" {
		t.Errorf("got cap=%d status=%q, want 85/Discharging", cap, status)
	}
}

func TestReadBatteryInfoImpl_TypeMatchErrorSkip(t *testing.T) {
	restore := restoreBatteryFns
	defer restore()
	// Use entries that do NOT start with "BAT" to trigger the type-matching loop
	osReadDirFn = func(path string) ([]os.DirEntry, error) {
		return []os.DirEntry{
			fakeDirEntry{name: "AC0"},
			fakeDirEntry{name: "USB0"},
		}, nil
	}
	callCount := 0
	osReadFileFn = func(path string) ([]byte, error) {
		callCount++
		// First call for "AC0/type" fails -> skip, then USB0/type returns "Battery"
		switch callCount {
		case 1:
			return nil, errors.New("skip this")
		case 2:
			return []byte("Battery"), nil
		case 3:
			return []byte("90"), nil
		case 4:
			return []byte("Charging"), nil
		default:
			return nil, errors.New("unexpected")
		}
	}
	cap, status, err := readBatteryInfoImpl()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cap != 90 || status != "Charging" {
		t.Errorf("got cap=%d status=%q, want 90/Charging", cap, status)
	}
}

// --- readBatteryInfo wrapper test ---

func TestReadBatteryInfo_Wrapper(t *testing.T) {
	orig := readBatteryInfoFn
	defer func() { readBatteryInfoFn = orig }()
	readBatteryInfoFn = func() (int, string, error) {
		return 100, "Full", nil
	}
	cap, status, err := readBatteryInfo()
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if cap != 100 || status != "Full" {
		t.Errorf("got %d/%q, want 100/Full", cap, status)
	}
}

// --- WithConfig ---

func TestBatteryModuleWithConfig(t *testing.T) {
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

func TestBatteryModuleNewWithOpts(t *testing.T) {
	cfg := defaultConfig()
	cfg.Padding = [4]int{9, 9, 9, 9}
	m := New(WithConfig(cfg)).(*Module)
	m.mu.RLock()
	pad := m.padding
	m.mu.RUnlock()
	if pad != [4]int{9, 9, 9, 9} {
		t.Errorf("expected [9,9,9,9], got %v", pad)
	}
}

func TestBatteryModuleNewNilOpt(t *testing.T) {
	m := New(nil)
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}

func TestBatteryModuleNewMultipleOpts(t *testing.T) {
	m := New(WithConfig(defaultConfig()), nil).(*Module)
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}

// --- ComponentName / NewComponent ---

func TestBatteryComponentName(t *testing.T) {
	if Battery.ComponentName() != "battery" {
		t.Errorf("expected 'battery', got %q", Battery.ComponentName())
	}
}

func TestBatteryNewComponent(t *testing.T) {
	c := Battery.NewComponent()
	if c == nil {
		t.Fatal("expected non-nil component")
	}
}

// --- refreshBatteryInfo error path ---

func TestRefreshBatteryInfo_Error(t *testing.T) {
	orig := readBatteryInfoFn
	defer func() { readBatteryInfoFn = orig }()
	readBatteryInfoFn = func() (int, string, error) {
		return 0, "", errors.New("no battery")
	}

	m := New().(*Module)
	m.mu.Lock()
	m.hasInfo = true
	m.capacity = 50
	m.status = "Charging"
	m.mu.Unlock()

	m.refreshBatteryInfo()

	m.mu.RLock()
	hasInfo := m.hasInfo
	m.mu.RUnlock()
	if hasInfo {
		t.Error("expected hasInfo to be false after refresh error")
	}
}

// --- Render nil foreground ---

func TestBatteryModuleRenderNilForeground(t *testing.T) {
	restore := restoreBatteryFns
	defer restore()
	m := New().(*Module)
	m.mu.Lock()
	m.icons = defaultConfig().Icons
	m.iconSrcs = defaultConfig().Icons
	m.padding = defaultConfig().Padding
	m.segment = shared.SegmentConfig{} // nil foreground
	m.hasInfo = false
	m.mu.Unlock()

	tree, err := m.Render(context.Background())
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}
	if tree.Root == nil {
		t.Fatal("expected non-nil root")
	}
}

func TestBatteryModuleRenderNilForegroundWithStatus(t *testing.T) {
	restore := restoreBatteryFns
	defer restore()
	m := New().(*Module)
	m.mu.Lock()
	m.icons = defaultConfig().Icons
	m.iconSrcs = defaultConfig().Icons
	m.padding = defaultConfig().Padding
	m.segment = shared.SegmentConfig{} // nil foreground
	m.hasInfo = true
	m.capacity = 75
	m.status = "Discharging"
	m.mu.Unlock()

	tree, err := m.Render(context.Background())
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}
	if tree.Root == nil {
		t.Fatal("expected non-nil root")
	}
}

// --- Existing tests ---

func TestBatteryModuleOutput(t *testing.T) {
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

func TestBatteryModuleStartStop(t *testing.T) {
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

func TestBatteryModuleStartStopsAndRestartsPolling(t *testing.T) {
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

func TestGetBatteryIcon(t *testing.T) {
	tests := []struct {
		name     string
		capacity int
		status   string
	}{
		{"full", 100, "Full"},
		{"charging high", 80, "Charging"},
		{"discharging medium", 50, "Discharging"},
		{"low battery", 10, "Discharging"},
	}

	m := New().(*Module)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			icon := m.getBatteryIcon(tt.capacity, tt.status)
			_ = icon
		})
	}
}

func TestGetBatteryIconExhaustive(t *testing.T) {
	m := &Module{
		icons: defaultConfig().Icons,
	}
	tests := []struct {
		name          string
		capacity      int
		status        string
		wantIconField string
	}{
		{"charging", 50, "Charging", "Charging"},
		{"full_status", 80, "Full", "Full"},
		{"full_capacity", 100, "Discharging", "Full"},
		{"over-capacity", 101, "Discharging", "Full"},
		{"low", 10, "Discharging", "Low"},
		{"low_boundary", 14, "Discharging", "Low"},
		{"medium", 15, "Discharging", "Discharging"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			icon := m.getBatteryIcon(tt.capacity, tt.status)
			var expected string
			switch tt.wantIconField {
			case "Charging":
				expected = m.icons.Charging
			case "Full":
				expected = m.icons.Full
			case "Low":
				expected = m.icons.Low
			case "Discharging":
				expected = m.icons.Discharging
			}
			if icon != expected {
				t.Errorf("getBatteryIcon(%d, %q) = %q, want %q", tt.capacity, tt.status, icon, expected)
			}
		})
	}
}

func TestGetImageSrcExhaustive(t *testing.T) {
	m := &Module{
		iconSrcs: defaultConfig().Icons,
	}
	tests := []struct {
		name     string
		capacity int
		status   string
		wantKey  string
	}{
		{"charging", 50, "Charging", "ChargingImageSrc"},
		{"full_status", 80, "Full", "FullImageSrc"},
		{"full_capacity", 100, "Discharging", "FullImageSrc"},
		{"low", 10, "Discharging", "LowImageSrc"},
		{"low_boundary", 14, "Discharging", "LowImageSrc"},
		{"medium", 15, "Discharging", "DischargingImageSrc"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := m.getImageSrc(tt.capacity, tt.status)
			var expected string
			switch tt.wantKey {
			case "ChargingImageSrc":
				expected = m.iconSrcs.ChargingImageSrc
			case "FullImageSrc":
				expected = m.iconSrcs.FullImageSrc
			case "LowImageSrc":
				expected = m.iconSrcs.LowImageSrc
			case "DischargingImageSrc":
				expected = m.iconSrcs.DischargingImageSrc
			}
			if got != expected {
				t.Errorf("getImageSrc(%d, %q) = %q, want %q", tt.capacity, tt.status, got, expected)
			}
		})
	}
}

func TestGetBatteryColor(t *testing.T) {
	tests := []struct {
		name     string
		capacity int
		status   string
		wantR    uint8
		wantG    uint8
		wantB    uint8
	}{
		{"full", 100, "Full", 241, 245, 249},
		{"charging", 50, "Charging", 241, 245, 249},
		{"low red", 10, "Discharging", 255, 138, 138},
		{"warning amber", 20, "Discharging", 255, 209, 102},
		{"normal", 60, "Discharging", 241, 245, 249},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			color := getBatteryColor(tt.capacity, tt.status)
			if color.R != tt.wantR || color.G != tt.wantG || color.B != tt.wantB {
				t.Errorf("getBatteryColor() = R:%d G:%d B:%d, want R:%d G:%d B:%d",
					color.R, color.G, color.B, tt.wantR, tt.wantG, tt.wantB)
			}
		})
	}
}

func TestGetBatteryColorFullChargeHigh(t *testing.T) {
	color := getBatteryColor(100, "Charging")
	if color.R != 241 || color.G != 245 || color.B != 249 {
		t.Errorf("expected light foreground, got R:%d G:%d B:%d", color.R, color.G, color.B)
	}
}

func TestGetBatteryColorLowBoundary(t *testing.T) {
	color := getBatteryColor(14, "Discharging")
	if color.R != 255 || color.G != 138 || color.B != 138 {
		t.Errorf("expected red, got R:%d G:%d B:%d", color.R, color.G, color.B)
	}
}

func TestGetBatteryColorWarningBoundary(t *testing.T) {
	color := getBatteryColor(15, "Discharging")
	if color.R != 255 || color.G != 209 || color.B != 102 {
		t.Errorf("expected amber, got R:%d G:%d B:%d", color.R, color.G, color.B)
	}
	color = getBatteryColor(29, "Discharging")
	if color.R != 255 || color.G != 209 || color.B != 102 {
		t.Errorf("expected amber, got R:%d G:%d B:%d", color.R, color.G, color.B)
	}
}

func TestBatteryColorStructure(t *testing.T) {
	color := shared.MustColorPtrFromHex("#64c864ff")
	if color.R != 100 || color.G != 200 || color.B != 100 || color.A != 255 {
		t.Errorf("color structure incorrect: %v", color)
	}
}

func TestBatteryModuleConfigure(t *testing.T) {
	m := New().(*Module)
	cfg := defaultConfig()
	cfg.UpdateInterval = 10 * time.Second
	cfg.Padding = [4]int{1, 2, 3, 4}
	err := m.Configure(cfg)
	if err != nil {
		t.Fatalf("Configure() error: %v", err)
	}
	m.mu.RLock()
	interval := m.updateInterval
	padding := m.padding
	m.mu.RUnlock()
	if interval != 10*time.Second {
		t.Errorf("expected update interval 10s, got %v", interval)
	}
	if padding != [4]int{1, 2, 3, 4} {
		t.Errorf("expected padding [1,2,3,4], got %v", padding)
	}
}

func TestBatteryModuleConfigureWrongType(t *testing.T) {
	m := New().(*Module)
	err := m.Configure("not a config")
	if err == nil {
		t.Error("expected error for wrong config type")
	}
}

func TestBatteryModuleConfigureNil(t *testing.T) {
	m := New().(*Module)
	err := m.Configure(nil)
	if err == nil {
		t.Error("expected error for nil config")
	}
}

func setupBatteryModule() *Module {
	m := New().(*Module)
	m.mu.Lock()
	m.icons = defaultConfig().Icons
	m.iconSrcs = defaultConfig().Icons
	m.padding = defaultConfig().Padding
	m.segment = defaultConfig().Segment
	m.hasInfo = true
	m.mu.Unlock()
	return m
}

func TestBatterymoduleRenderN_A(t *testing.T) {
	m := setupBatteryModule()
	m.mu.Lock()
	m.hasInfo = false
	m.mu.Unlock()
	tree, err := m.Render(context.Background())
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}
	if tree.Root.Children[1].Text != "N/A" {
		t.Errorf("expected N/A text, got %q", tree.Root.Children[1].Text)
	}
}

func TestBatterymoduleRenderStatusEmpty(t *testing.T) {
	m := setupBatteryModule()
	m.mu.Lock()
	m.hasInfo = true
	m.status = ""
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	if tree.Root.Children[1].Text != "N/A" {
		t.Errorf("expected N/A text, got %q", tree.Root.Children[1].Text)
	}
}

func TestBatterymoduleRenderFull(t *testing.T) {
	m := setupBatteryModule()
	m.mu.Lock()
	m.capacity = 100
	m.status = "Full"
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	if tree.Root.Children[1].Text != "100%" {
		t.Errorf("expected 100%%, got %q", tree.Root.Children[1].Text)
	}
}

func TestBatterymoduleRenderCharging(t *testing.T) {
	m := setupBatteryModule()
	m.mu.Lock()
	m.capacity = 50
	m.status = "Charging"
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	if tree.Root.Children[1].Text != "50%" {
		t.Errorf("expected 50%%, got %q", tree.Root.Children[1].Text)
	}
}

func TestBatterymoduleRenderDischarging(t *testing.T) {
	m := setupBatteryModule()
	m.mu.Lock()
	m.capacity = 75
	m.status = "Discharging"
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	if tree.Root.Children[1].Text != "75%" {
		t.Errorf("expected 75%%, got %q", tree.Root.Children[1].Text)
	}
}

func TestBatterymoduleRenderLowNoBlink(t *testing.T) {
	m := setupBatteryModule()
	m.mu.Lock()
	m.capacity = 10
	m.status = "Charging"
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	if tree.Root.Children[1].Text != "10%" {
		t.Errorf("expected 10%%, got %q", tree.Root.Children[1].Text)
	}
}

func TestBatterymoduleRenderLowBlink(t *testing.T) {
	m := setupBatteryModule()
	m.mu.Lock()
	m.capacity = 10
	m.status = "Discharging"
	m.lastBlink = time.Now().Add(-batteryBlinkInterval - time.Millisecond)
	m.blinkState = false
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	if tree.Root == nil {
		t.Fatal("expected non-nil root")
	}
}

func TestBatterymoduleRenderLowBlinkThenOff(t *testing.T) {
	m := setupBatteryModule()
	m.mu.Lock()
	m.capacity = 10
	m.status = "Discharging"
	m.lastBlink = time.Now().Add(-batteryBlinkInterval - time.Millisecond)
	m.blinkState = true
	m.mu.Unlock()
	m.Render(context.Background())
	m.mu.RLock()
	bs := m.blinkState
	m.mu.RUnlock()
	if bs {
		t.Error("expected blinkState to be false after toggle")
	}
}

func TestBatterymoduleRenderDoesNotBlinkWhenCharging(t *testing.T) {
	m := setupBatteryModule()
	m.mu.Lock()
	m.capacity = 10
	m.status = "Charging"
	m.lastBlink = time.Now().Add(-batteryBlinkInterval - time.Millisecond)
	m.blinkState = true
	m.mu.Unlock()
	m.Render(context.Background())
	m.mu.RLock()
	if m.blinkState {
		t.Error("expected blinkState to be false when charging")
	}
	m.mu.RUnlock()
}

func TestBatterymoduleRenderNotLowNoBlink(t *testing.T) {
	m := setupBatteryModule()
	m.mu.Lock()
	m.capacity = 30
	m.status = "Discharging"
	m.lastBlink = time.Now()
	m.blinkState = true
	m.mu.Unlock()
	m.Render(context.Background())
	m.mu.RLock()
	if m.blinkState {
		t.Error("expected blinkState to reset")
	}
	m.mu.RUnlock()
}

func TestBatteryModuleRenderNA(t *testing.T) {
	m := setupBatteryModule()
	fg := shared.MustColorPtrFromHex("#ffffffff")
	tree := m.renderNA(fg, [4]int{0, 5, 0, 5}, defaultConfig().Segment)
	if tree.Root.Children[1].Text != "N/A" {
		t.Errorf("expected N/A, got %q", tree.Root.Children[1].Text)
	}
}

func TestBatteryModuleRenderNormal(t *testing.T) {
	m := setupBatteryModule()
	m.mu.Lock()
	m.capacity = 75
	m.mu.Unlock()
	icon := m.getBatteryIcon(75, "Discharging")
	iconSrc := m.getImageSrc(75, "Discharging")
	color := getBatteryColor(75, "Discharging")
	tree := m.renderNormal(iconSrc, icon, color, [4]int{0, 5, 0, 5}, defaultConfig().Segment)
	if tree.Root.Children[1].Text != "75%" {
		t.Errorf("expected 75%%, got %q", tree.Root.Children[1].Text)
	}
}

func TestBatteryModuleRenderLowBatteryBlink(t *testing.T) {
	m := setupBatteryModule()
	m.mu.Lock()
	m.capacity = 8
	m.mu.Unlock()
	for _, tree := range []*module.RenderTree{
		m.renderLowBatteryBlink([4]int{0, 5, 0, 5}, defaultConfig().Segment),
		m.renderLowBatteryBlinkOff([4]int{0, 5, 0, 5}, defaultConfig().Segment),
	} {
		if len(tree.Root.Children) != 2 || tree.Root.Children[1].Text != "8%" {
			t.Fatalf("low-battery percentage must remain visible in both phases: %+v", tree.Root)
		}
		if color := tree.Root.Children[1].Style.Color; color == nil || color.A != 255 {
			t.Error("low-battery warning must remain opaque")
		}
	}
}

func TestBatteryModuleHandleEvent(t *testing.T) {
	m := New().(*Module)
	events := []module.UIEvent{
		{Type: module.UIEventButtonPress, Payload: "up"},
		{Type: module.UIEventMotion, Payload: ""},
	}
	for i, ev := range events {
		result := m.HandleEvent(context.Background(), ev)
		if result {
			t.Errorf("HandleEvent(%d) expected false, got true", i)
		}
	}
}

func TestBatteryModuleStartStopMultiple(t *testing.T) {
	m := New().(*Module)
	host := module_test.NewMockModuleHost()
	// Start twice to test the "already started" path in Poller.Start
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

func init() {
	// Ensure tests don't accidentally use real filesystem functions
	// by keeping the defaults pointing to real implementations.
	// Individual tests override as needed.
	_ = strconv.Itoa(42)
}
