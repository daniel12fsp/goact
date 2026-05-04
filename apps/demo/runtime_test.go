package demo

import (
	"context"
	"testing"

	dsl "ui_toolkit/dsl"
	uicomponent "ui_toolkit/ui/components"
)

type testRuntimeApp struct {
	setRegistrarCalls int
	registerCalls     int
}

func (a *testRuntimeApp) Start(context.Context) error { return nil }
func (a *testRuntimeApp) Stop() error                 { return nil }
func (a *testRuntimeApp) Render(context.Context) (*uicomponent.RenderTree, error) {
	return nil, nil
}
func (a *testRuntimeApp) SetComponentRegistrar(uicomponent.ComponentRegistrar) {
	a.setRegistrarCalls++
}
func (a *testRuntimeApp) RegisterComponents() { a.registerCalls++ }

type testRegistrar struct {
	comps map[string]uicomponent.StateComponent
}

func newTestRegistrar() *testRegistrar {
	return &testRegistrar{comps: make(map[string]uicomponent.StateComponent)}
}

func (r *testRegistrar) Register(id string, comp uicomponent.StateComponent) {
	r.comps[id] = comp
}

func TestRuntimeRegisterComponentsRegistersDemoInputBeforeStart(t *testing.T) {
	t.Parallel()

	app := &testRuntimeApp{}
	r := NewRuntimeWithDeps(nil, func(root dsl.Element) runtimeApp {
		return app
	})
	registrar := newTestRegistrar()

	r.RegisterComponents(registrar)

	if _, ok := registrar.comps["demo-input"]; !ok {
		t.Fatalf("expected demo-input to be registered")
	}
	if app.setRegistrarCalls != 1 {
		t.Fatalf("expected SetComponentRegistrar to be called once, got %d", app.setRegistrarCalls)
	}
	if app.registerCalls != 1 {
		t.Fatalf("expected RegisterComponents to be called once, got %d", app.registerCalls)
	}
}

func TestRuntimeRegisterComponentsIsSafeOnRepeatedCalls(t *testing.T) {
	t.Parallel()

	r := NewRuntime(nil)
	registrar := newTestRegistrar()

	r.RegisterComponents(registrar)
	firstCount := len(registrar.comps)
	r.RegisterComponents(registrar)

	if firstCount == 0 {
		t.Fatalf("expected components to be registered")
	}
	if len(registrar.comps) != firstCount {
		t.Fatalf("expected repeated registration to be idempotent, first=%d second=%d", firstCount, len(registrar.comps))
	}
	if _, ok := registrar.comps["demo-input"]; !ok {
		t.Fatalf("expected demo-input to remain registered")
	}
}

func TestRuntimeRegisterComponentsNoopForNilRegistrarAndNilApp(t *testing.T) {
	t.Parallel()

	r := &Runtime{root: RenderRoot(nil)}
	r.RegisterComponents(nil)

	registrar := newTestRegistrar()
	r.RegisterComponents(registrar)

	if len(registrar.comps) == 0 {
		t.Fatalf("expected tree-based registration to work with nil app")
	}
	if _, ok := registrar.comps["demo-input"]; !ok {
		t.Fatalf("expected demo-input to be registered with nil app")
	}
}
