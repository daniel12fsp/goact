package traybar

import (
	"context"
	"sync"
	"testing"
	"time"

	module "bar/components"
	displayer "toolkit/displayer"

	"github.com/jezek/xgb/xproto"
)

// --- State machine integration tests ---

// TestStateMachine_NoTrayToHasIcons exercises the full state machine:
// no_tray -> tray_busy -> no_icons -> has_icons
func TestStateMachine_NoTray(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"

	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tree == nil {
		t.Fatal("expected error tree for no host")
	}
	text := extractNodeText(tree.Root)
	if text != "No Tray" {
		t.Errorf("expected 'No Tray', got '%s'", text)
	}
}

func TestStateMachine_NonOwningHostTornDown(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"
	mockHost := newMockTrayHost()
	mockHost.owning = false
	mod.trayHost = mockHost

	closed := false
	mockHost.closeHook = func() { closed = true }

	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tree == nil {
		t.Fatal("expected error tree after teardown + failed re-init")
	}
	if !closed {
		t.Error("expected Close to be called on non-owning host")
	}
	text := extractNodeText(tree.Root)
	if text != "No Tray" {
		t.Errorf("expected 'No Tray', got '%s'", text)
	}
}

func TestStateMachine_NoIcons(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"
	mockHost := newMockTrayHost()
	mockHost.owning = true
	mod.trayHost = mockHost

	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tree == nil {
		t.Fatal("expected zero-width tree for no icons")
	}
	if tree.Root.Style.Width != 0 {
		t.Errorf("expected zero width, got %d", tree.Root.Style.Width)
	}
}

func TestStateMachine_HasIcons(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"
	mockHost := newMockTrayHost()
	mockHost.owning = true
	mod.trayHost = mockHost
	mockHost.SetIcons([]displayer.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: displayer.IconStateEmbedded},
	})

	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tree == nil {
		t.Fatal("expected non-nil tree with icons")
	}
	if len(tree.Root.Children) != 1 {
		t.Errorf("expected 1 child, got %d", len(tree.Root.Children))
	}
}

// TestStateMachine_IconCountTransition tests transition from has_icons with
// different icon counts.
func TestStateMachine_IconCountTransition(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"

	mockHost := newMockTrayHost()
	mockHost.owning = true
	mod.trayHost = mockHost

	// Start with 2 icons
	mockHost.SetIcons([]displayer.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: displayer.IconStateEmbedded},
		{Window: xproto.Window(2), Name: "App2", State: displayer.IconStateEmbedded},
	})

	tree, _ := mod.Render(context.Background())
	if len(tree.Root.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(tree.Root.Children))
	}

	// Reduce to 1 icon
	mockHost.SetIcons([]displayer.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: displayer.IconStateEmbedded},
	})

	tree, _ = mod.Render(context.Background())
	if len(tree.Root.Children) != 1 {
		t.Errorf("expected 1 child after icon removal, got %d", len(tree.Root.Children))
	}
}

// TestStateMachine_LogStateSupression ensures duplicate log messages are
// suppressed for the same state.
func TestStateMachine_LogStateSupression(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"

	// No host at all → "No Tray" state / stateNoTray.
	tree, _ := mod.Render(context.Background())
	if tree == nil {
		t.Fatal("expected error tree")
	}
	text := extractNodeText(tree.Root)
	if text != "No Tray" {
		t.Errorf("expected 'No Tray', got '%s'", text)
	}

	// Second render - same state, should not log again.
	tree, _ = mod.Render(context.Background())
	if tree == nil {
		t.Fatal("expected error tree")
	}
	text = extractNodeText(tree.Root)
	if text != "No Tray" {
		t.Errorf("expected 'No Tray', got '%s'", text)
	}

	// State should still be stateNoTray.
	if mod.lastLogState != stateNoTray {
		t.Errorf("expected lastLogState '%s', got '%s'", stateNoTray, mod.lastLogState)
	}
}

// --- Error output tests ---

func TestErrorOutput_NoTrayMessage(t *testing.T) {
	mod := New().(*Module)
	mod.iconSize = 24

	tree, err := mod.errorOutput("No Tray")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil error output")
	}

	// Should contain image + text node
	if len(tree.Root.Children) != 2 {
		t.Errorf("expected 2 children (error icon + text), got %d", len(tree.Root.Children))
	}

	iconChild := tree.Root.Children[0]
	if iconChild.Type != module.NodeImage || iconChild.ImageAlt != "error" {
		t.Errorf("expected error image, got type=%d alt=%s", iconChild.Type, iconChild.ImageAlt)
	}

	textChild := tree.Root.Children[1]
	if textChild.Type != module.NodeText || textChild.Text != "No Tray" {
		t.Errorf("expected 'No Tray' text, got type=%d text='%s'", textChild.Type, textChild.Text)
	}
}

func TestErrorOutput_CustomMessage(t *testing.T) {
	mod := New().(*Module)
	mod.iconSize = 24

	tree, err := mod.errorOutput("Something Went Wrong")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil error output")
	}

	textChild := tree.Root.Children[1]
	if textChild.Text != "Something Went Wrong" {
		t.Errorf("expected 'Something Went Wrong', got '%s'", textChild.Text)
	}
}

// --- NotifyIconChange with Render integration ---

func TestNotifyIconChange_FiresOnIconCountChange(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"

	mockHost := newMockTrayHost()
	mockHost.owning = true
	mod.trayHost = mockHost

	var mu sync.Mutex
	var capturedCounts []int
	mod.SetOnIconChange(func(c int) {
		mu.Lock()
		capturedCounts = append(capturedCounts, c)
		mu.Unlock()
	})

	// Render with 2 icons - callback fires
	mockHost.SetIcons([]displayer.TrayIcon{
		{Window: xproto.Window(1), Name: "A", State: displayer.IconStateEmbedded},
		{Window: xproto.Window(2), Name: "B", State: displayer.IconStateEmbedded},
	})
	mod.Render(context.Background())

	mu.Lock()
	if len(capturedCounts) != 1 {
		t.Errorf("expected 1 callback call, got %d", len(capturedCounts))
	}
	if len(capturedCounts) > 0 && capturedCounts[0] != 2 {
		t.Errorf("expected count 2, got %d", capturedCounts[0])
	}
	mu.Unlock()
}

// TestCalculateWidthForCount covers the width formula.
func TestCalculateWidthForCount_EdgeCases(t *testing.T) {
	if w := calculateWidthForCount(0, 24, 4); w != 0 {
		t.Errorf("expected 0 for count=0, got %d", w)
	}
	if w := calculateWidthForCount(1, 24, 4); w != 24 {
		t.Errorf("expected 24 for count=1, got %d", w)
	}
	if w := calculateWidthForCount(1, 0, 4); w != 0 {
		t.Errorf("expected 0 for count=1 iconSize=0 spacing=4, got %d", w)
	}
	if w := calculateWidthForCount(2, 0, 4); w != 4 {
		t.Errorf("expected 4 for count=2 iconSize=0 spacing=4, got %d", w)
	}
}

// TestCalculateWidthNoLock ensures the function handles nil host correctly.
func TestCalculateWidthNoLock(t *testing.T) {
	// nil host - should return 0
	w := calculateWidthNoLock(nil, 24, 4)
	if w != 0 {
		t.Errorf("expected 0 for nil host, got %d", w)
	}
}

// TestCalculateWidthNoLock_WithIcons ensures spacing is included correctly.
func TestCalculateWidthNoLock_WithIcons(t *testing.T) {
	mockHost := newMockTrayHost()
	mockHost.SetIcons([]displayer.TrayIcon{
		{Window: xproto.Window(1), Name: "A", State: displayer.IconStateEmbedded},
		{Window: xproto.Window(2), Name: "B", State: displayer.IconStateEmbedded},
	})

	w := calculateWidthNoLock(mockHost, 24, 4)
	expected := 2*(24+4) - 4
	if w != expected {
		t.Errorf("expected %d, got %d", expected, w)
	}
}

// TestDef_ComponentName ensures the component definition is properly registered.
func TestDef_ComponentName(t *testing.T) {
	var d Def
	if d.ComponentName() != "traybar" {
		t.Errorf("expected 'traybar', got '%s'", d.ComponentName())
	}
}

func TestDef_NewComponent(t *testing.T) {
	var d Def
	comp := d.NewComponent()
	if comp == nil {
		t.Error("NewComponent should not return nil")
	}
}

// TestNew_ReturnsModule ensures New() returns a *Module with defaults.
func TestNew_ReturnsModule(t *testing.T) {
	m := New()
	if m == nil {
		t.Fatal("New() should not return nil")
	}
	mod, ok := m.(*Module)
	if !ok {
		t.Fatalf("New() should return *Module, got %T", m)
	}
	if mod.iconSize != 24 {
		t.Errorf("expected default iconSize 24, got %d", mod.iconSize)
	}
	if mod.spacing != 4 {
		t.Errorf("expected default spacing 4, got %d", mod.spacing)
	}
	if mod.initRetryBackoff != 2*time.Second {
		t.Errorf("expected default backoff 2s, got %v", mod.initRetryBackoff)
	}
}
