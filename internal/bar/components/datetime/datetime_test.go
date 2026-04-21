package datetime

import (
	"context"
	"io"
	"sync/atomic"
	"testing"
	"time"

	module "my_bar/internal/bar/components"
)

func TestDateTimeModuleOutput(t *testing.T) {
	m := New()
	ctx := context.Background()

	tree, err := m.Render(ctx)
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

func TestDateTimeModuleTriggerStopsAndRestarts(t *testing.T) {
	m := New().(*DateTimeModule)
	m.updateInterval = 10 * time.Millisecond
	host := &mockModuleHost{}

	if err := m.Start(context.Background(), host); err != nil {
		t.Fatalf("Start() returned error: %v", err)
	}

	var updates int32
	m.Trigger(context.Background(), func() {
		atomic.AddInt32(&updates, 1)
	})

	time.Sleep(35 * time.Millisecond)
	beforeStop := atomic.LoadInt32(&updates)
	if beforeStop < 2 {
		t.Fatalf("expected at least 2 updates before stop, got %d", beforeStop)
	}

	if err := m.Stop(); err != nil {
		t.Fatalf("Stop() returned error: %v", err)
	}

	time.Sleep(30 * time.Millisecond)
	afterStop := atomic.LoadInt32(&updates)
	if afterStop != beforeStop {
		t.Fatalf("expected updates to stop after Stop(), got before=%d after=%d", beforeStop, afterStop)
	}

	if err := m.Start(context.Background(), host); err != nil {
		t.Fatalf("second Start() returned error: %v", err)
	}
	m.Trigger(context.Background(), func() {
		atomic.AddInt32(&updates, 1)
	})
	time.Sleep(20 * time.Millisecond)

	afterRestart := atomic.LoadInt32(&updates)
	if afterRestart <= afterStop {
		t.Fatalf("expected updates to resume after restart, got before=%d after=%d", afterStop, afterRestart)
	}

	if err := m.Stop(); err != nil {
		t.Fatalf("final Stop() returned error: %v", err)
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
	tree, err := m.Render(ctx)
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
	if mod == nil {
		t.Errorf("datetime module should be constructible")
	}
}

func TestDateTimeModuleWithConfigOption(t *testing.T) {
	m := New(WithConfig(componentConfig{Format: "2006", UpdateInterval: 2 * time.Second})).(*DateTimeModule)

	if m.format != "2006" {
		t.Fatalf("expected format to be set by option")
	}
	if m.updateInterval != 2*time.Second {
		t.Fatalf("expected update interval to be set by option")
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

func (m *mockModuleHost) GetBarHeight() int {
	return 30
}
