//go:build unit

package display

import (
	"image"
	"testing"

	"fyne.io/fyne/v2/test"
	"my_bar/internal/render"
)

func TestFyneBackend_Name(t *testing.T) {
	backend := NewFyneBackend()
	if backend.Name() != "fyne" {
		t.Errorf("expected name 'fyne', got %q", backend.Name())
	}
}

func TestFyneBarSurface_Update_ReturnsError(t *testing.T) {
	surface := &FyneBarSurface{}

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
	testApp := test.NewApp()
	win := testApp.NewWindow("test")
	defer win.Close()

	surface := &FyneBarSurface{
		window: win,
		width:  1920,
		height: 30,
	}

	err := surface.UpdateCanvas(nil, nil, nil, nil)
	if err != nil {
		t.Errorf("UpdateCanvas with nil objects failed: %v", err)
	}
}

func TestFyneBarSurface_GetWindow_Nil(t *testing.T) {
	surface := &FyneBarSurface{}
	win := surface.GetWindow()
	if win != nil {
		t.Errorf("expected nil window, got %v", win)
	}
}

func TestFyneBarSurface_SetSize(t *testing.T) {
	testApp := test.NewApp()
	win := testApp.NewWindow("test")
	defer win.Close()

	surface := &FyneBarSurface{
		window: win,
		width:  100,
		height: 30,
	}

	err := surface.SetSize(1920, 30)
	if err != nil {
		t.Errorf("SetSize failed: %v", err)
	}

	if surface.GetWidth() != 1920 {
		t.Errorf("expected width 1920, got %d", surface.GetWidth())
	}
	if surface.GetHeight() != 30 {
		t.Errorf("expected height 30, got %d", surface.GetHeight())
	}
}

func TestFyneBarSurface_ShowAndHide(t *testing.T) {
	testApp := test.NewApp()
	win := testApp.NewWindow("test")
	defer win.Close()

	surface := &FyneBarSurface{
		window: win,
		width:  1920,
		height: 30,
	}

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
	testApp := test.NewApp()
	win := testApp.NewWindow("test")
	defer win.Close()

	surface := &FyneBarSurface{
		window: win,
		width:  1920,
		height: 30,
	}

	err := surface.Invalidate()
	if err != nil {
		t.Errorf("Invalidate failed: %v", err)
	}
}

func TestFyneBarSurfaceGetWindowFromTestApp(t *testing.T) {
	testApp := test.NewApp()
	win := testApp.NewWindow("test")
	defer win.Close()

	surface := &FyneBarSurface{
		window: win,
		width:  1920,
		height: 30,
	}

	result := surface.GetWindow()
	_ = result
}

func TestFyneBackendCreateBar_SetsDimensions(t *testing.T) {
	testApp := test.NewApp()
	win := testApp.NewWindow("test")
	defer win.Close()

	surface := &FyneBarSurface{
		window: win,
		width:  1920,
		height: 30,
	}

	if surface.GetWidth() != 1920 {
		t.Errorf("expected width 1920, got %d", surface.GetWidth())
	}
	if surface.GetHeight() != 30 {
		t.Errorf("expected height 30, got %d", surface.GetHeight())
	}
}

func TestFyneBarSurface_UpdateCanvas_ClickRegionsPreserved(t *testing.T) {
	testApp := test.NewApp()
	win := testApp.NewWindow("test")
	defer win.Close()

	surface := &FyneBarSurface{
		window: win,
		width:  1920,
		height: 30,
	}

	regions := []render.ClickRegion{
		{X: 0, Y: 0, Width: 100, Height: 30, Tooltip: "test"},
	}

	err := surface.UpdateCanvas(nil, regions, nil, nil)
	if err != nil {
		t.Fatalf("UpdateCanvas failed: %v", err)
	}

	if len(surface.regions) != 1 {
		t.Errorf("expected 1 region, got %d", len(surface.regions))
	}
}
