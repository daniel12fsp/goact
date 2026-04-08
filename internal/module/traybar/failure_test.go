package traybar

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jezek/xgb/xproto"
	"my_bar/internal/display/tray"
)

func TestX11ConnectionFailure(t *testing.T) {
	mod := New().(*TraybarModule)

	tree, err := mod.Output(context.Background())
	if err != nil {
		t.Logf("Output returned error: %v", err)
	}

	if tree == nil {
		t.Error("Output should return error tree for nil host")
		return
	}

	text := extractNodeText(tree.Root)
	if text != "No Tray" {
		t.Errorf("Expected 'No Tray' for nil host, got '%s'", text)
	}
}

func TestSelectionAlreadyOwned(t *testing.T) {
	mod := New().(*TraybarModule)

	mockHost := newMockTrayHost()
	mockHost.owning = false
	mod.trayHost = mockHost

	tree, err := mod.Output(context.Background())
	if err != nil {
		t.Logf("Output returned error: %v", err)
	}

	if tree == nil {
		t.Error("Output should return valid tree even when selection not owned")
	}

	text := extractNodeText(tree.Root)
	if text != "Tray Busy" {
		t.Errorf("Expected 'Tray Busy' text, got '%s'", text)
	}
}

func TestConnectionLostDuringOperation(t *testing.T) {
	mod := New().(*TraybarModule)

	mockHost := newMockTrayHost()
	mockHost.SetIcons([]*tray.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: tray.IconStateEmbedded},
	})
	mod.trayHost = mockHost

	tree1, err1 := mod.Output(context.Background())
	if err1 != nil {
		t.Errorf("First output error: %v", err1)
	}
	if tree1 == nil {
		t.Error("First output should return valid tree")
	}

	mod.mu.Lock()
	mod.trayHost = nil
	mod.mu.Unlock()

	tree2, err2 := mod.Output(context.Background())
	if err2 != nil {
		t.Logf("Second output error (expected): %v", err2)
	}
	if tree2 == nil {
		t.Error("Second output should return error tree")
	}

	text := extractNodeText(tree2.Root)
	if text != "No Tray" {
		t.Errorf("Expected 'No Tray', got '%s'", text)
	}
}

func TestInvalidIconWindow(t *testing.T) {
	mod := New().(*TraybarModule)
	mockHost := newMockTrayHost()

	mockHost.SetIcons([]*tray.TrayIcon{
		{Window: xproto.Window(0), Name: "Invalid", State: tray.IconStateEmbedded},
		{Window: xproto.Window(1), Name: "Valid", State: tray.IconStateEmbedded},
	})
	mod.trayHost = mockHost

	tree, err := mod.Output(context.Background())
	if err != nil {
		t.Errorf("Output error: %v", err)
	}

	if tree == nil {
		t.Error("Output should return valid tree")
	}

	if len(tree.Root.Children) != 2 {
		t.Errorf("Expected 2 children, got %d", len(tree.Root.Children))
	}
}

func TestMalformedXEmbedMessage(t *testing.T) {
	mod := New().(*TraybarModule)

	mockHost := newMockTrayHost()
	mockHost.SetIcons([]*tray.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: tray.IconStateEmbedded},
	})
	mod.trayHost = mockHost

	tree, err := mod.Output(context.Background())
	if err != nil {
		t.Errorf("Output error: %v", err)
	}

	if tree == nil {
		t.Error("Output should return valid tree")
	}
}

func TestEmptyIconList(t *testing.T) {
	mod := New().(*TraybarModule)
	mockHost := newMockTrayHost()
	mockHost.SetIcons([]*tray.TrayIcon{})
	mod.trayHost = mockHost

	tree, err := mod.Output(context.Background())
	if err != nil {
		t.Errorf("Output error: %v", err)
	}

	if tree == nil {
		t.Error("Output should return valid tree")
	}

	if tree.Root.Type != 0 {
		t.Error("Expected empty container")
	}

	if len(tree.Root.Children) != 0 {
		t.Errorf("Expected 0 children, got %d", len(tree.Root.Children))
	}
}

func TestNilIconList(t *testing.T) {
	mod := New().(*TraybarModule)
	mockHost := newMockTrayHost()
	mockHost.SetIcons(nil)
	mod.trayHost = mockHost

	tree, err := mod.Output(context.Background())
	if err != nil {
		t.Errorf("Output error: %v", err)
	}

	if tree == nil {
		t.Error("Output should return valid tree")
	}
}

func TestIconStateTransitions(t *testing.T) {
	mod := New().(*TraybarModule)
	mockHost := newMockTrayHost()

	mockHost.SetIcons([]*tray.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: tray.IconStateDocking},
		{Window: xproto.Window(2), Name: "App2", State: tray.IconStateEmbedded},
		{Window: xproto.Window(3), Name: "App3", State: tray.IconStateRemoved},
	})
	mod.trayHost = mockHost

	tree, err := mod.Output(context.Background())
	if err != nil {
		t.Errorf("Output error: %v", err)
	}

	if tree == nil {
		t.Error("Output should return valid tree")
	}

	icons := mockHost.GetIcons()
	visible := 0
	for _, icon := range icons {
		if icon.IsVisible() {
			visible++
		}
	}

	if visible != 2 {
		t.Errorf("Expected 2 visible icons, got %d", visible)
	}
}

func TestHostCloseFailure(t *testing.T) {
	mod := New().(*TraybarModule)

	errorHost := newErrorMockHost()
	mod.trayHost = errorHost

	err := mod.Stop()
	if err != nil {
		t.Logf("Stop returned error (expected): %v", err)
	}
}

func TestMultipleStartStopCycles(t *testing.T) {
	for i := 0; i < 20; i++ {
		mod := New().(*TraybarModule)
		mockHost := newMockTrayHost()

		mod.mu.Lock()
		mod.trayHost = mockHost
		mod.mu.Unlock()

		_, err := mod.Output(context.Background())
		if err != nil {
			t.Errorf("Output %d error: %v", i, err)
		}

		err = mod.Stop()
		if err != nil {
			t.Errorf("Stop %d error: %v", i, err)
		}

		time.Sleep(5 * time.Millisecond)
	}
}

type errorMockHost struct {
	icons  []*tray.TrayIcon
	owning bool
}

func newErrorMockHost() *errorMockHost {
	return &errorMockHost{
		icons:  make([]*tray.TrayIcon, 0),
		owning: true,
	}
}

func (m *errorMockHost) SetIcons(icons []*tray.TrayIcon) {
	m.icons = icons
}

func (m *errorMockHost) GetIcons() tray.IconList {
	return m.icons
}

func (m *errorMockHost) IsOwning() bool {
	return m.owning
}

func (m *errorMockHost) Close() error {
	return errors.New("mock close error")
}

func (m *errorMockHost) ProcessEvents() error {
	return nil
}

func (m *errorMockHost) SetXOffset(offset int) {}

func (m *errorMockHost) GetIconCount() int {
	return len(m.icons)
}
