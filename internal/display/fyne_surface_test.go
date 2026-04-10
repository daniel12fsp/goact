//go:build unit

package display

import (
	"image"
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"my_bar/internal/render"
)

func TestFyneBarSurfaceImplementsBarSurface(t *testing.T) {
	var _ BarSurface = (*FyneBarSurface)(nil)
}

func TestFyneBarSurfaceSetSize(t *testing.T) {
	surface := &FyneBarSurface{width: 100, height: 30}
	err := surface.SetSize(800, 30)
	if err != nil {
		t.Errorf("SetSize failed: %v", err)
	}
	if surface.width != 800 || surface.height != 30 {
		t.Errorf("expected 800x30, got %dx%d", surface.width, surface.height)
	}
}

func TestFyneBarSurfaceSetPosition(t *testing.T) {
	surface := &FyneBarSurface{}
	err := surface.SetPosition(0, 0)
	if err != nil {
		t.Errorf("SetPosition failed: %v", err)
	}
}

func TestFyneBarSurfaceSetPositionTop(t *testing.T) {
	strut := NewX11Strut()
	surface := &FyneBarSurface{
		width:        800,
		height:       30,
		strutManager: strut,
	}

	err := surface.SetPosition(0, 0)
	if err != nil {
		t.Errorf("SetPosition failed: %v", err)
	}
}

func TestFyneBarSurfaceShow(t *testing.T) {
	surface := &FyneBarSurface{}
	err := surface.Show()
	if err != nil {
		t.Errorf("Show failed: %v", err)
	}
}

func TestFyneBarSurfaceHide(t *testing.T) {
	surface := &FyneBarSurface{}
	err := surface.Hide()
	if err != nil {
		t.Errorf("Hide failed: %v", err)
	}
}

func TestFyneBarSurfaceInvalidate(t *testing.T) {
	surface := &FyneBarSurface{}
	err := surface.Invalidate()
	if err != nil {
		t.Errorf("Invalidate failed: %v", err)
	}
}

func TestFyneBarSurfaceClose(t *testing.T) {
	surface := &FyneBarSurface{}
	err := surface.Close()
	if err != nil {
		t.Errorf("Close failed: %v", err)
	}
}

func TestFyneBarSurfaceUpdateCanvas(t *testing.T) {
	surface := &FyneBarSurface{width: 100, height: 30}

	objects := []fyne.CanvasObject{
		canvas.NewText("Hello", color.White),
		canvas.NewRectangle(color.Black),
	}
	regions := []render.ClickRegion{
		{Bounds: image.Rect(0, 0, 50, 30)},
	}
	handler := func(x, y int) error {
		return nil
	}

	err := surface.UpdateCanvas(objects, regions, handler)
	if err != nil {
		t.Errorf("UpdateCanvas failed: %v", err)
	}

	if surface.content == nil {
		t.Error("expected content to be set")
	}

	if len(surface.regions) != 1 {
		t.Errorf("expected 1 region, got %d", len(surface.regions))
	}
}
