package registry

import (
	"context"
	"sync"
	"testing"

	"my_bar/internal/bar_components"
)

type mockModule struct {
	name string
}

func (m *mockModule) Name() string                      { return m.name }
func (m *mockModule) Capabilities() []module.Capability { return nil }
func (m *mockModule) Render(ctx context.Context) (*module.RenderTree, error) {
	return &module.RenderTree{Root: &module.Node{Type: module.NodeText, Text: "test"}}, nil
}
func (m *mockModule) Start(ctx context.Context, host module.ModuleHost) error {
	return nil
}
func (m *mockModule) Stop() error       { return nil }
func (m *mockModule) SetPosition(x int) {}
func (m *mockModule) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	_ = ev
	return false
}

func TestRegisterAndGet(t *testing.T) {
	registryMu.Lock()
	registry = make(map[string]func() module.Module)
	registryMu.Unlock()

	Register("test", func() module.Module {
		return &mockModule{name: "test"}
	})

	mod, exists := Get("test")
	if !exists {
		t.Error("Module should exist after registration")
	}
	if mod.Name() != "test" {
		t.Errorf("Module name = %s, want test", mod.Name())
	}
}

func TestGetNonExistent(t *testing.T) {
	registryMu.Lock()
	registry = make(map[string]func() module.Module)
	registryMu.Unlock()

	mod, exists := Get("nonexistent")
	if exists {
		t.Error("Module should not exist")
	}
	if mod != nil {
		t.Error("Module should be nil")
	}
}

func TestList(t *testing.T) {
	registryMu.Lock()
	registry = make(map[string]func() module.Module)
	registryMu.Unlock()

	Register("module1", func() module.Module { return &mockModule{name: "module1"} })
	Register("module2", func() module.Module { return &mockModule{name: "module2"} })
	Register("module3", func() module.Module { return &mockModule{name: "module3"} })

	names := List()
	if len(names) != 3 {
		t.Errorf("List() returned %d modules, want 3", len(names))
	}
}

func TestRegisterOverwrite(t *testing.T) {
	registryMu.Lock()
	registry = make(map[string]func() module.Module)
	registryMu.Unlock()

	Register("test", func() module.Module {
		return &mockModule{name: "test1"}
	})

	Register("test", func() module.Module {
		return &mockModule{name: "test2"}
	})

	mod, _ := Get("test")
	if mod.Name() != "test2" {
		t.Errorf("Module name = %s, want test2 (should have been overwritten)", mod.Name())
	}
}

func TestConcurrentAccess(t *testing.T) {
	registryMu.Lock()
	registry = make(map[string]func() module.Module)
	registryMu.Unlock()

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			name := string(rune('a' + i%26))
			Register(name, func() module.Module {
				return &mockModule{name: name}
			})
			Get(name)
		}(i)
	}
	wg.Wait()
}
