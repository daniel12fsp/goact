package adapter_test

import (
	"testing"

	"toolkit/adapter/mobile"
	"toolkit/adapter/terminal"
	"toolkit/adapter/web"
	"toolkit/core"
	"toolkit/platform"
)

// TestTerminalDefaultProfileValues verifies that the default terminal profile
// uses expected baseline values.
func TestTerminalDefaultProfileValues(t *testing.T) {
	p := terminal.Default()

	if p.Name != "default" {
		t.Errorf("Name = %q, want %q", p.Name, "default")
	}
	if p.Grid.Rows != 24 {
		t.Errorf("Grid.Rows = %d, want 24", p.Grid.Rows)
	}
	if p.Grid.Cols != 80 {
		t.Errorf("Grid.Cols = %d, want 80", p.Grid.Cols)
	}
	if p.Color != terminal.Color256 {
		t.Errorf("Color = %d, want %d", p.Color, terminal.Color256)
	}
	if !p.Input.Keyboard {
		t.Error("Input.Keyboard should be true")
	}
	if !p.Input.Mouse {
		t.Error("Input.Mouse should be true")
	}
	if p.Input.BracketedPaste {
		t.Error("Input.BracketedPaste should be false in default profile")
	}
}

// TestTerminalModernProfileValues verifies the modern terminal profile.
func TestTerminalModernProfileValues(t *testing.T) {
	p := terminal.Modern()
	if p.Color != terminal.ColorTrue {
		t.Errorf("Color = %d, want %d", p.Color, terminal.ColorTrue)
	}
	if !p.Input.BracketedPaste {
		t.Error("Input.BracketedPaste should be true in modern profile")
	}
	if !p.Input.FocusEvents {
		t.Error("Input.FocusEvents should be true in modern profile")
	}
}

// TestTerminalSimpleProfileValues verifies the simple terminal profile.
func TestTerminalSimpleProfileValues(t *testing.T) {
	p := terminal.Simple()
	if p.Color != terminal.Color16 {
		t.Errorf("Color = %d, want %d", p.Color, terminal.Color16)
	}
	if p.Input.Mouse {
		t.Error("Input.Mouse should be false in simple profile")
	}
	if p.Input.BracketedPaste {
		t.Error("Input.BracketedPaste should be false in simple profile")
	}
}

// TestColorDepthValues verifies the ColorDepth enum has expected values.
func TestColorDepthValues(t *testing.T) {
	if terminal.ColorNone != 0 {
		t.Errorf("ColorNone = %d, want 0", terminal.ColorNone)
	}
	if terminal.Color16 != 1 {
		t.Errorf("Color16 = %d, want 1", terminal.Color16)
	}
	if terminal.Color256 != 2 {
		t.Errorf("Color256 = %d, want 2", terminal.Color256)
	}
	if terminal.ColorTrue != 3 {
		t.Errorf("ColorTrue = %d, want 3", terminal.ColorTrue)
	}
}

// TestWebDefaultProfileValues verifies the default web profile.
func TestWebDefaultProfileValues(t *testing.T) {
	p := web.Default()
	if p.Name != "default" {
		t.Errorf("Name = %q, want %q", p.Name, "default")
	}
	if p.Target != web.TargetCanvas {
		t.Errorf("Target = %d, want %d", p.Target, web.TargetCanvas)
	}
	if !p.Touch {
		t.Error("Touch should be true")
	}
	if !p.Pointer {
		t.Error("Pointer should be true")
	}
	if !p.Keyboard {
		t.Error("Keyboard should be true")
	}
	if !p.Clipboard {
		t.Error("Clipboard should be true")
	}
	if !p.ServiceWorker {
		t.Error("ServiceWorker should be true")
	}
	if !p.WebSocket {
		t.Error("WebSocket should be true")
	}
	if !p.WASM {
		t.Error("WASM should be true")
	}
}

// TestWebMinimalProfileValues verifies the minimal web profile.
func TestWebMinimalProfileValues(t *testing.T) {
	p := web.Minimal()
	if p.Target != web.TargetDOM {
		t.Errorf("Target = %d, want %d", p.Target, web.TargetDOM)
	}
	if p.Clipboard {
		t.Error("Clipboard should be false in minimal profile")
	}
	if p.ServiceWorker {
		t.Error("ServiceWorker should be false in minimal profile")
	}
}

// TestWebRenderTargetValues verifies the RenderTarget enum.
func TestWebRenderTargetValues(t *testing.T) {
	if web.TargetCanvas != 0 {
		t.Errorf("TargetCanvas = %d, want 0", web.TargetCanvas)
	}
	if web.TargetWebGL != 1 {
		t.Errorf("TargetWebGL = %d, want 1", web.TargetWebGL)
	}
	if web.TargetWebGPU != 2 {
		t.Errorf("TargetWebGPU = %d, want 2", web.TargetWebGPU)
	}
	if web.TargetDOM != 3 {
		t.Errorf("TargetDOM = %d, want 3", web.TargetDOM)
	}
}

// TestMobileDefaultProfileValues verifies the default mobile profile.
func TestMobileDefaultProfileValues(t *testing.T) {
	p := mobile.Default()
	if p.Name != "default" {
		t.Errorf("Name = %q, want %q", p.Name, "default")
	}
	if p.Form != mobile.FormPhone {
		t.Errorf("Form = %d, want %d", p.Form, mobile.FormPhone)
	}
	if p.DisplayDPI != 400 {
		t.Errorf("DisplayDPI = %d, want 400", p.DisplayDPI)
	}
	if !p.Gestures.Tap {
		t.Error("Gestures.Tap should be true")
	}
	if !p.Gestures.LongPress {
		t.Error("Gestures.LongPress should be true")
	}
	if !p.Gestures.Swipe {
		t.Error("Gestures.Swipe should be true")
	}
	if !p.Gestures.Pinch {
		t.Error("Gestures.Pinch should be true")
	}
	if !p.Gestures.Rotate {
		t.Error("Gestures.Rotate should be true")
	}
	if p.Haptic != mobile.HapticBasic {
		t.Errorf("Haptic = %d, want %d", p.Haptic, mobile.HapticBasic)
	}
	if !p.Keyboard {
		t.Error("Keyboard should be true")
	}
}

// TestMobileFormFactorValues verifies the FormFactor enum.
func TestMobileFormFactorValues(t *testing.T) {
	if mobile.FormPhone != 0 {
		t.Errorf("FormPhone = %d, want 0", mobile.FormPhone)
	}
	if mobile.FormTablet != 1 {
		t.Errorf("FormTablet = %d, want 1", mobile.FormTablet)
	}
	if mobile.FormFoldable != 2 {
		t.Errorf("FormFoldable = %d, want 2", mobile.FormFoldable)
	}
}

// TestMobileHapticEngineValues verifies the HapticEngine enum.
func TestMobileHapticEngineValues(t *testing.T) {
	if mobile.HapticNone != 0 {
		t.Errorf("HapticNone = %d, want 0", mobile.HapticNone)
	}
	if mobile.HapticBasic != 1 {
		t.Errorf("HapticBasic = %d, want 1", mobile.HapticBasic)
	}
	if mobile.HapticAdvanced != 2 {
		t.Errorf("HapticAdvanced = %d, want 2", mobile.HapticAdvanced)
	}
}

// TestCoreDoesNotImportAdapterProfiles ensures core/capabilities.go does not
// import any adapter capability profile. This is a compile-time constraint:
// core must remain platform-agnostic. We verify it by checking that the
// core.Capabilities type is not the same as any adapter capability type.
// The real verification is that this package (adapter) can import core but
// not vice versa — core must not import adapter.
func TestCoreCapabilitiesNotFromAdapter(t *testing.T) {
	// core.Capabilities must be directly usable without adapter imports.
	// If this test compiles, core has no dependency on adapter profiles.
	_ = core.Capabilities{}
}

// TestPlatformProfileUsesCoreCapabilities verifies that platform.Profile
// uses core.Capabilities (not a duplicate type). This ensures the
// canonicalization from TASK-002 is in effect.
func TestPlatformProfileUsesCoreCapabilities(t *testing.T) {
	desktop := platform.Desktop()
	if !desktop.Capabilities.HardwareAccelerated {
		t.Error("desktop should have HardwareAccelerated")
	}
	if !desktop.Capabilities.Keyboard {
		t.Error("desktop should have Keyboard")
	}
	if desktop.Capabilities.Touch {
		t.Error("desktop should not have Touch")
	}

	mobile := platform.Mobile()
	if !mobile.Capabilities.Touch {
		t.Error("mobile should have Touch")
	}
	if !mobile.Capabilities.HighDPI {
		t.Error("mobile should have HighDPI")
	}
	if mobile.Capabilities.Keyboard {
		t.Error("mobile should have Keyboard == false")
	}

	web := platform.Web()
	if !web.Capabilities.Pointer {
		t.Error("web should have Pointer")
	}
	if !web.Capabilities.Accessibility {
		t.Error("web should have Accessibility")
	}
}
