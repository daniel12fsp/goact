package components

import (
	"context"
	"fmt"
	"io"
	"testing"
	"time"
)

type appTestModule struct {
	name     string
	startErr error
	started  bool
	stopped  bool
}

func (m *appTestModule) Render(_ context.Context) (*RenderTree, error) {
	return &RenderTree{Root: &RenderNode{Type: RenderNodeText, Text: m.name}}, nil
}
func (m *appTestModule) Start(_ context.Context, _ ModuleHost) error {
	if m.startErr != nil {
		return m.startErr
	}
	m.started = true
	return nil
}
func (m *appTestModule) Stop() error {
	m.stopped = true
	return nil
}
func (m *appTestModule) HandleEvent(_ context.Context, _ UIEvent) bool { return false }

type appTestHost struct{}

func (h *appTestHost) OpenConfig(_ string) (io.ReadCloser, error) {
	return nil, fmt.Errorf("no config")
}
func (h *appTestHost) Subscribe(_ ...HostEventType) <-chan HostEvent {
	ch := make(chan HostEvent)
	close(ch)
	return ch
}
func (h *appTestHost) Schedule(_ time.Duration, fn func()) {}
func (h *appTestHost) GetWindow() WindowHandle             { return nil }
func (h *appTestHost) GetBarHeight() int                   { return 0 }

func TestApp_SetModuleOutputs(t *testing.T) {
	app := NewApp(ElementSpec{Type: "window"})
	app.SetModuleOutputs(map[string]*RenderTree{"mod1": {Root: &RenderNode{Type: RenderNodeText, Text: "hello"}}})
}

func TestApp_SetModuleOutputsNil(t *testing.T) {
	app := NewApp(ElementSpec{Type: "window"})
	app.SetModuleOutputs(nil)
}

func TestApp_SetModuleResolver(t *testing.T) {
	app := NewApp(ElementSpec{Type: "window"})
	app.SetModuleResolver(func(name string) RuntimeComponent { return nil })
}

func TestApp_SetModuleHostFactory(t *testing.T) {
	app := NewApp(ElementSpec{Type: "window"})
	app.SetModuleHostFactory(func(name string) ModuleHost { return &appTestHost{} })
}

func TestApp_SetComponentRegistrar(t *testing.T) {
	app := NewApp(ElementSpec{Type: "window"})
	reg := &fakeComponentRegistrar{}
	app.SetComponentRegistrar(reg)
}

func TestApp_RegisterComponents_NilRegistrar(t *testing.T) {
	app := NewApp(ElementSpec{Type: "window"})
	app.node = NewNode("root", "window", nil)
	app.RegisterComponents()
	// Should not panic
}

func TestApp_RegisterComponents_NilNode(t *testing.T) {
	app := NewApp(ElementSpec{Type: "window"})
	reg := &fakeComponentRegistrar{}
	app.SetComponentRegistrar(reg)
	app.RegisterComponents()
	// Should not panic
}

func TestApp_StartDoubleStart(t *testing.T) {
	mod := &appTestModule{name: "test"}
	app := NewApp(ElementSpec{
		Type: "window",
		Children: []ElementSpec{{
			Type:  "module",
			Props: map[string]any{"name": "test", "moduleInstance": mod},
		}},
	})
	if err := app.Start(context.Background()); err != nil {
		t.Fatalf("Start error: %v", err)
	}
	if !mod.started {
		t.Fatal("first start should start modules")
	}
	// Reset for second start check
	mod.started = false
	// Second start should be no-op
	if err := app.Start(context.Background()); err != nil {
		t.Fatalf("Second Start error: %v", err)
	}
	if mod.started {
		t.Fatal("second start should not re-start modules")
	}
	if err := app.Stop(); err != nil {
		t.Fatalf("Stop error: %v", err)
	}
}

func TestApp_StopWhenNotStarted(t *testing.T) {
	app := NewApp(ElementSpec{Type: "window"})
	if err := app.Stop(); err != nil {
		t.Fatalf("Stop error: %v", err)
	}
}

func TestApp_Render(t *testing.T) {
	app := NewApp(ElementSpec{Type: "text", Text: "hello"})
	tree, err := app.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected render tree")
	}
	_ = app.Stop()
}

func TestApp_RenderWhenNotStarted(t *testing.T) {
	app := NewApp(ElementSpec{Type: "text", Text: "hello"})
	// Render calls Start internally if not started
	tree, err := app.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected render tree")
	}
	if tree.Root.Text != "hello" {
		t.Fatalf("text = %q, want hello", tree.Root.Text)
	}
	_ = app.Stop()
}

func TestApp_RenderErrorDuringStart(t *testing.T) {
	mod := &appTestModule{name: "fail", startErr: fmt.Errorf("start failed")}
	app := NewApp(ElementSpec{
		Type:  "module",
		Props: map[string]any{"name": "fail", "moduleInstance": mod},
	})
	tree, err := app.Render(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
	// Render returns nil tree on start error
	if tree != nil {
		t.Fatalf("expected nil tree on start error, got %+v", tree)
	}
}

func TestApp_StopMissingApp(t *testing.T) {
	app := NewApp(ElementSpec{Type: "window"})
	app.started = true
	// app is nil but started is true - should trigger error path
	err := app.Stop()
	if err == nil {
		t.Fatal("expected error for missing app state")
	}
}

func TestCollectRuntimeModules_NilRoot(t *testing.T) {
	modules := collectRuntimeModules(nil)
	if modules != nil {
		t.Fatal("expected nil modules")
	}
}

func TestCollectRuntimeModules_NoModuleProviders(t *testing.T) {
	root := NewNode("root", "window", NewContainerComponent("flex", nil))
	child := NewNode("child", "text", NewTextComponent("hello"))
	root.AddChild(child)
	modules := collectRuntimeModules(root)
	if len(modules) != 0 {
		t.Fatalf("modules = %d, want 0", len(modules))
	}
}

func TestApp_StartWithRegistrar(t *testing.T) {
	mod := &appTestModule{name: "test"}
	reg := &fakeComponentRegistrar{}
	app := NewApp(ElementSpec{
		Type: "window",
		Children: []ElementSpec{{
			Type:  "module",
			Props: map[string]any{"name": "test", "moduleInstance": mod},
		}},
	})
	app.SetComponentRegistrar(reg)
	if err := app.Start(context.Background()); err != nil {
		t.Fatalf("Start error: %v", err)
	}
	defer func() { _ = app.Stop() }()
}

func TestApp_RegisterComponentsFull(t *testing.T) {
	mod := &appTestModule{name: "test"}
	reg := &fakeComponentRegistrar{}
	app := NewApp(ElementSpec{
		Type: "window",
		Children: []ElementSpec{{
			Type:  "input",
			Props: map[string]any{"name": "field1"},
		}, {
			Type:  "module",
			Props: map[string]any{"name": "test", "moduleInstance": mod},
		}},
	})
	app.SetComponentRegistrar(reg)
	if err := app.Start(context.Background()); err != nil {
		t.Fatalf("Start error: %v", err)
	}
	app.RegisterComponents()
	if len(reg.registered) < 1 {
		t.Fatal("expected at least 1 registered component")
	}
	_ = app.Stop()
}

func TestApp_ComponentNodeTree_Nil(t *testing.T) {
	app := NewApp(ElementSpec{})
	node := app.ComponentNodeTree()
	if node != nil {
		t.Error("ComponentNodeTree should return nil for new App")
	}
}
