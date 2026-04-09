package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigWithGroups(t *testing.T) {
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

[modules.groups.left]
modules = ["workspace", "disk", "cpu"]
flex = 0

[modules.groups.center]
modules = ["ram", "battery"]
flex = 1
justify_content = "center"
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

	if len(cfg.Modules.Groups) != 2 {
		t.Errorf("expected 2 groups, got %d", len(cfg.Modules.Groups))
	}

	leftGroup, exists := cfg.Modules.Groups["left"]
	if !exists {
		t.Fatal("left group not found")
	}
	if len(leftGroup.Modules) != 3 {
		t.Errorf("left group should have 3 modules, got %d", len(leftGroup.Modules))
	}
	if leftGroup.Flex != 0 {
		t.Errorf("left group should have flex=0, got %d", leftGroup.Flex)
	}

	centerGroup, exists := cfg.Modules.Groups["center"]
	if !exists {
		t.Fatal("center group not found")
	}
	if len(centerGroup.Modules) != 2 {
		t.Errorf("center group should have 2 modules, got %d", len(centerGroup.Modules))
	}
	if centerGroup.Flex != 1 {
		t.Errorf("center group should have flex=1, got %d", centerGroup.Flex)
	}
	if centerGroup.JustifyContent != "center" {
		t.Errorf("center group should have justify_content='center', got '%s'", centerGroup.JustifyContent)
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

	if cfg.Modules.Groups != nil && len(cfg.Modules.Groups) > 0 {
		t.Errorf("expected no groups, got %d", len(cfg.Modules.Groups))
	}
}
