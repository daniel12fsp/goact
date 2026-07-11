package calendar

import (
	"path/filepath"
	"testing"
)

func TestConfigPath_EnvOverrideWins(t *testing.T) {
	t.Setenv("BAR_CALENDARS_CONFIG", "/tmp/bar-calendars.json")
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(t.TempDir(), "xdg"))

	got, err := ConfigPath()
	if err != nil {
		t.Fatalf("ConfigPath: %v", err)
	}
	if got != "/tmp/bar-calendars.json" {
		t.Fatalf("ConfigPath = %q, want env override", got)
	}
}

func TestConfigPath_UsesUserConfigDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "xdg")
	t.Setenv("BAR_CALENDARS_CONFIG", "")
	t.Setenv("XDG_CONFIG_HOME", dir)

	got, err := ConfigPath()
	if err != nil {
		t.Fatalf("ConfigPath: %v", err)
	}
	want := filepath.Join(dir, "bar", "calendars.json")
	if got != want {
		t.Fatalf("ConfigPath = %q, want %q", got, want)
	}
}

func TestFullExportPath_UsesUserConfigDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "xdg")
	t.Setenv("XDG_CONFIG_HOME", dir)

	got, err := FullExportPath()
	if err != nil {
		t.Fatalf("FullExportPath: %v", err)
	}
	want := filepath.Join(dir, "bar", "full_calendars.json")
	if got != want {
		t.Fatalf("FullExportPath = %q, want %q", got, want)
	}
}

func TestCacheDir_EnvOverrideWins(t *testing.T) {
	t.Setenv("BAR_CALENDAR_CACHE", "/tmp/bar-cache")
	got, err := CacheDir()
	if err != nil {
		t.Fatalf("CacheDir: %v", err)
	}
	if got != "/tmp/bar-cache" {
		t.Fatalf("CacheDir = %q, want env override", got)
	}
}
