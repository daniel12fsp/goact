package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	content := `
[bar]
display = "x11"
position = "top"
height = 40
max_update_hz = 60

[modules]
order = ["datetime", "space"]

[modules.datetime]
enabled = true
format = "2006-01-02"

[modules.space]
enabled = true
`

	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "config.toml")
	if err := os.WriteFile(tmpFile, []byte(content), 0600); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	cfg, err := LoadConfig(tmpFile)
	if err != nil {
		t.Fatalf("LoadConfig() returned error: %v", err)
	}

	if cfg.Bar.Display != "x11" {
		t.Errorf("expected display 'x11', got '%s'", cfg.Bar.Display)
	}
	if cfg.Bar.Position != "top" {
		t.Errorf("expected position 'top', got '%s'", cfg.Bar.Position)
	}
	if cfg.Bar.Height != 40 {
		t.Errorf("expected height 40, got %d", cfg.Bar.Height)
	}
	if cfg.Bar.MaxUpdateHz != 60 {
		t.Errorf("expected max_update_hz 60, got %d", cfg.Bar.MaxUpdateHz)
	}
	if len(cfg.Modules.Order) != 2 {
		t.Errorf("expected 2 modules in order, got %d", len(cfg.Modules.Order))
	}
}

func TestLoadConfigDefaults(t *testing.T) {
	content := `
[modules]
order = ["datetime"]
`

	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "config.toml")
	if err := os.WriteFile(tmpFile, []byte(content), 0600); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	cfg, err := LoadConfig(tmpFile)
	if err != nil {
		t.Fatalf("LoadConfig() returned error: %v", err)
	}

	if cfg.Bar.Display != "auto" {
		t.Errorf("expected default display 'auto', got '%s'", cfg.Bar.Display)
	}
	if cfg.Bar.Position != "top" {
		t.Errorf("expected default position 'top', got '%s'", cfg.Bar.Position)
	}
	if cfg.Bar.Height != 30 {
		t.Errorf("expected default height 30, got %d", cfg.Bar.Height)
	}
	if cfg.Bar.MaxUpdateHz != 30 {
		t.Errorf("expected default max_update_hz 30, got %d", cfg.Bar.MaxUpdateHz)
	}
}

func TestValidateConfig(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name: "valid config",
			config: &Config{
				Bar: BarConfig{Display: "auto", Position: "top", Height: 30, MaxUpdateHz: 30},
			},
			wantErr: false,
		},
		{
			name: "invalid display",
			config: &Config{
				Bar: BarConfig{Display: "invalid", Position: "top", Height: 30, MaxUpdateHz: 30},
			},
			wantErr: true,
		},
		{
			name: "invalid position",
			config: &Config{
				Bar: BarConfig{Display: "auto", Position: "middle", Height: 30, MaxUpdateHz: 30},
			},
			wantErr: true,
		},
		{
			name: "invalid update hz",
			config: &Config{
				Bar: BarConfig{Display: "auto", Position: "top", Height: 30, MaxUpdateHz: 0},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateConfig(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateConfig() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateJustifyContent(t *testing.T) {
	tests := []struct {
		value   string
		wantErr bool
	}{
		{"flex-start", false},
		{"flex-end", false},
		{"center", false},
		{"space-between", false},
		{"space-around", false},
		{"space-evenly", false},
		{"", false},
		{"invalid", true},
	}

	for _, tt := range tests {
		cfg := &Config{Bar: BarConfig{Display: "auto", Position: "top", Height: 30, MaxUpdateHz: 30, JustifyContent: tt.value}}
		err := ValidateConfig(cfg)
		if (err != nil) != tt.wantErr {
			t.Errorf("justify=%q err=%v wantErr=%v", tt.value, err, tt.wantErr)
		}
	}
}
