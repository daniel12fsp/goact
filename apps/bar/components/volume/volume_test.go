package volume

import (
	"context"
	"errors"
	"testing"
	"time"

	module "bar/components"
	"bar/components/shared"

	module_test "bar/components/testing"
)

func TestVolumeModuleOutput(t *testing.T) {
	m := New()
	ctx := context.Background()
	tree, err := m.Render(ctx)
	if err != nil {
		t.Fatalf("Output() error: %v", err)
	}
	if tree.Root == nil {
		t.Fatal("Output() returned nil root")
	}
	if len(tree.Root.Children) < 2 {
		t.Fatal("Output() missing children nodes")
	}
}

func TestVolumeModuleStartStop(t *testing.T) {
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

func TestVolumeModuleStartStopsAndRestartsPolling(t *testing.T) {
	m := New().(*VolumeModule)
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

func TestVolumeModuleStartTwice(t *testing.T) {
	m := New().(*VolumeModule)
	host := module_test.NewMockModuleHost()
	if err := m.Start(context.Background(), host); err != nil {
		t.Fatalf("first Start() error: %v", err)
	}
	if err := m.Start(context.Background(), host); err != nil {
		t.Fatalf("second Start() error: %v", err)
	}
	m.Stop()
}

func TestVolumeModuleConfigure(t *testing.T) {
	m := New().(*VolumeModule)
	cfg := defaultConfig()
	cfg.UpdateInterval = 3 * time.Second
	cfg.Padding = [4]int{1, 2, 3, 4}
	err := m.Configure(cfg)
	if err != nil {
		t.Fatalf("Configure() error: %v", err)
	}
	m.mu.RLock()
	interval := m.updateInterval
	padding := m.padding
	m.mu.RUnlock()
	if interval != 3*time.Second {
		t.Errorf("expected 3s, got %v", interval)
	}
	if padding != [4]int{1, 2, 3, 4} {
		t.Errorf("expected [1,2,3,4], got %v", padding)
	}
}

func TestVolumeModuleConfigureWrongType(t *testing.T) {
	m := New().(*VolumeModule)
	err := m.Configure("not a config")
	if err == nil {
		t.Error("expected error for wrong config type")
	}
}

func TestVolumeModuleConfigureNil(t *testing.T) {
	m := New().(*VolumeModule)
	err := m.Configure(nil)
	if err == nil {
		t.Error("expected error for nil config")
	}
}

func TestVolumeModuleNewNilOpt(t *testing.T) {
	m := New(nil)
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}

func TestVolumeModuleNewWithOpts(t *testing.T) {
	cfg := defaultConfig()
	cfg.Padding = [4]int{9, 9, 9, 9}
	m := New(WithConfig(cfg)).(*VolumeModule)
	m.mu.RLock()
	pad := m.padding
	m.mu.RUnlock()
	if pad != [4]int{9, 9, 9, 9} {
		t.Errorf("expected [9,9,9,9], got %v", pad)
	}
}

func TestVolumeModuleNewMultipleOpts(t *testing.T) {
	m := New(WithConfig(defaultConfig()), nil).(*VolumeModule)
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}

func TestVolumeComponentName(t *testing.T) {
	if Volume.ComponentName() != "volume" {
		t.Errorf("expected 'volume', got %q", Volume.ComponentName())
	}
}

func TestVolumeNewComponent(t *testing.T) {
	c := Volume.NewComponent()
	if c == nil {
		t.Fatal("expected non-nil component")
	}
}

// --- refreshVolume error path ---

func TestRefreshVolume_Error(t *testing.T) {
	// Inject a failing audio config
	orig := shared.GetAudioVolume
	_ = orig
	// We can't swap GetAudioVolume directly, but we can set AudioConfig to fail
	origReset := sharedSetConfig
	_ = origReset

	// Use shared.AudioConfig to make GetAudioVolume fail
	shared.SetAudioConfig(shared.AudioConfig{
		HasCommandFn:  func(cmd string) bool { return false },
		CommandRunsFn: func(cmd string, args ...string) bool { return false },
	})
	defer shared.SetAudioConfig(shared.AudioConfig{})

	m := New().(*VolumeModule)
	m.mu.Lock()
	m.hasInfo = true
	m.volume = 50
	m.muted = false
	m.mu.Unlock()
	m.refreshVolume()
	m.mu.RLock()
	hm := m.hasInfo
	m.mu.RUnlock()
	if hm {
		t.Error("expected hasInfo to be false after refresh error")
	}
}

// sharedSetConfig is just for type safety, not used
var sharedSetConfig = shared.SetAudioConfig

func TestGetVolumeIcon(t *testing.T) {
	tests := []struct {
		name   string
		volume int
		muted  bool
	}{
		{"muted", 50, true},
		{"zero", 0, false},
		{"low", 20, false},
		{"medium", 50, false},
		{"high", 80, false},
	}
	m := New().(*VolumeModule)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			icon := m.getVolumeIcon(tt.volume, tt.muted)
			_ = icon
		})
	}
}

func TestGetVolumeIconExhaustive(t *testing.T) {
	m := &VolumeModule{icons: defaultConfig().Icons}
	tests := []struct {
		name     string
		volume   int
		muted    bool
		wantIcon string
	}{
		{"muted", 50, true, m.icons.Muted},
		{"zero", 0, false, m.icons.Muted},
		{"low", 10, false, m.icons.Low},
		{"low_boundary", 29, false, m.icons.Low},
		{"medium", 30, false, m.icons.Medium},
		{"medium_boundary", 69, false, m.icons.Medium},
		{"high", 70, false, m.icons.High},
		{"high_max", 100, false, m.icons.High},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := m.getVolumeIcon(tt.volume, tt.muted)
			if got != tt.wantIcon {
				t.Errorf("getVolumeIcon(%d, %v) = %q, want %q", tt.volume, tt.muted, got, tt.wantIcon)
			}
		})
	}
}

func TestGetVolumeImageSrcExhaustive(t *testing.T) {
	m := &VolumeModule{iconSrcs: defaultConfig().ImageSrcs}
	tests := []struct {
		name    string
		volume  int
		muted   bool
		wantSrc string
	}{
		{"muted", 50, true, m.iconSrcs.Muted},
		{"zero", 0, false, m.iconSrcs.Muted},
		{"low", 10, false, m.iconSrcs.Low},
		{"medium", 50, false, m.iconSrcs.Medium},
		{"high", 80, false, m.iconSrcs.High},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := m.getVolumeImageSrc(tt.volume, tt.muted)
			if got != tt.wantSrc {
				t.Errorf("getVolumeImageSrc(%d, %v) = %q, want %q", tt.volume, tt.muted, got, tt.wantSrc)
			}
		})
	}
}

func setupVolumeModule() *VolumeModule {
	m := New().(*VolumeModule)
	m.mu.Lock()
	m.icons = defaultConfig().Icons
	m.iconSrcs = defaultConfig().ImageSrcs
	m.padding = defaultConfig().Padding
	m.segment = defaultConfig().Segment
	m.hasInfo = true
	m.volume = 50
	m.muted = false
	m.mu.Unlock()
	return m
}

func TestVolumeModuleRenderNoInfo(t *testing.T) {
	m := setupVolumeModule()
	m.mu.Lock()
	m.hasInfo = false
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
		t.Error("expected ERR text when hasInfo=false")
	}
}

func TestVolumeModuleRenderMuted(t *testing.T) {
	m := setupVolumeModule()
	m.mu.Lock()
	m.volume = 50
	m.muted = true
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	if tree.Root.Children[1].Text != "50%" {
		t.Errorf("expected '50%%', got %q", tree.Root.Children[1].Text)
	}
}

func TestVolumeModuleRenderZeroVolume(t *testing.T) {
	m := setupVolumeModule()
	m.mu.Lock()
	m.volume = 0
	m.muted = false
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	if tree.Root.Children[1].Text != "0%" {
		t.Errorf("expected '0%%', got %q", tree.Root.Children[1].Text)
	}
}

func TestVolumeModuleRenderLow(t *testing.T) {
	m := setupVolumeModule()
	m.mu.Lock()
	m.volume = 20
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	if len(tree.Root.Children) < 2 {
		t.Fatal("expected at least 2 children")
	}
}

func TestVolumeModuleRenderHigh(t *testing.T) {
	m := setupVolumeModule()
	m.mu.Lock()
	m.volume = 80
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	if len(tree.Root.Children) < 2 {
		t.Fatal("expected at least 2 children")
	}
}

func TestVolumeModuleRenderWithNilSegmentForeground(t *testing.T) {
	m := setupVolumeModule()
	m.mu.Lock()
	m.segment = shared.SegmentConfig{}
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	if len(tree.Root.Children) < 2 {
		t.Fatal("expected at least 2 children")
	}
}

func TestVolumeModuleHandleEventNotButtonPress(t *testing.T) {
	m := New().(*VolumeModule)
	result := m.HandleEvent(context.Background(), module.UIEvent{Type: module.UIEventMotion, Payload: "up"})
	if result {
		t.Error("expected false for non-button-press event")
	}
}

func TestVolumeModuleHandleEventUnknownPayload(t *testing.T) {
	m := New().(*VolumeModule)
	result := m.HandleEvent(context.Background(), module.UIEvent{Type: module.UIEventButtonPress, Payload: "unknown"})
	if result {
		t.Error("expected false for unknown payload")
	}
}

func TestVolumeModuleHandleEventToggle(t *testing.T) {
	// Inject audio config so ToggleMute succeeds
	shared.SetAudioConfig(shared.AudioConfig{
		HasCommandFn:  func(cmd string) bool { return cmd == "pactl" },
		CommandRunsFn: func(cmd string, args ...string) bool { return cmd == "pactl" },
		CommandRunFn:  func(cmd string, args ...string) error { return nil },
		CommandOutFn:  func(cmd string, args ...string) ([]byte, error) { return []byte("Volume: 50%\n"), nil },
	})
	defer shared.SetAudioConfig(shared.AudioConfig{})

	m := New().(*VolumeModule)
	result := m.HandleEvent(context.Background(), module.UIEvent{Type: module.UIEventButtonPress, Payload: "toggle"})
	if !result {
		t.Error("expected true for toggle event")
	}
}

func TestVolumeModuleHandleEventUp(t *testing.T) {
	shared.SetAudioConfig(shared.AudioConfig{
		HasCommandFn:  func(cmd string) bool { return cmd == "pactl" },
		CommandRunsFn: func(cmd string, args ...string) bool { return cmd == "pactl" },
		CommandRunFn:  func(cmd string, args ...string) error { return nil },
		CommandOutFn:  func(cmd string, args ...string) ([]byte, error) { return []byte("Volume: 55%\n"), nil },
	})
	defer shared.SetAudioConfig(shared.AudioConfig{})

	m := New().(*VolumeModule)
	result := m.HandleEvent(context.Background(), module.UIEvent{Type: module.UIEventButtonPress, Payload: "up"})
	if !result {
		t.Error("expected true for up event")
	}
}

func TestVolumeModuleHandleEventDown(t *testing.T) {
	shared.SetAudioConfig(shared.AudioConfig{
		HasCommandFn:  func(cmd string) bool { return cmd == "pactl" },
		CommandRunsFn: func(cmd string, args ...string) bool { return cmd == "pactl" },
		CommandRunFn:  func(cmd string, args ...string) error { return nil },
		CommandOutFn:  func(cmd string, args ...string) ([]byte, error) { return []byte("Volume: 45%\n"), nil },
	})
	defer shared.SetAudioConfig(shared.AudioConfig{})

	m := New().(*VolumeModule)
	result := m.HandleEvent(context.Background(), module.UIEvent{Type: module.UIEventButtonPress, Payload: "down"})
	if !result {
		t.Error("expected true for down event")
	}
}

func TestVolumeModuleHandleEventEmptyPayload(t *testing.T) {
	shared.SetAudioConfig(shared.AudioConfig{
		HasCommandFn:  func(cmd string) bool { return cmd == "pactl" },
		CommandRunsFn: func(cmd string, args ...string) bool { return cmd == "pactl" },
		CommandRunFn:  func(cmd string, args ...string) error { return nil },
		CommandOutFn:  func(cmd string, args ...string) ([]byte, error) { return []byte("Volume: 50%\n"), nil },
	})
	defer shared.SetAudioConfig(shared.AudioConfig{})

	m := New().(*VolumeModule)
	result := m.HandleEvent(context.Background(), module.UIEvent{Type: module.UIEventButtonPress, Payload: ""})
	if !result {
		t.Error("expected true for empty payload (toggle)")
	}
}

func TestVolumeModuleHandleEventUpError(t *testing.T) {
	shared.SetAudioConfig(shared.AudioConfig{
		HasCommandFn:  func(cmd string) bool { return cmd == "pactl" },
		CommandRunsFn: func(cmd string, args ...string) bool { return cmd == "pactl" },
		CommandRunFn:  func(cmd string, args ...string) error { return errors.New("command failed") },
	})
	defer shared.SetAudioConfig(shared.AudioConfig{})

	m := New().(*VolumeModule)
	result := m.HandleEvent(context.Background(), module.UIEvent{Type: module.UIEventButtonPress, Payload: "up"})
	if result {
		t.Error("expected false when SetVolume fails")
	}
}

func TestVolumeModuleHandleEventDownError(t *testing.T) {
	shared.SetAudioConfig(shared.AudioConfig{
		HasCommandFn:  func(cmd string) bool { return cmd == "pactl" },
		CommandRunsFn: func(cmd string, args ...string) bool { return cmd == "pactl" },
		CommandRunFn:  func(cmd string, args ...string) error { return errors.New("command failed") },
	})
	defer shared.SetAudioConfig(shared.AudioConfig{})

	m := New().(*VolumeModule)
	result := m.HandleEvent(context.Background(), module.UIEvent{Type: module.UIEventButtonPress, Payload: "down"})
	if result {
		t.Error("expected false when SetVolume fails")
	}
}

func TestVolumeModuleHandleEventToggleError(t *testing.T) {
	shared.SetAudioConfig(shared.AudioConfig{
		HasCommandFn:  func(cmd string) bool { return cmd == "pactl" },
		CommandRunsFn: func(cmd string, args ...string) bool { return cmd == "pactl" },
		CommandRunFn:  func(cmd string, args ...string) error { return errors.New("command failed") },
	})
	defer shared.SetAudioConfig(shared.AudioConfig{})

	m := New().(*VolumeModule)
	result := m.HandleEvent(context.Background(), module.UIEvent{Type: module.UIEventButtonPress, Payload: "toggle"})
	if result {
		t.Error("expected false when ToggleMute fails")
	}
}

func TestVolumeModuleRenderIsInteractive(t *testing.T) {
	m := setupVolumeModule()
	m.mu.Lock()
	m.volume = 50
	m.muted = false
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	textNode := tree.Root.Children[1]
	if !textNode.Interactive {
		t.Error("expected text node to be interactive")
	}
	if textNode.EventPayload != "toggle" {
		t.Errorf("expected payload 'toggle', got %q", textNode.EventPayload)
	}
}
