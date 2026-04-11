package display

import (
	"os"
	"testing"

	"fyne.io/fyne/v2"
	"my_bar/internal/render"
)

func TestDetectDisplay_Wayland(t *testing.T) {
	origWayland := os.Getenv("WAYLAND_DISPLAY")
	origDisplay := os.Getenv("DISPLAY")
	defer func() {
		os.Setenv("WAYLAND_DISPLAY", origWayland)
		os.Setenv("DISPLAY", origDisplay)
	}()

	os.Setenv("WAYLAND_DISPLAY", "wayland-0")
	os.Unsetenv("DISPLAY")

	result, err := DetectDisplay()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if result != DisplayWayland {
		t.Errorf("expected %s, got %s", DisplayWayland, result)
	}
}

func TestDetectDisplay_X11(t *testing.T) {
	origWayland := os.Getenv("WAYLAND_DISPLAY")
	origDisplay := os.Getenv("DISPLAY")
	defer func() {
		os.Setenv("WAYLAND_DISPLAY", origWayland)
		os.Setenv("DISPLAY", origDisplay)
	}()

	os.Unsetenv("WAYLAND_DISPLAY")
	os.Setenv("DISPLAY", ":0")

	result, err := DetectDisplay()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if result != DisplayX11 {
		t.Errorf("expected %s, got %s", DisplayX11, result)
	}
}

func TestDetectDisplay_WaylandPrecedence(t *testing.T) {
	origWayland := os.Getenv("WAYLAND_DISPLAY")
	origDisplay := os.Getenv("DISPLAY")
	defer func() {
		os.Setenv("WAYLAND_DISPLAY", origWayland)
		os.Setenv("DISPLAY", origDisplay)
	}()

	os.Setenv("WAYLAND_DISPLAY", "wayland-0")
	os.Setenv("DISPLAY", ":0")

	result, err := DetectDisplay()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if result != DisplayWayland {
		t.Errorf("expected %s (wayland takes precedence), got %s", DisplayWayland, result)
	}
}

func TestDetectDisplay_NoDisplay(t *testing.T) {
	origWayland := os.Getenv("WAYLAND_DISPLAY")
	origDisplay := os.Getenv("DISPLAY")
	defer func() {
		os.Setenv("WAYLAND_DISPLAY", origWayland)
		os.Setenv("DISPLAY", origDisplay)
	}()

	os.Unsetenv("WAYLAND_DISPLAY")
	os.Unsetenv("DISPLAY")

	result, err := DetectDisplay()
	if err == nil {
		t.Fatalf("expected error for no display, got result: %s", result)
	}
	if err != ErrNoDisplay {
		t.Errorf("expected ErrNoDisplay, got: %v", err)
	}
}

func TestNewDisplayBackend_Auto(t *testing.T) {
	origWayland := os.Getenv("WAYLAND_DISPLAY")
	defer func() {
		os.Setenv("WAYLAND_DISPLAY", origWayland)
	}()

	os.Setenv("WAYLAND_DISPLAY", "wayland-0")

	backend, err := NewDisplayBackend(DisplayAuto)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if backend.Name() != "wayland" {
		t.Errorf("expected wayland backend, got: %s", backend.Name())
	}
}

func TestNewDisplayBackend_X11(t *testing.T) {
	backend, err := NewDisplayBackend(DisplayX11)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if backend.Name() != "x11" {
		t.Errorf("expected x11 backend, got: %s", backend.Name())
	}
}

func TestNewDisplayBackend_Wayland(t *testing.T) {
	backend, err := NewDisplayBackend(DisplayWayland)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if backend.Name() != "wayland" {
		t.Errorf("expected wayland backend, got: %s", backend.Name())
	}
}

func TestNewDisplayBackend_Invalid(t *testing.T) {
	_, err := NewDisplayBackend("invalid")
	if err == nil {
		t.Fatal("expected error for invalid display type")
	}
}

func TestDisplayBackend_InterfaceConformance(t *testing.T) {
	var _ DisplayBackend = NewX11Backend()
	var _ DisplayBackend = NewWaylandBackend()
}

func TestBarSurface_InterfaceConformance(t *testing.T) {
	var _ BarSurface = &X11BarSurface{}
	var _ BarSurface = &WaylandBarSurface{}
}

func TestBarSurfaceUpdateCanvasSignature(t *testing.T) {
	var surface BarSurface = &FyneBarSurface{}

	objects := []fyne.CanvasObject{}
	regions := []render.ClickRegion{}
	clickHandler := func(x, y int) error { return nil }
	hoverHandler := func(x, y int, tooltip string) {}

	err := surface.UpdateCanvas(objects, regions, clickHandler, hoverHandler)
	if err != nil {
		t.Errorf("UpdateCanvas failed: %v", err)
	}
}
