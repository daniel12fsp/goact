//go:build unit

package display

import (
	"image"
	"testing"

	"fyne.io/fyne/v2/test"
)

func TestFyneBackend_Name(t *testing.T) {
	backend := NewFyneBackend()
	if backend.Name() != "fyne" {
		t.Errorf("expected name 'fyne', got %q", backend.Name())
	}
}

func TestFyneBackend_Init(t *testing.T) {
	test.NewApp()

	backend := NewFyneBackend()
	cfg := &DisplayConfig{
		Type:     DisplayFyne,
		Position: PositionTop,
		Height:   30,
	}
	err := backend.Init(cfg)
	if err != nil {
		t.Errorf("Init failed: %v", err)
	}
	defer backend.Close()
}

func TestFyneBackend_CreateBar(t *testing.T) {
	test.NewApp()

	backend := NewFyneBackend()
	_ = backend.Init(&DisplayConfig{Height: 30, Position: PositionTop})
	defer backend.Close()

	opts := BarOptions{
		Position: PositionTop,
		Height:   30,
		Width:    1920,
	}
	surface, err := backend.CreateBar(opts)
	if err != nil {
		t.Fatalf("CreateBar failed: %v", err)
	}
	if surface == nil {
		t.Fatal("expected non-nil BarSurface")
	}
}

func TestFyneBackend_ProcessEvents(t *testing.T) {
	test.NewApp()

	backend := NewFyneBackend()
	_ = backend.Init(&DisplayConfig{})
	defer backend.Close()

	// ProcessEvents should not error in test environment
	// Note: In real environment, this blocks on main thread
	err := backend.ProcessEvents()
	if err != nil {
		t.Errorf("ProcessEvents failed: %v", err)
	}
}

func TestFyneBackend_Close(t *testing.T) {
	test.NewApp()

	backend := NewFyneBackend()
	_ = backend.Init(&DisplayConfig{})
	err := backend.Close()
	if err != nil {
		t.Errorf("Close failed: %v", err)
	}
}

func TestFyneBarSurface_Update_ReturnsError(t *testing.T) {
	test.NewApp()

	backend := NewFyneBackend()
	_ = backend.Init(&DisplayConfig{Height: 30})
	defer backend.Close()

	surface, _ := backend.CreateBar(BarOptions{Height: 30})

	// Update() should return error - use UpdateCanvas() instead
	img := image.NewRGBA(image.Rect(0, 0, 100, 30))
	err := surface.Update(img, nil, nil, nil)

	if err == nil {
		t.Error("Update() should return error for Fyne backend")
	}

	if err.Error() != "Update not supported by Fyne backend, use UpdateCanvas" {
		t.Errorf("Unexpected error message: %v", err)
	}
}

func TestFyneBarSurface_UpdateCanvas_AcceptsNilObjects(t *testing.T) {
	test.NewApp()

	backend := NewFyneBackend()
	_ = backend.Init(&DisplayConfig{Height: 30})
	defer backend.Close()

	surface, _ := backend.CreateBar(BarOptions{Height: 30})

	// Should accept nil objects without error
	err := surface.UpdateCanvas(nil, nil, nil, nil)
	if err != nil {
		t.Errorf("UpdateCanvas with nil objects failed: %v", err)
	}
}

func TestFyneBarSurface_GetWindow(t *testing.T) {
	test.NewApp()

	backend := NewFyneBackend()
	_ = backend.Init(&DisplayConfig{Height: 30})
	defer backend.Close()

	surface, _ := backend.CreateBar(BarOptions{Height: 30})

	// GetWindow may return nil in test environment
	win := surface.GetWindow()
	// Just verify it doesn't panic
	_ = win
}

func TestFyneBarSurface_SetSize(t *testing.T) {
	test.NewApp()

	backend := NewFyneBackend()
	_ = backend.Init(&DisplayConfig{Height: 30})
	defer backend.Close()

	surface, _ := backend.CreateBar(BarOptions{Height: 30})

	err := surface.SetSize(1920, 30)
	if err != nil {
		t.Errorf("SetSize failed: %v", err)
	}
}

func TestFyneBarSurface_ShowAndHide(t *testing.T) {
	test.NewApp()

	backend := NewFyneBackend()
	_ = backend.Init(&DisplayConfig{Height: 30})
	defer backend.Close()

	surface, _ := backend.CreateBar(BarOptions{Height: 30})

	err := surface.Show()
	if err != nil {
		t.Errorf("Show failed: %v", err)
	}

	err = surface.Hide()
	if err != nil {
		t.Errorf("Hide failed: %v", err)
	}
}

func TestFyneBarSurface_Invalidate(t *testing.T) {
	test.NewApp()

	backend := NewFyneBackend()
	_ = backend.Init(&DisplayConfig{Height: 30})
	defer backend.Close()

	surface, _ := backend.CreateBar(BarOptions{Height: 30})

	err := surface.Invalidate()
	if err != nil {
		t.Errorf("Invalidate failed: %v", err)
	}
}
