package searchtower

import (
	"context"
	"errors"
	"testing"

	"search_tower/tabs"
	dsl "toolkit/dsl"
	uicomponent "toolkit/ui/components"
)

// mockApp implements runtimeApp for testing.
type mockApp struct {
	startCalled             bool
	startErr                error
	stopCalled              bool
	stopErr                 error
	renderCalled            bool
	renderTree              *uicomponent.RenderTree
	renderErr               error
	registrar               uicomponent.ComponentRegistrar
	registerComponentsCount int
}

func (m *mockApp) Start(ctx context.Context) error {
	m.startCalled = true
	return m.startErr
}

func (m *mockApp) Stop() error {
	m.stopCalled = true
	return m.stopErr
}

func (m *mockApp) Render(ctx context.Context) (*uicomponent.RenderTree, error) {
	m.renderCalled = true
	return m.renderTree, m.renderErr
}

func (m *mockApp) SetComponentRegistrar(r uicomponent.ComponentRegistrar) {
	m.registrar = r
}

func (m *mockApp) RegisterComponents() {
	m.registerComponentsCount++
}

// mockRegistrar implements ComponentRegistrar for testing.
type mockRegistrar struct {
	registered map[string]uicomponent.StateComponent
}

func (r *mockRegistrar) Register(id string, comp uicomponent.StateComponent) {
	if r.registered == nil {
		r.registered = make(map[string]uicomponent.StateComponent)
	}
	r.registered[id] = comp
}

func TestRuntime_RenderAndRoot(t *testing.T) {
	rt := NewRuntime(DefaultConfig(), nil, nil)
	if rt == nil {
		t.Fatal("expected runtime")
	}
	if rt.Controller() == nil {
		t.Fatal("expected runtime controller")
	}

	root := rt.RuntimeRoot()
	if root.Type != "window" {
		t.Fatalf("root type = %q, want window", root.Type)
	}

	if err := rt.Start(context.Background()); err != nil {
		t.Fatalf("start error: %v", err)
	}
	defer func() {
		if err := rt.Stop(); err != nil {
			t.Logf("stop error: %v", err)
		}
	}()

	tree, err := rt.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil render tree")
	}
}

func TestRuntime_FluxStore_ReturnsStore(t *testing.T) {
	rt := NewRuntime(DefaultConfig(), nil, nil)
	store := rt.FluxStore()
	if store == nil {
		t.Fatal("expected non-nil flux store")
	}
}

func TestRuntime_RegisterComponents_NilRegistrar(t *testing.T) {
	rt := NewRuntime(DefaultConfig(), nil, nil)
	// Must not panic with nil registrar
	rt.RegisterComponents(nil)
}

func TestRuntime_RegisterComponents_WithRegistrar(t *testing.T) {
	mock := &mockApp{renderTree: &uicomponent.RenderTree{Root: &uicomponent.RenderNode{Type: uicomponent.RenderNodeContainer}}}
	rt := NewRuntimeWithDeps(DefaultConfig(), nil, nil, func(root dsl.Element) runtimeApp {
		return mock
	})

	reg := &mockRegistrar{}
	rt.RegisterComponents(reg)
	if mock.registrar != reg {
		t.Fatal("expected registrar to be set on mock app")
	}
}

func TestRuntime_Start_NilApp(t *testing.T) {
	rt := NewRuntimeWithDeps(DefaultConfig(), nil, nil, func(root dsl.Element) runtimeApp {
		return nil
	})
	// Start with nil app should return nil (no-op)
	err := rt.Start(context.Background())
	if err != nil {
		t.Fatalf("Start with nil app should return nil, got: %v", err)
	}
}

func TestRuntime_Start_AppError(t *testing.T) {
	expectedErr := errors.New("start failure")
	mock := &mockApp{startErr: expectedErr}
	rt := NewRuntimeWithDeps(DefaultConfig(), nil, nil, func(root dsl.Element) runtimeApp {
		return mock
	})

	err := rt.Start(context.Background())
	if err != expectedErr {
		t.Fatalf("Start error = %v, want %v", err, expectedErr)
	}
}

func TestRuntime_Stop_NilApp(t *testing.T) {
	rt := NewRuntimeWithDeps(DefaultConfig(), nil, nil, func(root dsl.Element) runtimeApp {
		return nil
	})
	// Stop with nil app should return nil (no-op)
	err := rt.Stop()
	if err != nil {
		t.Fatalf("Stop with nil app should return nil, got: %v", err)
	}
}

func TestRuntime_Stop_AppError(t *testing.T) {
	expectedErr := errors.New("stop failure")
	mock := &mockApp{stopErr: expectedErr}
	rt := NewRuntimeWithDeps(DefaultConfig(), nil, nil, func(root dsl.Element) runtimeApp {
		return mock
	})

	err := rt.Stop()
	if err != expectedErr {
		t.Fatalf("Stop error = %v, want %v", err, expectedErr)
	}
}

func TestRuntime_Render_NilApp(t *testing.T) {
	rt := NewRuntimeWithDeps(DefaultConfig(), nil, nil, func(root dsl.Element) runtimeApp {
		return nil
	})
	tree, err := rt.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil render tree for nil app")
	}
	if tree.Root.Type != uicomponent.RenderNodeContainer {
		t.Fatalf("root type = %v, want RenderNodeContainer", tree.Root.Type)
	}
}

func TestRuntime_Render_AppError(t *testing.T) {
	expectedErr := errors.New("render failure")
	mock := &mockApp{renderErr: expectedErr}
	rt := NewRuntimeWithDeps(DefaultConfig(), nil, nil, func(root dsl.Element) runtimeApp {
		return mock
	})

	_, err := rt.Render(context.Background())
	if err != expectedErr {
		t.Fatalf("Render error = %v, want %v", err, expectedErr)
	}
}

func TestRuntime_RootIntProp_NilProps(t *testing.T) {
	root := dsl.Element{Props: nil}
	got := rootIntProp(root, "width", 100)
	if got != 100 {
		t.Fatalf("rootIntProp with nil props = %d, want 100", got)
	}
}

func TestRuntime_RootIntProp_MissingKey(t *testing.T) {
	root := dsl.Element{Props: map[string]any{}}
	got := rootIntProp(root, "width", 200)
	if got != 200 {
		t.Fatalf("rootIntProp with missing key = %d, want 200", got)
	}
}

func TestRuntime_RootIntProp_NonPositiveValue(t *testing.T) {
	root := dsl.Element{Props: map[string]any{"width": 0}}
	got := rootIntProp(root, "width", 300)
	if got != 300 {
		t.Fatalf("rootIntProp with zero value = %d, want 300", got)
	}
}

func TestRuntime_PositiveIntProp_Types(t *testing.T) {
	// int
	n, ok := positiveIntProp(42)
	if !ok || n != 42 {
		t.Fatalf("positiveIntProp(int 42) = (%d, %v), want (42, true)", n, ok)
	}

	// int32
	n, ok = positiveIntProp(int32(10))
	if !ok || n != 10 {
		t.Fatalf("positiveIntProp(int32 10) = (%d, %v), want (10, true)", n, ok)
	}

	// int64
	n, ok = positiveIntProp(int64(99))
	if !ok || n != 99 {
		t.Fatalf("positiveIntProp(int64 99) = (%d, %v), want (99, true)", n, ok)
	}

	// float64
	n, ok = positiveIntProp(float64(3.14))
	if !ok || n != 3 {
		t.Fatalf("positiveIntProp(float64 3.14) = (%d, %v), want (3, true)", n, ok)
	}

	// zero int
	n, ok = positiveIntProp(0)
	if ok || n != 0 {
		t.Fatalf("positiveIntProp(0) = (%d, %v), want (0, false)", n, ok)
	}

	// negative int
	n, ok = positiveIntProp(-5)
	if ok || n != 0 {
		t.Fatalf("positiveIntProp(-5) = (%d, %v), want (0, false)", n, ok)
	}

	// string (unsupported type)
	n, ok = positiveIntProp("hello")
	if ok || n != 0 {
		t.Fatalf("positiveIntProp(\"hello\") = (%d, %v), want (0, false)", n, ok)
	}

	// nil
	n, ok = positiveIntProp(nil)
	if ok || n != 0 {
		t.Fatalf("positiveIntProp(nil) = (%d, %v), want (0, false)", n, ok)
	}

	// bool (unsupported type)
	n, ok = positiveIntProp(true)
	if ok || n != 0 {
		t.Fatalf("positiveIntProp(true) = (%d, %v), want (0, false)", n, ok)
	}
}

func TestRuntime_NewRuntimeWithDeps_NilFactoryUsesDefault(t *testing.T) {
	// A nil factory should fall back to the default app factory.
	// We verify that the runtime is still created successfully.
	rt := NewRuntimeWithDeps(DefaultConfig(), nil, nil, nil)
	if rt == nil {
		t.Fatal("expected non-nil runtime with nil factory")
	}
	if rt.app == nil {
		t.Fatal("expected default app factory to be used when nil factory provided")
	}
	// The default factory creates a real app, so Start should work.
	if err := rt.Start(context.Background()); err != nil {
		t.Fatalf("start error: %v", err)
	}
	defer func() {
		if err := rt.Stop(); err != nil {
			t.Logf("stop error: %v", err)
		}
	}()
}

func TestRuntime_WindowGeometry(t *testing.T) {
	rt := NewRuntime(DefaultConfig(), nil, map[string]tabs.TabSource{
		"drun": &fakeSource{items: []tabs.TabItem{{ID: "firefox", Label: "Firefox", Exec: "firefox"}}},
	})
	if err := rt.Start(context.Background()); err != nil {
		t.Fatalf("start error: %v", err)
	}
	defer func() {
		if err := rt.Stop(); err != nil {
			t.Logf("stop error: %v", err)
		}
	}()

	tree, err := rt.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	w, h, center := rt.RuntimeWindowGeometry(tree)
	if w != 100 || h != 800 || !center {
		t.Fatalf("geometry = (%d,%d,%v), want (100,800,true)", w, h, center)
	}

	emptyTree := &uicomponent.RenderTree{Root: &uicomponent.RenderNode{Type: uicomponent.RenderNodeContainer, Children: []*uicomponent.RenderNode{{Type: uicomponent.RenderNodeText}, {Type: uicomponent.RenderNodeText}}}}
	w, h, center = rt.RuntimeWindowGeometry(emptyTree)
	if w != 100 || h != 800 || !center {
		t.Fatalf("empty geometry = (%d,%d,%v), want (100,800,true)", w, h, center)
	}
}
