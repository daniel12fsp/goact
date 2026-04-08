package traybar_test

import (
	"context"
	"io"
	"testing"
	"time"

	"my_bar/internal/config"
	"my_bar/internal/module"
	"my_bar/internal/registry"
)

func TestTraybarRegisteredInRegistry(t *testing.T) {
	mod, exists := registry.Get("traybar")
	if !exists {
		t.Fatal("traybar not registered - check main.go imports")
	}
	if mod.Name() != "traybar" {
		t.Errorf("expected module name 'traybar', got '%s'", mod.Name())
	}
}

func TestTraybarHasRequiredCapabilities(t *testing.T) {
	mod, exists := registry.Get("traybar")
	if !exists {
		t.Fatal("traybar not registered")
	}

	caps := mod.Capabilities()
	found := false
	for _, cap := range caps {
		if cap == module.CapIPC {
			found = true
			break
		}
	}

	if !found {
		t.Error("traybar must declare CapIPC for system tray access")
	}
}

func TestTraybarGracefulWithoutDisplay(t *testing.T) {
	mod, exists := registry.Get("traybar")
	if !exists {
		t.Fatal("traybar not registered")
	}

	ctx := context.Background()

	tree, err := mod.Output(ctx)
	if err != nil {
		t.Logf("Expected graceful handling, got error: %v", err)
	}

	if tree == nil || tree.Root == nil {
		t.Error("Output must return valid RenderTree even on failure")
		return
	}

	if !containsErrorIndicator(tree.Root) {
		t.Error("Expected error indicator when tray unavailable")
	}
}

func TestTraybarLifecycle(t *testing.T) {
	mod, exists := registry.Get("traybar")
	if !exists {
		t.Fatal("traybar not registered")
	}

	ctx := context.Background()
	host := newMockHost(mod.Capabilities())

	if err := mod.Start(ctx, host); err != nil {
		t.Errorf("Start() should not error: %v", err)
	}

	tree, err := mod.Output(ctx)
	if err != nil {
		t.Errorf("Output() should not error: %v", err)
	}
	if tree == nil {
		t.Error("Output() must return non-nil RenderTree")
	}

	if err := mod.Stop(); err != nil {
		t.Errorf("Stop() should not error: %v", err)
	}
}

func TestConfigWithTraybar(t *testing.T) {
	cfg := &config.Config{
		Bar: config.BarConfig{
			Display:  "auto",
			Position: "top",
			Height:   30,
		},
		Security: config.SecurityConfig{
			ConfigPerms: "strict",
			MaxUpdateHz: 30,
		},
		Modules: config.ModulesConfig{
			Order: []string{"workspace", "space", "datetime", "traybar"},
		},
	}

	if err := config.ValidateConfig(cfg); err != nil {
		t.Errorf("Config with traybar should be valid: %v", err)
	}
}

func containsErrorIndicator(node *module.Node) bool {
	if node.Type == module.NodeText {
		return node.Text == "No Tray" || node.Text == "Tray Busy" || node.Text == "!"
	}
	for _, child := range node.Children {
		if containsErrorIndicator(child) {
			return true
		}
	}
	return false
}

type mockHost struct {
	caps []module.Capability
}

func newMockHost(caps []module.Capability) *mockHost {
	return &mockHost{caps: caps}
}

func (m *mockHost) OpenConfig(path string) (io.ReadCloser, error) {
	return nil, nil
}

func (m *mockHost) Subscribe(events ...module.EventType) <-chan module.Event {
	ch := make(chan module.Event)
	return ch
}

func (m *mockHost) Schedule(d time.Duration, fn func()) {}

func (m *mockHost) GetWindow() module.WindowHandle {
	return nil
}

func (m *mockHost) GetX11Connection() module.X11Connection {
	return nil
}

func (m *mockHost) GetBarHeight() int {
	return 30
}
