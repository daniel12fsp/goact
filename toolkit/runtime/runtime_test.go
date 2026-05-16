package runtime

import (
	"context"
	"errors"
	"testing"

	dsl "toolkit/dsl"
	"toolkit/ui/components"
)

type fakeApp struct {
	setRegistrarCalls int
	registerCalls     int
	startErr          error
	stopErr           error
	renderTree        *components.RenderTree
	renderErr         error
}

func (a *fakeApp) Start(context.Context) error { return a.startErr }
func (a *fakeApp) Stop() error                 { return a.stopErr }
func (a *fakeApp) Render(context.Context) (*components.RenderTree, error) {
	return a.renderTree, a.renderErr
}
func (a *fakeApp) SetComponentRegistrar(components.ComponentRegistrar) { a.setRegistrarCalls++ }
func (a *fakeApp) RegisterComponents()                                 { a.registerCalls++ }

type fakeRegistrar struct {
	ids []string
}

func (r *fakeRegistrar) Register(id string, _ components.StateComponent) {
	r.ids = append(r.ids, id)
}

func TestCore_RenderNilCoreReturnsEmptyTree(t *testing.T) {
	var c *Core
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error = %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatalf("expected non-nil tree")
	}
	if tree.Root.Type != components.RenderNodeContainer {
		t.Fatalf("root type = %v, want container", tree.Root.Type)
	}
}

func TestCore_RenderNilAppReturnsEmptyTree(t *testing.T) {
	c := NewCore(dsl.Window(nil), Options{Factory: func(dsl.Element) App { return nil }})
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error = %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatalf("expected non-nil tree")
	}
}

func TestCore_StartStopNilAppNoop(t *testing.T) {
	c := NewCore(dsl.Window(nil), Options{Factory: func(dsl.Element) App { return nil }})
	if err := c.Start(context.Background()); err != nil {
		t.Fatalf("Start error = %v", err)
	}
	if err := c.Stop(); err != nil {
		t.Fatalf("Stop error = %v", err)
	}
}

func TestCore_StartWrapsError(t *testing.T) {
	want := errors.New("start")
	c := NewCore(dsl.Window(nil), Options{Factory: func(dsl.Element) App { return &fakeApp{startErr: want} }})
	err := c.Start(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, want) {
		t.Fatalf("expected errors.Is(err, want) true; err=%v", err)
	}
}

func TestCore_StopWrapsError(t *testing.T) {
	want := errors.New("stop")
	c := NewCore(dsl.Window(nil), Options{Factory: func(dsl.Element) App { return &fakeApp{stopErr: want} }})
	err := c.Stop()
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, want) {
		t.Fatalf("expected errors.Is(err, want) true; err=%v", err)
	}
}

func TestCore_RegisterComponentsUsesAppWhenPresent(t *testing.T) {
	app := &fakeApp{}
	c := NewCore(dsl.Window(nil), Options{Factory: func(dsl.Element) App { return app }})
	reg := &fakeRegistrar{}
	c.RegisterComponents(reg)
	if app.setRegistrarCalls != 1 {
		t.Fatalf("SetComponentRegistrar calls = %d, want 1", app.setRegistrarCalls)
	}
	if app.registerCalls != 1 {
		t.Fatalf("RegisterComponents calls = %d, want 1", app.registerCalls)
	}
}

func TestCore_RegisterComponentsFallbackBuildsTree(t *testing.T) {
	root := dsl.Window(nil,
		dsl.Input(map[string]any{"name": "core-input"}),
	)
	c := NewCore(root, Options{Factory: func(dsl.Element) App { return nil }})
	reg := &fakeRegistrar{}
	c.RegisterComponents(reg)
	found := false
	for _, id := range reg.ids {
		if id == "core-input" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected core-input to be registered, got %v", reg.ids)
	}
}
