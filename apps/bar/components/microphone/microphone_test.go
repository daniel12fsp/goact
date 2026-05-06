package microphone

import (
	"context"
	"errors"
	"testing"
	"time"

	module "bar/components"
	"bar/components/shared"
	module_test "bar/components/testing"
)

func TestMicrophoneModuleOutput(t *testing.T) {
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

func TestMicrophoneModuleStartStop(t *testing.T) {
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

func TestGetMicIcon(t *testing.T) {
	tests := []struct {
		name   string
		volume int
		muted  bool
	}{
		{"muted", 50, true},
		{"active low", 30, false},
		{"active high", 80, false},
	}

	m := New().(*MicrophoneModule)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			icon := m.getMicIcon(tt.volume, tt.muted)
			_ = icon
		})
	}
}

func TestMicrophoneModuleStartStopsAndRestartsPolling(t *testing.T) {
	m := New().(*MicrophoneModule)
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

func TestGetMicImageSrc(t *testing.T) {
	m := New().(*MicrophoneModule)
	tests := []struct {
		name   string
		volume int
		muted  bool
	}{
		{"muted", 50, true},
		{"active low", 30, false},
		{"active high", 80, false},
		{"zero volume", 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := m.getMicImageSrc(tt.volume, tt.muted)
			if src == "" {
				t.Error("expected non-empty image src")
			}
		})
	}
}

func TestColorConfigToModule(t *testing.T) {
	cfg := &shared.ColorConfig{
		R: 0x12,
		G: 0x34,
		B: 0x56,
		A: 0xff,
	}
	color := colorConfigToModule(cfg)
	if color == nil {
		t.Error("expected non-nil color")
	}
}

func TestColorConfigToModuleNil(t *testing.T) {
	color := colorConfigToModule(nil)
	if color != nil {
		t.Error("expected nil color for nil config")
	}
}

func TestComponentName(t *testing.T) {
	d := Def{}
	if d.ComponentName() != "microphone" {
		t.Errorf("ComponentName() = %q, want %q", d.ComponentName(), "microphone")
	}
}

func TestNewComponent(t *testing.T) {
	d := Def{}
	comp := d.NewComponent()
	if comp == nil {
		t.Error("NewComponent() returned nil")
	}
}

func TestWithConfigOption(t *testing.T) {
	cfg := componentConfig{
		UpdateInterval: 2 * time.Second,
	}
	opt := WithConfig(cfg)
	if opt == nil {
		t.Error("WithConfig() returned nil")
	}

	m := New().(*MicrophoneModule)
	opt(m)
}

func TestConfigure(t *testing.T) {
	m := New().(*MicrophoneModule)
	cfg := componentConfig{
		UpdateInterval: 2 * time.Second,
	}
	err := m.Configure(cfg)
	if err != nil {
		t.Errorf("Configure() error: %v", err)
	}
}

func TestConfigureInvalidType(t *testing.T) {
	m := New().(*MicrophoneModule)
	err := m.Configure("invalid")
	if err == nil {
		t.Error("Configure() should error on invalid type")
	}
}

func TestApplyConfig(t *testing.T) {
	m := New().(*MicrophoneModule)
	cfg := componentConfig{
		UpdateInterval: 3 * time.Second,
	}
	m.applyConfig(cfg)

	m.mu.RLock()
	interval := m.updateInterval
	m.mu.RUnlock()

	if interval != 3*time.Second {
		t.Errorf("UpdateInterval = %v, want %v", interval, 3*time.Second)
	}
}

func TestRenderWithInfo(t *testing.T) {
	m := New().(*MicrophoneModule)
	m.mu.Lock()
	m.hasInfo = true
	m.volume = 75
	m.muted = false
	m.mu.Unlock()

	ctx := context.Background()
	tree, err := m.Render(ctx)
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("Render() returned nil")
	}
}

func TestRenderMutedWithVolume(t *testing.T) {
	m := New().(*MicrophoneModule)
	m.mu.Lock()
	m.hasInfo = true
	m.volume = 50
	m.muted = true
	m.mu.Unlock()

	ctx := context.Background()
	tree, err := m.Render(ctx)
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("Render() returned nil")
	}
}

func TestRenderZeroVolume(t *testing.T) {
	m := New().(*MicrophoneModule)
	m.mu.Lock()
	m.hasInfo = true
	m.volume = 0
	m.muted = false
	m.mu.Unlock()

	ctx := context.Background()
	tree, err := m.Render(ctx)
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("Render() returned nil")
	}
}

func TestRenderNilForeground(t *testing.T) {
	m := New().(*MicrophoneModule)
	m.mu.Lock()
	m.hasInfo = true
	m.volume = 50
	m.muted = false
	m.segment = shared.SegmentConfig{} // nil foreground
	m.mu.Unlock()

	ctx := context.Background()
	tree, err := m.Render(ctx)
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("Render() returned nil")
	}
}

func TestHandleEventInvalidType(t *testing.T) {
	m := New().(*MicrophoneModule)
	ctx := context.Background()
	ev := module.UIEvent{Type: module.UIEventKeyPress}
	result := m.HandleEvent(ctx, ev)
	if result {
		t.Error("HandleEvent() should return false for non-button-press event")
	}
}

func TestHandleEventUp(t *testing.T) {
	m := New().(*MicrophoneModule)
	ctx := context.Background()
	ev := module.UIEvent{Type: module.UIEventButtonPress, Payload: "up"}
	_ = m.HandleEvent(ctx, ev)
}

func TestHandleEventDown(t *testing.T) {
	m := New().(*MicrophoneModule)
	ctx := context.Background()
	ev := module.UIEvent{Type: module.UIEventButtonPress, Payload: "down"}
	_ = m.HandleEvent(ctx, ev)
}

func TestHandleEventToggle(t *testing.T) {
	m := New().(*MicrophoneModule)
	ctx := context.Background()
	ev := module.UIEvent{Type: module.UIEventButtonPress, Payload: "toggle"}
	_ = m.HandleEvent(ctx, ev)
}

func TestHandleEventEmptyPayload(t *testing.T) {
	m := New().(*MicrophoneModule)
	ctx := context.Background()
	ev := module.UIEvent{Type: module.UIEventButtonPress, Payload: ""}
	_ = m.HandleEvent(ctx, ev)
}

func TestHandleEventUnknown(t *testing.T) {
	m := New().(*MicrophoneModule)
	ctx := context.Background()
	ev := module.UIEvent{Type: module.UIEventButtonPress, Payload: "unknown"}
	result := m.HandleEvent(ctx, ev)
	if result {
		t.Error("HandleEvent() should return false for unknown payload")
	}
}

// --- refreshMic error path ---

func TestRefreshMic_Error(t *testing.T) {
	shared.SetAudioConfig(shared.AudioConfig{
		HasCommandFn:  func(cmd string) bool { return false },
		CommandRunsFn: func(cmd string, args ...string) bool { return false },
	})
	defer shared.SetAudioConfig(shared.AudioConfig{})

	m := New().(*MicrophoneModule)
	m.mu.Lock()
	m.hasInfo = true
	m.volume = 50
	m.muted = false
	m.mu.Unlock()
	m.refreshMic()
	m.mu.RLock()
	if m.hasInfo {
		t.Error("expected hasInfo to be false after refresh error")
	}
	m.mu.RUnlock()
}

// --- HandleEvent error paths (SetVolume/ToggleMute fail) ---

func TestHandleEventUpError(t *testing.T) {
	shared.SetAudioConfig(shared.AudioConfig{
		HasCommandFn:  func(cmd string) bool { return cmd == "pactl" },
		CommandRunsFn: func(cmd string, args ...string) bool { return cmd == "pactl" },
		CommandRunFn:  func(cmd string, args ...string) error { return errors.New("fail") },
	})
	defer shared.SetAudioConfig(shared.AudioConfig{})

	m := New().(*MicrophoneModule)
	result := m.HandleEvent(context.Background(), module.UIEvent{Type: module.UIEventButtonPress, Payload: "up"})
	if result {
		t.Error("expected false when SetVolume fails")
	}
}

func TestHandleEventDownError(t *testing.T) {
	shared.SetAudioConfig(shared.AudioConfig{
		HasCommandFn:  func(cmd string) bool { return cmd == "pactl" },
		CommandRunsFn: func(cmd string, args ...string) bool { return cmd == "pactl" },
		CommandRunFn:  func(cmd string, args ...string) error { return errors.New("fail") },
	})
	defer shared.SetAudioConfig(shared.AudioConfig{})

	m := New().(*MicrophoneModule)
	result := m.HandleEvent(context.Background(), module.UIEvent{Type: module.UIEventButtonPress, Payload: "down"})
	if result {
		t.Error("expected false when SetVolume fails")
	}
}

func TestHandleEventToggleError(t *testing.T) {
	shared.SetAudioConfig(shared.AudioConfig{
		HasCommandFn:  func(cmd string) bool { return cmd == "pactl" },
		CommandRunsFn: func(cmd string, args ...string) bool { return cmd == "pactl" },
		CommandRunFn:  func(cmd string, args ...string) error { return errors.New("fail") },
	})
	defer shared.SetAudioConfig(shared.AudioConfig{})

	m := New().(*MicrophoneModule)
	result := m.HandleEvent(context.Background(), module.UIEvent{Type: module.UIEventButtonPress, Payload: "toggle"})
	if result {
		t.Error("expected false when ToggleMute fails")
	}
}

// --- New with nil opt ---

func TestMicrophoneModuleNewNilOpt(t *testing.T) {
	m := New(nil)
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}

func TestMicrophoneModuleNewMultipleOpts(t *testing.T) {
	m := New(WithConfig(defaultConfig()), nil).(*MicrophoneModule)
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}

// --- Render with no info ---

func TestRenderNoInfo(t *testing.T) {
	m := New().(*MicrophoneModule)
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
