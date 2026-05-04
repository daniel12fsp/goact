package traybar

import (
	"context"
	"testing"
)

// TestShouldRender_Integration_AllMonitors ensures that 'all' renders on both
// primary and secondary monitors.
func TestShouldRender_Integration_AllMonitors(t *testing.T) {
	mod := New().(*TraybarModule)

	// Configure componentConfig BEFORE MonitorConfig.
	mod.Configure(componentConfig{ShowOnMonitor: "all"})
	mod.Configure(MonitorConfig{MonitorID: "primary", IsPrimary: true, ForceTake: false})

	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tree == nil {
		t.Fatal("expected non-nil tree on primary with show_on=all")
	}

	// Simulate secondary monitor
	mod.Configure(MonitorConfig{MonitorID: "secondary", IsPrimary: false, ForceTake: false})

	tree, err = mod.Render(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tree == nil {
		t.Fatal("expected non-nil tree on secondary with show_on=all")
	}
}

// TestShouldRender_Integration_PrimaryOnly ensures that 'primary' only renders
// on the primary monitor.
func TestShouldRender_Integration_PrimaryOnly(t *testing.T) {
	mod := New().(*TraybarModule)

	// Configure ShowOnMonitor BEFORE MonitorConfig, since
	// componentConfig replaces the entire config struct.
	mod.Configure(componentConfig{ShowOnMonitor: "primary"})
	mod.Configure(MonitorConfig{MonitorID: "primary", IsPrimary: true, ForceTake: false})

	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tree == nil {
		t.Fatal("expected non-nil tree on primary with show_on=primary")
	}

	// Secondary monitor - should NOT render
	mod.Configure(MonitorConfig{MonitorID: "secondary", IsPrimary: false, ForceTake: false})

	tree, err = mod.Render(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tree != nil {
		t.Fatal("expected nil tree on secondary with show_on=primary")
	}
}

// TestShouldRender_Integration_None ensures that 'none' hides on all monitors.
func TestShouldRender_Integration_None(t *testing.T) {
	mod := New().(*TraybarModule)

	mod.Configure(componentConfig{ShowOnMonitor: "none"})

	// Primary
	mod.Configure(MonitorConfig{MonitorID: "primary", IsPrimary: true, ForceTake: false})
	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tree != nil {
		t.Fatal("expected nil tree on primary with show_on=none")
	}

	// Secondary
	mod.Configure(MonitorConfig{MonitorID: "secondary", IsPrimary: false, ForceTake: false})
	tree, err = mod.Render(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tree != nil {
		t.Fatal("expected nil tree on secondary with show_on=none")
	}
}

// TestShouldRender_Integration_SpecificMonitor ensures rendering only on
// the specified monitor ID.
func TestShouldRender_Integration_SpecificMonitor(t *testing.T) {
	mod := New().(*TraybarModule)

	// Configure componentConfig BEFORE MonitorConfig.
	mod.Configure(componentConfig{ShowOnMonitor: "left-monitor"})
	mod.Configure(MonitorConfig{MonitorID: "left-monitor", IsPrimary: false, ForceTake: false})
	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tree == nil {
		t.Fatal("expected non-nil tree when monitor ID matches")
	}

	// Non-matching monitor
	mod.Configure(MonitorConfig{MonitorID: "right-monitor", IsPrimary: true, ForceTake: false})
	tree, err = mod.Render(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tree != nil {
		t.Fatal("expected nil tree when monitor ID does not match")
	}
}

// TestMonitorConfig_ForceTake ensures force_take is propagated.
func TestMonitorConfig_ForceTake(t *testing.T) {
	mod := New().(*TraybarModule)

	// Initially false
	if mod.forceTake {
		t.Error("expected forceTake to be false initially")
	}

	mod.Configure(MonitorConfig{MonitorID: "mon-1", IsPrimary: true, ForceTake: true})

	if !mod.forceTake {
		t.Error("expected forceTake to be true after MonitorConfig")
	}
}

// TestMonitorConfig_PreservesIsPrimary ensures IsPrimary is correctly stored.
func TestMonitorConfig_PreservesIsPrimary(t *testing.T) {
	mod := New().(*TraybarModule)

	mod.Configure(MonitorConfig{MonitorID: "mon-1", IsPrimary: true, ForceTake: false})

	if mod.config.MonitorID != "mon-1" {
		t.Errorf("expected MonitorID 'mon-1', got '%s'", mod.config.MonitorID)
	}
	if !mod.config.IsPrimary {
		t.Error("expected IsPrimary to be true")
	}
}
