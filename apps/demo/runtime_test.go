package demo

import (
	"context"
	"errors"
	"testing"

	dsl "toolkit/dsl"
	"toolkit/flux"
	uicomponent "toolkit/ui/components"
)

func testStore() *flux.Store {
	return flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.ComponentStateReducer, flux.FocusReducer)))
}

type testRuntimeApp struct {
	setRegistrarCalls int
	registerCalls     int
	startErr          error
	stopErr           error
	renderTree        *uicomponent.RenderTree
	renderErr         error
}

func (a *testRuntimeApp) Start(_ context.Context) error { return a.startErr }
func (a *testRuntimeApp) Stop() error                   { return a.stopErr }
func (a *testRuntimeApp) Render(_ context.Context) (*uicomponent.RenderTree, error) {
	return a.renderTree, a.renderErr
}
func (a *testRuntimeApp) SetComponentRegistrar(uicomponent.ComponentRegistrar) {
	a.setRegistrarCalls++
}
func (a *testRuntimeApp) RegisterComponents()                  { a.registerCalls++ }
func (a *testRuntimeApp) ComponentNodeTree() *uicomponent.Node { return nil }

type testRegistrar struct {
	comps map[string]uicomponent.StateComponent
}

func newTestRegistrar() *testRegistrar {
	return &testRegistrar{comps: make(map[string]uicomponent.StateComponent)}
}

func (r *testRegistrar) Register(id string, comp uicomponent.StateComponent) {
	r.comps[id] = comp
}

func TestRuntimeRegisterComponentsUsesAppRegistrationWhenAppPresent(t *testing.T) {
	t.Parallel()

	app := &testRuntimeApp{}
	r := NewRuntimeWithDeps(nil, func(root dsl.Element) runtimeApp {
		return app
	})
	registrar := newTestRegistrar()

	r.RegisterComponents(registrar)

	if app.setRegistrarCalls != 1 {
		t.Fatalf("expected SetComponentRegistrar to be called once, got %d", app.setRegistrarCalls)
	}
	if app.registerCalls != 1 {
		t.Fatalf("expected RegisterComponents to be called once, got %d", app.registerCalls)
	}
}

func TestRuntimeRegisterComponentsIsSafeOnRepeatedCalls(t *testing.T) {
	t.Parallel()

	app := &testRuntimeApp{}
	r := NewRuntimeWithDeps(nil, func(root dsl.Element) runtimeApp {
		return app
	})
	registrar := newTestRegistrar()

	r.RegisterComponents(registrar)
	r.RegisterComponents(registrar)

	if app.setRegistrarCalls != 2 {
		t.Fatalf("expected SetComponentRegistrar to be called twice, got %d", app.setRegistrarCalls)
	}
	if app.registerCalls != 2 {
		t.Fatalf("expected RegisterComponents to be called twice, got %d", app.registerCalls)
	}
}

func TestRuntimeRegisterComponentsNoopForNilRegistrarAndNilApp(t *testing.T) {
	t.Parallel()

	r := NewRuntimeWithDeps(nil, func(dsl.Element) runtimeApp { return nil })
	r.RegisterComponents(nil)

	registrar := newTestRegistrar()
	r.RegisterComponents(registrar)

	if len(registrar.comps) == 0 {
		t.Fatalf("expected tree-based registration to work with nil app")
	}
	if _, ok := registrar.comps["demo-city-input"]; !ok {
		t.Fatalf("expected demo-city-input to be registered with nil app")
	}
}

func TestRenderRootWindowEscapeHandlerCalled(t *testing.T) {
	t.Parallel()

	called := false
	onClose := func() { called = true }

	root := RenderRoot(onClose, testStore())

	if root.Type != "window" {
		t.Fatalf("expected window, got %s", root.Type)
	}

	onKeyPress, ok := root.GetProp("onKeyPress").(func(*dsl.KeyEvent))
	if !ok {
		t.Fatalf("expected onKeyPress func, got %T", root.GetProp("onKeyPress"))
	}

	ev := &dsl.KeyEvent{KeySym: dsl.KeySymEscape}
	onKeyPress(ev)
	if !called {
		t.Fatalf("expected onClose to be called on Escape")
	}
}

func TestRenderRootWindowEscapeHandlerNilOnClose(t *testing.T) {
	t.Parallel()

	root := RenderRoot(nil, testStore())

	onKeyPress, ok := root.GetProp("onKeyPress").(func(*dsl.KeyEvent))
	if !ok {
		t.Fatalf("expected onKeyPress func, got %T", root.GetProp("onKeyPress"))
	}

	// Trigger Escape with nil onClose - should not panic
	ev := &dsl.KeyEvent{KeySym: dsl.KeySymEscape}
	onKeyPress(ev)
}

func TestRuntimeStartWithNilApp_ReturnsNil(t *testing.T) {
	t.Parallel()

	r := NewRuntimeWithDeps(nil, func(dsl.Element) runtimeApp { return nil })
	err := r.Start(context.Background())

	if err != nil {
		t.Fatalf("expected nil error for nil app, got %v", err)
	}
}

func TestRuntimeStartWithApp_ReturnsAppError(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("start failed")
	app := &testRuntimeApp{startErr: wantErr}
	r := NewRuntimeWithDeps(nil, func(root dsl.Element) runtimeApp {
		return app
	})
	err := r.Start(context.Background())

	if !errors.Is(err, wantErr) {
		t.Fatalf("expected errors.Is(err, wantErr); err=%v", err)
	}
}

func TestRuntimeStopWithNilApp_ReturnsNil(t *testing.T) {
	t.Parallel()

	r := NewRuntimeWithDeps(nil, func(dsl.Element) runtimeApp { return nil })
	err := r.Stop()

	if err != nil {
		t.Fatalf("expected nil error for nil app, got %v", err)
	}
}

func TestRuntimeStopWithApp_ReturnsAppError(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("stop failed")
	app := &testRuntimeApp{stopErr: wantErr}
	r := NewRuntimeWithDeps(nil, func(root dsl.Element) runtimeApp {
		return app
	})
	err := r.Stop()

	if !errors.Is(err, wantErr) {
		t.Fatalf("expected errors.Is(err, wantErr); err=%v", err)
	}
}

func TestRuntimeRenderWithNilApp_ReturnsEmptyTree(t *testing.T) {
	t.Parallel()

	r := NewRuntimeWithDeps(nil, func(dsl.Element) runtimeApp { return nil })
	tree, err := r.Render(context.Background())

	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatalf("expected non-nil tree with root")
	}
	if tree.Root.Type != uicomponent.RenderNodeContainer {
		t.Fatalf("expected container root type, got %v", tree.Root.Type)
	}
}

func TestRuntimeRenderWithApp_ReturnsAppTree(t *testing.T) {
	t.Parallel()

	wantTree := &uicomponent.RenderTree{Root: &uicomponent.RenderNode{Type: uicomponent.RenderNodeContainer}}
	app := &testRuntimeApp{renderTree: wantTree}
	r := NewRuntimeWithDeps(nil, func(root dsl.Element) runtimeApp {
		return app
	})
	tree, err := r.Render(context.Background())

	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatalf("expected non-nil tree")
	}
}

func TestRuntimeRuntimeRoot_ReturnsRootElement(t *testing.T) {
	t.Parallel()

	r := NewRuntime(nil)
	got := r.RuntimeRoot()

	if got.Type != "window" {
		t.Fatalf("expected window type, got %v", got.Type)
	}
}

func TestRuntimeFluxStore_ReturnsStore(t *testing.T) {
	t.Parallel()

	r := NewRuntime(nil)
	store := r.FluxStore()

	if store == nil {
		t.Fatalf("expected non-nil store")
	}
}

func TestRuntimeWindowGeometry_ReturnsExpectedValues(t *testing.T) {
	t.Parallel()

	r := NewRuntime(nil)
	w, h, fullscreen := r.RuntimeWindowGeometry(nil)

	if w != 1920 {
		t.Fatalf("expected width 1920, got %d", w)
	}
	if h != 1080 {
		t.Fatalf("expected height 1080, got %d", h)
	}
	if fullscreen != false {
		t.Fatalf("expected fullscreen false, got %v", fullscreen)
	}
}

func TestRuntimeRegisterComponentsNoopForNilRegistrar(t *testing.T) {
	t.Parallel()

	r := NewRuntime(nil)
	r.RegisterComponents(nil)
}
