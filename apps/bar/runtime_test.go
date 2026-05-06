package bar

import (
	"context"
	"testing"

	module "bar/components"
	dsl "toolkit/dsl"
	uicomponent "toolkit/ui/components"
)

func TestBarSetRuntimeWindow_UpdatesModuleHosts(t *testing.T) {
	hostA := NewHost().(*hostImpl)
	hostB := NewHost().(*hostImpl)

	b := &Bar{moduleHosts: map[string]runtimeModuleHost{
		"workspace": hostA,
		"traybar":   hostB,
	}}

	b.SetRuntimeWindow(uintptr(1234), 33)

	if got := hostA.GetWindow(); got != uintptr(1234) {
		t.Fatalf("hostA window = %v, want %v", got, uintptr(1234))
	}
	if got := hostB.GetWindow(); got != uintptr(1234) {
		t.Fatalf("hostB window = %v, want %v", got, uintptr(1234))
	}
	if got := hostA.GetBarHeight(); got != 33 {
		t.Fatalf("hostA barHeight = %d, want %d", got, 33)
	}
	if got := hostB.GetBarHeight(); got != 33 {
		t.Fatalf("hostB barHeight = %d, want %d", got, 33)
	}
}

func TestBarDispatchModuleEvent_ForwardsButtonPress(t *testing.T) {
	m := &mockRuntimeModule{}
	b := &Bar{components: map[string]module.Component{"workspace": m}}

	handled := b.DispatchModuleEvent(context.Background(), "workspace", "2:web")
	if !handled {
		t.Fatal("expected handled=true")
	}
	if m.lastEvent.Type != module.UIEventButtonPress {
		t.Fatalf("event type = %v, want %v", m.lastEvent.Type, module.UIEventButtonPress)
	}
	if m.lastEvent.Payload != "2:web" {
		t.Fatalf("payload = %q, want %q", m.lastEvent.Payload, "2:web")
	}
}

type mockRuntimeModule struct {
	lastEvent module.UIEvent
}

func TestBarSetModuleOffset_ForwardsToTraybar(t *testing.T) {
	m := &mockTrayOffsetModule{}
	b := &Bar{components: map[string]module.Component{"traybar": m}}

	b.SetModuleOffset("traybar", 123)
	if m.lastXOffset != 123 {
		t.Fatalf("lastXOffset=%d, want %d", m.lastXOffset, 123)
	}
}

type mockTrayOffsetModule struct {
	lastXOffset int
}

func (m *mockTrayOffsetModule) Render(context.Context) (*module.RenderTree, error) {
	return &module.RenderTree{Root: &module.Node{Type: module.NodeContainer}}, nil
}
func (m *mockTrayOffsetModule) Start(context.Context, module.ModuleHost) error { return nil }
func (m *mockTrayOffsetModule) Stop() error                                    { return nil }
func (m *mockTrayOffsetModule) HandleEvent(context.Context, module.UIEvent) bool {
	return false
}
func (m *mockTrayOffsetModule) SetXOffset(offset int) { m.lastXOffset = offset }

func (m *mockRuntimeModule) Render(ctx context.Context) (*module.RenderTree, error) {
	_ = ctx
	return &module.RenderTree{Root: &module.Node{Type: module.NodeContainer}}, nil
}

func (m *mockRuntimeModule) Start(ctx context.Context, host module.ModuleHost) error {
	_ = ctx
	_ = host
	return nil
}

func (m *mockRuntimeModule) Stop() error {
	return nil
}

func (m *mockRuntimeModule) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	m.lastEvent = ev
	return true
}

// ── Start / lifecycle tests using mock runtimeApp ──

func TestBarStartWithMockApp(t *testing.T) {
	mockApp := &mockRuntimeApp{}
	b, _ := newBarWithMockApp(mockApp)

	err := b.Start(context.Background())
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	if !mockApp.started {
		t.Error("expected mockApp to be started")
	}
}

func TestBarStartAlreadyStarted(t *testing.T) {
	mockApp := &mockRuntimeApp{}
	b, _ := newBarWithMockApp(mockApp)

	b.mu.Lock()
	b.started = true
	b.mu.Unlock()

	err := b.Start(context.Background())
	if err != nil {
		t.Fatalf("Start() when already started error = %v", err)
	}
}

func TestBarStartAppError(t *testing.T) {
	mockApp := &mockRuntimeApp{startErr: context.DeadlineExceeded}
	b, _ := newBarWithMockApp(mockApp)

	err := b.Start(context.Background())
	if err == nil {
		t.Fatal("expected Start() to return error from app")
	}
}

func TestBarStartHeadless(t *testing.T) {
	mockApp := &mockRuntimeApp{}
	b, _ := newBarWithMockApp(mockApp)

	err := b.StartHeadless()
	if err != nil {
		t.Fatalf("StartHeadless() error = %v", err)
	}
	if !mockApp.started {
		t.Error("expected mockApp to be started")
	}
}

func TestBarRenderWithMockApp(t *testing.T) {
	mockApp := &mockRuntimeApp{}
	b, _ := newBarWithMockApp(mockApp)

	tree, err := b.Render(context.Background())
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if tree == nil {
		t.Fatal("expected non-nil render tree")
	}
}

func TestBarRenderAppError(t *testing.T) {
	mockApp := &mockRuntimeApp{renderErr: context.DeadlineExceeded}
	b, _ := newBarWithMockApp(mockApp)

	tree, err := b.Render(context.Background())
	if err != nil {
		t.Fatalf("Render() error = %v (expected graceful fallback)", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected fallback render tree on error")
	}
}

func TestBarRunDebugRender(t *testing.T) {
	mockApp := &mockRuntimeApp{}
	b, _ := newBarWithMockApp(mockApp)

	err := b.RunDebugRender(context.Background())
	if err != nil {
		t.Fatalf("RunDebugRender() error = %v", err)
	}
}

func TestBarRunDebugRenderWithRenderError(t *testing.T) {
	// Render swallows errors from app.Render and returns a fallback tree.
	// RunDebugRender should print module_count=0 for the fallback (nil) root.
	mockApp := &mockRuntimeApp{renderErr: context.DeadlineExceeded}
	b, _ := newBarWithMockApp(mockApp)

	err := b.RunDebugRender(context.Background())
	if err != nil {
		t.Fatalf("RunDebugRender() error = %v (render always returns non-nil tree)", err)
	}
}

func TestBarRunDebugRenderNilTree(t *testing.T) {
	mockApp := &mockRuntimeApp{}
	mockApp.renderTree = &uicomponent.RenderTree{Root: nil}
	b, _ := newBarWithMockApp(mockApp)

	err := b.RunDebugRender(context.Background())
	if err != nil {
		t.Fatalf("RunDebugRender() error = %v", err)
	}
}

func TestBarRuntimeRoot_NoMonitor(t *testing.T) {
	mockApp := &mockRuntimeApp{}
	b, _ := newBarWithMockApp(mockApp)

	root := b.RuntimeRoot()
	if root.Type != "window" {
		t.Errorf("expected window type, got %s", root.Type)
	}
}

func TestBarRuntimeRoot_WithMonitor(t *testing.T) {
	SetMonitorInfos([]MonitorInfo{
		{ID: "DP-1", Primary: true, Width: 1920, Height: 1080},
	})

	mockApp := &mockRuntimeApp{}
	b, _ := newBarWithMonitorMockApp("DP-1", mockApp)

	root := b.RuntimeRoot()
	if root.Type != "window" {
		t.Errorf("expected window type, got %s", root.Type)
	}
	if root.Props["monitorID"] != "DP-1" {
		t.Errorf("expected monitorID DP-1, got %v", root.Props["monitorID"])
	}
}

func TestBarFluxStore(t *testing.T) {
	mockApp := &mockRuntimeApp{}
	b, _ := newBarWithMockApp(mockApp)

	store := b.FluxStore()
	if store == nil {
		t.Fatal("expected non-nil flux store")
	}
}

func TestBarRegisterComponents(t *testing.T) {
	mockApp := &mockRuntimeApp{}
	b, _ := newBarWithMockApp(mockApp)

	b.RegisterComponents(nil)
	if mockApp.registered {
		t.Error("expected registered to be false with nil registrar")
	}

	b.RegisterComponents(&mockComponentRegistrar{})
	if !mockApp.registered {
		t.Error("expected registered to be true")
	}

	if mockApp.registrar == nil {
		t.Error("expected registrar to be set on app")
	}
}

func TestBarRegisterComponentsNilApp(t *testing.T) {
	b := &Bar{app: nil}
	b.RegisterComponents(&mockComponentRegistrar{})
	// Should not panic
}

func TestBarCreateModuleHost_NilHosts(t *testing.T) {
	mockApp := &mockRuntimeApp{}
	b, _ := newBarWithMockApp(mockApp)
	b.moduleHosts = nil

	host := b.createModuleHost("test")
	if host == nil {
		t.Fatal("expected non-nil host")
	}

	b.mu.RLock()
	restored := b.moduleHosts != nil
	b.mu.RUnlock()
	if !restored {
		t.Error("expected moduleHosts to be re-initialized")
	}
}

func TestBarGetModule_NilComponents(t *testing.T) {
	b := &Bar{components: nil}
	mod := b.getModule("anything")
	if mod != nil {
		t.Error("expected nil module with nil components")
	}
}

func TestNewForMonitor(t *testing.T) {
	SetMonitorInfos([]MonitorInfo{
		{ID: "DP-1", Primary: true, Width: 1920, Height: 1080},
	})

	b := NewForMonitor("DP-1", nil, false, false)
	if b == nil {
		t.Fatal("NewForMonitor() returned nil")
	}
	if b.monitorID != "DP-1" {
		t.Errorf("expected monitorID DP-1, got %s", b.monitorID)
	}
}

func TestNewForMonitorWithDeps(t *testing.T) {
	SetMonitorInfos([]MonitorInfo{
		{ID: "DP-1", Primary: true, Width: 1920, Height: 1080},
	})

	mockApp := &mockRuntimeApp{}
	b := NewForMonitorWithDeps("DP-1", nil, false, false, func(root dsl.Element) runtimeApp {
		return mockApp
	})
	if b == nil {
		t.Fatal("NewForMonitorWithDeps() returned nil")
	}
	if b.monitorID != "DP-1" {
		t.Errorf("expected monitorID DP-1, got %s", b.monitorID)
	}
}

func TestNewForMonitorWithDepsNilConfig(t *testing.T) {
	SetMonitorInfos([]MonitorInfo{
		{ID: "DP-1", Primary: true, Width: 1920},
	})

	b := NewForMonitorWithDeps("DP-1", nil, false, false, nil)
	if b == nil {
		t.Fatal("NewForMonitorWithDeps() with nil config returned nil")
	}
	if b.config == nil {
		t.Fatal("expected config to be initialized")
	}
}

func TestGetMonitorInfo_Found(t *testing.T) {
	SetMonitorInfos([]MonitorInfo{
		{ID: "DP-1", Primary: true, Width: 1920},
		{ID: "HDMI-1", Primary: false, Width: 2560, X: 1920},
	})

	m := getMonitorInfo("HDMI-1")
	if m == nil {
		t.Fatal("expected monitor info")
	}
	if m.ID != "HDMI-1" {
		t.Errorf("expected HDMI-1, got %s", m.ID)
	}
}

func TestGetMonitorInfo_NotFound(t *testing.T) {
	SetMonitorInfos([]MonitorInfo{
		{ID: "DP-1", Primary: true, Width: 1920},
	})

	m := getMonitorInfo("NoSuchMonitor")
	if m != nil {
		t.Error("expected nil for unknown monitor")
	}
}

func TestConfigureComponentsForMonitor_NilMonitor(t *testing.T) {
	// Should not panic with nil monitor
	configureComponentsForMonitor(map[string]module.Component{}, nil)
}

func TestNewWithDepsNilFactory(t *testing.T) {
	b := NewWithDeps(nil, false, false, nil)
	if b == nil {
		t.Fatal("expected non-nil Bar when factory is nil")
	}
	if b.app == nil {
		t.Fatal("expected app to be set with default factory")
	}
}

func TestNewWithDepsNilConfig(t *testing.T) {
	mockApp := &mockRuntimeApp{}
	b := NewWithDeps(nil, false, false, func(root dsl.Element) runtimeApp {
		return mockApp
	})
	if b == nil {
		t.Fatal("expected non-nil Bar")
	}
	if b.config == nil {
		t.Fatal("expected config to be initialized")
	}
}

// ── Helpers for constructing Bar with mock app ──

func newBarWithMockApp(mockApp *mockRuntimeApp) (*Bar, func(dsl.Element) runtimeApp) {
	factory := func(root dsl.Element) runtimeApp {
		return mockApp
	}
	b := NewWithDeps(nil, false, false, factory)
	return b, factory
}

func newBarWithMonitorMockApp(monitorID string, mockApp *mockRuntimeApp) (*Bar, func(dsl.Element) runtimeApp) {
	factory := func(root dsl.Element) runtimeApp {
		return mockApp
	}
	b := NewForMonitorWithDeps(monitorID, nil, false, false, factory)
	return b, factory
}

type mockComponentRegistrar struct{}

func (m *mockComponentRegistrar) Register(id string, comp uicomponent.StateComponent) {}
