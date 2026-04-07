//go:build linux

package plugin

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewPluginLoader(t *testing.T) {
	loader, err := NewPluginLoader()
	if err != nil {
		t.Fatalf("NewPluginLoader() failed: %v", err)
	}

	if loader.pluginDir == "" {
		t.Error("pluginDir should not be empty")
	}

	homeDir, _ := os.UserHomeDir()
	expectedDir := filepath.Join(homeDir, ".local", "share", "my_bar", "plugins")

	if loader.pluginDir != expectedDir {
		t.Errorf("expected pluginDir %s, got %s", expectedDir, loader.pluginDir)
	}
}

func TestPluginDir(t *testing.T) {
	loader, _ := NewPluginLoader()

	if loader.PluginDir() != loader.pluginDir {
		t.Error("PluginDir() should return pluginDir")
	}
}

func TestLoadPluginNotExists(t *testing.T) {
	loader, _ := NewPluginLoader()

	_, err := loader.LoadPlugin("nonexistent.so")
	if err == nil {
		t.Error("LoadPlugin should fail for nonexistent plugin")
	}
}

func TestLoadPluginFromPathOutsideDir(t *testing.T) {
	loader, _ := NewPluginLoader()

	_, err := loader.LoadPluginFromPath("/tmp/nonexistent.so")
	if err == nil {
		t.Error("LoadPluginFromPath should fail for paths outside plugin directory")
	}
}

func TestUnloadPlugin(t *testing.T) {
	loader, _ := NewPluginLoader()

	err := loader.UnloadPlugin("nonexistent")
	if err != nil {
		t.Error("UnloadPlugin should not fail for nonexistent plugin")
	}
}

func TestUnloadAll(t *testing.T) {
	loader, _ := NewPluginLoader()

	err := loader.UnloadAll()
	if err != nil {
		t.Errorf("UnloadAll failed: %v", err)
	}
}

func TestListLoaded(t *testing.T) {
	loader, _ := NewPluginLoader()

	loaded := loader.ListLoaded()
	if loaded == nil {
		loaded = []string{}
	}

	if len(loaded) != 0 {
		t.Error("ListLoaded should return empty slice initially")
	}
}

func TestListAvailable(t *testing.T) {
	loader, _ := NewPluginLoader()

	plugins, err := loader.ListAvailable()
	if err != nil {
		t.Errorf("ListAvailable failed: %v", err)
	}

	if plugins == nil {
		plugins = []string{}
	}

	for _, p := range plugins {
		if filepath.Ext(p) != ".so" {
			t.Errorf("ListAvailable returned non-.so file: %s", p)
		}
	}
}
