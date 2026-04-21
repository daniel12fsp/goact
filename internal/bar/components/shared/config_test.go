package shared

import (
	"testing"

	module "my_bar/internal/bar/components"
)

func TestColorConfigToColor(t *testing.T) {
	cfg := &ColorConfig{R: 255, G: 128, B: 64, A: 200}

	color := cfg.ToColor()
	if color == nil {
		t.Fatal("ToColor() returned nil")
	}
	if color.R != 255 {
		t.Errorf("expected R=255, got %d", color.R)
	}
	if color.G != 128 {
		t.Errorf("expected G=128, got %d", color.G)
	}
	if color.B != 64 {
		t.Errorf("expected B=64, got %d", color.B)
	}
	if color.A != 200 {
		t.Errorf("expected A=200, got %d", color.A)
	}
}

func TestColorConfigToColorNil(t *testing.T) {
	var cfg *ColorConfig

	color := cfg.ToColor()
	if color != nil {
		t.Error("expected nil for nil config")
	}
}

func TestColorFromConfig(t *testing.T) {
	cfg := &ColorConfig{R: 100, G: 150, B: 200, A: 255}

	color := ColorFromConfig(cfg)
	if color == nil {
		t.Fatal("ColorFromConfig() returned nil")
	}
	if color.R != 100 {
		t.Errorf("expected R=100, got %d", color.R)
	}
}

func TestColorFromConfigNil(t *testing.T) {
	var cfg *ColorConfig

	color := ColorFromConfig(cfg)
	if color != nil {
		t.Error("expected nil for nil config")
	}
}

func TestSegmentConfigDefaultSegmentConfig(t *testing.T) {
	seg := DefaultSegmentConfig(30, 30, 30, 200, 200, 200)

	if seg.Background == nil {
		t.Fatal("expected background to be set")
	}
	if seg.Background.R != 30 {
		t.Errorf("expected background R=30, got %d", seg.Background.R)
	}
	if seg.Foreground == nil {
		t.Fatal("expected foreground to be set")
	}
	if seg.SeparatorBackground == nil {
		t.Fatal("expected separator background to be set")
	}
	if seg.BorderRadius == 0 {
		t.Error("expected non-zero border radius")
	}
}

func TestSegmentConfigApplyDefaults(t *testing.T) {
	defaults := DefaultSegmentConfig(30, 30, 30, 200, 200, 200)

	seg := &SegmentConfig{}
	seg.ApplyDefaults(defaults)

	if seg.Background == nil {
		t.Error("expected background to be applied")
	}
	if seg.Foreground == nil {
		t.Error("expected foreground to be applied")
	}
	if seg.SeparatorBackground == nil {
		t.Error("expected separator background to be applied")
	}
}

func TestSegmentConfigApplyDefaultsPartial(t *testing.T) {
	bg := &ColorConfig{R: 50, G: 50, B: 50, A: 255}
	defaults := DefaultSegmentConfig(30, 30, 30, 200, 200, 200)

	seg := &SegmentConfig{Background: bg}
	seg.ApplyDefaults(defaults)

	if seg.Background != bg {
		t.Error("expected existing background to be preserved")
	}
}

func TestSegmentConfigApplyDefaultsZeroRadius(t *testing.T) {
	defaults := SegmentConfig{
		Background:          &ColorConfig{R: 30, G: 30, B: 30, A: 255},
		Foreground:          &ColorConfig{R: 200, G: 200, B: 200, A: 255},
		SeparatorBackground: &ColorConfig{R: 30, G: 30, B: 30, A: 255},
		BorderRadius:        4,
	}

	seg := &SegmentConfig{}
	seg.ApplyDefaults(defaults)

	if seg.BorderRadius != 4 {
		t.Errorf("expected border radius 4, got %d", seg.BorderRadius)
	}
}

func TestModuleColorConversion(t *testing.T) {
	cfg := &ColorConfig{R: 255, G: 0, B: 0, A: 255}

	modColor := ColorFromConfig(cfg)
	if modColor == nil {
		t.Fatal("expected non-nil module color")
	}
	if modColor.R != 255 {
		t.Errorf("expected R=255, got %d", modColor.R)
	}
}

func TestSegmentConfigImplementsModuleStyle(t *testing.T) {
	seg := DefaultSegmentConfig(30, 30, 30, 200, 200, 200)

	_ = module.Style{
		Background:   seg.Background.ToColor(),
		Color:        seg.Foreground.ToColor(),
		BorderRadius: seg.BorderRadius,
	}
}
