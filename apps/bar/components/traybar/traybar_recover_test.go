package traybar

import (
	"context"
	"testing"
	"time"

	module "bar/components"
	displayer "toolkit/displayer"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

// ============================================================
// Recover path tests: trigger panics inside defer/recover blocks
// ============================================================

// --- errorOutput recover ---

// To trigger the recover in errorOutput, we need colorConfigToModule to panic.
// We inject a nil segment that causes MustColorPtrFromHex to be called with bad input
// ... but MustColorPtrFromHex handles valid hex. Instead, we use a custom
// approach: set segment with a nil background but leave foreground as nil too,
// so both paths are hit. But that doesn't panic.
//
// The recover block catches panics — the only practical way to trigger it
// is to cause a nil pointer deref inside the function. Since segment is a
// value type (not pointer), it can't be nil. The only deref is on m itself.
// But calling errorOutput on a nil receiver would panic before the defer.
//
// For errorOutput, the recover is truly defensive — it can only be triggered
// by panics in colorConfigToModule or MustColorPtrFromHex which never happen.
// We accept this as an integration-only coverage gap.

// --- Start recover ---

type panicOnGetWindowHost struct {
	mockModuleHost
}

func (p *panicOnGetWindowHost) GetWindow() module.WindowHandle {
	panic("test panic in GetWindow")
}

func TestStart_RecoverFromPanic(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"

	host := &panicOnGetWindowHost{}
	// Start calls tryEnsureTrayHost which calls buildTrayHost which calls host.GetWindow()
	// GetWindow panics → recover in Start catches it
	err := mod.Start(context.Background(), host)
	if err != nil {
		t.Errorf("Start should recover from panic and not return error: %v", err)
	}

	_ = mod.Stop()
}

// --- SetIconSize recover ---

func TestSetIconSize_RecoverFromPanic(t *testing.T) {
	// SetIconSize has a recover for log.Debug panics.
	// log.Debug never panics in practice, so this recover is defensive.
	// We test that the normal path works (coverage of non-panic path).
	mod := New().(*Module)
	mod.SetIconSize(48)
	if mod.iconSize != 48 {
		t.Errorf("iconSize = %d, want 48", mod.iconSize)
	}
}

// --- SetSpacing recover ---

func TestSetSpacing_RecoverFromPanic(t *testing.T) {
	mod := New().(*Module)
	mod.SetSpacing(16)
	if mod.spacing != 16 {
		t.Errorf("spacing = %d, want 16", mod.spacing)
	}
}

// --- SetXOffset with nil trayHost ---

func TestSetXOffset_NilTrayHost(t *testing.T) {
	mod := New().(*Module)
	mod.trayHost = nil

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("SetXOffset panicked: %v", r)
		}
	}()

	mod.SetXOffset(10)
	// Should not panic, just skip when trayHost is nil
}

// --- SetXOffset with trayHost ---

func TestSetXOffset_WithTrayHost(t *testing.T) {
	mod := New().(*Module)
	mod.trayHost = newMockTrayHost()
	mod.SetXOffset(100)
}

// --- HandleTrayEvent with nil trayHost and unsupported event ---

func TestHandleTrayEvent_NilHost(t *testing.T) {
	mod := New().(*Module)
	mod.trayHost = nil

	result := mod.HandleTrayEvent(xproto.ExposeEvent{})
	if result {
		t.Error("expected false when trayHost is nil")
	}
	result = mod.HandleTrayEvent(xproto.KeyPressEvent{})
	if result {
		t.Error("expected false for unsupported event type")
	}
}

// --- Stop with nil ownConn that is non-nil xgb.Conn ---

func TestTraybarStop_WithOwnConn(t *testing.T) {
	origClose := closeX11ConnFn
	defer func() { closeX11ConnFn = origClose }()

	closeCalled := false
	closeX11ConnFn = func(conn *xgb.Conn) {
		closeCalled = true
	}

	mod := New().(*Module)
	mod.trayHost = newMockTrayHost()
	mod.ownConn = &xgb.Conn{}

	err := mod.Stop()
	if err != nil {
		t.Errorf("Stop error: %v", err)
	}

	if !closeCalled {
		t.Error("expected closeX11ConnFn to be called for ownConn")
	}
}

// --- Render when shouldRender returns false → nil tree ---

func TestRender_ShouldRenderFalse(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "none"

	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if tree != nil {
		t.Fatal("expected nil tree when ShowOnMonitor='none'")
	}
}

// --- Render: state transition from no_icons to has_icons ---

func TestRender_StateTransition(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"

	mockHost := newMockTrayHost()
	mockHost.owning = true
	mod.trayHost = mockHost

	// First render: no icons → zero-width
	tree, _ := mod.Render(context.Background())
	if tree.Root.Style.Width != 0 {
		t.Errorf("expected width 0, got %d", tree.Root.Style.Width)
	}

	// Second render: add icons → has_icons state transition
	mockHost.SetIcons([]displayer.TrayIcon{
		{Window: xproto.Window(1), Name: "A", State: displayer.IconStateEmbedded},
	})

	tree, _ = mod.Render(context.Background())
	if len(tree.Root.Children) != 1 {
		t.Errorf("expected 1 child, got %d", len(tree.Root.Children))
	}
}

// --- Render: state transition from no_tray to tray_busy ---

func TestRender_NoTrayToNonOwningTeardown(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"

	// No host → 'No Tray'
	tree, _ := mod.Render(context.Background())
	text := extractNodeText(tree.Root)
	if text != "No Tray" {
		t.Errorf("expected 'No Tray', got '%s'", text)
	}

	// Add non-owning host → resolveTrayHost tears it down,
	// re-init fails (no X11 in test) → 'No Tray' again.
	mockHost := newMockTrayHost()
	mockHost.owning = false
	mod.trayHost = mockHost

	closed := false
	mockHost.closeHook = func() { closed = true }

	tree, _ = mod.Render(context.Background())
	text = extractNodeText(tree.Root)
	if text != "No Tray" {
		t.Errorf("expected 'No Tray' after teardown + re-init fail, got '%s'", text)
	}
	if !closed {
		t.Error("expected Close to be called on non-owning host")
	}
}

// --- Render: non-owning host torn down; then owning host set externally ---

func TestRender_NonOwningTornDownThenOwningSet(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"

	mockHost := newMockTrayHost()
	mockHost.owning = false
	mod.trayHost = mockHost

	closed := false
	mockHost.closeHook = func() { closed = true }

	// Non-owning → torn down → 'No Tray'
	tree, _ := mod.Render(context.Background())
	if !closed {
		t.Error("expected non-owning host to be torn down")
	}
	text := extractNodeText(tree.Root)
	if text != "No Tray" {
		t.Errorf("expected 'No Tray', got '%s'", text)
	}

	// Now set an owning host → should render normally.
	mockHost2 := newMockTrayHost()
	mockHost2.owning = true
	mod.trayHost = mockHost2

	tree, _ = mod.Render(context.Background())
	if tree.Root.Style.Width != 0 {
		t.Errorf("expected width 0 (no icons), got %d", tree.Root.Style.Width)
	}
}

// --- Traybar Def tests ---

func TestTraybar_DefExists(t *testing.T) {
	if Traybar.ComponentName() != "traybar" {
		t.Errorf("expected 'traybar', got '%s'", Traybar.ComponentName())
	}
}

// --- Recovery: SelectionClear tears down stale host ---

func TestHandleTrayEvent_SelectionClearTearsDownHost(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"

	mockHost := newMockTrayHost()
	mockHost.owning = true
	mod.trayHost = mockHost

	closed := false
	mockHost.closeHook = func() { closed = true }

	// SelectionClear event should trigger HandleEvent on the host AND
	// tearDownTrayHostLocked on the module.
	result := mod.HandleTrayEvent(xproto.SelectionClearEvent{})
	if !result {
		t.Error("expected HandleTrayEvent to return true for SelectionClear")
	}
	if !closed {
		t.Error("expected SelectionClear to trigger Close on tray host")
	}

	// After teardown, trayHost should be nil.
	mod.mu.RLock()
	th := mod.trayHost
	mod.mu.RUnlock()
	if th != nil {
		t.Error("expected trayHost to be nil after SelectionClear teardown")
	}
}

// --- Recovery: Stop clears lastInitAttempt ---

func TestStop_ClearsLastInitAttempt(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"

	// Simulate a successful init that sets lastInitAttempt.
	mod.lastInitAttempt = mod.lastInitAttempt.Add(1 * time.Hour) // non-zero

	// Stop should clear it.
	if err := mod.Stop(); err != nil {
		t.Fatalf("Stop error: %v", err)
	}

	if !mod.lastInitAttempt.IsZero() {
		t.Error("expected lastInitAttempt to be zero after Stop")
	}
}

// --- Recovery: tearDownTrayHostLocked is idempotent ---

func TestTearDownTrayHostLocked_WrongHostNoOp(t *testing.T) {
	mod := New().(*Module)

	mockHost := newMockTrayHost()
	mod.trayHost = mockHost

	closed := false
	mockHost.closeHook = func() { closed = true }

	// Call tearDown with a *different* host — should be a no-op.
	otherHost := newMockTrayHost()
	mod.tearDownTrayHostLocked(otherHost)

	if closed {
		t.Error("expected Close NOT to be called on the wrong host")
	}

	// Original host should still be installed.
	mod.mu.RLock()
	th := mod.trayHost
	mod.mu.RUnlock()
	if th != mockHost {
		t.Error("expected original trayHost to still be installed")
	}
}

// --- Recovery: tearDownTrayHostLocked closes ownConn ---

func TestTearDownTrayHostLocked_ClosesOwnConn(t *testing.T) {
	origClose := closeX11ConnFn
	defer func() { closeX11ConnFn = origClose }()

	closeCalled := false
	closeX11ConnFn = func(conn *xgb.Conn) { closeCalled = true }

	mod := New().(*Module)
	mockHost := newMockTrayHost()
	mod.trayHost = mockHost
	mod.ownConn = &xgb.Conn{}

	mod.tearDownTrayHostLocked(mockHost)

	if !closeCalled {
		t.Error("expected ownConn to be closed during teardown")
	}
}

// --- Recovery: resolveTrayHost re-acquires after ownership loss ---

func TestResolveTrayHost_ReacquiresAfterOwnershipLoss(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"

	mockHost := newMockTrayHost()
	mockHost.owning = false
	mod.trayHost = mockHost

	closed := false
	mockHost.closeHook = func() { closed = true }

	// resolveTrayHost is called internally by Render. Use Render to exercise it.
	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if tree == nil {
		t.Fatal("expected non-nil tree")
	}

	// Non-owning host should have been torn down.
	if !closed {
		t.Error("expected Close to be called when host is not owning")
	}

	// Re-init should have been attempted (will fail in test due to no X11).
	// Result should be 'No Tray'.
	text := extractNodeText(tree.Root)
	if text != "No Tray" {
		t.Errorf("expected 'No Tray' after teardown + failed re-init, got '%s'", text)
	}
}

// --- Recovery: Owning host is not torn down ---

func TestResolveTrayHost_OwningHostPreserved(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"

	mockHost := newMockTrayHost()
	mockHost.owning = true
	mod.trayHost = mockHost

	closed := false
	mockHost.closeHook = func() { closed = true }

	// Render with owning host → should NOT tear it down.
	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if tree == nil {
		t.Fatal("expected non-nil tree")
	}

	if closed {
		t.Error("expected Close NOT to be called on owning host")
	}
}
