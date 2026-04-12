//go:build unit

package display

import (
	"image"
	"image/color"
	"sync/atomic"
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

func TestFyneBarSurfaceRunOnUIThreadWithNilApp(t *testing.T) {
	surface := &FyneBarSurface{width: 100, height: 30}
	var called atomic.Bool
	surface.runOnUIThread(func() {
		called.Store(true)
	})
	if !called.Load() {
		t.Error("expected runOnUIThread to call function directly when app is nil")
	}
}

func TestFyneBarSurfaceUpdateCanvasWithNilApp(t *testing.T) {
	surface := &FyneBarSurface{width: 100, height: 30}

	objects := []fyne.CanvasObject{
		canvas.NewText("Hello", color.White),
		canvas.NewRectangle(color.Black),
	}
	regions := []render.ClickRegion{
		{Bounds: image.Rect(0, 0, 50, 30)},
	}
	clickHandler := func(x, y int) error { return nil }
	hoverHandler := func(x, y int, tooltip string) {}

	err := surface.UpdateCanvas(objects, regions, clickHandler, hoverHandler)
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

func TestFyneBarSurfaceSetSizeWithNilApp(t *testing.T) {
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
	surface := &FyneBarSurface{
		width:  800,
		height: 30,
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
	clickHandler := func(x, y int) error {
		return nil
	}
	hoverHandler := func(x, y int, tooltip string) {}

	err := surface.UpdateCanvas(objects, regions, clickHandler, hoverHandler)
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

func TestFyneBarSurfaceHoverRegionDetection(t *testing.T) {
	surface := &FyneBarSurface{width: 800, height: 30}

	regions := []render.ClickRegion{
		{X: 0, Y: 0, Width: 100, Height: 30, Tooltip: "Region 1"},
		{X: 100, Y: 0, Width: 100, Height: 30, Tooltip: "Region 2"},
	}

	surface.UpdateCanvas(nil, regions, nil, nil)

	surface.onMouseMoved(50, 15)

	if surface.currentRegion == nil {
		t.Error("expected currentRegion to be set")
	}

	if surface.currentRegion.Tooltip != "Region 1" {
		t.Errorf("expected tooltip 'Region 1', got %q", surface.currentRegion.Tooltip)
	}
}

func TestFyneBarSurfaceHoverNoTooltip(t *testing.T) {
	surface := &FyneBarSurface{width: 800, height: 30}

	regions := []render.ClickRegion{
		{X: 0, Y: 0, Width: 100, Height: 30, Tooltip: ""},
	}

	surface.UpdateCanvas(nil, regions, nil, nil)

	surface.onMouseMoved(50, 15)

	if surface.currentRegion == nil {
		t.Error("expected currentRegion to be set even with empty tooltip")
	}
}

func TestFyneBarSurfaceHoverMouseOut(t *testing.T) {
	surface := &FyneBarSurface{width: 800, height: 30}

	regions := []render.ClickRegion{
		{X: 0, Y: 0, Width: 100, Height: 30, Tooltip: "Test"},
	}

	surface.UpdateCanvas(nil, regions, nil, nil)

	surface.onMouseMoved(50, 15)
	if surface.currentRegion == nil {
		t.Fatal("expected currentRegion to be set")
	}

	surface.onMouseOut()

	if surface.currentRegion != nil {
		t.Error("expected currentRegion to be nil after mouse out")
	}
}

func TestFyneBarSurfaceHoverRegionChange(t *testing.T) {
	surface := &FyneBarSurface{width: 800, height: 30}

	regions := []render.ClickRegion{
		{X: 0, Y: 0, Width: 100, Height: 30, Tooltip: "Region 1"},
		{X: 100, Y: 0, Width: 100, Height: 30, Tooltip: "Region 2"},
	}

	surface.UpdateCanvas(nil, regions, nil, nil)

	surface.onMouseMoved(50, 15)
	if surface.currentRegion.Tooltip != "Region 1" {
		t.Fatalf("expected Region 1, got %q", surface.currentRegion.Tooltip)
	}

	surface.onMouseMoved(150, 15)
	if surface.currentRegion.Tooltip != "Region 2" {
		t.Errorf("expected Region 2, got %q", surface.currentRegion.Tooltip)
	}
}

func TestFyneBarSurfaceGetWidth(t *testing.T) {
	surface := &FyneBarSurface{width: 1920, height: 30}
	if surface.GetWidth() != 1920 {
		t.Errorf("expected width 1920, got %d", surface.GetWidth())
	}
}

func TestFyneBarSurfaceGetHeight(t *testing.T) {
	surface := &FyneBarSurface{width: 1920, height: 30}
	if surface.GetHeight() != 30 {
		t.Errorf("expected height 30, got %d", surface.GetHeight())
	}
}

func TestFyneBarSurfaceGetWidthDefault(t *testing.T) {
	surface := &FyneBarSurface{}
	if surface.GetWidth() != 0 {
		t.Errorf("expected default width 0, got %d", surface.GetWidth())
	}
}

func TestFyneBarSurfaceGetHeightDefault(t *testing.T) {
	surface := &FyneBarSurface{}
	if surface.GetHeight() != 0 {
		t.Errorf("expected default height 0, got %d", surface.GetHeight())
	}
}
