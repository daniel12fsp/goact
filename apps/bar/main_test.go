package main

import (
	"path/filepath"
	"testing"
)

func TestCalendarConfigPath_EnvOverrideWins(t *testing.T) {
	t.Setenv("BAR_CALENDARS_CONFIG", "/tmp/bar-calendars.json")
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(t.TempDir(), "xdg"))

	got, err := calendarConfigPath()
	if err != nil {
		t.Fatalf("calendarConfigPath: %v", err)
	}
	if got != "/tmp/bar-calendars.json" {
		t.Fatalf("calendarConfigPath = %q, want env override", got)
	}
}

func TestCalendarConfigPath_UsesUserConfigDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "xdg")
	t.Setenv("BAR_CALENDARS_CONFIG", "")
	t.Setenv("XDG_CONFIG_HOME", dir)

	got, err := calendarConfigPath()
	if err != nil {
		t.Fatalf("calendarConfigPath: %v", err)
	}
	want := filepath.Join(dir, "bar", "calendars.json")
	if got != want {
		t.Fatalf("calendarConfigPath = %q, want %q", got, want)
	}
}

func TestCalendarFullExportPath_UsesUserConfigDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "xdg")
	t.Setenv("XDG_CONFIG_HOME", dir)

	got, err := calendarFullExportPath()
	if err != nil {
		t.Fatalf("calendarFullExportPath: %v", err)
	}
	want := filepath.Join(dir, "bar", "full_calendars.json")
	if got != want {
		t.Fatalf("calendarFullExportPath = %q, want %q", got, want)
	}
}
