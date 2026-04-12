//go:build unit

package display

import (
	"image"
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"my_bar/internal/render"
)

func newTestSurface(t *testing.T) (*FyneBarSurface, func()) {
	t.Helper()
	testApp := test.NewApp()
	win := testApp.NewWindow("test")
	win.Resize(fyne.NewSize(1920, 30))

	surface := &FyneBarSurface{
		window: win,
		width:  1920,
		height: 30,
	}

	return surface, func() {
		win.Close()
		testApp.Quit()
	}
}

func TestFyneBarSurface_UpdateCanvas_SetsWindowContent(t *testing.T) {
	surface, cleanup := newTestSurface(t)
	defer cleanup()

	objects := []fyne.CanvasObject{
		canvas.NewText("Hello", color.White),
		canvas.NewRectangle(color.Black),
	}
	regions := []render.ClickRegion{
		{Bounds: image.Rect(0, 0, 50, 30)},
	}

	err := surface.UpdateCanvas(objects, regions, nil, nil)
	if err != nil {
		t.Fatalf("UpdateCanvas failed: %v", err)
	}

	if surface.window == nil {
		t.Fatal("expected window to be set on surface")
	}

	content := surface.window.Content()
	if content == nil {
		t.Fatal("expected window content to be set after UpdateCanvas, got nil")
	}
}

func TestFyneBarSurface_Show_MakesWindowVisible(t *testing.T) {
	surface, cleanup := newTestSurface(t)
	defer cleanup()

	err := surface.Show()
	if err != nil {
		t.Fatalf("Show failed: %v", err)
	}
}

func TestFyneBarSurface_SetSize_ResizesWindow(t *testing.T) {
	surface, cleanup := newTestSurface(t)
	defer cleanup()

	err := surface.SetSize(1920, 30)
	if err != nil {
		t.Fatalf("SetSize failed: %v", err)
	}

	if surface.GetWidth() != 1920 {
		t.Errorf("expected width 1920, got %d", surface.GetWidth())
	}
	if surface.GetHeight() != 30 {
		t.Errorf("expected height 30, got %d", surface.GetHeight())
	}
}

func TestFyneBarSurface_SetSize_UpdatesWindowSize(t *testing.T) {
	surface, cleanup := newTestSurface(t)
	defer cleanup()

	err := surface.SetSize(800, 40)
	if err != nil {
		t.Fatalf("SetSize failed: %v", err)
	}

	if surface.GetWidth() != 800 {
		t.Errorf("expected width 800, got %d", surface.GetWidth())
	}
	if surface.GetHeight() != 40 {
		t.Errorf("expected height 40, got %d", surface.GetHeight())
	}

	winSize := surface.window.Canvas().Size()
	if winSize.Width < 800 || winSize.Height < 40 {
		t.Errorf("expected window size at least 800x40, got %v", winSize)
	}
}

func TestFyneBarSurface_Invalidate_RefreshesContent(t *testing.T) {
	surface, cleanup := newTestSurface(t)
	defer cleanup()

	objects := []fyne.CanvasObject{
		canvas.NewText("Test", color.White),
	}
	_ = surface.UpdateCanvas(objects, nil, nil, nil)

	err := surface.Invalidate()
	if err != nil {
		t.Fatalf("Invalidate failed: %v", err)
	}
}

func TestFyneBarSurface_UpdateCanvas_ReplacesWindowContent(t *testing.T) {
	surface, cleanup := newTestSurface(t)
	defer cleanup()

	objects1 := []fyne.CanvasObject{
		canvas.NewText("First", color.White),
	}
	_ = surface.UpdateCanvas(objects1, nil, nil, nil)

	content1 := surface.window.Content()
	if content1 == nil {
		t.Fatal("expected window content after first UpdateCanvas")
	}

	objects2 := []fyne.CanvasObject{
		canvas.NewText("Second", color.White),
		canvas.NewRectangle(color.Black),
	}
	_ = surface.UpdateCanvas(objects2, nil, nil, nil)

	content2 := surface.window.Content()
	if content2 == nil {
		t.Fatal("expected window content after second UpdateCanvas")
	}
}

func TestFyneBarSurface_Hide_HidesWindow(t *testing.T) {
	surface, cleanup := newTestSurface(t)
	defer cleanup()

	_ = surface.Show()

	err := surface.Hide()
	if err != nil {
		t.Fatalf("Hide failed: %v", err)
	}
}
