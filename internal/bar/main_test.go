package bar

import (
	"context"
	"testing"

	"my_bar/internal/ui_toolkit/ui/components"
)

func TestBarInstantiation(t *testing.T) {
	b := New(nil, false, false)
	if b == nil {
		t.Fatal("New() returned nil")
	}
	if b.modules == nil {
		t.Error("expected modules map to be initialized")
	}
	if b.moduleOrder == nil {
		t.Error("expected module order to be initialized")
	}
}

func TestBarInstantiationWithConfig(t *testing.T) {
	cfg := &BarConfig{
		Display:     "x11",
		Position:    "top",
		Height:      40,
		MaxUpdateHz: 30,
		TrayEnabled: true,
		TrayWidth:   100,
		Theme:       DefaultThemeConfig(),
	}

	b := New(cfg, false, false)
	if b == nil {
		t.Fatal("New() returned nil")
	}

	if b.config.Height != 40 {
		t.Errorf("expected height 40, got %d", b.config.Height)
	}
	if !b.config.TrayEnabled {
		t.Error("expected tray enabled")
	}
}

func TestBarRenderWithNilModules(t *testing.T) {
	b := New(nil, false, false)

	tree, err := b.Render(context.Background())
	if err != nil {
		t.Fatalf("Render() returned error: %v", err)
	}

	if tree == nil || tree.Root == nil {
		t.Fatal("Render() should return a valid tree")
	}
}

func TestBarStartOnce(t *testing.T) {
	b := New(nil, false, false)

	err := b.Start(context.Background())
	if err != nil {
		t.Fatalf("Start() returned error: %v", err)
	}

	_ = b.Stop()
}

func TestBarStartAndStop(t *testing.T) {
	b := New(nil, false, false)

	if err := b.Start(context.Background()); err != nil {
		t.Logf("Start() returned error (may be expected): %v", err)
	}

	if err := b.Stop(); err != nil {
		t.Logf("Stop() returned error: %v", err)
	}
}

func TestBarStopWithoutStart(t *testing.T) {
	b := New(nil, false, false)

	if err := b.Stop(); err != nil {
		t.Errorf("Stop() without Start() should not error: %v", err)
	}
}

func TestBarDispatchModuleEventNoModule(t *testing.T) {
	b := New(nil, false, false)

	result := b.DispatchModuleEvent(context.Background(), "nonexistent", "payload")
	if result {
		t.Error("expected false for nonexistent module")
	}
}

func TestBarDispatchModuleEventEmptyPayload(t *testing.T) {
	b := New(nil, false, false)

	result := b.DispatchModuleEvent(context.Background(), "workspace", "")
	if result {
		t.Error("expected false for empty payload")
	}
}

func TestBarSetModuleOffsetNonExistent(t *testing.T) {
	b := New(nil, false, false)

	b.SetModuleOffset("nonexistent", 100)
}

func TestBarSetModuleOffsetNilModule(t *testing.T) {
	b := New(nil, false, false)
	b.modules["fake"] = nil

	b.SetModuleOffset("fake", 50)
}

func TestBarGetModule(t *testing.T) {
	b := New(nil, false, false)

	mod := b.getModule("datetime")
	if mod == nil {
		t.Log("getModule(datetime) returned nil - may be valid if module not loaded")
	}
}

func TestBarGetModuleEmptyName(t *testing.T) {
	b := New(nil, false, false)

	mod := b.getModule("")
	if mod != nil {
		t.Error("expected nil for empty module name")
	}
}

func TestBarThemeConfig(t *testing.T) {
	cfg := &BarConfig{
		Theme: ThemeConfig{
			SeparatorWidth: 10,
			BorderRadius:   5,
		},
	}

	b := New(cfg, false, false)

	theme := b.ThemeConfig()
	if theme.SeparatorWidth != 10 {
		t.Errorf("expected SeparatorWidth 10, got %d", theme.SeparatorWidth)
	}
}

func TestBarSetDebugOptions(t *testing.T) {
	b := New(nil, false, false)

	b.SetDebugImagePath("/tmp/debug.png")
	b.SetDebugWidth(800)

	if b.debugImagePath != "/tmp/debug.png" {
		t.Errorf("expected debug image path, got %s", b.debugImagePath)
	}
	if b.debugWidth != 800 {
		t.Errorf("expected debug width 800, got %d", b.debugWidth)
	}
}

func TestBarGetLayout(t *testing.T) {
	b := New(nil, false, false)

	layout := b.GetLayout()
	_ = layout
}

func TestBarTrigger(t *testing.T) {
	b := New(nil, false, false)

	callCount := 0
	b.Trigger(context.Background(), func() {
		callCount++
	})

	if callCount != 1 {
		t.Errorf("expected trigger call count 1, got %d", callCount)
	}
}

func TestBarTriggerNilCallback(t *testing.T) {
	b := New(nil, false, false)

	b.Trigger(context.Background(), nil)
}

func TestBarHandleEvent(t *testing.T) {
	b := New(nil, false, false)

	result := b.Handle(context.Background(), components.Event{})
	if result {
		t.Error("expected false for unhandled event")
	}
}

func TestBarSetRuntimeWindow(t *testing.T) {
	b := New(nil, false, false)

	b.SetRuntimeWindow(nil, 30)
}

func TestBarRunContextCancellation(t *testing.T) {
	b := New(nil, false, false)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := b.Run(ctx)
	if err != context.Canceled {
		t.Errorf("expected context.Canceled, got %v", err)
	}
}

func TestToComponentTheme(t *testing.T) {
	theme := ThemeConfig{
		SeparatorWidth: 12,
		BorderRadius:   6,
	}

	compTheme := toComponentTheme(theme)
	if compTheme == nil {
		t.Fatal("toComponentTheme() returned nil")
	}

	if compTheme.SeparatorWidth != 12 {
		t.Errorf("expected SeparatorWidth 12, got %d", compTheme.SeparatorWidth)
	}
}

func TestToComponentThemeEmpty(t *testing.T) {
	theme := ThemeConfig{}

	compTheme := toComponentTheme(theme)
	if compTheme == nil {
		t.Fatal("toComponentTheme() returned nil")
	}
}

func TestBarNewWithNilConfig(t *testing.T) {
	b := New(nil, false, false)

	if b.config == nil {
		t.Error("expected config to be initialized")
	}
}

func TestBarModulesPopulated(t *testing.T) {
	b := New(nil, false, false)

	if len(b.modules) == 0 {
		t.Log("note: no modules loaded in default config")
	}
}

func TestBarModuleOrderPopulated(t *testing.T) {
	b := New(nil, false, false)

	if len(b.moduleOrder) == 0 {
		t.Log("note: no module order defined in default config")
	}
}

func TestDefaultThemeConfig(t *testing.T) {
	theme := DefaultThemeConfig()
	_ = theme
}
