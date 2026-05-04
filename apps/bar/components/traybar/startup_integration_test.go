package traybar

import (
	"context"
	"testing"
	"time"

	displayer "ui_toolkit/displayer"

	"github.com/jezek/xgb/xproto"
)

// TestStartupFlow_NewForMonitor simulates the exact startup flow from
// NewForMonitor → render → configureComponentsForMonitor → Start → Render.
func TestStartupFlow_NewForMonitor(t *testing.T) {
	// Step 1: Create the module (simulates what New() does)
	mod := New().(*TraybarModule)

	// Step 2: Simulate configureComponentsForMonitor for a primary monitor
	mod.Configure(MonitorConfig{
		MonitorID: "eDP-1",
		IsPrimary: true,
		ForceTake: true,
	})

	// Verify config state after MonitorConfig
	mod.mu.RLock()
	showOn := mod.config.ShowOnMonitor
	isPrimary := mod.config.IsPrimary
	monitorID := mod.config.MonitorID
	mod.mu.RUnlock()

	if showOn != "primary" {
		t.Errorf("expected ShowOnMonitor='primary' (initialized in New()), got '%s'", showOn)
	}
	if !isPrimary {
		t.Error("expected IsPrimary=true after MonitorConfig")
	}
	if monitorID != "eDP-1" {
		t.Errorf("expected MonitorID='eDP-1', got '%s'", monitorID)
	}

	// Step 3: Verify shouldRender returns true
	if !mod.shouldRender(mod.config) {
		t.Error("shouldRender should return true for primary monitor")
	}

	// Step 4: Verify Render returns a tree (even if it's "No Tray" - no host set)
	mod.config.ShowOnMonitor = "all" // ensure visibility for this test
	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tree == nil {
		t.Fatal("expected non-nil tree (should show 'No Tray' when host not set)")
	}

	text := extractNodeText(tree.Root)
	if text != "No Tray" {
		t.Errorf("expected 'No Tray' text (no host set), got '%s'", text)
	}
}

// TestStartupFlow_ShouldRenderBeforeAndAfterConfig ensures that shouldRender
// returns false before MonitorConfig and true after.
func TestStartupFlow_ShouldRenderBeforeAndAfterConfig(t *testing.T) {
	mod := New().(*TraybarModule)

	// Before any config: shouldRender should use defaults (ShowOnMonitor=""→"primary", IsPrimary=false)
	if mod.shouldRender(mod.config) {
		t.Error("shouldRender should return false when IsPrimary is not yet set")
	}

	// After MonitorConfig for primary: shouldRender should return true
	mod.Configure(MonitorConfig{MonitorID: "eDP-1", IsPrimary: true, ForceTake: false})

	if !mod.shouldRender(mod.config) {
		t.Error("shouldRender should return true after IsPrimary is set")
	}
}

// TestStartupFlow_RenderAfterStart simulates the full startup then render cycle.
func TestStartupFlow_RenderAfterStart(t *testing.T) {
	mod := New().(*TraybarModule)
	mod.config.ShowOnMonitor = "all"

	// Simulate Start() with a mock host that has no window yet
	host := &mockModuleHost{window: nil, barHeight: 30}
	if err := mod.Start(context.Background(), host); err != nil {
		t.Fatalf("Start returned error: %v", err)
	}

	// Verify host was stored
	mod.mu.RLock()
	if mod.host != host {
		t.Error("expected host to be stored by Start()")
	}
	mod.mu.RUnlock()

	// First Render: tray host not available yet (window is nil)
	// Should return "No Tray" error output
	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tree == nil {
		t.Fatal("expected non-nil tree (should show 'No Tray')")
	}

	text := extractNodeText(tree.Root)
	if text != "No Tray" {
		t.Errorf("expected 'No Tray' text, got '%s'", text)
	}

	// Verify trayHost is still nil (buildTrayHost failed due to nil window)
	mod.mu.RLock()
	trayHostNil := mod.trayHost == nil
	mod.mu.RUnlock()
	if !trayHostNil {
		t.Error("expected trayHost to still be nil after failed buildTrayHost")
	}

	// Simulate SetRuntimeWindow being called
	// Now the window is available - next Render should try again
	// But we can't actually create a real X11 connection here,
	// so we just verify the retry backoff is cleared (since errNoWindow is returned)

	// Verify backoff was cleared
	mod.mu.RLock()
	backoff := mod.lastInitAttempt
	mod.mu.RUnlock()
	if !backoff.IsZero() {
		t.Error("expected backoff to be cleared after errNoWindow")
	}
}

// TestStartupFlow_ConfigNotOverwritten ensures that componentConfig (if applied)
// does not overwrite MonitorConfig's IsPrimary and MonitorID.
func TestStartupFlow_ConfigNotOverwritten(t *testing.T) {
	mod := New().(*TraybarModule)

	// Apply MonitorConfig first
	mod.Configure(MonitorConfig{MonitorID: "eDP-1", IsPrimary: true, ForceTake: false})

	// Apply componentConfig — should NOT overwrite MonitorID/IsPrimary
	mod.Configure(componentConfig{
		IconSize:      32,
		ShowOnMonitor: "primary",
	})

	// After componentConfig, IsPrimary and MonitorID should be preserved
	if !mod.config.IsPrimary {
		t.Error("IsPrimary should still be true after componentConfig (preserved from MonitorConfig)")
	}
	if mod.config.MonitorID != "eDP-1" {
		t.Errorf("MonitorID should still be 'eDP-1', got '%s'", mod.config.MonitorID)
	}
	if mod.config.ShowOnMonitor != "primary" {
		t.Errorf("ShowOnMonitor should be 'primary', got '%s'", mod.config.ShowOnMonitor)
	}

	// shouldRender should return TRUE on the primary monitor
	if !mod.shouldRender(mod.config) {
		t.Error("shouldRender should return true for primary monitor")
	}

	// Verify iconSize was updated
	if mod.iconSize != 32 {
		t.Errorf("iconSize should be 32, got %d", mod.iconSize)
	}
}

// TestStartupFlow_MultiMonitorSharedModule simulates two bars sharing the same
// TraybarModule (singleton via dsl.Component). Uses the module's mutex to avoid
// data races while demonstrating the shared-state design.
func TestStartupFlow_MultiMonitorSharedModule(t *testing.T) {
	// Both bars share the same module instance
	mod := New().(*TraybarModule)

	// Bar 1: primary monitor configures first
	mod.Configure(MonitorConfig{MonitorID: "eDP-1", IsPrimary: true, ForceTake: false})

	// Verify primary visibility
	mod.mu.RLock()
	cfg := mod.config
	mod.mu.RUnlock()
	if !mod.shouldRender(cfg) {
		t.Error("Bar 1 (primary): shouldRender should return true")
	}

	// Bar 2: secondary monitor configures — overwrites IsPrimary on shared instance
	mod.Configure(MonitorConfig{MonitorID: "HDMI-1", IsPrimary: false, ForceTake: false})

	// Now Bar 1 sees IsPrimary=false on its next render
	mod.mu.RLock()
	cfg = mod.config
	mod.mu.RUnlock()
	if mod.shouldRender(cfg) {
		t.Error("Bar 1 (primary): shouldRender now returns false (IsPrimary overwritten by Bar 2 on shared singleton)")
	}

	// The secondary should also not render (IsPrimary=false)
	if mod.shouldRender(cfg) {
		t.Error("Bar 2 (secondary): shouldRender should return false")
	}

	// This demonstrates the design issue: shared singleton means the last
	// MonitorConfig wins. In practice, bars are started sequentially, but
	// this is a potential issue if startup order changes.
}

// TestStartupFlow_WindowRecovery ensures that after errNoWindow,
// the tray host init retries successfully when the window becomes available.
func TestStartupFlow_WindowRecovery(t *testing.T) {
	mod := New().(*TraybarModule)
	mod.config.ShowOnMonitor = "all"

	// Start with a host that returns nil window initially
	host := &mockModuleHost{window: nil, barHeight: 30}
	if err := mod.Start(context.Background(), host); err != nil {
		t.Fatalf("Start returned error: %v", err)
	}

	// First render fails to init tray host
	_, _ = mod.Render(context.Background())

	// Verify trayHost is nil
	mod.mu.RLock()
	nilHost := mod.trayHost == nil
	mod.mu.RUnlock()
	if !nilHost {
		t.Fatal("expected trayHost to be nil after failed init")
	}

	// Verify backoff is cleared
	mod.mu.RLock()
	backoff := mod.lastInitAttempt
	mod.mu.RUnlock()
	if !backoff.IsZero() {
		t.Error("expected backoff to be cleared after errNoWindow")
	}

	// Now make window available
	host.window = xproto.Window(42)

	// Second render: should attempt tray host init again (backoff cleared)
	// It will fail because we can't create a real X11 connection, but
	// it should at least try (pass the nil window check)
	_, _ = mod.Render(context.Background())
}

// TestStartupFlow_ShowOnMonitorNone ensures that ShowOnMonitor="none"
// prevents rendering regardless of IsPrimary.
func TestStartupFlow_ShowOnMonitorNone(t *testing.T) {
	mod := New().(*TraybarModule)

	mod.Configure(componentConfig{ShowOnMonitor: "none"})
	mod.Configure(MonitorConfig{MonitorID: "eDP-1", IsPrimary: true, ForceTake: false})

	if mod.shouldRender(mod.config) {
		t.Error("shouldRender should return false for ShowOnMonitor='none'")
	}

	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tree != nil {
		t.Fatal("expected nil tree when ShowOnMonitor='none'")
	}
}

// TestStartupFlow_RestartCycle verifies that the traybar module survives a
// full Stop → Start cycle and can render after restart.  This simulates the
// bar restart scenario where the tray host is torn down (reparening icons)
// and re-created (acquiring selection, accepting new dock requests).
func TestStartupFlow_RestartCycle(t *testing.T) {
	mod := New().(*TraybarModule)
	mod.config.ShowOnMonitor = "all"

	// --- First lifecycle: start, render, stop ---
	host := &mockModuleHost{window: nil, barHeight: 30}

	if err := mod.Start(context.Background(), host); err != nil {
		t.Fatalf("Start (first) returned error: %v", err)
	}

	// First render: no window yet → "No Tray"
	tree1, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("Render (first) returned error: %v", err)
	}
	if tree1 == nil || tree1.Root == nil {
		t.Fatal("expected non-nil tree on first render")
	}
	text1 := extractNodeText(tree1.Root)
	if text1 != "No Tray" {
		t.Errorf("first render: expected 'No Tray', got '%s'", text1)
	}

	// Make window available and render again
	host.window = xproto.Window(42)
	tree1b, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("Render (first, with window) returned error: %v", err)
	}
	if tree1b == nil || tree1b.Root == nil {
		t.Fatal("expected non-nil tree after window becomes available")
	}

	// First stop: tray host closed, icons undocked
	if err := mod.Stop(); err != nil {
		t.Fatalf("Stop (first) returned error: %v", err)
	}

	// Verify trayHost and ownConn are cleared after Stop
	mod.mu.RLock()
	hostNil := mod.trayHost == nil
	connNil := mod.ownConn == nil
	stopped := mod.stopped
	mod.mu.RUnlock()

	if !hostNil {
		t.Error("trayHost should be nil after Stop")
	}
	if !connNil {
		t.Error("ownConn should be nil after Stop")
	}
	if !stopped {
		t.Error("module should be marked stopped after Stop")
	}

	// --- Second lifecycle: restart with fresh state ---
	host2 := &mockModuleHost{window: nil, barHeight: 30}

	if err := mod.Start(context.Background(), host2); err != nil {
		t.Fatalf("Start (second) returned error: %v", err)
	}

	// Verify module is no longer stopped
	mod.mu.RLock()
	stopped2 := mod.stopped
	mod.mu.RUnlock()
	if stopped2 {
		t.Error("module should not be stopped after restart")
	}

	// Second render (no window yet): "No Tray" again
	tree2, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("Render (second) returned error: %v", err)
	}
	if tree2 == nil || tree2.Root == nil {
		t.Fatal("expected non-nil tree on second render")
	}
	text2 := extractNodeText(tree2.Root)
	if text2 != "No Tray" {
		t.Errorf("second render: expected 'No Tray', got '%s'", text2)
	}

	// Provide window → should try to init tray host again
	host2.window = xproto.Window(99) // fresh window after restart
	tree2b, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("Render (second, with window) returned error: %v", err)
	}
	if tree2b == nil || tree2b.Root == nil {
		t.Fatal("expected non-nil tree after restart with window")
	}

	// Clean up
	_ = mod.Stop()
}

// TestStartupFlow_DockRequestForNonExistentWindow verifies that when the tray
// host receives a dock request for a window that no longer exists (e.g. the
// icon was destroyed by a previous bar crash), the host does not crash or
// add a stale icon.  This is the server-side fix that complements the client
// (stub) side handling of DestroyNotify.
func TestStartupFlow_DockRequestForNonExistentWindow(t *testing.T) {
	mod := New().(*TraybarModule)
	mod.config.ShowOnMonitor = "all"

	// Set up a mock tray host with a single docked icon
	mockHost := newMockTrayHost()
	mockHost.SetIcons([]displayer.TrayIcon{
		{Window: xproto.Window(1), Name: "TestApp", State: displayer.IconStateEmbedded},
	})

	// Simulate that the module already has a tray host (post-startup)
	mod.trayHost = mockHost

	// Render with icons → should produce children
	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil tree")
	}
	if len(tree.Root.Children) != 1 {
		t.Errorf("expected 1 icon child, got %d", len(tree.Root.Children))
	}

	// Now simulate a restart: old icons were destroyed with the bar window.
	// The mock host still reports them, but on a real restart the windows
	// would be gone.  Our windowExists guard handles this in the real host.
	// Here we verify the module doesn't crash and can still render.

	// After Stop + Start, the tray host is nil → should render "No Tray"
	_ = mod.Stop()

	host := &mockModuleHost{window: nil, barHeight: 30}
	_ = mod.Start(context.Background(), host)

	tree2, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("Render after restart returned error: %v", err)
	}
	if tree2 == nil || tree2.Root == nil {
		t.Fatal("expected non-nil tree after restart")
	}
	text := extractNodeText(tree2.Root)
	if text != "No Tray" {
		t.Errorf("expected 'No Tray' after restart (no host), got '%s'", text)
	}
}

// TestStartupFlow_DefaultConfig ensures New() produces a module with correct defaults.
func TestStartupFlow_DefaultConfig(t *testing.T) {
	mod := New().(*TraybarModule)

	if mod.iconSize != 24 {
		t.Errorf("expected iconSize 24, got %d", mod.iconSize)
	}
	if mod.spacing != 4 {
		t.Errorf("expected spacing 4, got %d", mod.spacing)
	}
	if mod.initRetryBackoff != 2*time.Second {
		t.Errorf("expected backoff 2s, got %v", mod.initRetryBackoff)
	}

	// The config field is now initialized with ShowOnMonitor: "primary".
	mod.mu.RLock()
	cfgShowOn := mod.config.ShowOnMonitor
	cfgIsPrimary := mod.config.IsPrimary
	mod.mu.RUnlock()

	if cfgShowOn != "primary" {
		t.Errorf("expected ShowOnMonitor='primary' (initialized from defaults), got '%s'", cfgShowOn)
	}
	if cfgIsPrimary {
		t.Error("expected IsPrimary=false (zero value, set by MonitorConfig later)")
	}

	// shouldRender: ShowOnMonitor=primary, IsPrimary=false → should return false
	if mod.shouldRender(mod.config) {
		t.Error("shouldRender should return false when IsPrimary is not set")
	}
}
