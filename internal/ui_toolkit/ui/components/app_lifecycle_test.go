package components

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"sync"
	"testing"
	"time"
)

type mockRuntimeModule struct {
	mu         sync.Mutex
	startErr   error
	startCalls int
	stopCalls  int
	hosts      []ModuleHost
}

func (m *mockRuntimeModule) Render(_ context.Context) (*RenderTree, error) {
	return &RenderTree{Root: &RenderNode{Type: RenderNodeText, Text: "ok"}}, nil
}

func (m *mockRuntimeModule) Start(_ context.Context, host ModuleHost) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.startCalls++
	m.hosts = append(m.hosts, host)
	if m.startErr != nil {
		return m.startErr
	}
	return nil
}

func (m *mockRuntimeModule) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stopCalls++
	return nil
}

func (m *mockRuntimeModule) HandleEvent(_ context.Context, _ UIEvent) bool {
	return false
}

type mockModuleHost struct{}

func (m *mockModuleHost) OpenConfig(_ string) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(nil)), nil
}

func (m *mockModuleHost) Subscribe(_ ...HostEventType) <-chan HostEvent {
	ch := make(chan HostEvent)
	close(ch)
	return ch
}

func (m *mockModuleHost) Schedule(d time.Duration, fn func()) {
	if fn == nil {
		return
	}
	if d <= 0 {
		fn()
		return
	}
	go func() {
		time.Sleep(d)
		fn()
	}()
}

func (m *mockModuleHost) GetWindow() WindowHandle {
	return nil
}

func (m *mockModuleHost) GetBarHeight() int {
	return 0
}

func TestAppStartStop_ManagesRuntimeModuleLifecycle(t *testing.T) {
	mod := &mockRuntimeModule{}
	root := ElementSpec{
		Type: "window",
		Children: []ElementSpec{{
			Type:  "module",
			Props: map[string]any{"name": "battery", "moduleInstance": mod},
		}},
	}

	app := NewApp(root)
	app.SetModuleHostFactory(func(name string) ModuleHost {
		if name != "battery" {
			t.Fatalf("unexpected module name %q", name)
		}
		return &mockModuleHost{}
	})

	if err := app.Start(context.Background()); err != nil {
		t.Fatalf("Start() error: %v", err)
	}

	if err := app.Stop(); err != nil {
		t.Fatalf("Stop() error: %v", err)
	}

	if mod.startCalls != 1 {
		t.Fatalf("expected Start() to be called once, got %d", mod.startCalls)
	}
	if mod.stopCalls != 1 {
		t.Fatalf("expected Stop() to be called once, got %d", mod.stopCalls)
	}
	if len(mod.hosts) != 1 || mod.hosts[0] == nil {
		t.Fatal("expected module host factory result to be passed to Start()")
	}
}

func TestAppStart_DeduplicatesSharedRuntimeModuleInstance(t *testing.T) {
	mod := &mockRuntimeModule{}
	root := ElementSpec{
		Type: "window",
		Children: []ElementSpec{
			{Type: "module", Props: map[string]any{"name": "cpu", "moduleInstance": mod}},
			{Type: "module", Props: map[string]any{"name": "cpu-copy", "moduleInstance": mod}},
		},
	}

	app := NewApp(root)
	if err := app.Start(context.Background()); err != nil {
		t.Fatalf("Start() error: %v", err)
	}
	defer func() {
		_ = app.Stop()
	}()

	if mod.startCalls != 1 {
		t.Fatalf("expected shared module instance to start once, got %d", mod.startCalls)
	}
}

func TestAppStart_RollsBackStartedModulesOnFailure(t *testing.T) {
	okModule := &mockRuntimeModule{}
	failingModule := &mockRuntimeModule{startErr: fmt.Errorf("start failed")}
	root := ElementSpec{
		Type: "window",
		Children: []ElementSpec{
			{Type: "module", Props: map[string]any{"name": "ok", "moduleInstance": okModule}},
			{Type: "module", Props: map[string]any{"name": "fail", "moduleInstance": failingModule}},
		},
	}

	app := NewApp(root)
	err := app.Start(context.Background())
	if err == nil {
		t.Fatal("expected Start() error")
	}

	if okModule.startCalls != 1 {
		t.Fatalf("expected first module Start() once, got %d", okModule.startCalls)
	}
	if okModule.stopCalls != 1 {
		t.Fatalf("expected rollback Stop() for started module, got %d", okModule.stopCalls)
	}
	if failingModule.stopCalls != 0 {
		t.Fatalf("expected failing module not to be stopped, got %d", failingModule.stopCalls)
	}
}
