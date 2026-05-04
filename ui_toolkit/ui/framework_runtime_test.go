package ui

import (
	"bytes"
	"context"
	"image"
	"log/slog"
	"strings"
	"testing"
	"time"

	display "ui_toolkit/displayer"
	dsl "ui_toolkit/dsl"
	"ui_toolkit/flux"
	"ui_toolkit/log"
	renderpkg "ui_toolkit/render"
	"ui_toolkit/ui/components"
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
	t.Setenv("ui_toolkit_test_steps_file", "")
	t.Setenv("UI_TOOLKIT_TEST_STEPS_FILE", "")
	if got := automationStepsPathFromEnv(); got != "" {
		t.Fatalf("expected empty path, got %q", got)
	}

	t.Setenv("UI_TOOLKIT_TEST_STEPS_FILE", "upper.json")
	if got := automationStepsPathFromEnv(); got != "upper.json" {
		t.Fatalf("expected upper env path, got %q", got)
	}

	t.Setenv("ui_toolkit_test_steps_file", "lower.json")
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

func (testBackend) Init(*display.DisplayConfig) error { return nil }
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

func (testCanvasRenderer) Theme() renderpkg.ThemeConfig           { return renderpkg.ThemeConfig{} }
func (testCanvasRenderer) SetTheme(renderpkg.ThemeConfig)         {}
func (testCanvasRenderer) MeasureNode(*components.RenderNode) int { return 0 }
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
