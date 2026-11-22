package bar

import (
	"testing"

	module "bar/components"
	"bar/components/traybar"
)

type monitorConfigModule struct {
	mockRuntimeModule
	monitorID, monitorName string
}

func (m *monitorConfigModule) Configure(value interface{}) error {
	// Match the workspace component's supported monitor configuration shape.
	if cfg, ok := value.(struct {
		MonitorID   string
		MonitorName string
	}); ok {
		m.monitorID, m.monitorName = cfg.MonitorID, cfg.MonitorName
	}
	return nil
}

type trayMonitorConfigModule struct {
	mockRuntimeModule
	config traybar.MonitorConfig
}

func (m *trayMonitorConfigModule) Configure(value interface{}) error {
	if cfg, ok := value.(traybar.MonitorConfig); ok {
		m.config = cfg
	}
	return nil
}

func TestConfigureTrayMonitorVisibility(t *testing.T) {
	for _, primary := range []bool{true, false} {
		m := &trayMonitorConfigModule{}
		configureComponentsForMonitor(map[string]module.Component{"traybar": m}, &MonitorInfo{ID: "DP-1", Primary: primary})
		if m.config.ShowOnMonitor != trayMonitorVisibility() || m.config.IsPrimary != primary || m.config.MonitorID != "DP-1" {
			t.Fatalf("incorrect tray visibility: %+v", m.config)
		}
	}
}

func TestMonitorBarsOwnIndependentComponents(t *testing.T) {
	firstRoot, _ := render(&MonitorInfo{ID: "DP-1", Name: "DP-1", Width: 2560, Primary: true})
	secondRoot, _ := render(&MonitorInfo{ID: "HDMI-A-1", Name: "HDMI-A-1", Width: 1920})
	first := collectComponents(firstRoot)
	second := collectComponents(secondRoot)
	for name, component := range first {
		if other, exists := second[name]; exists && component == other {
			t.Errorf("monitors share %s component; configuring or stopping one bar affects the other", name)
		}
	}
	if first["workspace"] == nil || second["workspace"] == nil {
		t.Fatal("both monitor bars must contain a workspace component")
	}
}

func TestConfigureWorkspaceMonitorIdentity(t *testing.T) {
	for _, name := range []string{"DP-1", "HDMI-A-1"} {
		m := &monitorConfigModule{}
		configureComponentsForMonitor(map[string]module.Component{"workspace": m}, &MonitorInfo{ID: name, Name: name})
		if m.monitorID != name || m.monitorName != name {
			t.Fatalf("monitor configuration lost: got %q/%q, want %q", m.monitorID, m.monitorName, name)
		}
	}
}
