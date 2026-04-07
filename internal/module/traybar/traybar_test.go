package traybar

import (
	"context"
	"sync"
	"testing"

	"github.com/jezek/xgb/xproto"
	"my_bar/internal/display/tray"
	"my_bar/internal/module"
	"my_bar/internal/registry"
)

func TestTraybarModuleRegistration(t *testing.T) {
	mod, ok := registry.Get("traybar")
	if !ok {
		t.Fatal("traybar module not registered")
	}
	if mod.Name() != "traybar" {
		t.Errorf("expected name 'traybar', got '%s'", mod.Name())
	}
}

func TestTraybarCapabilities(t *testing.T) {
	mod := New()
	caps := mod.Capabilities()

	if len(caps) != 1 {
		t.Errorf("expected 1 capability, got %d", len(caps))
	}

	hasIPC := false
	for _, cap := range caps {
		if cap == module.CapIPC {
			hasIPC = true
			break
		}
	}
	if !hasIPC {
		t.Error("expected CapIPC capability")
	}
}

func TestTraybarOutput_NoHost(t *testing.T) {
	mod := New().(*TraybarModule)

	tree, err := mod.Output(context.Background())
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil tree")
	}

	text := extractNodeText(tree.Root)
	if text != "No Tray" {
		t.Errorf("expected 'No Tray', got '%s'", text)
	}
}

func TestTraybarOutput_WithMockHost(t *testing.T) {
	mod := New().(*TraybarModule)

	mockHost := newMockTrayHost()
	mockHost.SetIcons([]*tray.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: tray.IconStateEmbedded},
		{Window: xproto.Window(2), Name: "App2", State: tray.IconStateEmbedded},
	})

	mod.trayHost = mockHost

	tree, err := mod.Output(context.Background())
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil tree")
	}

	if len(tree.Root.Children) != 2 {
		t.Errorf("expected 2 children, got %d", len(tree.Root.Children))
	}

	for i, child := range tree.Root.Children {
		if child.Type != module.NodeIcon {
			t.Errorf("child %d: expected NodeIcon, got %d", i, child.Type)
		}
	}
}

func TestTraybarConfig(t *testing.T) {
	mod := New().(*TraybarModule)

	mod.SetIconSize(32)
	if mod.iconSize != 32 {
		t.Errorf("expected icon size 32, got %d", mod.iconSize)
	}

	mod.SetSpacing(8)
	if mod.spacing != 8 {
		t.Errorf("expected spacing 8, got %d", mod.spacing)
	}
}

func TestTraybarStop(t *testing.T) {
	mod := New().(*TraybarModule)
	mod.trayHost = newMockTrayHost()

	err := mod.Stop()
	if err != nil {
		t.Errorf("unexpected error on stop: %v", err)
	}
}

func extractNodeText(node *module.Node) string {
	if node.Type == module.NodeText {
		return node.Text
	}
	for _, child := range node.Children {
		if text := extractNodeText(child); text != "" {
			return text
		}
	}
	return ""
}

type mockTrayHost struct {
	mu     sync.RWMutex
	icons  []*tray.TrayIcon
	owning bool
}

func newMockTrayHost() *mockTrayHost {
	return &mockTrayHost{
		icons:  make([]*tray.TrayIcon, 0),
		owning: true,
	}
}

func (m *mockTrayHost) SetIcons(icons []*tray.TrayIcon) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.icons = icons
}

func (m *mockTrayHost) GetIcons() tray.IconList {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make(tray.IconList, 0, len(m.icons))
	for _, icon := range m.icons {
		result = append(result, icon)
	}
	return result
}

func (m *mockTrayHost) IsOwning() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.owning
}

func (m *mockTrayHost) Close() error {
	return nil
}

func (m *mockTrayHost) ProcessEvents() error {
	return nil
}
