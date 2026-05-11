package ui

import (
	"bytes"
	"context"
	"image"
	"log/slog"
	"strings"
	"testing"
	"time"

	"golang.org/x/image/font"

	display "toolkit/displayer"
	dsl "toolkit/dsl"
	flex "toolkit/flex"
	"toolkit/flux"
	"toolkit/log"
	renderpkg "toolkit/render"
	"toolkit/ui/components"
)

func TestClickPayloadForButton_VolumeScroll(t *testing.T) {
	if got := clickPayloadForButton("volume", "toggle", 4); got != "up" {
		t.Fatalf("expected up, got %q", got)
	}
	if got := clickPayloadForButton("volume", "toggle", 5); got != "down" {
		t.Fatalf("expected down, got %q", got)
	}
}

func TestClickPayloadForButton_MicrophoneScroll(t *testing.T) {
	if got := clickPayloadForButton("microphone", "toggle", 4); got != "up" {
		t.Fatalf("expected up, got %q", got)
	}
	if got := clickPayloadForButton("microphone", "toggle", 5); got != "down" {
		t.Fatalf("expected down, got %q", got)
	}
}

func TestClickPayloadForButton_NonAudioAndNormalClick(t *testing.T) {
	if got := clickPayloadForButton("workspace", "1", 4); got != "1" {
		t.Fatalf("expected unchanged payload, got %q", got)
	}
	if got := clickPayloadForButton("volume", "toggle", 1); got != "toggle" {
		t.Fatalf("expected toggle for regular click, got %q", got)
	}
	if got := clickPayloadForButton("volume", "", 4); got != "" {
		t.Fatalf("expected empty payload, got %q", got)
	}
}

func TestParseHexRenderColor(t *testing.T) {
	tests := []struct {
		name  string
		in    string
		want  components.RenderColor
		valid bool
	}{
		{
			name:  "rgb with hash",
			in:    "#112233",
			want:  mustParseHexRenderColor("#112233ff"),
			valid: true,
		},
		{
			name:  "rgba without hash",
			in:    "11223344",
			want:  mustParseHexRenderColor("#11223344"),
			valid: true,
		},
		{
			name:  "uppercase hex",
			in:    "#A1B2C3D4",
			want:  mustParseHexRenderColor("#a1b2c3d4"),
			valid: true,
		},
		{name: "reject short rgb", in: "#abc", valid: false},
		{name: "reject short rgba", in: "#abcd", valid: false},
		{name: "reject bad length", in: "#1122334", valid: false},
		{name: "reject non-hex", in: "#11223z", valid: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseHexRenderColor(tt.in)
			if ok != tt.valid {
				t.Fatalf("valid mismatch: got %v want %v", ok, tt.valid)
			}
			if !tt.valid {
				return
			}
			if got != tt.want {
				t.Fatalf("color mismatch: got %+v want %+v", got, tt.want)
			}
		})
	}
}

func TestParseThemeRenderColorInvalidLogsAndFallsBack(t *testing.T) {
	var buf bytes.Buffer
	log.Init(&buf, slog.LevelWarn)

	fallback := mustParseHexRenderColor("#1e1e1eff")
	got := parseThemeRenderColor("#xyz", "Background", fallback)
	if got != fallback {
		t.Fatalf("expected fallback color, got %+v", got)
	}

	out := buf.String()
	if !strings.Contains(out, "invalid theme color") {
		t.Fatalf("expected warning log, got %q", out)
	}
	if !strings.Contains(out, `"field":"Background"`) {
		t.Fatalf("expected field in warning log, got %q", out)
	}
}

func TestEffectiveModuleGap_UsesInnerFlexGap(t *testing.T) {
	root := dsl.Window(map[string]any{"width": 1920, "height": 30},
		dsl.Flex(map[string]any{"direction": "row", "justify": "space-between", "gap": 0},
			dsl.Text("left"),
			dsl.Flex(map[string]any{"direction": "row", "justify": "flex-start", "gap": 7},
				dsl.Text("a"),
				dsl.Text("b"),
			),
		),
	)

	if got := effectiveModuleGap(root); got != 7 {
		t.Fatalf("expected module gap 7, got %d", got)
	}
}

func TestEffectiveModuleGap_NoInnerFlex(t *testing.T) {
	root := dsl.Window(map[string]any{"width": 1920, "height": 30},
		dsl.Flex(map[string]any{"direction": "row", "justify": "space-between", "gap": 0},
			dsl.Text("left"),
			dsl.Text("right"),
		),
	)

	if got := effectiveModuleGap(root); got != 0 {
		t.Fatalf("expected module gap 0, got %d", got)
	}
}

func TestAutomationStepsPathFromEnv(t *testing.T) {
	t.Setenv("toolkit_test_steps_file", "")
	t.Setenv("UI_TOOLKIT_TEST_STEPS_FILE", "")
	if got := automationStepsPathFromEnv(); got != "" {
		t.Fatalf("expected empty path, got %q", got)
	}

	t.Setenv("UI_TOOLKIT_TEST_STEPS_FILE", "upper.json")
	if got := automationStepsPathFromEnv(); got != "upper.json" {
		t.Fatalf("expected upper env path, got %q", got)
	}

	t.Setenv("toolkit_test_steps_file", "lower.json")
	if got := automationStepsPathFromEnv(); got != "lower.json" {
		t.Fatalf("expected lower env to win, got %q", got)
	}
}

type testRuntimeProvider struct {
	renderCalls         int
	registerRenderCalls int
}

func (p *testRuntimeProvider) Render(_ context.Context) (*components.RenderTree, error) {
	p.renderCalls++
	return &components.RenderTree{Root: &components.RenderNode{Type: components.RenderNodeContainer}}, nil
}

func (p *testRuntimeProvider) RuntimeRoot() dsl.Element { return dsl.Window(nil) }

func (p *testRuntimeProvider) RegisterComponents(registrar components.ComponentRegistrar) {
	p.registerRenderCalls = p.renderCalls
	registrar.Register("demo-input", &testStateComponent{state: components.ComponentState{ID: "demo-input"}})
}

type testStateComponent struct {
	state components.ComponentState
}

func (c *testStateComponent) ID() string { return c.state.ID }
func (c *testStateComponent) Render(context.Context) (*components.RenderTree, error) {
	return &components.RenderTree{Root: &components.RenderNode{Type: components.RenderNodeContainer}}, nil
}
func (c *testStateComponent) Start(context.Context, components.ModuleHost) error { return nil }
func (c *testStateComponent) Stop() error                                        { return nil }
func (c *testStateComponent) HandleEvent(context.Context, components.UIEvent) bool {
	return false
}
func (c *testStateComponent) SetState(_ context.Context, patch components.ComponentStatePatch) error {
	if patch.Value != nil {
		c.state.Value = patch.Value
	}
	return nil
}
func (c *testStateComponent) GetState() components.ComponentState { return c.state }

type testSurface struct{}

func (testSurface) SetSize(int, int) error     { return nil }
func (testSurface) SetPosition(int, int) error { return nil }
func (testSurface) Show() error                { return nil }
func (testSurface) Hide() error                { return nil }
func (testSurface) Invalidate() error          { return nil }
func (testSurface) Close() error               { return nil }
func (testSurface) Update(image.Image, []renderpkg.ClickRegion, func(int, int) error, func(int, int, string)) error {
	return nil
}
func (testSurface) GetWidth() int  { return 100 }
func (testSurface) GetHeight() int { return 30 }
func (testSurface) GetWindow() any { return nil }

type testBackend struct{}

func (testBackend) Init(*display.Config) error { return nil }
func (testBackend) CreateBar(display.BarOptions) (display.BarSurface, error) {
	return testSurface{}, nil
}
func (testBackend) CreateTrayWindow(display.BarOptions) (display.BarSurface, error) {
	return testSurface{}, nil
}
func (testBackend) ProcessEvents(ctx context.Context) error { <-ctx.Done(); return context.Canceled }
func (testBackend) ProcessTrayEvents() error                { return nil }
func (testBackend) Close() error                            { return nil }
func (testBackend) Name() string                            { return "test" }
func (testBackend) SetClickHandler(func(interface{}) error) {}
func (testBackend) SetKeyHandler(func(uint32) error)        {}

type testCanvasRenderer struct{}

func (testCanvasRenderer) Theme() renderpkg.ThemeConfig                            { return renderpkg.ThemeConfig{} }
func (testCanvasRenderer) SetTheme(renderpkg.ThemeConfig)                          {}
func (testCanvasRenderer) MeasureNode(*components.RenderNode) int                  { return 0 }
func (testCanvasRenderer) MeasureNodeDimensions(*components.RenderNode) (int, int) { return 0, 0 }
func (testCanvasRenderer) Image([]*components.RenderTree, int, int, *components.RenderColor, *components.RenderColor, []components.LayoutUnit) (*image.RGBA, []renderpkg.ClickRegion, error) {
	return image.NewRGBA(image.Rect(0, 0, 100, 30)), nil, nil
}

func TestRun_RegistersComponentsAfterFirstRender(t *testing.T) {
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
	done := make(chan error, 1)
	go func() { done <- rt.Run(ctx) }()
	time.Sleep(20 * time.Millisecond)
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("run failed: %v", err)
	}

	if provider.registerRenderCalls == 0 {
		t.Fatalf("expected RegisterComponents to run after at least one render")
	}
	if !rt.HasComponent("demo-input") {
		t.Fatalf("expected demo-input to be registered")
	}
}

func TestClick_ButtonInvokesRegisteredHandler(t *testing.T) {
	components.ResetClickHandlers()
	t.Cleanup(components.ResetClickHandlers)

	clicked := make(chan struct{}, 1)
	components.RegisterClickHandler("Close", func() {
		clicked <- struct{}{}
	})

	rt := &FrameworkRuntime{
		componentRegistry: map[string]components.StateComponent{
			"demo-close": &testStateComponent{state: components.ComponentState{ID: "demo-close", Type: "button", Value: "Close"}},
		},
	}

	if err := rt.Click("demo-close"); err != nil {
		t.Fatalf("click failed: %v", err)
	}

	select {
	case <-clicked:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("expected button click handler to be invoked")
	}
}

func TestGetStateAndHasComponent_Fallbacks(t *testing.T) {
	store := flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.ComponentStateReducer)))
	store.Dispatch(flux.ComponentSetStateAction("from-flux", components.ComponentStatePatch{Value: "flux"}))

	rt := &FrameworkRuntime{
		store:             store,
		componentRegistry: make(map[string]components.StateComponent),
	}
	rt.Register("from-registry", &testStateComponent{state: components.ComponentState{ID: "from-registry", Value: "registry"}})

	fluxState, ok := rt.GetState("from-flux")
	if !ok || fluxState.Value != "flux" {
		t.Fatalf("expected flux fallback state, got ok=%v value=%v", ok, fluxState.Value)
	}

	registryState, ok := rt.GetState("from-registry")
	if !ok || registryState.Value != "registry" {
		t.Fatalf("expected registry fallback state, got ok=%v value=%v", ok, registryState.Value)
	}

	if !rt.HasComponent("from-registry") {
		t.Fatalf("expected registry component to be found")
	}
	if !rt.HasComponent("from-flux") {
		t.Fatalf("expected flux component fallback to be found")
	}
}

// ── Pure function tests ──

func TestDefaultRuntimeStyle(t *testing.T) {
	rs := defaultRuntimeStyle()
	if rs.Position != "top" {
		t.Errorf("position = %q, want top", rs.Position)
	}
	if rs.Height != 30 {
		t.Errorf("height = %d, want 30", rs.Height)
	}
	if rs.MaxUpdateHz != 30 {
		t.Errorf("maxUpdateHz = %d, want 30", rs.MaxUpdateHz)
	}
	if rs.WindowRole != display.WindowRoleBar {
		t.Errorf("windowRole = %v, want Bar", rs.WindowRole)
	}
}

func TestToInt(t *testing.T) {
	tests := []struct {
		name  string
		input any
		want  int
		ok    bool
	}{
		{"nil", nil, 0, false},
		{"empty string", "", 0, false},
		{"non-numeric string", "42", 0, false},
		{"int32", int32(7), 7, true},
		{"int64", int64(8), 8, true},
		{"float64", 3.14, 3, true},
		{"int", 10, 10, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := toInt(tt.input)
			if ok != tt.ok || got != tt.want {
				t.Errorf("toInt(%v) = (%d, %v), want (%d, %v)", tt.input, got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestToDisplayPositionTopBottom(t *testing.T) {
	if got := toDisplayPosition("top"); got != display.PositionTop {
		t.Errorf("toDisplayPosition(top) = %v, want PositionTop", got)
	}
	if got := toDisplayPosition("bottom"); got != display.PositionBottom {
		t.Errorf("toDisplayPosition(bottom) = %v, want PositionBottom", got)
	}
	if got := toDisplayPosition("left"); got != display.PositionLeft {
		t.Errorf("toDisplayPosition(left) = %v, want PositionLeft", got)
	}
	if got := toDisplayPosition("right"); got != display.PositionRight {
		t.Errorf("toDisplayPosition(right) = %v, want PositionRight", got)
	}
	if got := toDisplayPosition("unknown"); got != display.PositionTop {
		t.Errorf("toDisplayPosition(unknown) = %v, want PositionTop", got)
	}
}

func TestResolveBackendType(t *testing.T) {
	if got, _ := resolveBackendType(display.DisplayX11); got != display.DisplayX11 {
		t.Errorf("resolveBackendType(x11) = %q, want x11", got)
	}
	if got, _ := resolveBackendType(display.DisplayPNG); got != display.DisplayPNG {
		t.Errorf("resolveBackendType(png) = %q, want png", got)
	}
	if got, _ := resolveBackendType(""); got != display.DisplayX11 {
		t.Errorf("resolveBackendType(\"\") = %q, want x11", got)
	}
}

func TestParseThemeRenderColorMissing(t *testing.T) {
	fallback := mustParseHexRenderColor("#ffffffff")
	got := parseThemeRenderColor("", "Background", fallback)
	if got != fallback {
		t.Errorf("expected fallback for empty string")
	}
}

func TestParseHexRenderColorMissingHash(t *testing.T) {
	// 8-char string without # → treated as color code
	got, ok := parseHexRenderColor("AABBCCDD")
	if !ok {
		t.Error("expected valid parse")
	}
	want := mustParseHexRenderColor("#aabbccdd")
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestRuntimeStyleFromRoot(t *testing.T) {
	root := dsl.Window(map[string]any{
		"x":             100,
		"y":             200,
		"width":         800,
		"height":        40,
		"position":      "bottom",
		"backendTarget": "png",
		"font":          "Monospace",
		"windowRole":    "panel",
		"windowName":    "mybar",
		"maxUpdateHz":   60,
	})
	rs := runtimeStyleFromRoot(root)
	if rs.Position != "bottom" {
		t.Errorf("position = %q, want bottom", rs.Position)
	}
	if rs.Height != 40 {
		t.Errorf("height = %d, want 40", rs.Height)
	}
	if rs.BackendTarget != "png" {
		t.Errorf("backendTarget = %q, want png", rs.BackendTarget)
	}
	if rs.Font != "Monospace" {
		t.Errorf("font = %q, want Monospace", rs.Font)
	}
	if rs.WindowName != "mybar" {
		t.Errorf("windowName = %q, want mybar", rs.WindowName)
	}
	if rs.MaxUpdateHz != 60 {
		t.Errorf("maxUpdateHz = %d, want 60", rs.MaxUpdateHz)
	}
}

func TestIsFluxRenderRelevant(t *testing.T) {
	if !isFluxRenderRelevant(flux.Action{Type: flux.ActionComponentSetState}) {
		t.Error("ComponentSetState should be relevant")
	}
	if !isFluxRenderRelevant(flux.Action{Type: flux.ActionFocusSet}) {
		t.Error("FocusSet should be relevant")
	}
	if !isFluxRenderRelevant(flux.Action{Type: flux.ActionFocusClear}) {
		t.Error("FocusClear should be relevant")
	}
	if isFluxRenderRelevant(flux.Action{Type: "unknown"}) {
		t.Error("unknown action should not be relevant")
	}
}

func TestFocusedFromFlux(t *testing.T) {
	store := flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.FocusReducer)))
	rt := &FrameworkRuntime{store: store}
	_, ok := rt.focusedFromFlux()
	if ok {
		t.Error("expected no focus without focused state")
	}

	store.Dispatch(flux.Action{Type: flux.ActionFocusSet, Payload: "input1"})
	focused, ok := rt.focusedFromFlux()
	if !ok || focused != "input1" {
		t.Errorf("expected focused=input1, got ok=%v id=%q", ok, focused)
	}
}

func TestApplyFluxComponentState(t *testing.T) {
	rt := &FrameworkRuntime{componentRegistry: make(map[string]components.StateComponent)}
	rt.Register("comp1", &testStateComponent{state: components.ComponentState{ID: "comp1", Value: "old"}})

	rt.store = flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.ComponentStateReducer)))
	rt.store.Dispatch(flux.ComponentSetStateAction("comp1", components.ComponentStatePatch{Value: "new"}))
	rt.store.Dispatch(flux.ComponentSetStateAction("comp2", components.ComponentStatePatch{Value: "new"}))

	stateSnapshot := rt.store.GetState()
	rt.applyFluxComponentState(stateSnapshot)

	state, _ := rt.GetState("comp1")
	if state.Value != "new" {
		t.Errorf("comp1 value = %q, want new", state.Value)
	}
}

func TestApplyFluxAction(t *testing.T) {
	rt := &FrameworkRuntime{componentRegistry: make(map[string]components.StateComponent)}
	rt.Register("comp1", &testStateComponent{state: components.ComponentState{ID: "comp1", Value: "old"}})
	rt.store = flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.ComponentStateReducer)))
	rt.store.Dispatch(flux.ComponentSetStateAction("comp1", components.ComponentStatePatch{Value: "new"}))

	rt.applyFluxAction()

	state, _ := rt.GetState("comp1")
	if state.Value != "new" {
		t.Errorf("comp1 value = %q, want new", state.Value)
	}
}

func TestRegisterNilOrEmpty(t *testing.T) {
	rt := &FrameworkRuntime{componentRegistry: make(map[string]components.StateComponent)}
	rt.Register("", &testStateComponent{})
	if rt.HasComponent("") {
		t.Error("empty id should not be registered")
	}
	rt.Register("test", nil)
	if rt.HasComponent("test") {
		t.Error("nil component should not be registered")
	}
}

func TestModuleLeftBound(t *testing.T) {
	regions := []renderpkg.ClickRegion{
		{ModuleName: "a", Bounds: image.Rect(0, 0, 50, 30)},
		{ModuleName: "b", Bounds: image.Rect(50, 0, 100, 30)},
	}
	x, ok := moduleLeftBound(regions, "b")
	if !ok {
		t.Fatal("expected to find module left bound")
	}
	if x != 50 {
		t.Errorf("moduleLeftBound = %d, want 50", x)
	}
	_, ok = moduleLeftBound(regions, "nonexistent")
	if ok {
		t.Error("expected false for nonexistent module")
	}
}

type testRuntimeModule struct {
	name string
	text string
}

func (m *testRuntimeModule) Render(ctx context.Context) (*components.RenderTree, error) {
	return &components.RenderTree{
		Root: &components.RenderNode{Type: components.RenderNodeText, Text: m.text},
	}, nil
}
func (m *testRuntimeModule) Start(ctx context.Context, host components.ModuleHost) error { return nil }
func (m *testRuntimeModule) Stop() error                                                 { return nil }
func (m *testRuntimeModule) HandleEvent(ctx context.Context, ev components.UIEvent) bool {
	return false
}

func TestRenderFrame(t *testing.T) {
	provider := &testRuntimeProvider{}
	rt := &FrameworkRuntime{
		provider:       provider,
		style:          RuntimeStyle{Height: 30},
		surface:        testSurface{},
		canvasRenderer: testCanvasRenderer{},
	}
	err := rt.RenderFrame(context.Background())
	if err != nil {
		t.Fatalf("RenderFrame error: %v", err)
	}
}

func TestRenderFrameNegativeWidth(t *testing.T) {
	provider := &testRuntimeProvider{}
	rt := &FrameworkRuntime{
		provider:       provider,
		style:          RuntimeStyle{Height: 30},
		surface:        &testSurfaceWidth{w: 0, h: 30},
		canvasRenderer: testCanvasRenderer{},
	}
	err := rt.RenderFrame(context.Background())
	if err != nil {
		t.Fatalf("RenderFrame error: %v", err)
	}
}

type testSurfaceWidth struct {
	w, h int
}

func (s *testSurfaceWidth) SetSize(int, int) error     { return nil }
func (s *testSurfaceWidth) SetPosition(int, int) error { return nil }
func (s *testSurfaceWidth) Show() error                { return nil }
func (s *testSurfaceWidth) Hide() error                { return nil }
func (s *testSurfaceWidth) Invalidate() error          { return nil }
func (s *testSurfaceWidth) Close() error               { return nil }
func (s *testSurfaceWidth) Update(image.Image, []renderpkg.ClickRegion, func(int, int) error, func(int, int, string)) error {
	return nil
}
func (s *testSurfaceWidth) GetWidth() int  { return s.w }
func (s *testSurfaceWidth) GetHeight() int { return s.h }
func (s *testSurfaceWidth) GetWindow() any { return nil }

func TestEffectiveModuleGapMultipleFlexes(t *testing.T) {
	root := dsl.Window(map[string]any{"width": 1920, "height": 30},
		dsl.Flex(map[string]any{"direction": "row", "justify": "space-between", "gap": 0},
			dsl.Text("left"),
			dsl.Flex(map[string]any{"direction": "row", "justify": "flex-start", "gap": 3},
				dsl.Text("a"),
			),
			dsl.Flex(map[string]any{"direction": "row", "justify": "flex-start", "gap": 7},
				dsl.Text("b"),
			),
		),
	)
	if got := effectiveModuleGap(root); got != 3 {
		t.Fatalf("expected first inner flex gap 3, got %d", got)
	}
}

// ── events.go tests ──

func TestEventDispatcher_NewEventDispatcher(t *testing.T) {
	clicked := false
	d := NewEventDispatcher(func(el dsl.Element) error { clicked = true; return nil }, nil)
	if d == nil {
		t.Fatal("expected non-nil dispatcher")
	}
	_ = clicked
}

func TestEventDispatcher_SetWindows(t *testing.T) {
	d := NewEventDispatcher(nil, nil)
	d.SetWindows([]WindowInfo{{Element: dsl.Text("hello"), Rect: flex.Rect{X: 0, Y: 0, W: 100, H: 30}}})
	if len(d.windows) != 1 {
		t.Fatalf("expected 1 window, got %d", len(d.windows))
	}
}

func TestEventDispatcher_HandleButtonPress(t *testing.T) {
	clicked := false
	el := dsl.Button("click me", map[string]any{
		"onClick": func() { clicked = true },
	})

	d := NewEventDispatcher(func(el dsl.Element) error { return nil }, nil)
	d.SetWindows([]WindowInfo{
		{Element: el, Rect: flex.Rect{X: 0, Y: 0, W: 100, H: 30}},
	})

	err := d.HandleButtonPress(50, 15)
	if err != nil {
		t.Fatalf("HandleButtonPress error: %v", err)
	}
	if !clicked {
		t.Fatal("expected onClick to be called")
	}
}

func TestEventDispatcher_HandleButtonPressMiss(t *testing.T) {
	d := NewEventDispatcher(func(el dsl.Element) error { return nil }, nil)
	d.SetWindows([]WindowInfo{
		{Element: dsl.El("text", nil), Rect: flex.Rect{X: 0, Y: 0, W: 100, H: 30}},
	})
	err := d.HandleButtonPress(200, 200)
	if err != nil {
		t.Fatalf("HandleButtonPress error: %v", err)
	}
}

func TestEventDispatcher_HandleButtonPressFuncElement(t *testing.T) {
	clicked := false
	el := dsl.El("text", map[string]any{
		"onClick": func(el dsl.Element) { clicked = true },
	})

	d := NewEventDispatcher(func(el dsl.Element) error { return nil }, nil)
	d.SetWindows([]WindowInfo{
		{Element: el, Rect: flex.Rect{X: 0, Y: 0, W: 100, H: 30}},
	})

	d.HandleButtonPress(50, 15)
	if !clicked {
		t.Fatal("expected func(Element) onClick to be called")
	}
}

func TestContainsPoint(t *testing.T) {
	win := WindowInfo{Rect: flex.Rect{X: 10, Y: 20, W: 100, H: 30}}
	if !containsPoint(win, 10, 20) {
		t.Error("top-left corner should be inside")
	}
	if !containsPoint(win, 109, 49) {
		t.Error("bottom-right interior should be inside")
	}
	if containsPoint(win, 110, 20) {
		t.Error("x outside right should be false")
	}
	if containsPoint(win, 50, 50) {
		t.Error("y outside bottom should be false")
	}
	if containsPoint(win, 5, 20) {
		t.Error("x outside left should be false")
	}
	if containsPoint(win, 50, 10) {
		t.Error("y outside top should be false")
	}
}

func TestEventDispatcher_HandleMotionNotify(t *testing.T) {
	el := dsl.El("text", map[string]any{"tooltip": "help text"})

	d := NewEventDispatcher(nil, nil)
	d.SetWindows([]WindowInfo{
		{Element: el, Rect: flex.Rect{X: 0, Y: 0, W: 100, H: 30}},
	})

	tooltip, ok := d.HandleMotionNotify(50, 15)
	if !ok || tooltip != "help text" {
		t.Errorf("expected tooltip 'help text', got %q ok=%v", tooltip, ok)
	}
}

func TestEventDispatcher_HandleMotionNotifyMiss(t *testing.T) {
	d := NewEventDispatcher(nil, nil)
	d.SetWindows([]WindowInfo{
		{Element: dsl.El("text", nil), Rect: flex.Rect{X: 0, Y: 0, W: 100, H: 30}},
	})

	_, ok := d.HandleMotionNotify(200, 200)
	if ok {
		t.Error("expected no tooltip on miss")
	}
}

func TestEventDispatcher_HandleMotionNotifyHoverHandler(t *testing.T) {
	el := dsl.El("text", nil)

	d := NewEventDispatcher(nil, func(el dsl.Element) (string, bool) {
		return "from-hover", true
	})
	d.SetWindows([]WindowInfo{
		{Element: el, Rect: flex.Rect{X: 0, Y: 0, W: 100, H: 30}},
	})

	tooltip, ok := d.HandleMotionNotify(50, 15)
	if !ok || tooltip != "from-hover" {
		t.Errorf("expected hover tooltip, got %q ok=%v", tooltip, ok)
	}
}

func TestEventDispatcher_GetElementAt(t *testing.T) {
	el := dsl.El("text", nil, dsl.Text("hello"))
	el.Text = "hello"
	d := NewEventDispatcher(nil, nil)
	d.SetWindows([]WindowInfo{
		{Element: el, Rect: flex.Rect{X: 0, Y: 0, W: 100, H: 30}},
	})

	found := d.GetElementAt(50, 15)
	if found == nil {
		t.Fatal("expected to find element")
	}
	if found.Text != "hello" {
		t.Errorf("expected element text 'hello', got %q", found.Text)
	}
}

func TestEventDispatcher_GetElementAtMiss(t *testing.T) {
	d := NewEventDispatcher(nil, nil)
	d.SetWindows([]WindowInfo{
		{Element: dsl.El("text", nil), Rect: flex.Rect{X: 0, Y: 0, W: 100, H: 30}},
	})

	if d.GetElementAt(200, 200) != nil {
		t.Error("expected nil for miss")
	}
}

// ── FontManager mock for NewFrameworkRuntime tests ──

type testFontManager struct {
	closeCalls int
}

func (m *testFontManager) GetFace(size int) (font.Face, error)                 { return nil, nil }
func (m *testFontManager) MeasureText(text string, size int) (int, int, error) { return 0, 0, nil }
func (m *testFontManager) Close() error                                        { m.closeCalls++; return nil }

// ── NewFrameworkRuntime tests ──

func TestNewFrameworkRuntime_Success(t *testing.T) {
	rt, err := NewFrameworkRuntime(
		&testRuntimeProvider{},
		FrameworkDeps{
			Backend:      testBackend{},
			FontManager:  &testFontManager{},
			CanvasRender: testCanvasRenderer{},
		},
	)
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	if rt == nil {
		t.Fatal("expected non-nil runtime")
	}
	if rt.backend == nil {
		t.Error("backend should be set")
	}
	if rt.surface == nil {
		t.Error("surface should be set")
	}
	rt.Close()
}

func TestNewFrameworkRuntime_NilProvider(t *testing.T) {
	_, err := NewFrameworkRuntime(nil, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err == nil {
		t.Error("expected error for nil provider")
	}
}

func TestNewFrameworkRuntime_NilBackend(t *testing.T) {
	_, err := NewFrameworkRuntime(&testRuntimeProvider{}, FrameworkDeps{
		Backend:      nil,
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err == nil {
		t.Error("expected error for nil backend")
	}
}

func TestNewFrameworkRuntime_NilFontManager(t *testing.T) {
	_, err := NewFrameworkRuntime(&testRuntimeProvider{}, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  nil,
		CanvasRender: testCanvasRenderer{},
	})
	if err == nil {
		t.Error("expected error for nil font manager")
	}
}

func TestNewFrameworkRuntime_NilCanvasRenderer(t *testing.T) {
	_, err := NewFrameworkRuntime(&testRuntimeProvider{}, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: nil,
	})
	if err == nil {
		t.Error("expected error for nil canvas renderer")
	}
}

// ── Style functions via NewFrameworkRuntime ──

func TestRuntimeStyleFromRoot_Full(t *testing.T) {
	provider := &testRuntimeProvider{}
	rt, err := NewFrameworkRuntime(provider, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	// Verify style resolution from the root element
	if rt.style.Position != "top" {
		t.Errorf("position = %q, want top", rt.style.Position)
	}
	if rt.style.Height != 30 {
		t.Errorf("height = %d, want 30", rt.style.Height)
	}
	if rt.style.MaxUpdateHz != 30 {
		t.Errorf("maxUpdateHz = %d, want 30", rt.style.MaxUpdateHz)
	}
}

func TestRuntimeStyleFromRoot_WithStyleMap(t *testing.T) {
	window := dsl.Window(map[string]any{
		"style": map[string]any{
			"backend":    map[string]any{"target": "png"},
			"window":     map[string]any{"position": "bottom"},
			"font":       map[string]any{"family": "Monospace"},
			"refresh":    map[string]any{"maxUpdateHz": 60},
			"windowRole": "panel",
		},
	})
	rs := runtimeStyleFromRoot(window)
	if rs.Position != "bottom" {
		t.Errorf("position = %q, want bottom", rs.Position)
	}
	if rs.BackendTarget != "png" {
		t.Errorf("backendTarget = %q, want png", rs.BackendTarget)
	}
	if rs.Font != "Monospace" {
		t.Errorf("font = %q, want Monospace", rs.Font)
	}
	if rs.MaxUpdateHz != 60 {
		t.Errorf("maxUpdateHz = %d, want 60", rs.MaxUpdateHz)
	}
	if rs.WindowRole != "panel" {
		t.Errorf("windowRole = %v, want panel", rs.WindowRole)
	}
}

func TestRuntimeStyleFromRoot_WindowRoleEmptyFallback(t *testing.T) {
	// applyWindowRoleStyle only sets name/class/instance if current value is empty.
	// Since defaults are non-empty, only explicit "windowRole" at top level overrides.
	window := dsl.Window(map[string]any{
		"style": map[string]any{
			"windowRole": "panel",
			"window": map[string]any{
				"role":     "ignored",
				"name":     "testbar",
				"class":    "TestBar",
				"instance": "test_instance",
			},
		},
	})
	rs := runtimeStyleFromRoot(window)
	if rs.WindowRole != "panel" {
		t.Errorf("windowRole = %v, want panel", rs.WindowRole)
	}
	// name/class/instance stay as defaults since they were non-empty
	if rs.WindowName != "ui_toolkit" {
		t.Errorf("windowName = %q, want ui_toolkit (default)", rs.WindowName)
	}
	if rs.WindowClass != "UIToolkit" {
		t.Errorf("windowClass = %q, want UIToolkit (default)", rs.WindowClass)
	}
	if rs.InstanceName != "ui_toolkit" {
		t.Errorf("instanceName = %q, want ui_toolkit (default)", rs.InstanceName)
	}
}

// ── Close tests ──

func TestFrameworkRuntime_Close(t *testing.T) {
	fm := &testFontManager{}
	rt, err := NewFrameworkRuntime(&testRuntimeProvider{}, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  fm,
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	err = rt.Close()
	if err != nil {
		t.Errorf("Close: %v", err)
	}
	// Second close should be safe
	err = rt.Close()
	if err != nil {
		t.Errorf("second Close: %v", err)
	}
}

// ── Click/Type/Focus/Blur/SetState tests ──

func TestFrameworkRuntime_Click_ComponentNotFound(t *testing.T) {
	rt, err := NewFrameworkRuntime(&testRuntimeProvider{}, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	err = rt.Click("nonexistent")
	if err == nil {
		t.Error("expected error for nonexistent component")
	}
}

func TestFrameworkRuntime_Click_ButtonCallsHandler(t *testing.T) {
	components.ResetClickHandlers()
	t.Cleanup(components.ResetClickHandlers)

	clicked := make(chan struct{}, 1)
	components.RegisterClickHandler("test-button", func() {
		clicked <- struct{}{}
	})

	rt, err := NewFrameworkRuntime(&testRuntimeProvider{}, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	rt.Register("btn1", &testStateComponent{state: components.ComponentState{ID: "btn1", Type: "button", Value: "test-button"}})

	err = rt.Click("btn1")
	if err != nil {
		t.Fatalf("Click: %v", err)
	}

	select {
	case <-clicked:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("expected click handler to be invoked")
	}
}

func TestFrameworkRuntime_Type(t *testing.T) {
	rt, err := NewFrameworkRuntime(&testRuntimeProvider{}, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	rt.Register("input1", &testStateComponent{state: components.ComponentState{ID: "input1", Value: "old"}})
	err = rt.Type("input1", "hello")
	if err != nil {
		t.Fatalf("Type: %v", err)
	}

	state, ok := rt.GetState("input1")
	if !ok || state.Value != "hello" {
		t.Errorf("value = %q, want hello (ok=%v)", state.Value, ok)
	}
}

func TestFrameworkRuntime_Type_NotFound(t *testing.T) {
	rt, err := NewFrameworkRuntime(&testRuntimeProvider{}, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	err = rt.Type("nonexistent", "text")
	if err == nil {
		t.Error("expected error for nonexistent component")
	}
}

func TestFrameworkRuntime_Focus(t *testing.T) {
	rt, err := NewFrameworkRuntime(&testRuntimeProvider{}, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	rt.Register("input1", &testStateComponent{state: components.ComponentState{ID: "input1"}})
	err = rt.Focus("input1")
	if err != nil {
		t.Fatalf("Focus: %v", err)
	}
}

func TestFrameworkRuntime_Focus_NotFound(t *testing.T) {
	rt, err := NewFrameworkRuntime(&testRuntimeProvider{}, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	err = rt.Focus("nonexistent")
	if err == nil {
		t.Error("expected error for nonexistent component")
	}
}

// fluxProvider implements FluxStoreProvider for tests that need a store.
type fluxProvider struct {
	store *flux.Store
}

func (p *fluxProvider) Render(ctx context.Context) (*components.RenderTree, error) {
	return &components.RenderTree{Root: &components.RenderNode{Type: components.RenderNodeContainer}}, nil
}
func (p *fluxProvider) RuntimeRoot() dsl.Element { return dsl.Window(nil) }
func (p *fluxProvider) FluxStore() *flux.Store   { return p.store }

func TestFrameworkRuntime_Blur(t *testing.T) {
	store := flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.FocusReducer)))
	provider := &fluxProvider{store: store}
	rt, err := NewFrameworkRuntime(provider, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	// No focused component — should be no-op
	err = rt.Blur()
	if err != nil {
		t.Fatalf("Blur: %v", err)
	}
}

func TestFrameworkRuntime_SetState(t *testing.T) {
	rt, err := NewFrameworkRuntime(&testRuntimeProvider{}, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	rt.Register("comp1", &testStateComponent{state: components.ComponentState{ID: "comp1", Value: "old"}})
	err = rt.SetState("comp1", components.ComponentStatePatch{Value: "updated"})
	if err != nil {
		t.Fatalf("SetState: %v", err)
	}

	state, ok := rt.GetState("comp1")
	if !ok || state.Value != "updated" {
		t.Errorf("value = %q, want updated (ok=%v)", state.Value, ok)
	}
}

func TestFrameworkRuntime_SetState_Nonexistent(t *testing.T) {
	rt, err := NewFrameworkRuntime(&testRuntimeProvider{}, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	// SetState on nonexistent component should not error
	err = rt.SetState("nonexistent", components.ComponentStatePatch{Value: "x"})
	if err != nil {
		t.Errorf("SetState on nonexistent: %v", err)
	}
}

func TestFrameworkRuntime_GetAllState(t *testing.T) {
	rt, err := NewFrameworkRuntime(&testRuntimeProvider{}, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	// No flux store → GetAllState returns nil
	all := rt.GetAllState()
	if all != nil {
		t.Errorf("expected nil from GetAllState without store, got %v", all)
	}
}

func TestFrameworkRuntime_GetFocused(t *testing.T) {
	store := flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.FocusReducer)))
	provider := &fluxProvider{store: store}
	rt, err := NewFrameworkRuntime(provider, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	focused := rt.GetFocused()
	if focused != "" {
		t.Errorf("expected empty focused, got %q", focused)
	}
}

func TestFrameworkRuntime_Reset(t *testing.T) {
	rt, err := NewFrameworkRuntime(&testRuntimeProvider{}, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	err = rt.Reset()
	if err != nil {
		t.Fatalf("Reset: %v", err)
	}
}

func TestFrameworkRuntime_WaitUntilSettled(t *testing.T) {
	rt, err := NewFrameworkRuntime(&testRuntimeProvider{}, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	ctx := context.Background()
	err = rt.WaitUntilSettled(ctx, 100*time.Millisecond)
	if err != nil {
		t.Fatalf("WaitUntilSettled: %v", err)
	}
}

func TestFrameworkRuntime_WaitUntilSettled_ZeroTimeout(t *testing.T) {
	rt, err := NewFrameworkRuntime(&testRuntimeProvider{}, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	ctx := context.Background()
	// Zero timeout should default to 1s
	err = rt.WaitUntilSettled(ctx, 0)
	if err != nil {
		t.Fatalf("WaitUntilSettled with 0 timeout: %v", err)
	}
}

func TestFrameworkRuntime_VisibleTexts(t *testing.T) {
	rt, err := NewFrameworkRuntime(&testRuntimeProvider{}, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	texts, err := rt.VisibleTexts(context.Background())
	if err != nil {
		t.Fatalf("VisibleTexts: %v", err)
	}
	if texts == nil {
		t.Fatal("expected non-nil texts")
	}
}

func TestFrameworkRuntime_HasText(t *testing.T) {
	rt, err := NewFrameworkRuntime(&testRuntimeProvider{}, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	found, err := rt.HasText(context.Background(), "nonexistent")
	if err != nil {
		t.Fatalf("HasText: %v", err)
	}
	if found {
		t.Error("expected HasText to return false")
	}
}

func TestFrameworkRuntime_LastImage(t *testing.T) {
	rt, err := NewFrameworkRuntime(&testRuntimeProvider{}, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	img := rt.LastImage()
	if img != nil {
		t.Log("LastImage returned non-nil before render")
	}
}

func TestFrameworkRuntime_CaptureScreenshot(t *testing.T) {
	rt, err := NewFrameworkRuntime(&testRuntimeProvider{}, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	img, err := rt.CaptureScreenshot(context.Background())
	if err != nil {
		t.Fatalf("CaptureScreenshot: %v", err)
	}
	if img == nil {
		t.Fatal("expected non-nil image")
	}
}

func TestFrameworkRuntime_HasComponent(t *testing.T) {
	rt, err := NewFrameworkRuntime(&testRuntimeProvider{}, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	if rt.HasComponent("nonexistent") {
		t.Error("HasComponent should return false for nonexistent")
	}

	rt.Register("exists", &testStateComponent{state: components.ComponentState{ID: "exists"}})
	if !rt.HasComponent("exists") {
		t.Error("HasComponent should return true for registered")
	}
}

// ── resolveBackendType edge cases ──

func TestResolveBackendType_Auto(t *testing.T) {
	got, err := resolveBackendType(display.DisplayAuto)
	if err != nil {
		t.Logf("resolveBackendType(auto) = %q (err=%v)", got, err)
	}
}

// ── Click/Key handler tests via backend ──

func TestFrameworkRuntime_HandleClickAction(t *testing.T) {
	rt, err := NewFrameworkRuntime(&testRuntimeProvider{}, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	// Test various click action types through handleClickAction
	err = rt.handleClickAction(display.ClickPoint{X: 50, Y: 10, Button: 1})
	if err != nil {
		t.Errorf("handleClickAction ClickPoint: %v", err)
	}
	err = rt.handleClickAction(&display.ClickPoint{X: 50, Y: 10, Button: 1})
	if err != nil {
		t.Errorf("handleClickAction *ClickPoint: %v", err)
	}
	err = rt.handleClickAction(nil)
	if err != nil {
		t.Errorf("handleClickAction nil: %v", err)
	}
	var nilPtr *display.ClickPoint
	err = rt.handleClickAction(nilPtr)
	if err != nil {
		t.Errorf("handleClickAction nil pointer: %v", err)
	}
	err = rt.handleClickAction("unknown type")
	if err != nil {
		t.Errorf("handleClickAction unknown: %v", err)
	}
}

func TestFrameworkRuntime_HandleKeyAction(t *testing.T) {
	store := flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.FocusReducer)))
	provider := &fluxProvider{store: store}
	rt, err := NewFrameworkRuntime(provider, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	// No focused component — key handler returns nil
	err = rt.handleKeyAction(42)
	if err != nil {
		t.Errorf("handleKeyAction no focus: %v", err)
	}
}

func TestFrameworkRuntime_Click(t *testing.T) {
	rt, err := NewFrameworkRuntime(&testRuntimeProvider{}, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	// click with no regions — returns nil
	err = rt.click(50, 10)
	if err != nil {
		t.Errorf("click: %v", err)
	}
}

func TestFrameworkRuntime_ClickWithButton(t *testing.T) {
	rt, err := NewFrameworkRuntime(&testRuntimeProvider{}, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	// clickWithButton with negative coordinates — no regions, returns nil
	err = rt.clickWithButton(-1, -1, 1)
	if err != nil {
		t.Errorf("clickWithButton: %v", err)
	}
}

func TestFrameworkRuntime_ClickWithButton_InputFocusesAndTypingWorks(t *testing.T) {
	components.ResetClickHandlers()
	t.Cleanup(components.ResetClickHandlers)

	store := flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.ComponentStateReducer, flux.FocusReducer)))
	rt := &FrameworkRuntime{store: store, componentRegistry: make(map[string]components.StateComponent)}
	rt.setupStateChangeDispatcher()

	input := components.NewInputComponent(map[string]any{"name": "demo-input"})
	rt.Register("demo-input", &focusedInputStateAdapter{in: input})

	payload := mustRenderPayload(t, input)
	rt.regions = []renderpkg.ClickRegion{{
		Bounds:       image.Rect(0, 0, 100, 20),
		EventPayload: payload,
		Interactive:  true,
	}}

	if err := rt.clickWithButton(10, 10, 1); err != nil {
		t.Fatalf("clickWithButton: %v", err)
	}
	waitForFocus(t, rt, "demo-input")

	mustSendKey(t, rt, 'h')
	mustSendKey(t, rt, 'i')

	state := mustGetState(t, rt, "demo-input")
	if state.Value != "hi" {
		t.Fatalf("value=%q, want hi", state.Value)
	}
}

func TestFrameworkRuntime_ClickWithButton_ButtonInvokesHandlerByName(t *testing.T) {
	components.ResetClickHandlers()
	t.Cleanup(components.ResetClickHandlers)

	didClick := make(chan struct{}, 1)
	btn := components.NewButtonComponent("Close", map[string]any{
		"name":    "demo-close",
		"onClick": func() { didClick <- struct{}{} },
	})
	tree, err := btn.Render(context.Background())
	if err != nil {
		t.Fatalf("button.Render: %v", err)
	}
	if tree == nil || tree.Root == nil || tree.Root.EventPayload != "demo-close" {
		t.Fatalf("payload=%q, want demo-close", tree.Root.EventPayload)
	}

	rt := &FrameworkRuntime{componentRegistry: make(map[string]components.StateComponent)}
	rt.regions = []renderpkg.ClickRegion{{
		Bounds:       image.Rect(0, 0, 100, 20),
		EventPayload: tree.Root.EventPayload,
		Interactive:  true,
	}}

	if err := rt.clickWithButton(10, 10, 1); err != nil {
		t.Fatalf("clickWithButton: %v", err)
	}

	select {
	case <-didClick:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("expected click handler to be invoked")
	}
}

type focusedInputStateAdapter struct {
	in *components.InputComponent
}

func (a *focusedInputStateAdapter) Render(context.Context) (*components.RenderTree, error) {
	return nil, nil
}
func (a *focusedInputStateAdapter) Start(context.Context, components.ModuleHost) error { return nil }
func (a *focusedInputStateAdapter) Stop() error                                        { return nil }
func (a *focusedInputStateAdapter) HandleEvent(context.Context, components.UIEvent) bool {
	return false
}
func (a *focusedInputStateAdapter) ID() string                          { return a.in.ID() }
func (a *focusedInputStateAdapter) GetState() components.ComponentState { return a.in.GetState() }
func (a *focusedInputStateAdapter) SetState(ctx context.Context, patch components.ComponentStatePatch) error {
	return a.in.SetState(ctx, patch)
}
func (a *focusedInputStateAdapter) HandleFocusedKey(keySym uint32) bool {
	return a.in.HandleFocusedKey(keySym)
}

func mustRenderPayload(t *testing.T, c interface {
	Render(context.Context) (*components.RenderTree, error)
}) string {
	t.Helper()
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if tree == nil || tree.Root == nil || tree.Root.EventPayload == "" {
		t.Fatalf("expected Render to return a root with a click payload")
	}
	return tree.Root.EventPayload
}

func waitForFocus(t *testing.T, rt *FrameworkRuntime, id string) {
	t.Helper()
	deadline := time.Now().Add(200 * time.Millisecond)
	for time.Now().Before(deadline) {
		if rt.GetFocused() == id {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("focused=%q, want %s", rt.GetFocused(), id)
}

func mustSendKey(t *testing.T, rt *FrameworkRuntime, key uint32) {
	t.Helper()
	if err := rt.handleKeyAction(key); err != nil {
		t.Fatalf("handleKeyAction: %v", err)
	}
}

func mustGetState(t *testing.T, rt *FrameworkRuntime, id string) components.ComponentState {
	t.Helper()
	state, ok := rt.GetState(id)
	if !ok {
		t.Fatalf("expected to find %s state", id)
	}
	return state
}

func TestFrameworkRuntime_RequestRender(t *testing.T) {
	rt, err := NewFrameworkRuntime(&testRuntimeProvider{}, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	// requestRender when not running — should do a direct render
	rt.requestRender()
}

func TestFrameworkRuntime_GetAllState_WithStore(t *testing.T) {
	store := flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.ComponentStateReducer)))
	store.Dispatch(flux.ComponentSetStateAction("c1", components.ComponentStatePatch{Value: "v1"}))

	provider := &fluxProvider{store: store}
	rt, err := NewFrameworkRuntime(provider, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	all := rt.GetAllState()
	if all == nil {
		t.Fatal("expected non-nil state map")
	}
	if v, ok := all["c1"]; !ok || v.Value != "v1" {
		t.Errorf("c1 value = %q, want v1", v.Value)
	}
}

func TestFrameworkRuntime_Type_WithStore(t *testing.T) {
	store := flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.ComponentStateReducer)))
	provider := &fluxProvider{store: store}
	rt, err := NewFrameworkRuntime(provider, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	rt.Register("input1", &testStateComponent{state: components.ComponentState{ID: "input1", Value: "old"}})
	err = rt.Type("input1", "hello")
	if err != nil {
		t.Fatalf("Type: %v", err)
	}
}

func TestFrameworkRuntime_Run(t *testing.T) {
	rt, err := NewFrameworkRuntime(&testRuntimeProvider{}, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err = rt.Run(ctx)
	if err != nil {
		t.Logf("Run cancelled: %v", err)
	}
}

func TestFrameworkRuntime_ApplyFluxAction_FullChain(t *testing.T) {
	store := flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.ComponentStateReducer, flux.FocusReducer)))
	provider := &fluxProvider{store: store}
	rt, err := NewFrameworkRuntime(provider, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	rt.Register("comp1", &testStateComponent{state: components.ComponentState{ID: "comp1", Value: "old"}})

	// Dispatch an action that applyFluxAction should handle
	store.Dispatch(flux.ComponentSetStateAction("comp1", components.ComponentStatePatch{Value: "via-store"}))

	// Check state was propagated
	state, _ := rt.GetState("comp1")
	if state.Value != "via-store" {
		t.Errorf("value = %q, want via-store", state.Value)
	}
}

func TestFrameworkRuntime_CollectVisibleTexts(t *testing.T) {
	tree := &components.RenderNode{
		Type: components.RenderNodeContainer,
		Children: []*components.RenderNode{
			{Type: components.RenderNodeText, Text: "hello"},
			{Type: components.RenderNodeText, Text: "world"},
			{Type: components.RenderNodeContainer, Children: []*components.RenderNode{
				{Type: components.RenderNodeText, Text: "nested"},
			}},
		},
	}
	texts := make([]string, 0)
	collectVisibleTexts(tree, &texts)
	if len(texts) != 3 {
		t.Errorf("expected 3 texts, got %d: %v", len(texts), texts)
	}
	// Test nil node
	collectVisibleTexts(nil, &texts)
}
