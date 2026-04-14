package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigWithUI(t *testing.T) {
	content := `
[bar]
display = "x11"
position = "top"
height = 30
justify_content = "space-between"
align_items = "center"

[security]
allow_exec = false
allow_network = false
max_update_hz = 30
config_permissions = "strict"

[modules]
order = ["workspace", "disk", "cpu", "ram", "battery"]

[modules.workspace]
enabled = true
flex = 0

[modules.disk]
enabled = true
flex = 0

[modules.cpu]
enabled = true
flex = 0

[modules.ram]
enabled = true
flex = 1

[modules.battery]
enabled = true
flex = 0

[ui]
enabled = true
height = 30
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

	if cfg.Bar.JustifyContent != "space-between" {
		t.Errorf("expected justify_content 'space-between', got '%s'", cfg.Bar.JustifyContent)
	}

	if cfg.Bar.AlignItems != "center" {
		t.Errorf("expected align_items 'center', got '%s'", cfg.Bar.AlignItems)
	}

	if !cfg.UI.Enabled {
		t.Error("expected UI enabled")
	}
	if cfg.UI.Height != 30 {
		t.Errorf("expected UI height 30, got %d", cfg.UI.Height)
	}
}

func TestLoadConfigFlexDefaults(t *testing.T) {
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
order = ["workspace"]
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

	if cfg.Bar.JustifyContent != "flex-start" {
		t.Errorf("expected default justify_content 'flex-start', got '%s'", cfg.Bar.JustifyContent)
	}

	if cfg.Bar.AlignItems != "center" {
		t.Errorf("expected default align_items 'center', got '%s'", cfg.Bar.AlignItems)
	}
}

func TestLoadConfigEmptyGroups(t *testing.T) {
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
order = ["workspace"]

[ui]
enabled = true
height = 30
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

	if cfg.UI.Enabled != true {
		t.Error("expected UI enabled by default")
	}
}
