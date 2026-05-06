package display

import (
	"os"
	"testing"

	"github.com/jezek/xgb/xproto"
)

func TestNewTrayIcon_Defaults(t *testing.T) {
	icon := NewTrayIcon(xproto.Window(42))
	if icon.Window != 42 {
		t.Errorf("Window = %d, want 42", icon.Window)
	}
	if icon.State != IconStateDocking {
		t.Errorf("State = %d, want IconStateDocking", icon.State)
	}
	if icon.Width != DefaultIconSize {
		t.Errorf("Width = %d, want %d", icon.Width, DefaultIconSize)
	}
	if icon.Height != DefaultIconSize {
		t.Errorf("Height = %d, want %d", icon.Height, DefaultIconSize)
	}
	if icon.Name != "" {
		t.Errorf("Name = %q, want empty", icon.Name)
	}
}

func TestTrayIcon_SetEmbedded(t *testing.T) {
	icon := NewTrayIcon(xproto.Window(1))
	icon.SetEmbedded()
	if icon.State != IconStateEmbedded {
		t.Errorf("State = %d, want IconStateEmbedded", icon.State)
	}
}

func TestTrayIcon_SetRemoved(t *testing.T) {
	icon := NewTrayIcon(xproto.Window(1))
	icon.SetRemoved()
	if icon.State != IconStateRemoved {
		t.Errorf("State = %d, want IconStateRemoved", icon.State)
	}
}

func TestTrayIcon_IsEmbedded(t *testing.T) {
	icon := NewTrayIcon(xproto.Window(1))
	if icon.IsEmbedded() {
		t.Error("new icon should not be embedded")
	}
	icon.SetEmbedded()
	if !icon.IsEmbedded() {
		t.Error("should be embedded after SetEmbedded")
	}
}

func TestTrayIcon_IsVisible(t *testing.T) {
	icon := NewTrayIcon(xproto.Window(1))
	if !icon.IsVisible() {
		t.Error("new (docking) icon should be visible")
	}
	icon.SetEmbedded()
	if !icon.IsVisible() {
		t.Error("embedded icon should be visible")
	}
	icon.SetRemoved()
	if icon.IsVisible() {
		t.Error("removed icon should not be visible")
	}
}

func TestIconList_Len(t *testing.T) {
	il := IconList{
		NewTrayIcon(xproto.Window(1)),
		NewTrayIcon(xproto.Window(2)),
		NewTrayIcon(xproto.Window(3)),
	}
	if il.Len() != 3 {
		t.Errorf("Len = %d, want 3", il.Len())
	}
	if IconList(nil).Len() != 0 {
		t.Error("nil IconList Len() should be 0")
	}
}

func TestIconList_Less(t *testing.T) {
	il := IconList{
		NewTrayIcon(xproto.Window(10)),
		NewTrayIcon(xproto.Window(5)),
	}
	if !il.Less(1, 0) {
		t.Error("Less(1, 0) should be true (priority 5 < 10)")
	}
	if il.Less(0, 1) {
		t.Error("Less(0, 1) should be false (priority 10 not < 5)")
	}
}

func TestIconList_Swap(t *testing.T) {
	a := NewTrayIcon(xproto.Window(10))
	b := NewTrayIcon(xproto.Window(5))
	il := IconList{a, b}
	il.Swap(0, 1)
	if il[0].Priority != 5 || il[1].Priority != 10 {
		t.Errorf("after Swap: priorities = [%d, %d], want [5, 10]", il[0].Priority, il[1].Priority)
	}
}

func TestDetectDisplay_PNG(t *testing.T) {
	os.Setenv("UI_TOOLKIT_PNG_OUTPUT", "/tmp/test.png")
	defer os.Unsetenv("UI_TOOLKIT_PNG_OUTPUT")

	got, err := DetectDisplay()
	if err != nil {
		t.Fatalf("DetectDisplay error: %v", err)
	}
	if got != DisplayPNG {
		t.Errorf("DetectDisplay = %q, want %q", got, DisplayPNG)
	}
}

func TestDetectDisplay_X11(t *testing.T) {
	os.Unsetenv("UI_TOOLKIT_PNG_OUTPUT")
	os.Setenv("DISPLAY", ":0")
	defer os.Unsetenv("DISPLAY")

	got, err := DetectDisplay()
	if err != nil {
		t.Fatalf("DetectDisplay error: %v", err)
	}
	if got != DisplayX11 {
		t.Errorf("DetectDisplay = %q, want %q", got, DisplayX11)
	}
}

func TestDetectDisplay_None(t *testing.T) {
	os.Unsetenv("UI_TOOLKIT_PNG_OUTPUT")
	os.Unsetenv("DISPLAY")

	got, err := DetectDisplay()
	if err != ErrNoDisplay {
		t.Errorf("DetectDisplay error = %v, want ErrNoDisplay", err)
	}
	if got != "" {
		t.Errorf("DetectDisplay = %q, want empty", got)
	}
}

func TestNewDisplayBackend_AutoWithPNGEnv(t *testing.T) {
	os.Setenv("UI_TOOLKIT_PNG_OUTPUT", "/tmp/test.png")
	defer os.Unsetenv("UI_TOOLKIT_PNG_OUTPUT")
	os.Unsetenv("DISPLAY")

	backend, err := NewDisplayBackend(DisplayAuto)
	if err != nil {
		t.Fatalf("NewDisplayBackend(auto) error: %v", err)
	}
	if backend == nil {
		t.Fatal("expected non-nil backend")
	}
	if name := backend.Name(); name != "png" {
		t.Errorf("Name = %q, want 'png'", name)
	}
}

func TestNewDisplayBackend_RegistryFails(t *testing.T) {
	_, err := NewDisplayBackend("unknown_backend_xyz")
	if err == nil {
		t.Fatal("expected error for unknown backend")
	}
}
