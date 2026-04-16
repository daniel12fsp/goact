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
