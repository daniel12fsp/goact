package traybar

import (
	"context"
	"sync"
	"testing"

	"github.com/jezek/xgb/xproto"
	"my_bar/internal/display/tray"
	"my_bar/internal/bar_components"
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

	tree, err := mod.Render(context.Background())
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

	tree, err := mod.Render(context.Background())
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

func TestTraybarCalculateWidth(t *testing.T) {
	mod := New().(*TraybarModule)
	mod.iconSize = 24
	mod.spacing = 4

	tests := []struct {
		name      string
		iconCount int
		wantWidth int
	}{
		{"zero_icons", 0, 0},
		{"one_icon", 1, 24},
		{"two_icons", 2, 24 + 4 + 24},
		{"three_icons", 3, 24 + 4 + 24 + 4 + 24},
		{"five_icons", 5, 5*24 + 4*4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockHost := newMockTrayHost()
			icons := make([]*tray.TrayIcon, tt.iconCount)
			for i := 0; i < tt.iconCount; i++ {
				icons[i] = &tray.TrayIcon{
					Window: xproto.Window(i + 1),
					State:  tray.IconStateEmbedded,
				}
			}
			mockHost.SetIcons(icons)
			mod.trayHost = mockHost

			width := mod.CalculateWidth()
			if width != tt.wantWidth {
				t.Errorf("CalculateWidth() = %d, want %d", width, tt.wantWidth)
			}
		})
	}
}

func TestTraybarCalculateWidth_NoHost(t *testing.T) {
	mod := New().(*TraybarModule)
	mod.iconSize = 24
	mod.spacing = 4

	width := mod.CalculateWidth()
	if width != 0 {
		t.Errorf("CalculateWidth() with no host = %d, want 0", width)
	}
}

func TestTraybarSetOnIconChange(t *testing.T) {
	mod := New().(*TraybarModule)

	called := false
	count := 0
	mod.SetOnIconChange(func(c int) {
		called = true
		count = c
	})

	mod.notifyIconChange(5)

	if !called {
		t.Error("callback was not called")
	}
	if count != 5 {
		t.Errorf("callback received count %d, want 5", count)
	}
}

func TestTraybarSetOnIconChange_NilCallback(t *testing.T) {
	mod := New().(*TraybarModule)

	mod.SetOnIconChange(nil)

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("unexpected panic: %v", r)
		}
	}()

	mod.notifyIconChange(5)
}

func TestTraybarSetXOffset(t *testing.T) {
	mod := New().(*TraybarModule)

	mockHost := newMockTrayHost()
	mod.trayHost = mockHost

	mod.SetXOffset(100)

	if mod.xOffset != 100 {
		t.Errorf("xOffset = %d, want 100", mod.xOffset)
	}
}

func TestTraybarSetXOffset_NoHost(t *testing.T) {
	mod := New().(*TraybarModule)

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("unexpected panic: %v", r)
		}
	}()

	mod.SetXOffset(100)

	if mod.xOffset != 100 {
		t.Errorf("xOffset = %d, want 100", mod.xOffset)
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
		if icon.IsVisible() {
			result = append(result, icon)
		}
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

func (m *mockTrayHost) ProcessEvents(ctx context.Context) error {
	return nil
}

func (m *mockTrayHost) SetXOffset(offset int) {}

func (m *mockTrayHost) SetSpacing(spacing int) {}

func (m *mockTrayHost) GetIconCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.icons)
}
