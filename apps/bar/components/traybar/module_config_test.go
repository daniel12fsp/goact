package traybar

import (
	"context"
	"errors"
	"testing"
	"time"

	module "bar/components"
	"bar/components/shared"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

// --- Configure tests ---

func TestConfigure_ComponentConfig_IconSize(t *testing.T) {
	mod := New().(*TraybarModule)

	mod.Configure(componentConfig{IconSize: 48})

	if mod.iconSize != 48 {
		t.Errorf("expected iconSize 48, got %d", mod.iconSize)
	}
}

func TestConfigure_ComponentConfig_Spacing(t *testing.T) {
	mod := New().(*TraybarModule)

	mod.Configure(componentConfig{Spacing: 8})

	if mod.spacing != 8 {
		t.Errorf("expected spacing 8, got %d", mod.spacing)
	}
}

func TestConfigure_ComponentConfig_Padding(t *testing.T) {
	mod := New().(*TraybarModule)

	cfg := componentConfig{Padding: [4]int{2, 4, 2, 4}}
	mod.Configure(cfg)

	if mod.padding != [4]int{2, 4, 2, 4} {
		t.Errorf("expected padding [2,4,2,4], got %v", mod.padding)
	}
}

func TestConfigure_ComponentConfig_ForceTake(t *testing.T) {
	mod := New().(*TraybarModule)

	mod.Configure(componentConfig{ForceTake: true})

	if !mod.forceTake {
		t.Error("expected forceTake true after Configure")
	}
}

func TestConfigure_UnknownType(t *testing.T) {
	mod := New().(*TraybarModule)
	err := mod.Configure("invalid")
	if err != nil {
		t.Errorf("Configure with unknown type should not error: %v", err)
	}
}

func TestConfigure_MultipleCalls(t *testing.T) {
	mod := New().(*TraybarModule)

	mod.Configure(componentConfig{IconSize: 32, Spacing: 6})
	mod.Configure(MonitorConfig{
		MonitorID: "mon-1",
		IsPrimary: true,
		ForceTake: true,
	})

	if mod.iconSize != 32 {
		t.Errorf("expected iconSize 32, got %d", mod.iconSize)
	}
	if mod.spacing != 6 {
		t.Errorf("expected spacing 6, got %d", mod.spacing)
	}
	if mod.config.MonitorID != "mon-1" {
		t.Errorf("expected MonitorID 'mon-1', got '%s'", mod.config.MonitorID)
	}
	if !mod.config.IsPrimary {
		t.Error("expected IsPrimary true")
	}
	if !mod.forceTake {
		t.Error("expected forceTake true")
	}
}

// --- barWindowFromHandle tests ---

func TestBarWindowFromHandle_X11WindowConn(t *testing.T) {
	// x11WindowConn is an interface, test with a mock implementation
	mockWin := &mockX11WindowConn{window: xproto.Window(42), conn: &xgb.Conn{}}

	win, conn, ok := barWindowFromHandle(mockWin)
	if !ok {
		t.Fatal("expected ok for x11WindowConn")
	}
	if win != xproto.Window(42) {
		t.Errorf("expected window 42, got %d", win)
	}
	if conn == nil {
		t.Error("expected non-nil conn")
	}
}

func TestBarWindowFromHandle_NilInterface(t *testing.T) {
	win, conn, ok := barWindowFromHandle(nil)
	if ok {
		t.Error("expected false for nil")
	}
	if win != 0 {
		t.Errorf("expected window 0, got %d", win)
	}
	if conn != nil {
		t.Error("expected nil conn for nil input")
	}
}

func TestBarWindowFromHandle_NegativeInt(t *testing.T) {
	win, conn, ok := barWindowFromHandle(int(-1))
	if ok {
		t.Error("expected false for negative int (treated as <= 0 check)")
	}
	if win != 0 {
		t.Errorf("expected window 0, got %d", win)
	}
	if conn != nil {
		t.Error("expected nil conn")
	}
}

func TestBarWindowFromHandle_ZeroUintptr(t *testing.T) {
	win, conn, ok := barWindowFromHandle(uintptr(0))
	if !ok {
		t.Error("expected ok for uintptr(0) (zero window is valid)")
	}
	if win != 0 {
		t.Errorf("expected window 0, got %d", win)
	}
	if conn != nil {
		t.Error("expected nil conn")
	}
}

// --- HandleEvent tests ---

func TestHandleEvent_ReturnsFalse(t *testing.T) {
	mod := New().(*TraybarModule)

	// HandleEvent always returns false (event not consumed)
	if mod.HandleEvent(context.Background(), module.UIEvent{Type: module.UIEventButtonPress}) {
		t.Error("HandleEvent should always return false")
	}
}

func TestHandleEvent_NilContext(t *testing.T) {
	mod := New().(*TraybarModule)

	if mod.HandleEvent(nil, module.UIEvent{}) {
		t.Error("HandleEvent should always return false")
	}
}

// --- SetXOffset tests ---

func TestSetXOffset_NoHost(t *testing.T) {
	mod := New().(*TraybarModule)

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("SetXOffset should not panic: %v", r)
		}
	}()

	mod.SetXOffset(10)
}

func TestSetXOffset_WithHost(t *testing.T) {
	mod := New().(*TraybarModule)
	mockHost := newMockTrayHost()
	mod.trayHost = mockHost

	mod.SetXOffset(42)
	// Should not panic
}

// --- colorConfigToModule tests ---

func TestColorConfigToModule_Nil(t *testing.T) {
	result := colorConfigToModule(nil)
	if result != nil {
		t.Errorf("expected nil from nil config, got %v", result)
	}
}

func TestColorConfigToModule_ValidConfig(t *testing.T) {
	cfg := &shared.ColorConfig{R: 255, G: 0, B: 0, A: 255}
	result := colorConfigToModule(cfg)
	if result == nil {
		t.Fatal("expected non-nil color for valid config")
	}
	if result.R != 255 || result.G != 0 || result.B != 0 || result.A != 255 {
		t.Errorf("expected RGBA(255,0,0,255), got RGBA(%d,%d,%d,%d)", result.R, result.G, result.B, result.A)
	}
}

// --- configure with zero/nil values ---

func TestConfigure_ComponentConfig_ZeroValuesDontOverride(t *testing.T) {
	mod := New().(*TraybarModule)
	mod.iconSize = 24
	mod.spacing = 4

	// Configure with zero values - should retain existing
	mod.Configure(componentConfig{IconSize: 0, Spacing: 0})

	if mod.iconSize != 24 {
		t.Errorf("expected iconSize 24, got %d", mod.iconSize)
	}
	if mod.spacing != 4 {
		t.Errorf("expected spacing 4, got %d", mod.spacing)
	}
}

// --- buildTrayHost tests ---

func TestBuildTrayHost_NilHost(t *testing.T) {
	m := New().(*TraybarModule)

	th, conn, err := m.buildTrayHost(nil, 16, 4, false)
	if err == nil {
		t.Error("expected error for nil host")
	}
	if err.Error() != "host is nil" {
		t.Errorf("expected 'host is nil' error, got: %v", err)
	}
	if th != nil || conn != nil {
		t.Error("expected nil trayHost and conn")
	}
}

func TestBuildTrayHost_NilWindow(t *testing.T) {
	m := New().(*TraybarModule)
	host := &mockModuleHost{window: nil, barHeight: 30}

	th, conn, err := m.buildTrayHost(host, 16, 4, false)
	if err == nil {
		t.Error("expected error for nil window")
	}
	if !errors.Is(err, errNoWindow) {
		t.Errorf("expected errNoWindow, got: %v", err)
	}
	if th != nil || conn != nil {
		t.Error("expected nil trayHost and conn")
	}
}

func TestBuildTrayHost_UnsupportedWindowType(t *testing.T) {
	m := New().(*TraybarModule)
	host := &mockModuleHost{window: "invalid-type", barHeight: 30}

	th, conn, err := m.buildTrayHost(host, 16, 4, false)
	if err == nil {
		t.Error("expected error for unsupported window type")
	}
	if th != nil || conn != nil {
		t.Error("expected nil trayHost and conn")
	}
}

// --- TryEnsureTrayHost tests ---

func TestTryEnsureTrayHost_AlreadyHasHost(t *testing.T) {
	m := New().(*TraybarModule)
	mockHost := newMockTrayHost()
	m.trayHost = mockHost

	result := m.tryEnsureTrayHost(context.Background())
	if !result {
		t.Error("tryEnsureTrayHost should return true when host already exists")
	}
}

func TestTryEnsureTrayHost_Stopped(t *testing.T) {
	m := New().(*TraybarModule)
	m.stopped = true

	result := m.tryEnsureTrayHost(context.Background())
	if result {
		t.Error("tryEnsureTrayHost should return false when stopped")
	}
}

func TestTryEnsureTrayHost_BackoffRespected(t *testing.T) {
	m := New().(*TraybarModule)
	m.initRetryBackoff = 10 * time.Second
	m.lastInitAttempt = time.Now() // just now, so backoff prevents retry

	result := m.tryEnsureTrayHost(context.Background())
	if result {
		t.Error("tryEnsureTrayHost should return false when backoff is active")
	}
}

func TestTryEnsureTrayHost_BackoffExpired(t *testing.T) {
	m := New().(*TraybarModule)
	m.initRetryBackoff = 1 * time.Millisecond
	m.lastInitAttempt = time.Now().Add(-2 * time.Second) // expired

	result := m.tryEnsureTrayHost(context.Background())
	// Should attempt but fail because no host/window
	if result {
		t.Error("expected false when backoff expired but no host/window configured")
	}
}

func TestTryEnsureTrayHost_NilHost(t *testing.T) {
	m := New().(*TraybarModule)
	m.host = nil

	result := m.tryEnsureTrayHost(context.Background())
	if result {
		t.Error("tryEnsureTrayHost should return false when m.host is nil")
	}
}

// --- ClearInitBackoff tests ---

func TestClearInitBackoff(t *testing.T) {
	m := New().(*TraybarModule)
	m.lastInitAttempt = time.Now()

	m.clearInitBackoff()

	if !m.lastInitAttempt.IsZero() {
		t.Error("clearInitBackoff should reset lastInitAttempt to zero")
	}
}

// --- BarWindowFromHandle extended tests ---

func TestBarWindowFromHandle_Uint32(t *testing.T) {
	win, conn, ok := barWindowFromHandle(uint32(12345))
	if !ok {
		t.Fatal("expected ok for uint32")
	}
	if win != xproto.Window(12345) {
		t.Errorf("expected window 12345, got %d", win)
	}
	if conn != nil {
		t.Error("expected nil conn for uint32")
	}
}

func TestBarWindowFromHandle_Int(t *testing.T) {
	win, conn, ok := barWindowFromHandle(int(98765))
	if !ok {
		t.Fatal("expected ok for int")
	}
	if win != xproto.Window(98765) {
		t.Errorf("expected window 98765, got %d", win)
	}
	if conn != nil {
		t.Error("expected nil conn for int")
	}
}

// --- mock helpers ---

type mockX11WindowConn struct {
	window xproto.Window
	conn   *xgb.Conn
}

func (m *mockX11WindowConn) X11Window() xproto.Window { return m.window }
func (m *mockX11WindowConn) X11Conn() *xgb.Conn       { return m.conn }

type mockX11WindowWithRegistrar struct {
	mockX11WindowConn
	handler func(xgb.Event) bool
}

func (m *mockX11WindowWithRegistrar) RegisterTrayEventHandler(handler func(xgb.Event) bool) {
	m.handler = handler
}

type trayHostWithEventHandler struct {
	*mockTrayHost
	handledEvents int
}

func (m *trayHostWithEventHandler) HandleEvent(xgb.Event) {
	m.handledEvents++
}

func TestHandleTrayEvent_ForwardsSupportedEvents(t *testing.T) {
	mod := New().(*TraybarModule)
	h := &trayHostWithEventHandler{mockTrayHost: newMockTrayHost()}
	mod.trayHost = h

	handled := mod.HandleTrayEvent(xproto.ClientMessageEvent{})
	if !handled {
		t.Fatal("expected supported tray event to be handled")
	}
	if h.handledEvents != 1 {
		t.Fatalf("expected HandleEvent called once, got %d", h.handledEvents)
	}

	handled = mod.HandleTrayEvent(xproto.KeyPressEvent{})
	if handled {
		t.Fatal("expected non-tray event to be ignored")
	}
	if h.handledEvents != 1 {
		t.Fatalf("expected HandleEvent calls unchanged, got %d", h.handledEvents)
	}
}
