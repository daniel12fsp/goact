package traybar

import (
	"context"
	"io"
	"sync"
	"testing"
	"time"

	module "bar/components"
	x11tray "ui_toolkit/displayer/x11/tray"

	"github.com/jezek/xgb/xproto"
)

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
	mockHost.SetIcons([]*x11tray.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: x11tray.IconStateEmbedded},
		{Window: xproto.Window(2), Name: "App2", State: x11tray.IconStateEmbedded},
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
		if child.Type != module.NodeImage {
			t.Errorf("child %d: expected NodeImage, got %d", i, child.Type)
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

func TestBarWindowFromHandle(t *testing.T) {
	tests := []struct {
		name  string
		input any
		want  xproto.Window
		ok    bool
	}{
		{name: "xproto_window", input: xproto.Window(99), want: xproto.Window(99), ok: true},
		{name: "uintptr", input: uintptr(42), want: xproto.Window(42), ok: true},
		{name: "uint32", input: uint32(77), want: xproto.Window(77), ok: true},
		{name: "int", input: 123, want: xproto.Window(123), ok: true},
		{name: "zero_int", input: 0, want: 0, ok: false},
		{name: "unsupported", input: "win", want: 0, ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := barWindowFromHandle(tt.input)
			if ok != tt.ok {
				t.Fatalf("barWindowFromHandle() ok = %v, want %v", ok, tt.ok)
			}
			if got != tt.want {
				t.Fatalf("barWindowFromHandle() got = %v, want %v", got, tt.want)
			}
		})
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
			icons := make([]*x11tray.TrayIcon, tt.iconCount)
			for i := 0; i < tt.iconCount; i++ {
				icons[i] = &x11tray.TrayIcon{
					Window: xproto.Window(i + 1),
					State:  x11tray.IconStateEmbedded,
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

func TestTraybarStartStoresHostWhenWindowUnavailable(t *testing.T) {
	mod := New().(*TraybarModule)
	host := &mockModuleHost{window: nil, barHeight: 30}

	if err := mod.Start(context.Background(), host); err != nil {
		t.Fatalf("Start() returned error: %v", err)
	}

	mod.mu.RLock()
	gotHost := mod.host
	mod.mu.RUnlock()
	if gotHost != host {
		t.Fatal("expected module host to be stored for deferred tray init")
	}

	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("Render() returned error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil render tree")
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
	icons  []*x11tray.TrayIcon
	owning bool
}

func newMockTrayHost() *mockTrayHost {
	return &mockTrayHost{
		icons:  make([]*x11tray.TrayIcon, 0),
		owning: true,
	}
}

func (m *mockTrayHost) SetIcons(icons []*x11tray.TrayIcon) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.icons = icons
}

func (m *mockTrayHost) GetIcons() x11tray.IconList {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make(x11tray.IconList, 0, len(m.icons))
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

type mockModuleHost struct {
	window    module.WindowHandle
	barHeight int
}

func (m *mockModuleHost) OpenConfig(path string) (io.ReadCloser, error) {
	_ = path
	return nil, nil
}

func (m *mockModuleHost) Subscribe(events ...module.EventType) <-chan module.Event {
	_ = events
	return make(chan module.Event, 1)
}

func (m *mockModuleHost) Schedule(d time.Duration, fn func()) {
	_ = d
	if fn != nil {
		fn()
	}
}

func (m *mockModuleHost) GetWindow() module.WindowHandle {
	return m.window
}

func (m *mockModuleHost) GetBarHeight() int {
	return m.barHeight
}
