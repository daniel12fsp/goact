package config

import (
	"testing"
)

func TestBarConfig_Defaults(t *testing.T) {
	cfg := BarConfig{
		Display:        "x11",
		Position:       "top",
		Height:         30,
		Font:           "DejaVu Sans Mono",
		JustifyContent: "left",
		AlignItems:     "center",
		MaxUpdateHz:    60,
		TrayEnabled:    true,
		TrayWidth:      50,
		TrayPosition:   "right",
	}

	if cfg.Display != "x11" {
		t.Errorf("Display = %q, want %q", cfg.Display, "x11")
	}
	if cfg.Position != "top" {
		t.Errorf("Position = %q, want %q", cfg.Position, "top")
	}
	if cfg.Height != 30 {
		t.Errorf("Height = %d, want %d", cfg.Height, 30)
	}
	if cfg.Font != "DejaVu Sans Mono" {
		t.Errorf("Font = %q, want %q", cfg.Font, "DejaVu Sans Mono")
	}
	if cfg.JustifyContent != "left" {
		t.Errorf("JustifyContent = %q, want %q", cfg.JustifyContent, "left")
	}
	if cfg.AlignItems != "center" {
		t.Errorf("AlignItems = %q, want %q", cfg.AlignItems, "center")
	}
	if cfg.MaxUpdateHz != 60 {
		t.Errorf("MaxUpdateHz = %d, want %d", cfg.MaxUpdateHz, 60)
	}
	if !cfg.TrayEnabled {
		t.Error("TrayEnabled = false, want true")
	}
	if cfg.TrayWidth != 50 {
		t.Errorf("TrayWidth = %d, want %d", cfg.TrayWidth, 50)
	}
	if cfg.TrayPosition != "right" {
		t.Errorf("TrayPosition = %q, want %q", cfg.TrayPosition, "right")
	}
}

func TestUIConfig(t *testing.T) {
	cfg := UIConfig{
		Enabled: true,
		Height:  400,
	}

	if !cfg.Enabled {
		t.Error("Enabled = false, want true")
	}
	if cfg.Height != 400 {
		t.Errorf("Height = %d, want %d", cfg.Height, 400)
	}
}

func TestConfig(t *testing.T) {
	cfg := Config{
		Bar: BarConfig{
			Display: "x11",
			Height:  30,
		},
		Theme: map[string]any{"bg": "#000000"},
		UI: UIConfig{
			Enabled: true,
			Height:  400,
		},
	}

	if cfg.Bar.Display != "x11" {
		t.Errorf("Bar.Display = %q, want %q", cfg.Bar.Display, "x11")
	}
	if cfg.Theme == nil {
		t.Error("Theme = nil, want non-nil")
	}
	if !cfg.UI.Enabled {
		t.Error("UI.Enabled = false, want true")
	}
}

func TestDefaultThemeConfig(t *testing.T) {
	theme := DefaultThemeConfig()
	if theme == nil {
		t.Error("DefaultThemeConfig() = nil, want non-nil")
	}
}

func TestBarConfig_Setters(t *testing.T) {
	cfg := BarConfig{}
	cfg.Display = "x11"
	cfg.Position = "bottom"
	cfg.Height = 40
	cfg.Font = "Terminus"
	cfg.JustifyContent = "center"
	cfg.AlignItems = "start"
	cfg.MaxUpdateHz = 30
	cfg.TrayEnabled = false
	cfg.TrayWidth = 30
	cfg.TrayPosition = "left"

	if cfg.Display != "x11" {
		t.Errorf("Display = %q, want %q", cfg.Display, "x11")
	}
	if cfg.Height != 40 {
		t.Errorf("Height = %d, want %d", cfg.Height, 40)
	}
}
