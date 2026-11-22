package searchtower

import (
	"context"
	"errors"
	"testing"

	"search_tower/tabs"
	dsl "toolkit/dsl"
	uicomponent "toolkit/ui/components"
)

func TestRuntimeEscapeRequestsShutdown(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rt := NewRuntimeWithCloseHandler(DefaultConfig(), nil, nil, cancel)
	handler, ok := rt.RuntimeRoot().GetProp("onKeyPress").(func(*dsl.KeyEvent))
	if !ok {
		t.Fatal("missing launcher key handler")
	}
	handler(&dsl.KeyEvent{KeySym: 'a'})
	if ctx.Err() != nil {
		t.Fatal("ordinary typing must not close the launcher")
	}
	handler(&dsl.KeyEvent{KeySym: uicomponent.KeySymEscape})
	if ctx.Err() != context.Canceled {
		t.Fatal("Escape must cancel the launcher context")
	}
}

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
	if focused := rt.FluxStore().GetState().Data["focused"]; focused != "search-query" {
		t.Fatalf("initial focus = %v, want search-query", focused)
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
	if !errors.Is(err, expectedErr) {
		t.Fatalf("Start error = %v, want errors.Is(err, expectedErr)", err)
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
	if !errors.Is(err, expectedErr) {
		t.Fatalf("Stop error = %v, want errors.Is(err, expectedErr)", err)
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
	if !errors.Is(err, expectedErr) {
		t.Fatalf("Render error = %v, want errors.Is(err, expectedErr)", err)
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
	tests := []struct {
		name   string
		input  any
		wantN  int
		wantOK bool
	}{
		{name: "int positive", input: 42, wantN: 42, wantOK: true},
		{name: "int32 positive", input: int32(10), wantN: 10, wantOK: true},
		{name: "int64 positive", input: int64(99), wantN: 99, wantOK: true},
		{name: "float64 positive", input: float64(3.14), wantN: 3, wantOK: true},
		{name: "int zero", input: 0, wantN: 0, wantOK: false},
		{name: "int negative", input: -5, wantN: 0, wantOK: false},
		{name: "string unsupported", input: "hello", wantN: 0, wantOK: false},
		{name: "nil", input: nil, wantN: 0, wantOK: false},
		{name: "bool unsupported", input: true, wantN: 0, wantOK: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n, ok := positiveIntProp(tt.input)
			if ok != tt.wantOK || n != tt.wantN {
				t.Fatalf("positiveIntProp(%v) = (%d, %v), want (%d, %v)", tt.input, n, ok, tt.wantN, tt.wantOK)
			}
		})
	}
}

func TestRuntime_NewRuntimeWithDeps_NilFactoryUsesDefault(t *testing.T) {
	// A nil factory should fall back to the default app factory.
	// We verify that the runtime is still created successfully.
	rt := NewRuntimeWithDeps(DefaultConfig(), nil, nil, nil)
	if rt == nil {
		t.Fatal("expected non-nil runtime with nil factory")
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
		"desktop": &fakeSource{items: []tabs.TabItem{{ID: "firefox", Label: "Firefox", Exec: "firefox"}}},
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
	if w != 640 || h != 480 || !center {
		t.Fatalf("geometry = (%d,%d,%v), want (640,480,true)", w, h, center)
	}

	emptyTree := &uicomponent.RenderTree{Root: &uicomponent.RenderNode{Type: uicomponent.RenderNodeContainer, Children: []*uicomponent.RenderNode{{Type: uicomponent.RenderNodeText}, {Type: uicomponent.RenderNodeText}}}}
	w, h, center = rt.RuntimeWindowGeometry(emptyTree)
	if w != 640 || h != 480 || !center {
		t.Fatalf("empty geometry = (%d,%d,%v), want (640,480,true)", w, h, center)
	}
}
