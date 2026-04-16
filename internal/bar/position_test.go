package bar

import (
	"image"
	"testing"

	"my_bar/internal/display"
	"my_bar/internal/render"
)

type mockSurfaceWithScreenSize struct {
	width        int
	height       int
	screenWidth  int
	screenHeight int
}

func (m *mockSurfaceWithScreenSize) SetSize(width, height int) error { return nil }
func (m *mockSurfaceWithScreenSize) SetPosition(x, y int) error      { return nil }
func (m *mockSurfaceWithScreenSize) Show() error                     { return nil }
func (m *mockSurfaceWithScreenSize) Hide() error                     { return nil }
func (m *mockSurfaceWithScreenSize) Invalidate() error               { return nil }
func (m *mockSurfaceWithScreenSize) Close() error                    { return nil }
func (m *mockSurfaceWithScreenSize) Update(img image.Image, regions []render.ClickRegion, clickHandler func(x, y int) error, hoverHandler func(x, y int, tooltip string)) error {
	return nil
}
func (m *mockSurfaceWithScreenSize) GetWidth() int  { return m.width }
func (m *mockSurfaceWithScreenSize) GetHeight() int { return m.height }
func (m *mockSurfaceWithScreenSize) GetWindow() any { return nil }
func (m *mockSurfaceWithScreenSize) GetScreenSize() (int, int) {
	return m.screenWidth, m.screenHeight
}

func TestCalculateBarPositionFromSurface_UsesScreenSizeProviderForBottom(t *testing.T) {
	surface := &mockSurfaceWithScreenSize{
		width:        1400,
		height:       35,
		screenWidth:  3440,
		screenHeight: 1440,
	}

	x, y := calculateBarPositionFromSurface(surface, display.PositionBottom)

	if x != 0 {
		t.Errorf("expected x=0 for bottom position, got %d", x)
	}
	if y != 1405 {
		t.Errorf("expected y=1405 (1440-35), got %d", y)
	}
}

func TestCalculateBarPositionFromSurface_UsesScreenSizeProviderForRight(t *testing.T) {
	surface := &mockSurfaceWithScreenSize{
		width:        300,
		height:       1440,
		screenWidth:  2560,
		screenHeight: 1440,
	}

	x, y := calculateBarPositionFromSurface(surface, display.PositionRight)

	if x != 2260 {
		t.Errorf("expected x=2260 (2560-300), got %d", x)
	}
	if y != 0 {
		t.Errorf("expected y=0 for right position, got %d", y)
	}
}
