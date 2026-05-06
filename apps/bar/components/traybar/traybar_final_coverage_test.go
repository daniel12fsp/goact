package traybar

import (
	"context"
	"testing"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"

	displayer "toolkit/displayer"
)


// ============================================================
// closeTrayResources with non-nil conn (using swappable closeX11ConnFn)
// ============================================================

func TestCloseTrayResources_WithConn(t *testing.T) {
	origClose := closeX11ConnFn
	defer func() { closeX11ConnFn = origClose }()

	closeCalled := false
	closeX11ConnFn = func(conn *xgb.Conn) {
		closeCalled = true
	}

	th := newMockTrayHost()
	ownConn := &xgb.Conn{}
	closeTrayResources(th, ownConn)

	if !closeCalled {
		t.Error("expected closeX11ConnFn to be called")
	}
}

// ============================================================
// tryEnsureTrayHost → installTrayHost fails → closeTrayResources
// ============================================================

// setStoppedAfterBuild is a mock trayHostAccessor that, when AcquireSelection is called,
// sets the module's stopped flag to cause installTrayHost to fail.
type setStoppedAfterBuild struct {
	*mockTrayHost
	module *TraybarModule
}

func (s *setStoppedAfterBuild) AcquireSelection() error {
	// After buildTrayHost returns and before installTrayHost runs,
	// AcquireSelection is called in buildTrayHost.
	// We set stopped here so that installTrayHost will fail.
	s.module.mu.Lock()
	s.module.stopped = true
	s.module.mu.Unlock()
	return nil
}

func TestTryEnsureTrayHost_InstallFailsThenCleansUp(t *testing.T) {
	origTrayHost := newTrayHostFn
	origClose := closeX11ConnFn
	defer func() {
		newTrayHostFn = origTrayHost
		closeX11ConnFn = origClose
	}()

	closeX11ConnFn = func(conn *xgb.Conn) {} // no-op to prevent hang

	m := New().(*TraybarModule)
	// Window handle with non-nil conn to avoid triggering ownConn creation
	dummyConn := &xgb.Conn{}
	m.host = &mockX11WindowHandle{win: xproto.Window(99), conn: dummyConn}
	m.lastInitAttempt = time.Time{}
	m.initRetryBackoff = 0

	mockBase := newMockTrayHost()
	mockTh := &setStoppedAfterBuild{mockTrayHost: mockBase, module: m}
	newTrayHostFn = func(cfg displayer.TrayConfig) (trayHostAccessor, error) {
		return mockTh, nil
	}

	ok := m.tryEnsureTrayHost(context.Background())
	if ok {
		t.Error("expected tryEnsureTrayHost to fail when installTrayHost fails")
	}

	// trayHost should NOT be installed
	m.mu.RLock()
	if m.trayHost != nil {
		t.Error("expected trayHost to be nil after install failure")
	}
	m.mu.RUnlock()

	// Reset stopped flag so Stop() works properly
	m.mu.Lock()
	m.stopped = false
	m.mu.Unlock()
	_ = m.Stop()
}

// ============================================================
// HandleTrayEvent: trayHost that does NOT implement HandleEvent
// ============================================================

// trayHostNoHandle implements trayHostAccessor but does NOT have a HandleEvent method.
// This is used to test the !ok path in HandleTrayEvent.
type trayHostNoHandle struct {
	icons  []displayer.TrayIcon
	owning bool
}

func (m *trayHostNoHandle) GetIcons() []displayer.TrayIcon                { return nil }
func (m *trayHostNoHandle) GetIconCount() int                              { return 0 }
func (m *trayHostNoHandle) IsOwning() bool                                 { return m.owning }
func (m *trayHostNoHandle) ProcessEvents(ctx context.Context) error        { return nil }
func (m *trayHostNoHandle) Close() error                                   { return nil }
func (m *trayHostNoHandle) SetXOffset(offset int)                          {}
func (m *trayHostNoHandle) SetSpacing(spacing int)                         {}
func (m *trayHostNoHandle) AcquireSelection() error                        { return nil }

func TestHandleTrayEvent_NoHandler(t *testing.T) {
	m := New().(*TraybarModule)
	m.trayHost = &trayHostNoHandle{owning: true}

	// ClientMessageEvent matches in the type switch, but the type assertion
	// for HandleEvent should fail because trayHostNoHandle has no HandleEvent method.
	result := m.HandleTrayEvent(xproto.ClientMessageEvent{})
	if result {
		t.Error("expected false when tray host does not have HandleEvent method")
	}

	// Also test with other supported event types
	result = m.HandleTrayEvent(xproto.DestroyNotifyEvent{})
	if result {
		t.Error("expected false for DestroyNotifyEvent without handler")
	}
}

// ============================================================
// Stop: double-stop and recovery from Close panic
// ============================================================

type panicOnCloseTrayHost struct {
	*mockTrayHost
}

func (m *panicOnCloseTrayHost) Close() error {
	panic("test panic in Close")
}

func TestTraybarStop_DoubleStop(t *testing.T) {
	mod := New().(*TraybarModule)
	mod.trayHost = newMockTrayHost()

	err := mod.Stop()
	if err != nil {
		t.Errorf("first stop error: %v", err)
	}

	// Second stop should be a no-op
	err = mod.Stop()
	if err != nil {
		t.Errorf("second stop error: %v", err)
	}
}

func TestTraybarStop_RecoversFromClosePanic(t *testing.T) {
	mod := New().(*TraybarModule)
	base := newMockTrayHost()
	mod.trayHost = &panicOnCloseTrayHost{mockTrayHost: base}

	// Stop should recover from the panic in Close()
	err := mod.Stop()
	if err != nil {
		t.Errorf("Stop should recover from panic: %v", err)
	}

	// Verify trayHost was cleared despite the panic
	mod.mu.RLock()
	hostNil := mod.trayHost == nil
	mod.mu.RUnlock()
	if !hostNil {
		t.Error("expected trayHost to be nil after Stop (even with panic)")
	}
}

func TestTraybarStop_RecoversFromClosePanicWithOwnConn(t *testing.T) {
	origClose := closeX11ConnFn
	defer func() { closeX11ConnFn = origClose }()
	closeX11ConnFn = func(conn *xgb.Conn) {} // no-op

	mod := New().(*TraybarModule)
	base := newMockTrayHost()
	mod.trayHost = &panicOnCloseTrayHost{mockTrayHost: base}
	mod.ownConn = &xgb.Conn{}

	// Stop should recover from panic and still close the owned conn
	err := mod.Stop()
	if err != nil {
		t.Errorf("Stop should recover from panic: %v", err)
	}
}

// ============================================================
// buildTrayHost: non-registrar window (else branch for X11EventRegistrar)
// ============================================================

func TestBuildTrayHost_NonRegistrarWindow(t *testing.T) {
	origTrayHost := newTrayHostFn
	defer func() { newTrayHostFn = origTrayHost }()

	mockTh := newMockTrayHost()
	newTrayHostFn = func(cfg displayer.TrayConfig) (trayHostAccessor, error) {
		return mockTh, nil
	}

	m := New().(*TraybarModule)
	dummyConn := &xgb.Conn{}
	// Use a window handle that is x11WindowConn but NOT X11EventRegistrar
	host := &mockX11WindowHandle{win: xproto.Window(42), conn: dummyConn}

	th, _, err := m.buildTrayHost(host, 16, 4, false)
	if err != nil {
		t.Fatalf("buildTrayHost error: %v", err)
	}
	if th != mockTh {
		t.Error("expected mockTrayHost to be returned")
	}
	// The log.Warn about "window handle does not support tray event registration"
	// should be logged but not cause failure
}

// ============================================================
// Configure: MonitorConfig with empty ShowOnMonitor
// ============================================================

func TestConfigure_MonitorConfig_EmptyShowOnMonitor(t *testing.T) {
	mod := New().(*TraybarModule)

	// First set ShowOnMonitor to something non-default
	mod.Configure(componentConfig{ShowOnMonitor: "all"})
	mod.mu.RLock()
	if mod.config.ShowOnMonitor != "all" {
		t.Errorf("expected ShowOnMonitor='all', got '%s'", mod.config.ShowOnMonitor)
	}
	mod.mu.RUnlock()

	// Now apply MonitorConfig with empty ShowOnMonitor - should NOT overwrite
	mod.Configure(MonitorConfig{
		MonitorID:     "eDP-1",
		IsPrimary:     true,
		ForceTake:     false,
		ShowOnMonitor: "", // empty!
	})

	mod.mu.RLock()
	if mod.config.ShowOnMonitor != "all" {
		t.Errorf("expected ShowOnMonitor to remain 'all', got '%s'", mod.config.ShowOnMonitor)
	}
	mod.mu.RUnlock()
}

// ============================================================
// Render: tryEnsureTrayHost succeeds with install path
// ============================================================
// This covers the Render path where trayHost is nil initially, and
// tryEnsureTrayHost is called (first call fails, or later succeeds).

func TestRender_TryEnsureTrayHostCalled(t *testing.T) {
	mod := New().(*TraybarModule)
	mod.config.ShowOnMonitor = "all"

	// trayHost is nil, so Render calls tryEnsureTrayHost.
	// Since host is nil, it fails → "No Tray" output
	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil tree")
	}

	text := extractNodeText(tree.Root)
	if text != "No Tray" {
		t.Errorf("expected 'No Tray', got '%s'", text)
	}
}

// ============================================================
// Render: trayHost nil → tryEnsureTrayHost succeeds (covers retry path)
// ============================================================

func TestRender_TryEnsureSucceedsOnRetry(t *testing.T) {
	origTrayHost := newTrayHostFn
	defer func() { newTrayHostFn = origTrayHost }()

	mockTh := newMockTrayHost()
	mockTh.SetIcons([]displayer.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: displayer.IconStateEmbedded},
	})
	mockTh.owning = true

	newTrayHostFn = func(cfg displayer.TrayConfig) (trayHostAccessor, error) {
		return mockTh, nil
	}

	m := New().(*TraybarModule)
	m.config.ShowOnMonitor = "all"

	// Set up host and window so tryEnsureTrayHost can succeed
	dummyConn := &xgb.Conn{}
	m.host = &mockX11WindowHandle{win: xproto.Window(99), conn: dummyConn}
	m.lastInitAttempt = time.Time{}
	m.initRetryBackoff = 0

	// First call: trayHost is nil, tryEnsureTrayHost will be called
	tree, err := m.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil tree")
	}
	if len(tree.Root.Children) != 1 {
		t.Errorf("expected 1 child icon, got %d", len(tree.Root.Children))
	}

	_ = m.Stop()
}

// ============================================================
// Render: zero icons returns zero-width container (no_icons state)
// ============================================================

func TestRender_ZeroIconsReturnsZeroWidthContainer(t *testing.T) {
	mod := New().(*TraybarModule)
	mod.config.ShowOnMonitor = "all"

	mockHost := newMockTrayHost()
	mockHost.owning = true
	mockHost.SetIcons([]displayer.TrayIcon{})
	mod.trayHost = mockHost

	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil tree")
	}
	if tree.Root.Style.Width != 0 {
		t.Errorf("expected width 0 for zero icons, got %d", tree.Root.Style.Width)
	}
}

// ============================================================
// calculateWidthForCount edge cases
// ============================================================

func TestCalculateWidthForCount_TwoIconsZeroSize(t *testing.T) {
	w := calculateWidthForCount(2, 0, 4)
	// 2*(0+4) - 4 = 4
	if w != 4 {
		t.Errorf("expected 4, got %d", w)
	}
}

func TestCalculateWidthForCount_ZeroSpacing(t *testing.T) {
	w := calculateWidthForCount(3, 24, 0)
	// 3*(24+0) - 0 = 72
	if w != 72 {
		t.Errorf("expected 72, got %d", w)
	}
}

// ============================================================
// tryEnsureTrayHost: beginTrayInitAttempt returns false (trayHost already set)
// This covers the path where getTrayInitState returns canAttempt=true
// but beginTrayInitAttempt finds trayHost != nil (race condition).
// ============================================================

func TestTryEnsureTrayHost_RaceConditionHasTray(t *testing.T) {
	m := New().(*TraybarModule)

	// Set trayHost so beginTrayInitAttempt finds it non-nil and returns false.
	m.trayHost = newMockTrayHost()

	result := m.beginTrayInitAttempt()
	if result {
		t.Error("expected false when trayHost is already set")
	}

	// Also verify stopped=true blocks attempts
	m.trayHost = nil
	m.stopped = true
	result = m.beginTrayInitAttempt()
	if result {
		t.Error("expected false when stopped")
	}
}
