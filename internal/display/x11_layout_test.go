package display

import (
	"testing"

	"github.com/jezek/xgb/xproto"
)

func TestDefaultBarWidth_UsesRequestedWidth(t *testing.T) {
	screen := &xproto.ScreenInfo{WidthInPixels: 3440}
	got := defaultBarWidth(screen, 1200)
	if got != 1200 {
		t.Errorf("defaultBarWidth() = %d, want 1200", got)
	}
}

func TestDefaultBarWidth_UsesScreenWidthWhenRequestedMissing(t *testing.T) {
	screen := &xproto.ScreenInfo{WidthInPixels: 3440}
	got := defaultBarWidth(screen, 0)
	if got != 3440 {
		t.Errorf("defaultBarWidth() = %d, want 3440", got)
	}
}

func TestDefaultBarWidth_FallsBackToDefault(t *testing.T) {
	got := defaultBarWidth(nil, 0)
	if got != 1920 {
		t.Errorf("defaultBarWidth() = %d, want 1920", got)
	}
}

func TestBarGeometryForPosition_Bottom(t *testing.T) {
	screen := &xproto.ScreenInfo{WidthInPixels: 1920, HeightInPixels: 1080}
	x, y, w, h := barGeometryForPosition(screen, BarOptions{Position: PositionBottom, Height: 30})
	if x != 0 || y != 1050 || w != 1920 || h != 30 {
		t.Fatalf("barGeometryForPosition(bottom) = (%d,%d,%d,%d), want (0,1050,1920,30)", x, y, w, h)
	}
}

func TestBarGeometryForPosition_Right(t *testing.T) {
	screen := &xproto.ScreenInfo{WidthInPixels: 1920, HeightInPixels: 1080}
	x, y, w, h := barGeometryForPosition(screen, BarOptions{Position: PositionRight, Height: 40})
	if x != 1880 || y != 0 || w != 40 || h != 1080 {
		t.Fatalf("barGeometryForPosition(right) = (%d,%d,%d,%d), want (1880,0,40,1080)", x, y, w, h)
	}
}
