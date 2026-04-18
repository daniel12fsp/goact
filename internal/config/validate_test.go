package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateConfigFilePermissions(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "config-*.toml")
	if err != nil {
		t.Fatalf("CreateTemp() error = %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if err := tmpFile.Chmod(0600); err != nil {
		t.Fatalf("Chmod(0600) error = %v", err)
	}
	if err := ValidateConfigFilePermissions(tmpFile.Name(), true); err != nil {
		t.Fatalf("ValidateConfigFilePermissions() error = %v", err)
	}

	if err := tmpFile.Chmod(0644); err != nil {
		t.Fatalf("Chmod(0644) error = %v", err)
	}
	if err := ValidateConfigFilePermissions(tmpFile.Name(), true); err == nil {
		t.Fatal("expected permissions error")
	}

	if err := ValidateConfigFilePermissions(tmpFile.Name(), false); err != nil {
		t.Fatalf("expected loose mode to allow permissions, got %v", err)
	}
}

func TestValidatePluginPath(t *testing.T) {
	pluginDir := t.TempDir()

	if err := ValidatePluginPath("plugin.so", pluginDir); err != nil {
		t.Fatalf("expected valid plugin path, got %v", err)
	}

	absPath := filepath.Join(pluginDir, "plugin.so")
	if err := ValidatePluginPath(absPath, pluginDir); err == nil {
		t.Fatal("expected absolute path to be rejected")
	}

	if err := ValidatePluginPath("../escape.so", pluginDir); err == nil {
		t.Fatal("expected path traversal to be rejected")
	}
}

func TestValidateResourceLimits(t *testing.T) {
	if err := ValidateResourceLimits(30); err != nil {
		t.Fatalf("expected valid limit, got %v", err)
	}
	if err := ValidateResourceLimits(0); err == nil {
		t.Fatal("expected lower bound error")
	}
	if err := ValidateResourceLimits(1001); err == nil {
		t.Fatal("expected upper bound error")
	}
}
