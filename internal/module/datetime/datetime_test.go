package datetime

import (
	"context"
	"io"
	"testing"
	"time"

	"my_bar/internal/module"
)

func TestDateTimeModuleName(t *testing.T) {
	m := New()
	if m.Name() != "datetime" {
		t.Errorf("expected name 'datetime', got '%s'", m.Name())
	}
}

func TestDateTimeModuleCapabilities(t *testing.T) {
	m := New()
	caps := m.Capabilities()
	if caps != nil {
		t.Errorf("expected nil capabilities, got %v", caps)
	}
}

func TestDateTimeModuleOutput(t *testing.T) {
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

	if child.Text == "" {
		t.Error("expected non-empty text")
	}

	if child.Style.Color == nil {
		t.Error("expected color to be set")
	}
}

func TestDateTimeModuleLifecycle(t *testing.T) {
	m := New().(*DateTimeModule)
	ctx := context.Background()

	mockHost := &mockModuleHost{}

	err := m.Start(ctx, mockHost)
	if err != nil {
		t.Fatalf("Start() returned error: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	err = m.Stop()
	if err != nil {
		t.Fatalf("Stop() returned error: %v", err)
	}
}

func TestDateTimeModuleSetFormat(t *testing.T) {
	m := New().(*DateTimeModule)

	m.SetFormat("15:04:05")

	if m.format != "15:04:05" {
		t.Errorf("expected format '15:04:05', got '%s'", m.format)
	}
}

func TestDateTimeModuleCustomFormat(t *testing.T) {
	m := New().(*DateTimeModule)
	m.SetFormat("2006-01-02")

	ctx := context.Background()
	tree, err := m.Output(ctx)
	if err != nil {
		t.Fatalf("Output() returned error: %v", err)
	}

	child := tree.Root.Children[0]
	now := time.Now()
	expected := now.Format("2006-01-02")

	if child.Text != expected {
		t.Errorf("expected text '%s', got '%s'", expected, child.Text)
	}
}

func TestDateTimeModuleRegistration(t *testing.T) {
	mod := New()
	if mod.Name() != "datetime" {
		t.Errorf("datetime module not properly registered")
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
