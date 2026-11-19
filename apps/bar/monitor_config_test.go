package bar

import (
	"testing"

	module "bar/components"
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

func TestConfigureWorkspaceMonitorIdentity(t *testing.T) {
	for _, name := range []string{"DP-1", "HDMI-A-1"} {
		m := &monitorConfigModule{}
		configureComponentsForMonitor(map[string]module.Component{"workspace": m}, &MonitorInfo{ID: name, Name: name})
		if m.monitorID != name || m.monitorName != name {
			t.Fatalf("monitor configuration lost: got %q/%q, want %q", m.monitorID, m.monitorName, name)
		}
	}
}
