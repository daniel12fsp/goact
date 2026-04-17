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

[security]
allow_exec = true
allow_network = false
max_update_hz = 60
config_permissions = "loose"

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

	if cfg.Security.AllowExec != true {
		t.Errorf("expected allow_exec true, got %v", cfg.Security.AllowExec)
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

	if cfg.Security.ConfigPerms != "strict" {
		t.Errorf("expected default config_permissions 'strict', got '%s'", cfg.Security.ConfigPerms)
	}
}

func TestLoadConfigHexColors(t *testing.T) {
	content := `
[theme]
background = "#112233"
foreground = "#44556677"
error_color = "#FF0000"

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

	if cfg.Theme.Background == nil {
		t.Fatal("expected theme background to be set")
	}
	if cfg.Theme.Background.R != 0x11 || cfg.Theme.Background.G != 0x22 || cfg.Theme.Background.B != 0x33 || cfg.Theme.Background.A != 0xFF {
		t.Fatalf("unexpected background color: %#v", cfg.Theme.Background)
	}

	if cfg.Theme.Foreground == nil {
		t.Fatal("expected theme foreground to be set")
	}
	if cfg.Theme.Foreground.R != 0x44 || cfg.Theme.Foreground.G != 0x55 || cfg.Theme.Foreground.B != 0x66 || cfg.Theme.Foreground.A != 0x77 {
		t.Fatalf("unexpected foreground color: %#v", cfg.Theme.Foreground)
	}
}

func TestLoadConfigRejectsLegacyColorTable(t *testing.T) {
	content := `
[theme]
background = {r = 30, g = 30, b = 30, a = 255}

[modules]
order = ["datetime"]
`

	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "config.toml")
	if err := os.WriteFile(tmpFile, []byte(content), 0600); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	if _, err := LoadConfig(tmpFile); err == nil {
		t.Fatal("expected LoadConfig() to fail for legacy color table format")
	}
}

func TestLoadConfigRejectsInvalidHexColor(t *testing.T) {
	content := `
[theme]
background = "#12ZZ34"

[modules]
order = ["datetime"]
`

	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "config.toml")
	if err := os.WriteFile(tmpFile, []byte(content), 0600); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	if _, err := LoadConfig(tmpFile); err == nil {
		t.Fatal("expected LoadConfig() to fail for invalid hex color")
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
				Bar:      BarConfig{Display: "auto", Position: "top", Height: 30},
				Security: SecurityConfig{ConfigPerms: "strict", MaxUpdateHz: 30},
			},
			wantErr: false,
		},
		{
			name: "valid config with traybar",
			config: &Config{
				Bar:      BarConfig{Display: "auto", Position: "top", Height: 30},
				Security: SecurityConfig{ConfigPerms: "strict", MaxUpdateHz: 30},
				Modules:  ModulesConfig{Order: []string{"workspace", "space", "datetime", "traybar"}},
			},
			wantErr: false,
		},
		{
			name: "invalid display",
			config: &Config{
				Bar:      BarConfig{Display: "invalid", Position: "top", Height: 30},
				Security: SecurityConfig{ConfigPerms: "strict", MaxUpdateHz: 30},
			},
			wantErr: true,
		},
		{
			name: "invalid position",
			config: &Config{
				Bar:      BarConfig{Display: "auto", Position: "middle", Height: 30},
				Security: SecurityConfig{ConfigPerms: "strict", MaxUpdateHz: 30},
			},
			wantErr: true,
		},
		{
			name: "invalid height too low",
			config: &Config{
				Bar:      BarConfig{Display: "auto", Position: "top", Height: 0},
				Security: SecurityConfig{ConfigPerms: "strict", MaxUpdateHz: 30},
			},
			wantErr: true,
		},
		{
			name: "invalid height too high",
			config: &Config{
				Bar:      BarConfig{Display: "auto", Position: "top", Height: 501},
				Security: SecurityConfig{ConfigPerms: "strict", MaxUpdateHz: 30},
			},
			wantErr: true,
		},
		{
			name: "invalid permissions",
			config: &Config{
				Bar:      BarConfig{Display: "auto", Position: "top", Height: 30},
				Security: SecurityConfig{ConfigPerms: "invalid", MaxUpdateHz: 30},
			},
			wantErr: true,
		},
		{
			name: "invalid update hz",
			config: &Config{
				Bar:      BarConfig{Display: "auto", Position: "top", Height: 30},
				Security: SecurityConfig{ConfigPerms: "strict", MaxUpdateHz: 0},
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

func TestLoadConfigWithTraybar(t *testing.T) {
	content := `
[bar]
display = "x11"
position = "top"
height = 30

[security]
allow_exec = false
allow_network = false
max_update_hz = 30
config_permissions = "strict"

[modules]
order = ["workspace", "space", "datetime", "traybar"]

[modules.traybar]
enabled = true
icon_size = 24
spacing = 4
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

	if len(cfg.Modules.Order) != 4 {
		t.Errorf("expected 4 modules in order, got %d", len(cfg.Modules.Order))
	}

	if cfg.Modules.Order[3] != "traybar" {
		t.Errorf("expected traybar as 4th module, got %s", cfg.Modules.Order[3])
	}
}

func TestValidateJustifyContent(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name: "valid flex-start",
			config: &Config{
				Bar:      BarConfig{Display: "auto", Position: "top", Height: 30, JustifyContent: "flex-start"},
				Security: SecurityConfig{ConfigPerms: "strict", MaxUpdateHz: 30},
			},
			wantErr: false,
		},
		{
			name: "valid flex-end",
			config: &Config{
				Bar:      BarConfig{Display: "auto", Position: "top", Height: 30, JustifyContent: "flex-end"},
				Security: SecurityConfig{ConfigPerms: "strict", MaxUpdateHz: 30},
			},
			wantErr: false,
		},
		{
			name: "valid center",
			config: &Config{
				Bar:      BarConfig{Display: "auto", Position: "top", Height: 30, JustifyContent: "center"},
				Security: SecurityConfig{ConfigPerms: "strict", MaxUpdateHz: 30},
			},
			wantErr: false,
		},
		{
			name: "valid space-between",
			config: &Config{
				Bar:      BarConfig{Display: "auto", Position: "top", Height: 30, JustifyContent: "space-between"},
				Security: SecurityConfig{ConfigPerms: "strict", MaxUpdateHz: 30},
			},
			wantErr: false,
		},
		{
			name: "valid space-around",
			config: &Config{
				Bar:      BarConfig{Display: "auto", Position: "top", Height: 30, JustifyContent: "space-around"},
				Security: SecurityConfig{ConfigPerms: "strict", MaxUpdateHz: 30},
			},
			wantErr: false,
		},
		{
			name: "valid space-evenly",
			config: &Config{
				Bar:      BarConfig{Display: "auto", Position: "top", Height: 30, JustifyContent: "space-evenly"},
				Security: SecurityConfig{ConfigPerms: "strict", MaxUpdateHz: 30},
			},
			wantErr: false,
		},
		{
			name: "empty allowed",
			config: &Config{
				Bar:      BarConfig{Display: "auto", Position: "top", Height: 30, JustifyContent: ""},
				Security: SecurityConfig{ConfigPerms: "strict", MaxUpdateHz: 30},
			},
			wantErr: false,
		},
		{
			name: "invalid justify",
			config: &Config{
				Bar:      BarConfig{Display: "auto", Position: "top", Height: 30, JustifyContent: "invalid"},
				Security: SecurityConfig{ConfigPerms: "strict", MaxUpdateHz: 30},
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
