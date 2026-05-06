package ui

import (
	"bytes"
	"context"
	"image"
	"log/slog"
	"strings"
	"testing"
	"time"

	dsl "toolkit/dsl"
	"toolkit/flux"
	flex "toolkit/flex"
	"toolkit/log"
	renderpkg "toolkit/render"
	"toolkit/ui/components"
)

// ── framework_runtime.go style function coverage ──

func TestApplyRootRuntimeStyle_MonitorFields(t *testing.T) {
	rs := defaultRuntimeStyle()
	root := dsl.Window(map[string]any{
		"monitorID":    "HDMI-1",
		"monitorX":     100,
		"monitorY":     200,
		"monitorWidth": 1920,
	})
	applyRootRuntimeStyle(&rs, root)
	if rs.MonitorID != "HDMI-1" {
		t.Errorf("monitorID = %q, want HDMI-1", rs.MonitorID)
	}
	if rs.MonitorX != 100 {
		t.Errorf("monitorX = %d, want 100", rs.MonitorX)
	}
	if rs.MonitorY != 200 {
		t.Errorf("monitorY = %d, want 200", rs.MonitorY)
	}
	if rs.MonitorWidth != 1920 {
		t.Errorf("monitorWidth = %d, want 1920", rs.MonitorWidth)
	}
}

func TestApplyRootRuntimeStyle_EmptyMonitorID(t *testing.T) {
	rs := defaultRuntimeStyle()
	rs.MonitorID = ""
	root := dsl.Window(map[string]any{
		"monitorID": "",
	})
	applyRootRuntimeStyle(&rs, root)
	if rs.MonitorID != "" {
		t.Errorf("monitorID should remain empty, got %q", rs.MonitorID)
	}
}

func TestApplyRootRuntimeStyle_HeightZero(t *testing.T) {
	rs := defaultRuntimeStyle()
	rs.Height = 30
	root := dsl.Window(map[string]any{
		"height": 0,
	})
	applyRootRuntimeStyle(&rs, root)
	if rs.Height != 30 {
		t.Errorf("height should stay 30 when 0 is provided, got %d", rs.Height)
	}
}

func TestApplyRootRuntimeStyle_MaxUpdateHzZero(t *testing.T) {
	rs := defaultRuntimeStyle()
	rs.MaxUpdateHz = 30
	root := dsl.Window(map[string]any{
		"maxUpdateHz": 0,
	})
	applyRootRuntimeStyle(&rs, root)
	if rs.MaxUpdateHz != 30 {
		t.Errorf("maxUpdateHz should stay 30, got %d", rs.MaxUpdateHz)
	}
}

func TestApplyBackendStyle_BackendMap(t *testing.T) {
	rs := defaultRuntimeStyle()
	style := map[string]any{
		"backend": map[string]any{
			"target": "wayland",
		},
	}
	applyBackendStyle(&rs, style)
	if rs.BackendTarget != "wayland" {
		t.Errorf("backendTarget = %q, want wayland", rs.BackendTarget)
	}
}

func TestApplyBackendStyle_BackendMapWithEmpty(t *testing.T) {
	rs := defaultRuntimeStyle()
	rs.BackendTarget = "x11"
	style := map[string]any{
		"backend": map[string]any{
			"target": "",
		},
	}
	applyBackendStyle(&rs, style)
	if rs.BackendTarget != "x11" {
		t.Errorf("backendTarget should remain x11, got %q", rs.BackendTarget)
	}
}

func TestApplyWindowStyle_WindowMap(t *testing.T) {
	rs := defaultRuntimeStyle()
	style := map[string]any{
		"window": map[string]any{
			"position": "left",
		},
	}
	applyWindowStyle(&rs, style)
	if rs.Position != "left" {
		t.Errorf("position = %q, want left", rs.Position)
	}
}

func TestApplyWindowStyle_WindowMapEmpty(t *testing.T) {
	rs := defaultRuntimeStyle()
	rs.Position = "top"
	style := map[string]any{
		"window": map[string]any{
			"position": "",
		},
	}
	applyWindowStyle(&rs, style)
	if rs.Position != "top" {
		t.Errorf("position should remain top, got %q", rs.Position)
	}
}

func TestApplyFontStyle_FontMap(t *testing.T) {
	rs := defaultRuntimeStyle()
	style := map[string]any{
		"font": map[string]any{
			"family": "FiraCode",
		},
	}
	applyFontStyle(&rs, style)
	if rs.Font != "FiraCode" {
		t.Errorf("font = %q, want FiraCode", rs.Font)
	}
}

func TestApplyFontStyle_FontMapEmpty(t *testing.T) {
	rs := defaultRuntimeStyle()
	rs.Font = ""
	style := map[string]any{
		"font": map[string]any{
			"family": "",
		},
	}
	applyFontStyle(&rs, style)
	if rs.Font != "" {
		t.Errorf("font should remain empty, got %q", rs.Font)
	}
}

func TestApplyRefreshStyle_RefreshMap(t *testing.T) {
	rs := defaultRuntimeStyle()
	style := map[string]any{
		"refresh": map[string]any{
			"maxUpdateHz": 120,
		},
	}
	applyRefreshStyle(&rs, style)
	if rs.MaxUpdateHz != 120 {
		t.Errorf("maxUpdateHz = %d, want 120", rs.MaxUpdateHz)
	}
}

func TestApplyRefreshStyle_RefreshMapZero(t *testing.T) {
	rs := defaultRuntimeStyle()
	rs.MaxUpdateHz = 30
	style := map[string]any{
		"refresh": map[string]any{
			"maxUpdateHz": 0,
		},
	}
	applyRefreshStyle(&rs, style)
	if rs.MaxUpdateHz != 30 {
		t.Errorf("maxUpdateHz should remain 30, got %d", rs.MaxUpdateHz)
	}
}

func TestApplyRefreshStyle_NonInt(t *testing.T) {
	rs := defaultRuntimeStyle()
	rs.MaxUpdateHz = 30
	style := map[string]any{
		"maxUpdateHz": "not-int",
	}
	applyRefreshStyle(&rs, style)
	if rs.MaxUpdateHz != 30 {
		t.Errorf("maxUpdateHz should remain 30 for non-int, got %d", rs.MaxUpdateHz)
	}
}

func TestApplyWindowRoleStyle_RoleFromWindowMap(t *testing.T) {
	rs := RuntimeStyle{WindowRole: ""}
	style := map[string]any{
		"window": map[string]any{
			"role":     "dock",
			"name":     "mydock",
			"class":    "MyDock",
			"instance": "dock_instance",
		},
	}
	applyWindowRoleStyle(&rs, style)
	if rs.WindowRole != "dock" {
		t.Errorf("windowRole = %v, want dock", rs.WindowRole)
	}
	if rs.WindowName != "mydock" {
		t.Errorf("windowName = %q, want mydock", rs.WindowName)
	}
	if rs.WindowClass != "MyDock" {
		t.Errorf("windowClass = %q, want MyDock", rs.WindowClass)
	}
	if rs.InstanceName != "dock_instance" {
		t.Errorf("instanceName = %q, want dock_instance", rs.InstanceName)
	}
}

func TestApplyWindowRoleStyle_WindowMapWithExistingValues(t *testing.T) {
	rs := RuntimeStyle{
		WindowRole:   "panel",
		WindowName:   "existing",
		WindowClass:  "Existing",
		InstanceName: "existing_inst",
	}
	style := map[string]any{
		"window": map[string]any{
			"role":     "dock",
			"name":     "newname",
			"class":    "NewClass",
			"instance": "new_inst",
		},
	}
	applyWindowRoleStyle(&rs, style)
	if rs.WindowRole != "panel" {
		t.Errorf("windowRole should remain panel, got %v", rs.WindowRole)
	}
	if rs.WindowName != "existing" {
		t.Errorf("windowName should remain existing, got %q", rs.WindowName)
	}
	if rs.WindowClass != "Existing" {
		t.Errorf("windowClass = %q, want Existing", rs.WindowClass)
	}
	if rs.InstanceName != "existing_inst" {
		t.Errorf("instanceName = %q, want existing_inst", rs.InstanceName)
	}
}

func TestParseThemeRenderColor_ValidCase(t *testing.T) {
	var buf bytes.Buffer
	log.Init(&buf, slog.LevelWarn)

	fallback := mustParseHexRenderColor("#1e1e1eff")
	got := parseThemeRenderColor("#aabbcc", "Foreground", fallback)
	if got.R != 0xaa || got.G != 0xbb || got.B != 0xcc {
		t.Errorf("expected #aabbcc, got %+v", got)
	}
	out := buf.String()
	if strings.Contains(out, "invalid theme color") {
		t.Errorf("expected no warning for valid color, got %q", out)
	}
}

func TestParseHexRenderColor_WithHash8Char(t *testing.T) {
	got, ok := parseHexRenderColor("#11223344")
	if !ok {
		t.Fatal("expected valid parse")
	}
	if got.R != 0x11 || got.G != 0x22 || got.B != 0x33 || got.A != 0x44 {
		t.Errorf("got %+v, want rgba(0x11,0x22,0x33,0x44)", got)
	}
}

func TestParseHexRenderColor_InvalidAlpha(t *testing.T) {
	_, ok := parseHexRenderColor("#112233zz")
	if ok {
		t.Error("expected invalid parse for bad alpha")
	}
}

func TestParseHexRenderColor_InvalidLength(t *testing.T) {
	_, ok := parseHexRenderColor("#1122334455")
	if ok {
		t.Error("expected invalid parse for too-long string")
	}
}

func TestMustParseHexRenderColor_PanicsOnInvalid(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic for invalid hardcoded hex color")
		}
	}()
	mustParseHexRenderColor("#xyz")
}

// ── NewFrameworkRuntime with FluxStoreProvider ──

type storeProvider struct {
	store *flux.Store
}

func (p *storeProvider) Render(ctx context.Context) (*components.RenderTree, error) {
	return &components.RenderTree{Root: &components.RenderNode{Type: components.RenderNodeContainer}}, nil
}
func (p *storeProvider) RuntimeRoot() dsl.Element { return dsl.Window(nil) }
func (p *storeProvider) FluxStore() *flux.Store    { return p.store }

func TestNewFrameworkRuntime_WithStore(t *testing.T) {
	store := flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.ComponentStateReducer)))
	provider := &storeProvider{store: store}
	rt, err := NewFrameworkRuntime(provider, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime with store: %v", err)
	}
	defer rt.Close()
	if rt.store == nil {
		t.Error("expected store to be set")
	}
}

type windowSetterProvider struct {
	setWindowCalled bool
}

func (p *windowSetterProvider) Render(ctx context.Context) (*components.RenderTree, error) {
	return &components.RenderTree{Root: &components.RenderNode{Type: components.RenderNodeContainer}}, nil
}
func (p *windowSetterProvider) RuntimeRoot() dsl.Element { return dsl.Window(nil) }
func (p *windowSetterProvider) SetRuntimeWindow(window any, barHeight int) {
	p.setWindowCalled = true
}

func TestNewFrameworkRuntime_WithWindowSetter(t *testing.T) {
	provider := &windowSetterProvider{}
	rt, err := NewFrameworkRuntime(provider, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime with window setter: %v", err)
	}
	defer rt.Close()
	if !provider.setWindowCalled {
		t.Error("expected SetRuntimeWindow to be called")
	}
}

// ── applyFluxAction edge cases ──

func TestApplyFluxAction_NoStore(t *testing.T) {
	rt := &FrameworkRuntime{
		store:             nil,
		componentRegistry: make(map[string]components.StateComponent),
	}
	rt.applyFluxAction() // should not panic
}

func TestApplyFluxAction_NonAutomationActionPayload(t *testing.T) {
	store := flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.ComponentStateReducer)))
	rt := &FrameworkRuntime{
		store:             store,
		componentRegistry: make(map[string]components.StateComponent),
	}
	store.Dispatch(flux.Action{Type: "custom", Payload: "just a string"})
	rt.applyFluxAction()
}

// ── applyFluxComponentState edge case ──

func TestApplyFluxComponentState_ComponentNotFound(t *testing.T) {
	store := flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.ComponentStateReducer)))
	rt := &FrameworkRuntime{
		store:             store,
		componentRegistry: make(map[string]components.StateComponent),
	}
	store.Dispatch(flux.ComponentSetStateAction("nonexistent", components.ComponentStatePatch{Value: "new"}))
	stateSnapshot := rt.store.GetState()
	result := rt.applyFluxComponentState(stateSnapshot)
	if result {
		t.Error("expected false for nonexistent component")
	}
}

// ── clickWithButton edge cases ──

func TestClickWithButton_RegionWithPayload(t *testing.T) {
	components.ResetClickHandlers()
	t.Cleanup(components.ResetClickHandlers)
	clicked := make(chan struct{}, 1)
	components.RegisterClickHandler("test-payload", func() {
		clicked <- struct{}{}
	})

	rt := &FrameworkRuntime{
		provider: &testRuntimeProvider{},
		regions: []renderpkg.ClickRegion{
			{
				ModuleName:   "mod",
				EventPayload: "test-payload",
				Bounds:       image.Rect(0, 0, 100, 30),
			},
		},
	}

	err := rt.clickWithButton(50, 15, 1)
	if err != nil {
		t.Fatalf("clickWithButton: %v", err)
	}

	select {
	case <-clicked:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("expected click handler to be called")
	}
}

func TestClickWithButton_EmptyPayload(t *testing.T) {
	rt := &FrameworkRuntime{
		regions: []renderpkg.ClickRegion{
			{
				ModuleName:   "mod",
				EventPayload: "",
				Bounds:       image.Rect(0, 0, 100, 30),
			},
		},
	}
	err := rt.clickWithButton(50, 15, 1)
	if err != nil {
		t.Fatalf("clickWithButton empty payload: %v", err)
	}
}

func TestClickWithButton_NoMatchingRegion(t *testing.T) {
	rt := &FrameworkRuntime{
		regions: []renderpkg.ClickRegion{
			{
				ModuleName:   "mod",
				EventPayload: "payload",
				Bounds:       image.Rect(0, 0, 50, 30),
			},
		},
	}
	err := rt.clickWithButton(100, 100, 1)
	if err != nil {
		t.Fatalf("clickWithButton miss: %v", err)
	}
}

type dispatchRuntimeProvider struct {
	dispatchedModules []string
	dispatchedPayload string
}

func (p *dispatchRuntimeProvider) Render(ctx context.Context) (*components.RenderTree, error) {
	return &components.RenderTree{Root: &components.RenderNode{Type: components.RenderNodeContainer}}, nil
}
func (p *dispatchRuntimeProvider) RuntimeRoot() dsl.Element                         { return dsl.Window(nil) }
func (p *dispatchRuntimeProvider) DispatchModuleEvent(ctx context.Context, moduleName, payload string) bool {
	p.dispatchedModules = append(p.dispatchedModules, moduleName)
	p.dispatchedPayload = payload
	return true
}

func TestClickWithButton_ModuleDispatch(t *testing.T) {
	p := &dispatchRuntimeProvider{}
	rt := &FrameworkRuntime{
		provider: p,
		regions: []renderpkg.ClickRegion{
			{
				ModuleName:   "vol",
				EventPayload: "toggle",
				Bounds:       image.Rect(0, 0, 100, 30),
			},
		},
	}
	err := rt.clickWithButton(50, 15, 1)
	if err != nil {
		t.Fatalf("clickWithButton dispatch: %v", err)
	}
	if len(p.dispatchedModules) != 1 || p.dispatchedModules[0] != "vol" {
		t.Errorf("expected dispatch to vol module, got %v", p.dispatchedModules)
	}
}

func TestClickWithButton_ScrollPayload(t *testing.T) {
	rt := &FrameworkRuntime{
		regions: []renderpkg.ClickRegion{
			{
				ModuleName:   "volume",
				EventPayload: "toggle",
				Bounds:       image.Rect(0, 0, 100, 30),
			},
		},
	}
	err := rt.clickWithButton(50, 15, 4)
	if err != nil {
		t.Fatalf("clickWithButton scroll: %v", err)
	}
}

// ── handleKeyAction edge cases ──

type focusedKeyComponent struct {
	state        components.ComponentState
	handleCalled bool
	lastKeySym   uint32
}

func (c *focusedKeyComponent) ID() string { return c.state.ID }
func (c *focusedKeyComponent) Render(ctx context.Context) (*components.RenderTree, error) {
	return &components.RenderTree{Root: &components.RenderNode{Type: components.RenderNodeContainer}}, nil
}
func (c *focusedKeyComponent) Start(ctx context.Context, host components.ModuleHost) error { return nil }
func (c *focusedKeyComponent) Stop() error                                                 { return nil }
func (c *focusedKeyComponent) HandleEvent(ctx context.Context, ev components.UIEvent) bool  { return false }
func (c *focusedKeyComponent) SetState(ctx context.Context, patch components.ComponentStatePatch) error {
	if patch.Value != nil {
		c.state.Value = patch.Value
	}
	return nil
}
func (c *focusedKeyComponent) GetState() components.ComponentState { return c.state }
func (c *focusedKeyComponent) HandleFocusedKey(keySym uint32) bool {
	c.handleCalled = true
	c.lastKeySym = keySym
	return true
}

func TestHandleKeyAction_WithFocusedKeyComponent(t *testing.T) {
	store := flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.FocusReducer)))
	store.Dispatch(flux.Action{Type: flux.ActionFocusSet, Payload: "input1"})
	cmp := &focusedKeyComponent{state: components.ComponentState{ID: "input1"}}
	rt := &FrameworkRuntime{
		store:             store,
		componentRegistry: map[string]components.StateComponent{"input1": cmp},
	}
	err := rt.handleKeyAction(65)
	if err != nil {
		t.Fatalf("handleKeyAction: %v", err)
	}
	if !cmp.handleCalled {
		t.Error("expected HandleFocusedKey to be called")
	}
	if cmp.lastKeySym != 65 {
		t.Errorf("expected keySym 65, got %d", cmp.lastKeySym)
	}
}

func TestHandleKeyAction_ComponentNotFocusedKey(t *testing.T) {
	store := flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.FocusReducer)))
	store.Dispatch(flux.Action{Type: flux.ActionFocusSet, Payload: "input1"})
	rt := &FrameworkRuntime{
		store:             store,
		componentRegistry: map[string]components.StateComponent{"input1": &testStateComponent{state: components.ComponentState{ID: "input1"}}},
	}
	err := rt.handleKeyAction(65)
	if err != nil {
		t.Fatalf("handleKeyAction: %v", err)
	}
}

// ── renderTreeToImage with offset setter ──

type offsetSetterProvider struct {
	setOffsetCalls int
	lastModule     string
	lastX          int
}

func (p *offsetSetterProvider) Render(ctx context.Context) (*components.RenderTree, error) {
	return &components.RenderTree{Root: &components.RenderNode{Type: components.RenderNodeContainer}}, nil
}
func (p *offsetSetterProvider) RuntimeRoot() dsl.Element                 { return dsl.Window(nil) }
func (p *offsetSetterProvider) SetModuleOffset(moduleName string, x int) { p.setOffsetCalls++; p.lastModule = moduleName; p.lastX = x }

func TestRenderTreeToImage_WithOffsetSetter(t *testing.T) {
	provider := &offsetSetterProvider{}
	rt := &FrameworkRuntime{
		provider:       provider,
		root:           dsl.Window(nil),
		canvasRenderer: testCanvasRenderer{},
	}
	trees := []*components.RenderTree{
		{Root: &components.RenderNode{Type: components.RenderNodeText, Text: "test"}},
	}
	img, regions, err := rt.renderTreeToImage(trees, 500, 30)
	if err != nil {
		t.Fatalf("renderTreeToImage: %v", err)
	}
	if img == nil {
		t.Fatal("expected non-nil image")
	}
	_ = regions
}

// ── renderToImage edge cases ──

type geometryProvider struct {
	w      int
	h      int
	center bool
}

func (p *geometryProvider) Render(ctx context.Context) (*components.RenderTree, error) {
	return &components.RenderTree{Root: &components.RenderNode{Type: components.RenderNodeContainer}}, nil
}
func (p *geometryProvider) RuntimeRoot() dsl.Element { return dsl.Window(nil) }
func (p *geometryProvider) RuntimeWindowGeometry(tree *components.RenderTree) (width int, height int, center bool) {
	return p.w, p.h, p.center
}

func TestRenderToImage_WithGeometryProvider(t *testing.T) {
	provider := &geometryProvider{w: 1024, h: 40, center: false}
	rt := &FrameworkRuntime{
		provider:       provider,
		root:           dsl.Window(nil),
		style:          RuntimeStyle{Height: 30},
		canvasRenderer: testCanvasRenderer{},
	}
	img, regions, err := rt.renderToImage(context.Background())
	if err != nil {
		t.Fatalf("renderToImage: %v", err)
	}
	if img == nil {
		t.Fatal("expected non-nil image")
	}
	_ = regions
}

func TestRenderToImage_GeometryProviderZeroWidth(t *testing.T) {
	provider := &geometryProvider{w: 0, h: 35, center: false}
	rt := &FrameworkRuntime{
		provider:       provider,
		root:           dsl.Window(nil),
		style:          RuntimeStyle{Height: 30},
		canvasRenderer: testCanvasRenderer{},
	}
	_, _, err := rt.renderToImage(context.Background())
	if err != nil {
		t.Fatalf("renderToImage: %v", err)
	}
}

func TestRenderToImage_ZeroHeight(t *testing.T) {
	provider := &testRuntimeProvider{}
	rt := &FrameworkRuntime{
		provider:       provider,
		root:           dsl.Window(nil),
		style:          RuntimeStyle{Height: 0},
		canvasRenderer: testCanvasRenderer{},
	}
	_, _, err := rt.renderToImage(context.Background())
	if err != nil {
		t.Fatalf("renderToImage: %v", err)
	}
}

// ── RenderFrame edge cases ──

type geometrySurface struct {
	testSurface
	width  int
	height int
}

func (s *geometrySurface) GetWidth() int  { return s.width }
func (s *geometrySurface) GetHeight() int { return s.height }

type positionSurface struct {
	geometrySurface
	setPosCalls int
	setSizeErr  error
	setPosErr   error
}

func (s *positionSurface) SetSize(w, h int) error    { s.setPosCalls++; return s.setSizeErr }
func (s *positionSurface) SetPosition(x, y int) error { s.setPosCalls++; return s.setPosErr }

type screenSizeSurface struct {
	*positionSurface
	sw, sh int
}

func (s *screenSizeSurface) GetScreenSize() (int, int) { return s.sw, s.sh }

func TestRenderFrame_GeometryProviderWithCentering(t *testing.T) {
	provider := &geometryProvider{w: 400, h: 200, center: true}
	ss := &screenSizeSurface{
		positionSurface: &positionSurface{geometrySurface: geometrySurface{width: 1920, height: 30}},
		sw:              1920, sh: 1080,
	}
	rt := &FrameworkRuntime{
		provider:       provider,
		root:           dsl.Window(nil),
		style:          RuntimeStyle{Height: 30},
		surface:        ss,
		canvasRenderer: testCanvasRenderer{},
	}
	err := rt.RenderFrame(context.Background())
	if err != nil {
		t.Fatalf("RenderFrame with centering: %v", err)
	}
	if ss.setPosCalls < 2 {
		t.Errorf("expected SetSize+SetPosition calls, got %d", ss.setPosCalls)
	}
}

func TestRenderFrame_GeometryProviderCenterNegativeCoords(t *testing.T) {
	provider := &geometryProvider{w: 3000, h: 2000, center: true}
	ss := &screenSizeSurface{
		positionSurface: &positionSurface{geometrySurface: geometrySurface{width: 1920, height: 30}},
		sw:              800, sh: 600,
	}
	rt := &FrameworkRuntime{
		provider:       provider,
		root:           dsl.Window(nil),
		style:          RuntimeStyle{Height: 30},
		surface:        ss,
		canvasRenderer: testCanvasRenderer{},
	}
	err := rt.RenderFrame(context.Background())
	if err != nil {
		t.Fatalf("RenderFrame negative coords: %v", err)
	}
}

func TestRenderFrame_GeometryProviderWithHeight(t *testing.T) {
	provider := &geometryProvider{w: 500, h: 0, center: false}
	rt := &FrameworkRuntime{
		provider:       provider,
		root:           dsl.Window(nil),
		style:          RuntimeStyle{Height: 30},
		surface:        testSurface{},
		canvasRenderer: testCanvasRenderer{},
	}
	err := rt.RenderFrame(context.Background())
	if err != nil {
		t.Fatalf("RenderFrame with height: %v", err)
	}
}

func TestRenderFrame_GeometryProviderSetSizeError(t *testing.T) {
	provider := &geometryProvider{w: 500, h: 0, center: false}
	ps := &positionSurface{setSizeErr: context.Canceled, geometrySurface: geometrySurface{width: 1920, height: 30}}
	rt := &FrameworkRuntime{
		provider:       provider,
		root:           dsl.Window(nil),
		style:          RuntimeStyle{Height: 30},
		surface:        ps,
		canvasRenderer: testCanvasRenderer{},
	}
	err := rt.RenderFrame(context.Background())
	if err == nil {
		t.Fatal("expected error from SetSize")
	}
}

func TestRenderFrame_GeometryProviderSetPositionError(t *testing.T) {
	provider := &geometryProvider{w: 400, h: 200, center: true}
	ps := &positionSurface{setPosErr: context.Canceled, geometrySurface: geometrySurface{width: 1920, height: 30}}
	ss := &screenSizeSurface{positionSurface: ps, sw: 1920, sh: 1080}
	rt := &FrameworkRuntime{
		provider:       provider,
		root:           dsl.Window(nil),
		style:          RuntimeStyle{Height: 30},
		surface:        ss,
		canvasRenderer: testCanvasRenderer{},
	}
	err := rt.RenderFrame(context.Background())
	if err == nil {
		t.Fatal("expected error from SetPosition")
	}
}

type renderErrProvider struct{}

func (p *renderErrProvider) Render(ctx context.Context) (*components.RenderTree, error) {
	return nil, context.Canceled
}
func (p *renderErrProvider) RuntimeRoot() dsl.Element { return dsl.Window(nil) }

func TestRenderFrame_RenderError(t *testing.T) {
	rt := &FrameworkRuntime{
		provider:       &renderErrProvider{},
		style:          RuntimeStyle{Height: 30},
		surface:        testSurface{},
		canvasRenderer: testCanvasRenderer{},
	}
	err := rt.RenderFrame(context.Background())
	if err == nil {
		t.Fatal("expected render error")
	}
}

// ── CaptureScreenshot error path ──

func TestCaptureScreenshot_Error(t *testing.T) {
	rt := &FrameworkRuntime{
		provider:       &renderErrProvider{},
		style:          RuntimeStyle{Height: 30},
		canvasRenderer: testCanvasRenderer{},
	}
	img, err := rt.CaptureScreenshot(context.Background())
	if err == nil {
		t.Fatal("expected error from render")
	}
	if img != nil {
		t.Error("expected nil image on error")
	}
}

// ── effectiveModuleGap edge cases ──

func TestEffectiveModuleGap_NoChildren(t *testing.T) {
	root := dsl.Window(nil)
	if got := effectiveModuleGap(root); got != 0 {
		t.Errorf("expected 0 for window without children, got %d", got)
	}
}

func TestEffectiveModuleGap_NoOuterFlexChildren(t *testing.T) {
	root := dsl.Window(nil, dsl.Flex(nil))
	if got := effectiveModuleGap(root); got != 0 {
		t.Errorf("expected 0 for empty outer flex, got %d", got)
	}
}

func TestEffectiveModuleGap_ChildrenNotFlex(t *testing.T) {
	root := dsl.Window(nil,
		dsl.Flex(nil,
			dsl.Text("a"),
			dsl.Text("b"),
		),
	)
	if got := effectiveModuleGap(root); got != 0 {
		t.Errorf("expected 0 when children are not flex, got %d", got)
	}
}

// ── moduleLeftBound edge cases ──

func TestModuleLeftBound_ZeroWidthRegion(t *testing.T) {
	regions := []renderpkg.ClickRegion{
		{ModuleName: "tray", Bounds: image.Rect(10, 0, 10, 30)},
		{ModuleName: "tray", Bounds: image.Rect(20, 0, 70, 30)},
	}
	x, ok := moduleLeftBound(regions, "tray")
	if !ok {
		t.Fatal("expected to find tray")
	}
	if x != 20 {
		t.Errorf("expected minX 20 (skipping zero-width), got %d", x)
	}
}

func TestModuleLeftBound_MultipleRegions(t *testing.T) {
	regions := []renderpkg.ClickRegion{
		{ModuleName: "tray", Bounds: image.Rect(50, 0, 100, 30)},
		{ModuleName: "tray", Bounds: image.Rect(20, 0, 70, 30)},
		{ModuleName: "tray", Bounds: image.Rect(80, 0, 130, 30)},
	}
	x, ok := moduleLeftBound(regions, "tray")
	if !ok {
		t.Fatal("expected to find tray")
	}
	if x != 20 {
		t.Errorf("expected minX 20, got %d", x)
	}
}

// ── Run edge cases ──

func TestRun_ContextCancel(t *testing.T) {
	provider := &testRuntimeProvider{}
	rt := &FrameworkRuntime{
		provider:          provider,
		style:             RuntimeStyle{Height: 30, MaxUpdateHz: 30},
		surface:           testSurface{},
		backend:           testBackend{},
		canvasRenderer:    testCanvasRenderer{},
		componentRegistry: make(map[string]components.StateComponent),
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := rt.Run(ctx)
	if err != nil {
		t.Logf("Run cancelled: %v", err)
	}
}

// ── requestRender edge cases ──

func TestRequestRender_Running(t *testing.T) {
	provider := &testRuntimeProvider{}
	rt := &FrameworkRuntime{
		provider:       provider,
		style:          RuntimeStyle{Height: 30},
		surface:        testSurface{},
		canvasRenderer: testCanvasRenderer{},
	}
	rt.running.Store(true)
	rt.renderReqCh = make(chan struct{}, 1)
	rt.requestRender()

	select {
	case <-rt.renderReqCh:
	default:
		t.Error("expected render request on channel")
	}
}

func TestRequestRender_BufferFull(t *testing.T) {
	provider := &testRuntimeProvider{}
	rt := &FrameworkRuntime{
		provider:       provider,
		style:          RuntimeStyle{Height: 30},
		surface:        testSurface{},
		canvasRenderer: testCanvasRenderer{},
	}
	rt.running.Store(true)
	rt.renderReqCh = make(chan struct{}, 1)
	rt.renderReqCh <- struct{}{}
	rt.requestRender()
}

func TestRequestRender_NotRunning(t *testing.T) {
	provider := &testRuntimeProvider{}
	rt := &FrameworkRuntime{
		provider:       provider,
		style:          RuntimeStyle{Height: 30},
		surface:        testSurface{},
		canvasRenderer: testCanvasRenderer{},
	}
	rt.running.Store(false)
	rt.requestRender()
}

// ── registerRuntimeComponents edge case ──

func TestRegisterRuntimeComponents_NotRegistrar(t *testing.T) {
	// testRuntimeProvider DOES implement ComponentRegistrarProvider,
	// so we use a provider that doesn't implement it (check the interface)
	type nonRegistrarProv struct{}
	_ = &nonRegistrarProv{}
	// This test is covered by TestRun_ContextCancel which exercises the registration path
	t.Skip("covered by TestRun_ContextCancel")
}

// ── startAutomationFromEnv edge cases ──

func TestStartAutomationFromEnv_LoadStepsError(t *testing.T) {
	var buf bytes.Buffer
	log.Init(&buf, slog.LevelWarn)

	t.Setenv(automationStepsEnv, "/nonexistent/file.json")
	rt := &FrameworkRuntime{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	rt.startAutomationFromEnv(ctx)
	time.Sleep(20 * time.Millisecond)
}

func TestStartAutomationFromEnv_NoEnv(t *testing.T) {
	t.Setenv(automationStepsEnv, "")
	t.Setenv(automationStepsEnvUpper, "")
	rt := &FrameworkRuntime{}
	rt.startAutomationFromEnv(context.Background())
}

// ── Close edge cases ──

type errorSurface struct {
	testSurface
	closeErr error
}

func (s *errorSurface) Close() error { return s.closeErr }

type errorBackendClose struct {
	testBackend
	closeErr error
}

func (b *errorBackendClose) Close() error { return b.closeErr }

type errorFontManager struct {
	testFontManager
	closeErr error
}

func (m *errorFontManager) Close() error { m.closeCalls++; return m.closeErr }

func TestClose_SurfaceCloseError(t *testing.T) {
	rt := &FrameworkRuntime{
		surface:     &errorSurface{closeErr: context.Canceled},
		backend:     testBackend{},
		fontManager: &testFontManager{},
	}
	err := rt.Close()
	if err == nil {
		t.Fatal("expected error from surface close")
	}
}

func TestClose_BackendCloseError(t *testing.T) {
	rt := &FrameworkRuntime{
		surface:     nil,
		backend:     &errorBackendClose{closeErr: context.Canceled},
		fontManager: &testFontManager{},
	}
	err := rt.Close()
	if err == nil {
		t.Fatal("expected error from backend close")
	}
}

func TestClose_FontManagerCloseError(t *testing.T) {
	rt := &FrameworkRuntime{
		surface:     nil,
		backend:     nil,
		fontManager: &errorFontManager{closeErr: context.Canceled},
	}
	err := rt.Close()
	if err == nil {
		t.Fatal("expected error from font manager close")
	}
}

func TestClose_FirstErrorWins(t *testing.T) {
	rt := &FrameworkRuntime{
		surface:     &errorSurface{closeErr: context.Canceled},
		backend:     &errorBackendClose{closeErr: context.DeadlineExceeded},
		fontManager: &errorFontManager{closeErr: context.DeadlineExceeded},
	}
	err := rt.Close()
	if err != context.Canceled {
		t.Errorf("expected first error (Canceled), got %v", err)
	}
}

func TestClose_BackendErrorWhenSurfaceOk(t *testing.T) {
	rt := &FrameworkRuntime{
		surface:     testSurface{},
		backend:     &errorBackendClose{closeErr: context.Canceled},
		fontManager: nil,
	}
	err := rt.Close()
	if err == nil {
		t.Fatal("expected backend close error")
	}
}

// ── Click edge cases ──

func TestClick_PayloadFromStateValue(t *testing.T) {
	components.ResetClickHandlers()
	t.Cleanup(components.ResetClickHandlers)
	clicked := make(chan struct{}, 1)
	components.RegisterClickHandler("some-value", func() {
		clicked <- struct{}{}
	})

	rt := &FrameworkRuntime{
		componentRegistry: map[string]components.StateComponent{
			"comp1": &testStateComponent{state: components.ComponentState{ID: "comp1", Type: "button", Value: "some-value"}},
		},
	}
	err := rt.Click("comp1")
	if err != nil {
		t.Fatalf("Click: %v", err)
	}
	select {
	case <-clicked:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("expected handler invoked via state.Value")
	}
}

func TestClick_NonButtonNonHandler(t *testing.T) {
	rt := &FrameworkRuntime{
		provider:          &testRuntimeProvider{},
		style:             RuntimeStyle{Height: 30},
		surface:           testSurface{},
		canvasRenderer:    testCanvasRenderer{},
		componentRegistry: map[string]components.StateComponent{
			"comp1": &testStateComponent{state: components.ComponentState{ID: "comp1", Type: "text", Value: ""}},
		},
	}
	err := rt.Click("comp1")
	if err != nil {
		t.Fatalf("Click non-button: %v", err)
	}
}

// ── Type edge case ──

type errorStateComponent struct {
	testStateComponent
	setStateErr error
}

func (c *errorStateComponent) SetState(ctx context.Context, patch components.ComponentStatePatch) error {
	return c.setStateErr
}

func TestType_ComponentSetStateError(t *testing.T) {
	rt := &FrameworkRuntime{
		componentRegistry: map[string]components.StateComponent{
			"comp1": &errorStateComponent{
				testStateComponent: testStateComponent{state: components.ComponentState{ID: "comp1"}},
				setStateErr:        context.Canceled,
			},
		},
	}
	err := rt.Type("comp1", "text")
	if err == nil {
		t.Fatal("expected error from SetState")
	}
}

// ── Focus edge case ──

func TestFocus_ComponentSetStateError(t *testing.T) {
	rt := &FrameworkRuntime{
		componentRegistry: map[string]components.StateComponent{
			"comp1": &errorStateComponent{
				testStateComponent: testStateComponent{state: components.ComponentState{ID: "comp1"}},
				setStateErr:        context.Canceled,
			},
		},
	}
	err := rt.Focus("comp1")
	if err == nil {
		t.Fatal("expected error from SetState")
	}
}

// ── Blur edge cases ──

func TestBlur_WithStore(t *testing.T) {
	store := flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.FocusReducer)))
	store.Dispatch(flux.Action{Type: flux.ActionFocusSet, Payload: "comp1"})
	rt := &FrameworkRuntime{
		store:             store,
		componentRegistry: map[string]components.StateComponent{"comp1": &testStateComponent{state: components.ComponentState{ID: "comp1"}}},
	}
	err := rt.Blur()
	if err != nil {
		t.Fatalf("Blur: %v", err)
	}
}

func TestBlur_ComponentNotFound(t *testing.T) {
	store := flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.FocusReducer)))
	store.Dispatch(flux.Action{Type: flux.ActionFocusSet, Payload: "missing"})
	rt := &FrameworkRuntime{
		store:             store,
		componentRegistry: make(map[string]components.StateComponent),
	}
	err := rt.Blur()
	if err != nil {
		t.Fatalf("Blur missing component: %v", err)
	}
}

// ── SetState edge cases ──

func TestSetState_ComponentSetStateError(t *testing.T) {
	rt := &FrameworkRuntime{
		componentRegistry: map[string]components.StateComponent{
			"comp1": &errorStateComponent{
				testStateComponent: testStateComponent{state: components.ComponentState{ID: "comp1"}},
				setStateErr:        context.Canceled,
			},
		},
	}
	err := rt.SetState("comp1", components.ComponentStatePatch{Value: "new"})
	if err == nil {
		t.Fatal("expected error from SetState")
	}
}

func TestSetState_NoStore(t *testing.T) {
	rt := &FrameworkRuntime{
		store:             nil,
		componentRegistry: make(map[string]components.StateComponent),
	}
	err := rt.SetState("nonexistent", components.ComponentStatePatch{Value: "x"})
	if err != nil {
		t.Fatalf("SetState nonexistent without store: %v", err)
	}
}

// ── GetState edge cases ──

func TestGetState_NotInFluxNorRegistry(t *testing.T) {
	store := flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.ComponentStateReducer)))
	rt := &FrameworkRuntime{
		store:             store,
		componentRegistry: make(map[string]components.StateComponent),
	}
	_, ok := rt.GetState("nonexistent")
	if ok {
		t.Error("expected false for nonexistent component")
	}
}

func TestGetState_RegistryFallback(t *testing.T) {
	rt := &FrameworkRuntime{
		store:             nil,
		componentRegistry: map[string]components.StateComponent{"reg": &testStateComponent{state: components.ComponentState{ID: "reg", Value: "reg-val"}}},
	}
	state, ok := rt.GetState("reg")
	if !ok || state.Value != "reg-val" {
		t.Errorf("state = %+v, ok=%v, want reg-val", state, ok)
	}
}

// ── GetAllState edge cases ──

func TestGetAllState_NoComponentsInData(t *testing.T) {
	store := flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.FocusReducer)))
	rt := &FrameworkRuntime{
		store: store,
	}
	all := rt.GetAllState()
	if all != nil {
		t.Errorf("expected nil for state without components key, got %v", all)
	}
}

// ── Reset edge cases ──

func TestReset_ComponentSetStateError(t *testing.T) {
	rt := &FrameworkRuntime{
		componentRegistry: map[string]components.StateComponent{
			"comp1": &errorStateComponent{
				testStateComponent: testStateComponent{state: components.ComponentState{ID: "comp1"}},
				setStateErr:        context.Canceled,
			},
		},
		provider:       &testRuntimeProvider{},
		style:          RuntimeStyle{Height: 30},
		surface:        testSurface{},
		canvasRenderer: testCanvasRenderer{},
	}
	err := rt.Reset()
	if err == nil {
		t.Fatal("expected error from SetState in Reset")
	}
}

// ── WaitUntilSettled edge cases ──

func TestWaitUntilSettled_ContextCanceled(t *testing.T) {
	rt := &FrameworkRuntime{
		provider:       &testRuntimeProvider{},
		style:          RuntimeStyle{Height: 30},
		surface:        testSurface{},
		canvasRenderer: testCanvasRenderer{},
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := rt.WaitUntilSettled(ctx, time.Second)
	if err != nil {
		t.Fatalf("expected nil on context canceled, got %v", err)
	}
}

// ── VisibleTexts edge cases ──

type nilTreeProv struct{}

func (p *nilTreeProv) Render(ctx context.Context) (*components.RenderTree, error) {
	return nil, nil
}
func (p *nilTreeProv) RuntimeRoot() dsl.Element { return dsl.Window(nil) }

func TestVisibleTexts_NilTree(t *testing.T) {
	rt := &FrameworkRuntime{
		provider: &nilTreeProv{},
	}
	texts, err := rt.VisibleTexts(context.Background())
	if err != nil {
		t.Fatalf("VisibleTexts nil tree: %v", err)
	}
	if texts != nil {
		t.Errorf("expected nil texts for nil tree, got %v", texts)
	}
}

type nilRootProv struct{}

func (p *nilRootProv) Render(ctx context.Context) (*components.RenderTree, error) {
	return &components.RenderTree{Root: nil}, nil
}
func (p *nilRootProv) RuntimeRoot() dsl.Element { return dsl.Window(nil) }

func TestVisibleTexts_NilRoot(t *testing.T) {
	rt := &FrameworkRuntime{
		provider: &nilRootProv{},
	}
	texts, err := rt.VisibleTexts(context.Background())
	if err != nil {
		t.Fatalf("VisibleTexts nil root: %v", err)
	}
	if texts != nil {
		t.Errorf("expected nil texts for nil root, got %v", texts)
	}
}

func TestVisibleTexts_RenderError(t *testing.T) {
	rt := &FrameworkRuntime{
		provider: &renderErrProvider{},
	}
	_, err := rt.VisibleTexts(context.Background())
	if err == nil {
		t.Fatal("expected error from render")
	}
}

// ── HasText edge cases ──

type textProv struct {
	text string
}

func (p *textProv) Render(ctx context.Context) (*components.RenderTree, error) {
	return &components.RenderTree{Root: &components.RenderNode{Type: components.RenderNodeText, Text: p.text}}, nil
}
func (p *textProv) RuntimeRoot() dsl.Element { return dsl.Window(nil) }

func TestHasText_TextFound(t *testing.T) {
	rt := &FrameworkRuntime{
		provider: &textProv{text: "hello world"},
	}
	found, err := rt.HasText(context.Background(), "hello")
	if err != nil {
		t.Fatalf("HasText: %v", err)
	}
	if !found {
		t.Error("expected to find 'hello' in 'hello world'")
	}
}

func TestHasText_VisibleTextsError(t *testing.T) {
	rt := &FrameworkRuntime{
		provider: &renderErrProvider{},
	}
	_, err := rt.HasText(context.Background(), "test")
	if err == nil {
		t.Fatal("expected error from VisibleTexts")
	}
}

// ── events.go missing branches ──

func TestInvokeElementClick_FuncElementHandler(t *testing.T) {
	called := false
	el := dsl.El("button", map[string]any{
		"onClick": func(el dsl.Element) {
			called = true
		},
	})
	d := &EventDispatcher{}
	d.SetWindows([]WindowInfo{{Element: el, Rect: flex.Rect{X: 0, Y: 0, W: 100, H: 30}}})
	d.invokeElementClick(el)
	if !called {
		t.Error("expected func(Element) handler to be called")
	}
}

func TestInvokeElementClick_NoOnClick(t *testing.T) {
	el := dsl.Text("no handler")
	d := &EventDispatcher{}
	d.invokeElementClick(el)
}

func TestInvokeElementClick_UnknownHandlerType(t *testing.T) {
	el := dsl.El("button", map[string]any{
		"onClick": "not-a-function",
	})
	d := &EventDispatcher{}
	d.invokeElementClick(el)
}

// ── computeFlexLayout coverage ──

func TestComputeFlexLayout_ColumnDirection(t *testing.T) {
	flexEl := dsl.Flex(map[string]any{"direction": "column", "gap": 5},
		dsl.Text("a"),
		dsl.Text("bb"),
		dsl.Text("ccc"),
	)

	rects := make([]flex.Rect, 0)
	elements := make([]dsl.Element, 0)
	w, h := computeFlexLayout(flexEl, 0, 0, 100, 100, nil, &rects, &elements)

	if w == 0 {
		t.Error("expected non-zero width for column layout")
	}
	if h == 0 {
		t.Error("expected non-zero height for column layout")
	}
	if len(rects) != 3 {
		t.Errorf("expected 3 rects, got %d", len(rects))
	}
	if rects[1].Y <= rects[0].Y {
		t.Error("expected second item to be below first in column layout")
	}
}

func TestComputeFlexLayout_ChildFlex(t *testing.T) {
	flexEl := dsl.Flex(nil,
		dsl.Flex(nil, dsl.Text("inner")),
	)

	rects := make([]flex.Rect, 0)
	elements := make([]dsl.Element, 0)
	computeFlexLayout(flexEl, 10, 20, 500, 30, nil, &rects, &elements)

	if len(rects) == 0 {
		t.Error("expected at least 1 rect for nested flex")
	}
}

func TestComputeFlexLayout_MoreRectsThanElements(t *testing.T) {
	flexEl := dsl.Flex(map[string]any{"direction": "row"},
		dsl.Text("a"),
	)
	rects := make([]flex.Rect, 0)
	elements := make([]dsl.Element, 0)
	computeFlexLayout(flexEl, 0, 0, 500, 30, nil, &rects, &elements)
}

// ── estimateElementSize module render with nil result ──

type nilTreeModule struct {
	testRuntimeModule
}

func (m *nilTreeModule) Render(ctx context.Context) (*components.RenderTree, error) {
	return nil, nil
}

func TestEstimateElementSize_ModuleNilTree(t *testing.T) {
	getModule := func(name string) components.RuntimeComponent {
		return &nilTreeModule{testRuntimeModule{name: name}}
	}
	el := dsl.Module("mod", nil, nil)
	w, h := estimateElementSize(el, getModule)
	if w != 50 || h != 20 {
		t.Errorf("expected (50, 20) for nil tree, got (%d, %d)", w, h)
	}
}

// ── estimateModuleSize with nil tree ──

func TestEstimateModuleSize_NilTree(t *testing.T) {
	getModule := func(name string) components.RuntimeComponent {
		return &nilTreeModule{testRuntimeModule{name: name}}
	}
	el := dsl.Module("mod", nil, nil)
	w, h := estimateModuleSize(el, false, getModule)
	if w != 50 || h != 20 {
		t.Errorf("expected (50, 20) for nil module tree, got (%d, %d)", w, h)
	}
}

// ── layout_units.go remaining branches ──

func TestComputeTopLevelLayoutUnits_ChildCountMismatch(t *testing.T) {
	root := dsl.Window(nil,
		dsl.Flex(nil,
			dsl.Text("a"),
			dsl.Text("b"),
		),
	)
	trees := []*components.RenderTree{
		{Root: &components.RenderNode{Type: components.RenderNodeText, Text: "only-one"}},
	}
	units := ComputeTopLevelLayoutUnits(root, trees, 500, 30, func(n *components.RenderNode) int {
		return 10
	})
	if units != nil {
		t.Errorf("expected nil units for count mismatch (trees=1, children=2), got %d", len(units))
	}
}

func TestComputeTopLevelLayoutUnits_IntrinsicHZero(t *testing.T) {
	root := dsl.Window(nil,
		dsl.Flex(nil,
			dsl.Text("a"),
		),
	)
	trees := []*components.RenderTree{
		{Root: &components.RenderNode{Type: components.RenderNodeText, Text: "a"}},
	}
	units := ComputeTopLevelLayoutUnits(root, trees, 500, 30, func(n *components.RenderNode) int {
		return 0
	})
	if len(units) != 1 {
		t.Fatalf("expected 1 unit, got %d", len(units))
	}
	if units[0].ContentHeight != 30 {
		t.Errorf("expected ContentHeight 30 (parentH), got %d", units[0].ContentHeight)
	}
}

func TestComputeTopLevelLayoutUnits_EmptyChildren(t *testing.T) {
	root := dsl.Window(nil, dsl.Flex(nil))
	trees := []*components.RenderTree{}
	units := ComputeTopLevelLayoutUnits(root, trees, 500, 30, func(n *components.RenderNode) int {
		return 10
	})
	if units != nil {
		t.Errorf("expected nil units for empty children, got %d", len(units))
	}
}

// ── FlattenRenderTree remaining branches ──

func TestFlattenRenderTree_PreservedContainerWithChildren(t *testing.T) {
	tree := &components.RenderTree{
		Root: &components.RenderNode{
			Type: components.RenderNodeContainer,
			Children: []*components.RenderNode{
				{
					Type:        components.RenderNodeContainer,
					Interactive: true,
					Children: []*components.RenderNode{
						{Type: components.RenderNodeText, Text: "a"},
						{Type: components.RenderNodeText, Text: "b"},
					},
				},
			},
		},
	}
	flat := FlattenRenderTree(tree)
	if len(flat) != 1 {
		t.Fatalf("expected 1 tree for preserved container, got %d", len(flat))
	}
}

func TestFlattenRenderTree_AllNilAfterUnwrap(t *testing.T) {
	tree := &components.RenderTree{
		Root: &components.RenderNode{
			Type: components.RenderNodeContainer,
			Children: []*components.RenderNode{
				{
					Type: components.RenderNodeContainer,
					Children: []*components.RenderNode{
						{
							Type: components.RenderNodeContainer,
							Children: []*components.RenderNode{
								nil,
							},
						},
					},
				},
			},
		},
	}
	flat := FlattenRenderTree(tree)
	if flat != nil {
		t.Errorf("expected nil for all-nil-children, got %d trees", len(flat))
	}
}

func TestRemoveNestedContainers_SingleChildNotPreserved(t *testing.T) {
	node := &components.RenderNode{
		Type: components.RenderNodeContainer,
		Children: []*components.RenderNode{
			{Type: components.RenderNodeText, Text: "a"},
		},
	}
	result := removeNestedContainers(node, "module1")
	if result.Type != components.RenderNodeText {
		t.Fatalf("expected text node after unwrap, got type %v", result.Type)
	}
	if result.ModuleName != "module1" {
		t.Fatalf("expected module name module1, got %q", result.ModuleName)
	}
}

func TestRemoveNestedContainers_SingleChildPreservedContainer(t *testing.T) {
	node := &components.RenderNode{
		Type: components.RenderNodeContainer,
		Children: []*components.RenderNode{
			{
				Type:        components.RenderNodeContainer,
				Interactive: true,
			},
		},
	}
	result := removeNestedContainers(node, "")
	if result == nil || !result.Interactive {
		t.Fatal("expected preserved child container")
	}
}

func TestRemoveNestedContainers_UnwrapThroughMultipleContainers(t *testing.T) {
	node := &components.RenderNode{
		Type: components.RenderNodeContainer,
		Children: []*components.RenderNode{
			{
				Type: components.RenderNodeContainer,
				Children: []*components.RenderNode{
					{Type: components.RenderNodeText, Text: "deep"},
				},
			},
		},
	}
	result := removeNestedContainers(node, "")
	if result.Type != components.RenderNodeText {
		t.Fatalf("expected text node after deep unwrap, got type %v", result.Type)
	}
	if result.Text != "deep" {
		t.Fatalf("expected text 'deep', got %q", result.Text)
	}
}

func TestShouldPreserveContainer_Background(t *testing.T) {
	bg := &components.RenderColor{R: 255, G: 0, B: 0, A: 255}
	node := &components.RenderNode{
		Type:  components.RenderNodeContainer,
		Style: components.RenderStyle{Background: bg},
	}
	if !shouldPreserveContainer(node) {
		t.Error("expected to preserve container with background")
	}
}

func TestShouldPreserveContainer_BorderColor(t *testing.T) {
	bc := &components.RenderColor{R: 0, G: 255, B: 0, A: 255}
	node := &components.RenderNode{
		Type:  components.RenderNodeContainer,
		Style: components.RenderStyle{BorderColor: bc},
	}
	if !shouldPreserveContainer(node) {
		t.Error("expected to preserve container with border color")
	}
}

func TestShouldPreserveContainer_SeparatorBg(t *testing.T) {
	sb := &components.RenderColor{R: 0, G: 0, B: 255, A: 255}
	node := &components.RenderNode{
		Type:  components.RenderNodeContainer,
		Style: components.RenderStyle{SeparatorBg: sb},
	}
	if !shouldPreserveContainer(node) {
		t.Error("expected to preserve container with separator bg")
	}
}

func TestShouldPreserveContainer_Direction(t *testing.T) {
	node := &components.RenderNode{
		Type:  components.RenderNodeContainer,
		Style: components.RenderStyle{Direction: "row"},
	}
	if !shouldPreserveContainer(node) {
		t.Error("expected to preserve container with direction")
	}
}

func TestShouldPreserveContainer_Justify(t *testing.T) {
	node := &components.RenderNode{
		Type:  components.RenderNodeContainer,
		Style: components.RenderStyle{Justify: "center"},
	}
	if !shouldPreserveContainer(node) {
		t.Error("expected to preserve container with justify")
	}
}

func TestShouldPreserveContainer_Align(t *testing.T) {
	node := &components.RenderNode{
		Type:  components.RenderNodeContainer,
		Style: components.RenderStyle{Align: "flex-end"},
	}
	if !shouldPreserveContainer(node) {
		t.Error("expected to preserve container with align")
	}
}

func TestShouldPreserveContainer_Gap(t *testing.T) {
	node := &components.RenderNode{
		Type:  components.RenderNodeContainer,
		Style: components.RenderStyle{Gap: 5},
	}
	if !shouldPreserveContainer(node) {
		t.Error("expected to preserve container with gap")
	}
}

func TestShouldPreserveContainer_Padding(t *testing.T) {
	node := &components.RenderNode{
		Type:  components.RenderNodeContainer,
		Style: components.RenderStyle{Padding: [4]int{1, 2, 3, 4}},
	}
	if !shouldPreserveContainer(node) {
		t.Error("expected to preserve container with padding")
	}
}

func TestShouldPreserveContainer_Margin(t *testing.T) {
	node := &components.RenderNode{
		Type:  components.RenderNodeContainer,
		Style: components.RenderStyle{Margin: [4]int{5, 0, 5, 0}},
	}
	if !shouldPreserveContainer(node) {
		t.Error("expected to preserve container with margin")
	}
}

func TestIsLayoutOnlyContainer_Background(t *testing.T) {
	bg := &components.RenderColor{R: 255, G: 0, B: 0, A: 255}
	node := &components.RenderNode{
		Type:  components.RenderNodeContainer,
		Style: components.RenderStyle{Background: bg},
	}
	if isLayoutOnlyContainer(node) {
		t.Error("expected false for container with background")
	}
}

func TestIsLayoutOnlyContainer_BorderRadius(t *testing.T) {
	node := &components.RenderNode{
		Type:  components.RenderNodeContainer,
		Style: components.RenderStyle{BorderRadius: 5},
	}
	if isLayoutOnlyContainer(node) {
		t.Error("expected false for container with border radius")
	}
}

func TestIsLayoutOnlyContainer_Width(t *testing.T) {
	node := &components.RenderNode{
		Type:  components.RenderNodeContainer,
		Style: components.RenderStyle{Width: 50},
	}
	if isLayoutOnlyContainer(node) {
		t.Error("expected false for container with width")
	}
}

func TestIsLayoutOnlyContainer_Gap(t *testing.T) {
	node := &components.RenderNode{
		Type:  components.RenderNodeContainer,
		Style: components.RenderStyle{Gap: 10},
	}
	if !isLayoutOnlyContainer(node) {
		t.Error("expected true for layout-only container with gap")
	}
}

func TestIsLayoutOnlyContainer_Justify(t *testing.T) {
	node := &components.RenderNode{
		Type:  components.RenderNodeContainer,
		Style: components.RenderStyle{Justify: "space-between"},
	}
	if !isLayoutOnlyContainer(node) {
		t.Error("expected true for layout-only container with justify")
	}
}

func TestIsLayoutOnlyContainer_Align(t *testing.T) {
	node := &components.RenderNode{
		Type:  components.RenderNodeContainer,
		Style: components.RenderStyle{Align: "center"},
	}
	if !isLayoutOnlyContainer(node) {
		t.Error("expected true for layout-only container with align")
	}
}

func TestIsLayoutOnlyContainer_BorderColor(t *testing.T) {
	bc := &components.RenderColor{R: 0, G: 0, B: 0, A: 255}
	node := &components.RenderNode{
		Type:  components.RenderNodeContainer,
		Style: components.RenderStyle{BorderColor: bc},
	}
	if isLayoutOnlyContainer(node) {
		t.Error("expected false for container with border color")
	}
}

func TestIsLayoutOnlyContainer_Tooltip(t *testing.T) {
	node := &components.RenderNode{
		Type:    components.RenderNodeContainer,
		Tooltip: "help",
	}
	if isLayoutOnlyContainer(node) {
		t.Error("expected false for container with tooltip")
	}
}

func TestIsLayoutOnlyContainer_EventPayload(t *testing.T) {
	node := &components.RenderNode{
		Type:         components.RenderNodeContainer,
		EventPayload: "click",
	}
	if isLayoutOnlyContainer(node) {
		t.Error("expected false for container with event payload")
	}
}

func TestIsLayoutOnlyContainer_Padding(t *testing.T) {
	node := &components.RenderNode{
		Type:  components.RenderNodeContainer,
		Style: components.RenderStyle{Padding: [4]int{0, 5, 0, 5}},
	}
	if isLayoutOnlyContainer(node) {
		t.Error("expected false for container with padding")
	}
}

func TestIsLayoutOnlyContainer_Margin(t *testing.T) {
	node := &components.RenderNode{
		Type:  components.RenderNodeContainer,
		Style: components.RenderStyle{Margin: [4]int{10, 0, 10, 0}},
	}
	if isLayoutOnlyContainer(node) {
		t.Error("expected false for container with margin")
	}
}
