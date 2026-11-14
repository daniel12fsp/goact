package traybar

import (
	"context"
	"testing"

	module "bar/components"
	"bar/components/shared"
	displayer "toolkit/displayer"

	"github.com/jezek/xgb/xproto"
)

// --- installTrayHost tests (0% uncovered) ---

func TestInstallTrayHost_Success(t *testing.T) {
	m := New().(*Module)
	th := newMockTrayHost()
	// Use the module's existing stopChan to match
	stopChan := m.stopChan
	ok := m.installTrayHost(th, nil, stopChan)
	if !ok {
		t.Error("expected installTrayHost to succeed")
	}
	if m.trayHost != th {
		t.Error("expected trayHost to be installed")
	}
}

func TestInstallTrayHost_Stopped(t *testing.T) {
	m := New().(*Module)
	m.stopped = true
	stopChan := make(chan struct{})
	th := newMockTrayHost()
	ok := m.installTrayHost(th, nil, stopChan)
	if ok {
		t.Error("expected installTrayHost to fail when stopped")
	}
}

func TestInstallTrayHost_AlreadyHasTray(t *testing.T) {
	m := New().(*Module)
	m.trayHost = newMockTrayHost()
	stopChan := make(chan struct{})
	th := newMockTrayHost()
	ok := m.installTrayHost(th, nil, stopChan)
	if ok {
		t.Error("expected installTrayHost to fail when trayHost already set")
	}
}

func TestInstallTrayHost_StopChanMismatch(t *testing.T) {
	m := New().(*Module)
	originalStop := make(chan struct{})
	m.stopChan = originalStop
	th := newMockTrayHost()
	ok := m.installTrayHost(th, nil, make(chan struct{}))
	if ok {
		t.Error("expected installTrayHost to fail on stopChan mismatch")
	}
}

// --- closeTrayResources tests (0% uncovered) ---

func TestCloseTrayResources_Nil(t *testing.T) {
	closeTrayResources(nil, nil)
}

func TestCloseTrayResources_WithHost(t *testing.T) {
	th := newMockTrayHost()
	closeTrayResources(th, nil)
}

// --- beginTrayInitAttempt stopped case ---

func TestBeginTrayInitAttempt_Stopped(t *testing.T) {
	m := New().(*Module)
	m.stopped = true
	result := m.beginTrayInitAttempt()
	if result {
		t.Error("expected false when stopped")
	}
}

// --- HandleTrayEvent uncovered paths ---

func TestHandleTrayEvent_NilTrayHost(t *testing.T) {
	m := New().(*Module)
	result := m.HandleTrayEvent(xproto.ExposeEvent{})
	if result {
		t.Error("expected false when trayHost is nil")
	}
}

func TestHandleTrayEvent_UnsupportedEventType(t *testing.T) {
	m := New().(*Module)
	th := newMockTrayHost()
	m.trayHost = th
	result := m.HandleTrayEvent(xproto.ExposeEvent{})
	if result {
		t.Error("expected false for ExposeEvent (unsupported)")
	}
}

func TestHandleTrayEvent_ClientMessageEvent(t *testing.T) {
	m := New().(*Module)
	th := newMockTrayHost()
	m.trayHost = th
	result := m.HandleTrayEvent(xproto.ClientMessageEvent{})
	if !result {
		t.Error("expected true for ClientMessageEvent")
	}
}

func TestHandleTrayEvent_ConfigureRequestEvent(t *testing.T) {
	m := New().(*Module)
	th := newMockTrayHost()
	m.trayHost = th
	result := m.HandleTrayEvent(xproto.ConfigureRequestEvent{})
	if !result {
		t.Error("expected true for ConfigureRequestEvent")
	}
}

// --- SetSpacing nil host ---

func TestSetSpacing_NilHost_Coverage(t *testing.T) {
	m := New().(*Module)
	m.mu.Lock()
	m.trayHost = nil
	m.mu.Unlock()
	m.SetSpacing(8)
	if m.spacing != 8 {
		t.Errorf("expected spacing 8, got %d", m.spacing)
	}
}

// --- HandleEvent always false ---

func TestTraybarHandleEvent(t *testing.T) {
	m := New().(*Module)
	for _, ev := range []module.UIEvent{
		{Type: module.UIEventButtonPress, Payload: "up"},
		{Type: module.UIEventMotion, Payload: ""},
	} {
		if m.HandleEvent(context.Background(), ev) {
			t.Error("HandleEvent should always return false")
		}
	}
}

// --- errorOutput nil foreground ---

func TestErrorOutput_NilForeground(t *testing.T) {
	m := New().(*Module)
	m.mu.Lock()
	m.segment = shared.SegmentConfig{}
	m.iconSize = 24
	m.mu.Unlock()
	tree, err := m.errorOutput("Test Error")
	if err != nil {
		t.Fatalf("errorOutput() error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil tree")
	}
}

// --- Render with onIconChange callback ---

func TestRender_CallsOnIconChange(t *testing.T) {
	m := New().(*Module)
	m.config.ShowOnMonitor = "all"
	called := false
	count := 0
	m.SetOnIconChange(func(c int) {
		called = true
		count = c
	})

	mockHost := newMockTrayHost()
	mockHost.SetIcons([]displayer.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: displayer.IconStateEmbedded},
	})
	m.trayHost = mockHost

	_, _ = m.Render(context.Background())
	if !called {
		t.Error("expected onIconChange to be called")
	}
	if count != 1 {
		t.Errorf("expected count=1, got %d", count)
	}
}

// --- Render when not owning (tray busy) ---

func TestRender_NotOwning_TearsDownHost(t *testing.T) {
	m := New().(*Module)
	m.config.ShowOnMonitor = "all"

	mockHost := newMockTrayHost()
	mockHost.owning = false
	m.trayHost = mockHost

	closed := false
	mockHost.closeHook = func() { closed = true }

	tree, err := m.Render(context.Background())
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil tree after teardown")
	}
	if !closed {
		t.Error("expected Close to be called when host is not owning")
	}
	text := extractNodeText(tree.Root)
	if text != "No Tray" {
		t.Errorf("expected 'No Tray', got %q", text)
	}
}
