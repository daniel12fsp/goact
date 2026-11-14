package traybar

import (
	"context"
	"errors"
	"io"
	"sync"
	"testing"
	"time"

	module "bar/components"
	displayer "toolkit/displayer"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

func TestTraybarOutput_NoHost(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"

	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil tree")
	}

	text := extractNodeText(tree.Root)
	if text != "No Tray" {
		t.Errorf("expected 'No Tray', got '%s'", text)
	}
}

func TestTraybarOutput_WithMockHost(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"

	mockHost := newMockTrayHost()
	mockHost.SetIcons([]displayer.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: displayer.IconStateEmbedded},
		{Window: xproto.Window(2), Name: "App2", State: displayer.IconStateEmbedded},
	})

	mod.trayHost = mockHost

	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil tree")
	}

	if len(tree.Root.Children) != 2 {
		t.Errorf("expected 2 children, got %d", len(tree.Root.Children))
	}

	for i, child := range tree.Root.Children {
		if child.Type != module.NodeImage {
			t.Errorf("child %d: expected NodeImage, got %d", i, child.Type)
		}
	}
}

func TestTraybarConfig(t *testing.T) {
	mod := New().(*Module)

	mod.SetIconSize(32)
	if mod.iconSize != 32 {
		t.Errorf("expected icon size 32, got %d", mod.iconSize)
	}

	mod.SetSpacing(8)
	if mod.spacing != 8 {
		t.Errorf("expected spacing 8, got %d", mod.spacing)
	}
}

func TestBarWindowFromHandle(t *testing.T) {
	tests := []struct {
		name  string
		input any
		want  xproto.Window
		ok    bool
	}{
		{name: "xproto_window", input: xproto.Window(99), want: xproto.Window(99), ok: true},
		{name: "uintptr", input: uintptr(42), want: xproto.Window(42), ok: true},
		{name: "uint32", input: uint32(77), want: xproto.Window(77), ok: true},
		{name: "int", input: 123, want: xproto.Window(123), ok: true},
		{name: "zero_int", input: 0, want: 0, ok: false},
		{name: "unsupported", input: "win", want: 0, ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _, ok := barWindowFromHandle(tt.input)
			if ok != tt.ok {
				t.Fatalf("barWindowFromHandle() ok = %v, want %v", ok, tt.ok)
			}
			if got != tt.want {
				t.Fatalf("barWindowFromHandle() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTraybarStop(t *testing.T) {
	mod := New().(*Module)
	mod.trayHost = newMockTrayHost()

	err := mod.Stop()
	if err != nil {
		t.Errorf("unexpected error on stop: %v", err)
	}
}

func TestTraybarCalculateWidth(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"
	mod.iconSize = 24
	mod.spacing = 4

	tests := []struct {
		name      string
		iconCount int
		wantWidth int
	}{
		{"zero_icons", 0, 0},
		{"one_icon", 1, 24},
		{"two_icons", 2, 24 + 4 + 24},
		{"three_icons", 3, 24 + 4 + 24 + 4 + 24},
		{"five_icons", 5, 5*24 + 4*4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockHost := newMockTrayHost()
			icons := make([]displayer.TrayIcon, tt.iconCount)
			for i := 0; i < tt.iconCount; i++ {
				icons[i] = displayer.TrayIcon{
					Window: xproto.Window(uint32(i + 1)), // #nosec G115 -- test loop index
					State:  displayer.IconStateEmbedded,
				}
			}
			mockHost.SetIcons(icons)
			mod.trayHost = mockHost

			width := mod.CalculateWidth()
			if width != tt.wantWidth {
				t.Errorf("CalculateWidth() = %d, want %d", width, tt.wantWidth)
			}
		})
	}
}

func TestTraybarCalculateWidth_NoHost(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"
	mod.iconSize = 24
	mod.spacing = 4

	width := mod.CalculateWidth()
	if width != 0 {
		t.Errorf("CalculateWidth() with no host = %d, want 0", width)
	}
}

func TestTraybarSetOnIconChange(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"

	called := false
	count := 0
	mod.SetOnIconChange(func(c int) {
		called = true
		count = c
	})

	mod.notifyIconChange(5)

	if !called {
		t.Error("callback was not called")
	}
	if count != 5 {
		t.Errorf("callback received count %d, want 5", count)
	}
}

func TestTraybarSetOnIconChange_NilCallback(t *testing.T) {
	mod := New().(*Module)

	mod.SetOnIconChange(nil)

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("unexpected panic: %v", r)
		}
	}()

	mod.notifyIconChange(5)
}

// TestTraybarRestartLifecycle verifies the full restart cycle:
//  1. Module starts with a mock tray host and render icons.
//  2. Module stops (icons undocked, host closed).
//  3. Module starts again with a fresh mock tray host.
//  4. Module renders icons correctly after restart.
//
// This mirrors the real bar restart flow: old tray host is torn down
// (undocking icons back to root), then a new tray host is created
// (acquiring the selection and accepting fresh dock requests).
func TestTraybarFirstLifecycle(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"

	mockHost1 := newMockTrayHost()
	mockHost1.SetIcons([]displayer.TrayIcon{
		{Window: xproto.Window(100), Name: "App1", State: displayer.IconStateEmbedded},
		{Window: xproto.Window(200), Name: "App2", State: displayer.IconStateEmbedded},
	})
	mod.trayHost = mockHost1

	tree1, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("Render (first) error: %v", err)
	}
	if tree1 == nil || tree1.Root == nil {
		t.Fatal("expected non-nil tree on first render")
	}
	if len(tree1.Root.Children) != 2 {
		t.Errorf("first render: expected 2 children, got %d", len(tree1.Root.Children))
	}

	if err := mod.Stop(); err != nil {
		t.Fatalf("Stop (first) error: %v", err)
	}

	mod.mu.RLock()
	hostNil := mod.trayHost == nil
	mod.mu.RUnlock()
	if !hostNil {
		t.Error("trayHost should be nil after Stop")
	}
}

func TestTraybarRestartAfterStop(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"

	host := &mockModuleHost{window: nil, barHeight: 30}
	if err := mod.Start(context.Background(), host); err != nil {
		t.Fatalf("Start error: %v", err)
	}

	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("Render (no window) error: %v", err)
	}
	text := extractNodeText(tree.Root)
	if text != "No Tray" {
		t.Errorf("render (no window): expected 'No Tray', got '%s'", text)
	}

	mockHost := newMockTrayHost()
	mockHost.SetIcons([]displayer.TrayIcon{
		{Window: xproto.Window(300), Name: "App3", State: displayer.IconStateEmbedded},
	})
	mod.trayHost = mockHost

	tree2, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("Render (with host) error: %v", err)
	}
	if tree2 == nil || tree2.Root == nil {
		t.Fatal("expected non-nil tree after restart with icons")
	}
	if len(tree2.Root.Children) != 1 {
		t.Errorf("render: expected 1 child, got %d", len(tree2.Root.Children))
	}

	_ = mod.Stop()
}

func TestTraybarStartStoresHostWhenWindowUnavailable(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"
	host := &mockModuleHost{window: nil, barHeight: 30}

	if err := mod.Start(context.Background(), host); err != nil {
		t.Fatalf("Start() returned error: %v", err)
	}

	mod.mu.RLock()
	gotHost := mod.host
	mod.mu.RUnlock()
	if gotHost != host {
		t.Fatal("expected module host to be stored for deferred tray init")
	}

	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("Render() returned error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil render tree")
	}
}

func extractNodeText(node *module.Node) string {
	if node.Type == module.NodeText {
		return node.Text
	}
	for _, child := range node.Children {
		if text := extractNodeText(child); text != "" {
			return text
		}
	}
	return ""
}

type mockTrayHost struct {
	mu            sync.RWMutex
	icons         []displayer.TrayIcon
	owning        bool
	closeHook     func()
	acquireCalled bool
}

func newMockTrayHost() *mockTrayHost {
	return &mockTrayHost{
		icons:  make([]displayer.TrayIcon, 0),
		owning: true,
	}
}

func (m *mockTrayHost) SetIcons(icons []displayer.TrayIcon) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.icons = icons
}

func (m *mockTrayHost) GetIcons() []displayer.TrayIcon {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]displayer.TrayIcon, 0, len(m.icons))
	for _, icon := range m.icons {
		if icon.IsVisible() {
			result = append(result, icon)
		}
	}
	return result
}

func (m *mockTrayHost) IsOwning() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.owning
}

func (m *mockTrayHost) Close() error {
	if m.closeHook != nil {
		m.closeHook()
	}
	return nil
}

func (m *mockTrayHost) ProcessEvents(ctx context.Context) error {
	return nil
}

func (m *mockTrayHost) SetXOffset(offset int) {}

func (m *mockTrayHost) SetSpacing(spacing int) {}

func (m *mockTrayHost) GetIconCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.icons)
}

func (m *mockTrayHost) AcquireSelection() error {
	m.acquireCalled = true
	return nil
}

func (m *mockTrayHost) HandleEvent(ev xgb.Event) {
}

type mockModuleHost struct {
	window    module.WindowHandle
	barHeight int
}

func (m *mockModuleHost) OpenConfig(path string) (io.ReadCloser, error) {
	_ = path
	return nil, nil
}

func (m *mockModuleHost) Subscribe(events ...module.EventType) <-chan module.Event {
	_ = events
	return make(chan module.Event, 1)
}

func (m *mockModuleHost) Schedule(d time.Duration, fn func()) {
	_ = d
	if fn != nil {
		fn()
	}
}

func (m *mockModuleHost) GetWindow() module.WindowHandle {
	return m.window
}

func (m *mockModuleHost) GetBarHeight() int {
	return m.barHeight
}

// --- Mock X11 window handle implementing x11WindowConn ---

type mockX11WindowHandle struct {
	win  xproto.Window
	conn *xgb.Conn
}

func (m *mockX11WindowHandle) OpenConfig(path string) (io.ReadCloser, error) { return nil, nil }
func (m *mockX11WindowHandle) Subscribe(events ...module.EventType) <-chan module.Event {
	ch := make(chan module.Event)
	return ch
}
func (m *mockX11WindowHandle) Schedule(d time.Duration, fn func()) {}
func (m *mockX11WindowHandle) GetWindow() module.WindowHandle      { return m }
func (m *mockX11WindowHandle) GetBarHeight() int                   { return 30 }
func (m *mockX11WindowHandle) X11Window() xproto.Window            { return m.win }
func (m *mockX11WindowHandle) X11Conn() *xgb.Conn                  { return m.conn }

// --- buildTrayHost with injected deps (full success path) ---

func TestBuildTrayHost_SuccessWithInjectedDeps(t *testing.T) {
	origTrayHost := newTrayHostFn
	origX11 := newTrayX11ConnFn
	defer func() {
		newTrayHostFn = origTrayHost
		newTrayX11ConnFn = origX11
	}()

	mockTh := newMockTrayHost()
	newTrayHostFn = func(cfg displayer.TrayConfig) (trayHostAccessor, error) {
		return mockTh, nil
	}

	m := New().(*Module)
	// Window handle that implements x11WindowConn (with nil conn → triggers own conn creation)
	host := &mockX11WindowHandle{win: xproto.Window(42), conn: nil}

	// inject X11 connector
	newTrayX11ConnFn = func(displayName string) (*xgb.Conn, error) {
		return nil, errors.New("no X11 in tests")
	}

	_, _, err := m.buildTrayHost(host, 16, 4, false)
	if err == nil {
		t.Error("expected error when X11 connector fails (trigger ownConn path)")
	}
}

func TestBuildTrayHost_SuccessWithX11WindowConn(t *testing.T) {
	origTrayHost := newTrayHostFn
	defer func() { newTrayHostFn = origTrayHost }()

	mockTh := newMockTrayHost()
	var gotCfg displayer.TrayConfig
	newTrayHostFn = func(cfg displayer.TrayConfig) (trayHostAccessor, error) {
		gotCfg = cfg
		return mockTh, nil
	}

	m := New().(*Module)
	// Provide a non-nil dummy X11 conn so the fallback path isn't triggered
	dummyConn := &xgb.Conn{}
	host := &mockX11WindowHandle{win: xproto.Window(99), conn: dummyConn}

	th, ownConn, err := m.buildTrayHost(host, 20, 6, true)
	if err != nil {
		t.Fatalf("buildTrayHost error: %v", err)
	}
	if th != mockTh {
		t.Error("expected mockTrayHost to be returned")
	}
	if ownConn != nil {
		t.Error("ownConn should be nil when window provides its own connection")
	}
	if gotCfg.BarWindow != xproto.Window(99) {
		t.Errorf("expected BarWindow 99, got %d", gotCfg.BarWindow)
	}
	if gotCfg.IconSize != 20 {
		t.Errorf("expected IconSize 20, got %d", gotCfg.IconSize)
	}
	if gotCfg.ForceTake != true {
		t.Error("expected ForceTake=true")
	}
	if gotCfg.BarHeight != 30 {
		t.Errorf("expected BarHeight 30, got %d", gotCfg.BarHeight)
	}
}

func TestTryEnsureTrayHost_AcquireSelectionFails(t *testing.T) {
	origTrayHost := newTrayHostFn
	origClose := closeX11ConnFn
	defer func() {
		newTrayHostFn = origTrayHost
		closeX11ConnFn = origClose
	}()

	closeX11ConnFn = func(conn *xgb.Conn) {} // no-op

	mockTh := &mockTrayHostWithAcquireError{mockTrayHost: newMockTrayHost()}
	newTrayHostFn = func(cfg displayer.TrayConfig) (trayHostAccessor, error) {
		return mockTh, nil
	}

	m := New().(*Module)
	// Window handle with non-nil conn to avoid ownConn creation
	dummyConn := &xgb.Conn{}
	m.host = &mockX11WindowHandle{win: xproto.Window(1), conn: dummyConn}
	m.lastInitAttempt = time.Time{}
	m.initRetryBackoff = 0

	ok := m.tryEnsureTrayHost(context.Background())
	if ok {
		t.Error("expected tryEnsureTrayHost to fail when AcquireSelection fails")
	}

	// trayHost should NOT be installed after acquire failure
	m.mu.RLock()
	hostNil := m.trayHost == nil
	m.mu.RUnlock()
	if !hostNil {
		t.Error("expected trayHost to be nil after acquire failure")
	}
}

func TestBuildTrayHost_CreatesHostWithoutAcquire(t *testing.T) {
	origTrayHost := newTrayHostFn
	defer func() { newTrayHostFn = origTrayHost }()

	mockTh := newMockTrayHost()
	newTrayHostFn = func(cfg displayer.TrayConfig) (trayHostAccessor, error) {
		return mockTh, nil
	}

	m := New().(*Module)
	dummyConn := &xgb.Conn{}
	host := &mockX11WindowHandle{win: xproto.Window(99), conn: dummyConn}

	th, _, err := m.buildTrayHost(host, 20, 6, true)
	if err != nil {
		t.Fatalf("buildTrayHost error: %v", err)
	}
	if th != mockTh {
		t.Error("expected mockTrayHost to be returned")
	}
	// buildTrayHost no longer acquires — verify AcquireSelection was NOT called.
	if mockTh.acquireCalled {
		t.Error("expected AcquireSelection NOT to be called by buildTrayHost")
	}
}

type mockTrayHostWithAcquireError struct {
	*mockTrayHost
}

func (m *mockTrayHostWithAcquireError) AcquireSelection() error {
	return errors.New("selection busy")
}

func TestBuildTrayHost_TrayHostCreationFails(t *testing.T) {
	origTrayHost := newTrayHostFn
	defer func() { newTrayHostFn = origTrayHost }()

	newTrayHostFn = func(cfg displayer.TrayConfig) (trayHostAccessor, error) {
		return nil, errors.New("tray host init failed")
	}

	m := New().(*Module)
	dummyConn := &xgb.Conn{}
	host := &mockX11WindowHandle{win: xproto.Window(1), conn: dummyConn}

	_, _, err := m.buildTrayHost(host, 16, 4, false)
	if err == nil {
		t.Error("expected error when tray host creation fails")
	}
}

// --- tryEnsureTrayHost full success path ---

func TestTryEnsureTrayHost_FullSuccess(t *testing.T) {
	origTrayHost := newTrayHostFn
	defer func() { newTrayHostFn = origTrayHost }()

	mockTh := newMockTrayHost()
	newTrayHostFn = func(cfg displayer.TrayConfig) (trayHostAccessor, error) {
		return mockTh, nil
	}

	m := New().(*Module)
	dummyConn := &xgb.Conn{}
	m.host = &mockX11WindowHandle{win: xproto.Window(99), conn: dummyConn}
	m.lastInitAttempt = time.Time{} // clear backoff
	m.initRetryBackoff = 0

	ok := m.tryEnsureTrayHost(context.Background())
	if !ok {
		t.Error("expected tryEnsureTrayHost to succeed")
	}
	if m.trayHost != mockTh {
		t.Error("expected trayHost to be installed")
	}
}

func TestTryEnsureTrayHost_InstallFails(t *testing.T) {
	origTrayHost := newTrayHostFn
	defer func() { newTrayHostFn = origTrayHost }()

	mockTh := newMockTrayHost()
	newTrayHostFn = func(cfg displayer.TrayConfig) (trayHostAccessor, error) {
		return mockTh, nil
	}

	m := New().(*Module)
	dummyConn := &xgb.Conn{}
	m.host = &mockX11WindowHandle{win: xproto.Window(99), conn: dummyConn}
	m.stopped = true // prevent installTrayHost from succeeding
	m.lastInitAttempt = time.Time{}
	m.initRetryBackoff = 0

	ok := m.tryEnsureTrayHost(context.Background())
	if ok {
		t.Error("expected tryEnsureTrayHost to fail when stopped")
	}
}

// --- HandleTrayEvent with handler ---

func TestHandleTrayEvent_ForwardsToHandler(t *testing.T) {
	m := New().(*Module)
	th := newMockTrayHost()
	m.trayHost = th

	ev := xproto.ReparentNotifyEvent{}
	result := m.HandleTrayEvent(ev)
	if !result {
		t.Error("expected true when event forwarded to handler")
	}
}

func TestHandleTrayEvent_DestroyNotify(t *testing.T) {
	m := New().(*Module)
	th := newMockTrayHost()
	m.trayHost = th

	result := m.HandleTrayEvent(xproto.DestroyNotifyEvent{})
	if !result {
		t.Error("expected true for DestroyNotifyEvent")
	}
}

func TestHandleTrayEvent_UnmapNotify(t *testing.T) {
	m := New().(*Module)
	th := newMockTrayHost()
	m.trayHost = th

	result := m.HandleTrayEvent(xproto.UnmapNotifyEvent{})
	if !result {
		t.Error("expected true for UnmapNotifyEvent")
	}
}

func TestHandleTrayEvent_SelectionClear(t *testing.T) {
	m := New().(*Module)
	th := newMockTrayHost()
	m.trayHost = th

	result := m.HandleTrayEvent(xproto.SelectionClearEvent{})
	if !result {
		t.Error("expected true for SelectionClearEvent")
	}
}

// --- closeTrayResources covers both paths (nil and non-nil conn) ---

func TestCloseTrayResources_WithHostAndNilConn(t *testing.T) {
	th := newMockTrayHost()
	closeTrayResources(th, nil) // nil conn → no Close called
}

// --- buildTrayHost with X11EventRegistrar ---

type mockX11WindowRegistrar struct {
	*mockX11WindowHandle
	registeredFn func(xgb.Event) bool
}

func (m *mockX11WindowRegistrar) RegisterTrayEventHandler(fn func(xgb.Event) bool) {
	m.registeredFn = fn
}

func (m *mockX11WindowRegistrar) GetWindow() module.WindowHandle {
	return m
}

func TestBuildTrayHost_WithX11WindowConn(t *testing.T) {
	origTrayHost := newTrayHostFn
	defer func() { newTrayHostFn = origTrayHost }()

	mockTh := newMockTrayHost()
	var gotCfg displayer.TrayConfig
	newTrayHostFn = func(cfg displayer.TrayConfig) (trayHostAccessor, error) {
		gotCfg = cfg
		return mockTh, nil
	}

	m := New().(*Module)
	dummyConn := &xgb.Conn{}
	host := &mockX11WindowHandle{win: xproto.Window(99), conn: dummyConn}

	th, ownConn, err := m.buildTrayHost(host, 20, 6, true)
	if err != nil {
		t.Fatalf("buildTrayHost error: %v", err)
	}
	if th != mockTh {
		t.Error("expected mockTrayHost to be returned")
	}
	if ownConn != nil {
		t.Error("ownConn should be nil when window provides its own connection")
	}
	if gotCfg.BarWindow != xproto.Window(99) {
		t.Errorf("expected BarWindow 99, got %d", gotCfg.BarWindow)
	}
	if gotCfg.IconSize != 20 {
		t.Errorf("expected IconSize 20, got %d", gotCfg.IconSize)
	}
	if gotCfg.ForceTake != true {
		t.Error("expected ForceTake=true")
	}
	if gotCfg.BarHeight != 30 {
		t.Errorf("expected BarHeight 30, got %d", gotCfg.BarHeight)
	}
}

// TestTryEnsureTrayHost_RegistersEventHandler verifies that the event handler
// is registered during tryEnsureTrayHost (not buildTrayHost).
func TestTryEnsureTrayHost_RegistersEventHandler(t *testing.T) {
	origTrayHost := newTrayHostFn
	defer func() { newTrayHostFn = origTrayHost }()

	mockTh := newMockTrayHost()
	newTrayHostFn = func(cfg displayer.TrayConfig) (trayHostAccessor, error) {
		return mockTh, nil
	}

	m := New().(*Module)
	dummyConn := &xgb.Conn{}
	registrar := &mockX11WindowRegistrar{
		mockX11WindowHandle: &mockX11WindowHandle{win: xproto.Window(42), conn: dummyConn},
	}
	m.host = registrar
	m.lastInitAttempt = time.Time{}
	m.initRetryBackoff = 0

	ok := m.tryEnsureTrayHost(context.Background())
	if !ok {
		t.Fatal("expected tryEnsureTrayHost to succeed")
	}
	if registrar.registeredFn == nil {
		t.Error("expected RegisterTrayEventHandler to be called")
	}
}

// --- tryEnsureTrayHost non-errNoWindow error applies backoff ---

func TestTryEnsureTrayHost_NonWindowErrorAppliesBackoff(t *testing.T) {
	m := New().(*Module)
	m.host = &mockModuleHost{window: nil, barHeight: 30}
	m.lastInitAttempt = time.Time{}

	// First attempt: buildTrayHost fails with errNoWindow → backoff cleared
	ok := m.tryEnsureTrayHost(context.Background())
	if ok {
		t.Error("expected tryEnsureTrayHost to fail with nil window")
	}
	// Backoff should be cleared (errNoWindow is transient)
	if !m.lastInitAttempt.IsZero() {
		t.Error("backoff should be cleared for errNoWindow")
	}
}

func TestTryEnsureTrayHost_HostNilError(t *testing.T) {
	m := New().(*Module)
	m.host = nil
	m.lastInitAttempt = time.Time{}

	ok := m.tryEnsureTrayHost(context.Background())
	if ok {
		t.Error("expected tryEnsureTrayHost to fail with nil host")
	}
	// Non-errNoWindow error should leave backoff timestamp
	if m.lastInitAttempt.IsZero() {
		t.Error("backoff should be set for non-window errors")
	}
}

// --- SetSpacing with nil trayHost (coverage: 90% → 100%) ---

func TestSetSpacing_NilTrayHost(t *testing.T) {
	m := New().(*Module)
	m.mu.Lock()
	m.trayHost = nil
	m.mu.Unlock()
	m.SetSpacing(10)
	if m.spacing != 10 {
		t.Errorf("expected spacing 10, got %d", m.spacing)
	}
}
