package shared

import (
	"testing"

	module "my_bar/internal/bar/components"
)

func TestColorConfigToColor(t *testing.T) {
	cfg := &ColorConfig{R: 0xff, G: 0x80, B: 0x40, A: 0xc8}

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
	cfg := &ColorConfig{R: 0x64, G: 0x96, B: 0xc8, A: 0xff}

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
	seg := DefaultSegmentConfigHex("#1e1e1eff", "#c8c8c8ff")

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
	if seg.BorderRadius != 0 {
		t.Errorf("expected border radius 0, got %d", seg.BorderRadius)
	}
}

func TestSegmentConfigApplyDefaults(t *testing.T) {
	defaults := DefaultSegmentConfigHex("#1e1e1eff", "#c8c8c8ff")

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
	bg := &ColorConfig{R: 0x32, G: 0x32, B: 0x32, A: 0xff}
	defaults := DefaultSegmentConfigHex("#1e1e1eff", "#c8c8c8ff")

	seg := &SegmentConfig{Background: bg}
	seg.ApplyDefaults(defaults)

	if seg.Background != bg {
		t.Error("expected existing background to be preserved")
	}
}

func TestSegmentConfigApplyDefaultsZeroRadius(t *testing.T) {
	defaults := SegmentConfig{
		Background:          &ColorConfig{R: 0x1e, G: 0x1e, B: 0x1e, A: 0xff},
		Foreground:          &ColorConfig{R: 0xc8, G: 0xc8, B: 0xc8, A: 0xff},
		SeparatorBackground: &ColorConfig{R: 0x1e, G: 0x1e, B: 0x1e, A: 0xff},
		BorderRadius:        4,
	}

	seg := &SegmentConfig{}
	seg.ApplyDefaults(defaults)

	if seg.BorderRadius != 4 {
		t.Errorf("expected border radius 4, got %d", seg.BorderRadius)
	}
}

func TestModuleColorConversion(t *testing.T) {
	cfg := &ColorConfig{R: 0xff, G: 0x00, B: 0x00, A: 0xff}

	modColor := ColorFromConfig(cfg)
	if modColor == nil {
		t.Fatal("expected non-nil module color")
	}
	if modColor.R != 255 {
		t.Errorf("expected R=255, got %d", modColor.R)
	}
}

func TestSegmentConfigImplementsModuleStyle(t *testing.T) {
	seg := DefaultSegmentConfigHex("#1e1e1eff", "#c8c8c8ff")

	_ = module.Style{
		Background:   seg.Background.ToColor(),
		Color:        seg.Foreground.ToColor(),
		BorderRadius: seg.BorderRadius,
	}
}
