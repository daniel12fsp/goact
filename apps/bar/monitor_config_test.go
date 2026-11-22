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

func TestConfigureWorkspaceMonitorIdentity(t *testing.T) {
	for _, name := range []string{"DP-1", "HDMI-A-1"} {
		m := &monitorConfigModule{}
		configureComponentsForMonitor(map[string]module.Component{"workspace": m}, &MonitorInfo{ID: name, Name: name})
		if m.monitorID != name || m.monitorName != name {
			t.Fatalf("monitor configuration lost: got %q/%q, want %q", m.monitorID, m.monitorName, name)
		}
	}
}
