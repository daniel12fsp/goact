package workspace

import (
	"context"
	"io"
	"testing"
	"time"

	"my_bar/internal/module"
	"my_bar/internal/wm"
)

func TestWorkspaceModuleName(t *testing.T) {
	m := New()
	if m.Name() != "workspace" {
		t.Errorf("expected name 'workspace', got '%s'", m.Name())
	}
}

func TestWorkspaceModuleCapabilities(t *testing.T) {
	m := New()
	caps := m.Capabilities()

	if len(caps) != 1 {
		t.Fatalf("expected 1 capability, got %d", len(caps))
	}

	if caps[0] != module.CapIPC {
		t.Errorf("expected capability CapIPC, got %s", caps[0])
	}
}

func TestWorkspaceModuleOutputNoWM(t *testing.T) {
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

	if len(tree.Root.Children) != 1 {
		t.Fatalf("expected 1 child, got %d", len(tree.Root.Children))
	}

	child := tree.Root.Children[0]
	if child.Type != module.NodeText {
		t.Errorf("expected child type NodeText, got %d", child.Type)
	}

	if child.Text != "No WM" {
		t.Errorf("expected text 'No WM', got '%s'", child.Text)
	}
}

func TestWorkspaceModuleLifecycle(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	m := New().(*WorkspaceModule)
	m.wmType = wm.WMTypeGeneric

	mockHost := &mockModuleHost{}

	err := m.Start(ctx, mockHost)
	if err != nil {
		t.Fatalf("Start() returned error: %v", err)
	}

	time.Sleep(50 * time.Millisecond)

	err = m.Stop()
	if err != nil {
		t.Fatalf("Stop() returned error: %v", err)
	}
}

func TestWorkspaceModuleSetBackend(t *testing.T) {
	m := New().(*WorkspaceModule)

	m.SetBackend(wm.WMTypeAuto)

	if m.wmType != wm.WMTypeAuto {
		t.Errorf("expected wmType 'auto', got '%s'", m.wmType)
	}
}

func TestWorkspaceModuleRegistration(t *testing.T) {
	mod := New()
	if mod.Name() != "workspace" {
		t.Errorf("workspace module not properly registered")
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
