package space

import (
	"context"
	"io"
	"testing"
	"time"

	"my_bar/internal/config"
	"my_bar/internal/module"
)

func TestSpaceModuleName(t *testing.T) {
	m := New()
	if m.Name() != "space" {
		t.Errorf("expected name 'space', got '%s'", m.Name())
	}
}

func TestSpaceModuleCapabilities(t *testing.T) {
	m := New()
	caps := m.Capabilities()
	if caps != nil {
		t.Errorf("expected nil capabilities, got %v", caps)
	}
}

func TestSpaceModuleOutput(t *testing.T) {
	m := New()
	ctx := context.Background()

	tree, err := m.Output(ctx)
	if err != nil {
		t.Fatalf("Output() returned error: %v", err)
	}

	if tree.Root == nil {
		t.Fatal("Root node is nil")
	}

	if tree.Root.Type != module.NodeContainer {
		t.Errorf("expected root type NodeContainer, got %d", tree.Root.Type)
	}

	if tree.Root.Style.Flex != 1 {
		t.Errorf("expected Flex=1, got %d", tree.Root.Style.Flex)
	}
}

func TestSpaceModuleOutputWithBackground(t *testing.T) {
	m := New().(*SpaceModule)
	ctx := context.Background()

	cfg := &config.SpaceConfig{
		Enabled:    true,
		Background: "#FF0000",
	}
	err := m.Configure(cfg)
	if err != nil {
		t.Fatalf("Configure() returned error: %v", err)
	}

	tree, err := m.Output(ctx)
	if err != nil {
		t.Fatalf("Output() returned error: %v", err)
	}

	if tree.Root == nil {
		t.Fatal("Root node is nil")
	}

	if tree.Root.Style.Background == nil {
		t.Fatal("expected Background to be set")
	}

	if tree.Root.Style.Background.R != 255 || tree.Root.Style.Background.G != 0 || tree.Root.Style.Background.B != 0 {
		t.Errorf("expected Background #FF0000, got R=%d, G=%d, B=%d",
			tree.Root.Style.Background.R, tree.Root.Style.Background.G, tree.Root.Style.Background.B)
	}
}

func TestSpaceModuleLifecycle(t *testing.T) {
	m := New()
	ctx := context.Background()

	mockHost := &mockModuleHost{}

	err := m.Start(ctx, mockHost)
	if err != nil {
		t.Fatalf("Start() returned error: %v", err)
	}

	err = m.Stop()
	if err != nil {
		t.Fatalf("Stop() returned error: %v", err)
	}
}

func TestSpaceModuleRegistration(t *testing.T) {
	mod := New()
	if mod.Name() != "space" {
		t.Errorf("space module not properly registered")
	}
}

type mockModuleHost struct{}

func (m *mockModuleHost) OpenConfig(path string) (io.ReadCloser, error) {
	return nil, nil
}

func (m *mockModuleHost) Subscribe(events ...module.EventType) <-chan module.Event {
	ch := make(chan module.Event, 100)
	return ch
}

func (m *mockModuleHost) Schedule(d time.Duration, fn func()) {
	go func() {
		time.Sleep(d)
		fn()
	}()
}

func (m *mockModuleHost) GetWindow() module.WindowHandle {
	return nil
}

func (m *mockModuleHost) GetX11Connection() module.X11Connection {
	return nil
}

func (m *mockModuleHost) GetBarHeight() int {
	return 30
}
