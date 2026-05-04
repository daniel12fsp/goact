package traybar

import (
	"testing"
)

func TestShouldRender_All(t *testing.T) {
	mod := New().(*TraybarModule)

	cfg := componentConfig{
		ShowOnMonitor: "all",
		IsPrimary:     false,
		MonitorID:     "",
	}

	if !mod.shouldRender(cfg) {
		t.Error("shouldRender('all') should return true regardless of primary/monitor")
	}
}

func TestShouldRender_Primary(t *testing.T) {
	mod := New().(*TraybarModule)

	tests := []struct {
		name      string
		isPrimary bool
		monitorID string
		want      bool
	}{
		{"primary monitor", true, "mon-1", true},
		{"secondary monitor", false, "mon-2", false},
		{"primary with empty monitorID", true, "", true},
		{"secondary with empty monitorID", false, "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := componentConfig{
				ShowOnMonitor: "primary",
				IsPrimary:     tt.isPrimary,
				MonitorID:     tt.monitorID,
			}
			got := mod.shouldRender(cfg)
			if got != tt.want {
				t.Errorf("shouldRender(primary) IsPrimary=%v = %v, want %v", tt.isPrimary, got, tt.want)
			}
		})
	}
}

func TestShouldRender_None(t *testing.T) {
	mod := New().(*TraybarModule)

	cfg := componentConfig{
		ShowOnMonitor: "none",
		IsPrimary:     true,
		MonitorID:     "mon-1",
	}

	if mod.shouldRender(cfg) {
		t.Error("shouldRender('none') should return false")
	}
}

func TestShouldRender_SpecificMonitor(t *testing.T) {
	mod := New().(*TraybarModule)

	tests := []struct {
		name      string
		showOn    string
		monitorID string
		want      bool
	}{
		{"matching monitor", "mon-1", "mon-1", true},
		{"non-matching monitor", "mon-2", "mon-1", false},
		{"case sensitive match", "HDMI-1", "HDMI-1", true},
		{"case mismatch", "hdmi-1", "HDMI-1", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := componentConfig{
				ShowOnMonitor: tt.showOn,
				MonitorID:     tt.monitorID,
			}
			got := mod.shouldRender(cfg)
			if got != tt.want {
				t.Errorf("shouldRender(%q) monitor=%q = %v, want %v", tt.showOn, tt.monitorID, got, tt.want)
			}
		})
	}
}

func TestShouldRender_DefaultEmptyShowOn(t *testing.T) {
	mod := New().(*TraybarModule)

	// Default ShowOnMonitor is now "primary" (initialized in New())
	defaults := defaultConfig()
	if defaults.ShowOnMonitor != "primary" {
		t.Errorf("expected default ShowOnMonitor='primary', got '%s'", defaults.ShowOnMonitor)
	}

	// New() initializes config.ShowOnMonitor = "primary"
	if mod.config.ShowOnMonitor != "primary" {
		t.Errorf("expected config.ShowOnMonitor='primary', got '%s'", mod.config.ShowOnMonitor)
	}

	// Empty ShowOnMonitor should still be handled as "primary" (defensive)
	cfg := componentConfig{
		ShowOnMonitor: "",
		IsPrimary:     false,
	}

	if mod.shouldRender(cfg) {
		t.Error("shouldRender with empty ShowOnMonitor and !IsPrimary should return false")
	}

	cfg.IsPrimary = true
	if !mod.shouldRender(cfg) {
		t.Error("shouldRender with empty ShowOnMonitor and IsPrimary should return true")
	}
}
