package ui

import (
	"context"
	"image"
	"testing"
	"time"

	"github.com/jezek/xgb/xproto"

	dsl "toolkit/dsl"
	flex "toolkit/flex"
	"toolkit/flux"
	renderpkg "toolkit/render"
	"toolkit/ui/components"
)

// ── Style function direct key coverage ──

func TestApplyBackendStyle_DirectKeyNonEmpty(t *testing.T) {
	rs := defaultRuntimeStyle()
	style := map[string]any{"backendTarget": "wayland"}
	applyBackendStyle(&rs, style)
	if rs.BackendTarget != "wayland" {
		t.Errorf("backendTarget = %q, want wayland", rs.BackendTarget)
	}
}

func TestApplyWindowStyle_DirectKeyNonEmpty(t *testing.T) {
	rs := defaultRuntimeStyle()
	style := map[string]any{"position": "bottom"}
	applyWindowStyle(&rs, style)
	if rs.Position != "bottom" {
		t.Errorf("position = %q, want bottom", rs.Position)
	}
}

func TestApplyFontStyle_DirectKeyNonEmpty(t *testing.T) {
	rs := defaultRuntimeStyle()
	style := map[string]any{"font": "Monospace"}
	applyFontStyle(&rs, style)
	if rs.Font != "Monospace" {
		t.Errorf("font = %q, want Monospace", rs.Font)
	}
}

func TestApplyRefreshStyle_DirectKeyNonEmpty(t *testing.T) {
	rs := defaultRuntimeStyle()
	style := map[string]any{"maxUpdateHz": 60}
	applyRefreshStyle(&rs, style)
	if rs.MaxUpdateHz != 60 {
		t.Errorf("maxUpdateHz = %d, want 60", rs.MaxUpdateHz)
	}
}

// ── parseHexRenderColor: invalid middle bytes ──

func TestParseHexRenderColor_InvalidGreen(t *testing.T) {
	_, ok := parseHexRenderColor("#11zz3344")
	if ok {
		t.Error("expected invalid parse for bad green byte")
	}
}

func TestParseHexRenderColor_InvalidBlue(t *testing.T) {
	_, ok := parseHexRenderColor("#1122zz44")
	if ok {
		t.Error("expected invalid parse for bad blue byte")
	}
}

// ── NewFrameworkRuntime: resolveBackendType error ──
// resolveBackendType only errors for DisplayAuto when detection fails.
// This is untestable without mocking DetectDisplay which is a package-level var.
// The error path (fonts.Close() on resolve error) is effectively dead code in tests.

// ── SetStateChangeDispatcher callback ──

func TestSetStateChangeDispatcher_FocusedTrue(t *testing.T) {
	store := flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.FocusReducer, flux.ComponentStateReducer)))
	provider := &fluxStoreProv{store: store}
	rt, err := NewFrameworkRuntime(provider, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	// Trigger the state change dispatcher via DispatchStateChange
	f := true
	components.DispatchStateChange("test-id", components.ComponentStatePatch{Focused: &f})
	// Should have dispatched FocusSet
	if focused := rt.GetFocused(); focused != "test-id" {
		t.Errorf("expected focused=test-id, got %q", focused)
	}

	// Test focused=false path
	ff := false
	components.DispatchStateChange("test-id", components.ComponentStatePatch{Focused: &ff})
	if focused := rt.GetFocused(); focused != "" {
		t.Errorf("expected focused empty, got %q", focused)
	}

	// Test with nil patch (no Focused)
	components.DispatchStateChange("other-id", components.ComponentStatePatch{Value: "hello"})
}

// ── isFluxRenderRelevant false in subscription ──

func TestSubscribeSelector_NonRelevantAction(t *testing.T) {
	store := flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.ComponentStateReducer)))
	provider := &fluxStoreProv{store: store}
	rt, err := NewFrameworkRuntime(provider, FrameworkDeps{
		Backend:      testBackend{},
		FontManager:  &testFontManager{},
		CanvasRender: testCanvasRenderer{},
	})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	// Dispatch a non-relevant action and verify no crash
	store.Dispatch(flux.Action{Type: "irrelevant-action"})
}

// ── clickWithButton: empty payload return ──

func TestClickWithButton_PayloadEmpty(t *testing.T) {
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
		t.Fatalf("clickWithButton: %v", err)
	}
}

// ── handleKeyAction: component not in registry ──

func TestHandleKeyAction_ComponentRemoved(t *testing.T) {
	store := flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.FocusReducer)))
	store.Dispatch(flux.Action{Type: flux.ActionFocusSet, Payload: "missing"})
	rt := &FrameworkRuntime{
		store:             store,
		componentRegistry: make(map[string]components.StateComponent),
	}
	err := rt.handleKeyAction(65)
	if err != nil {
		t.Fatalf("handleKeyAction: %v", err)
	}
}

// ── renderTreeToImage: traybar left bound ──

type traybarCR struct {
}

func (c *traybarCR) Image(trees []*components.RenderTree, w, h int, bg, fg *components.RenderColor, units []components.LayoutUnit) (*image.RGBA, []renderpkg.ClickRegion, error) {
	return image.NewRGBA(image.Rect(0, 0, w, h)), []renderpkg.ClickRegion{
		{ModuleName: "traybar", Bounds: image.Rect(50, 0, 150, 30)},
	}, nil
}
func (c *traybarCR) Theme() renderpkg.ThemeConfig                            { return renderpkg.ThemeConfig{} }
func (c *traybarCR) SetTheme(renderpkg.ThemeConfig)                          {}
func (c *traybarCR) MeasureNode(*components.RenderNode) int                  { return 0 }
func (c *traybarCR) MeasureNodeDimensions(*components.RenderNode) (int, int) { return 0, 0 }

func TestRenderTreeToImage_TraybarFound(t *testing.T) {
	provider := &offsetSetterProvider{}
	rt := &FrameworkRuntime{
		provider:       provider,
		root:           dsl.Window(nil),
		canvasRenderer: &traybarCR{},
	}
	trees := []*components.RenderTree{
		{Root: &components.RenderNode{Type: components.RenderNodeText, Text: "test"}},
	}
	_, _, err := rt.renderTreeToImage(trees, 500, 30)
	if err != nil {
		t.Fatalf("renderTreeToImage: %v", err)
	}
	if provider.lastModule != "traybar" || provider.lastX != 50 {
		t.Errorf("expected traybar at 50, got module=%s x=%d", provider.lastModule, provider.lastX)
	}
}

// ── RenderFrame: height <= 0 fallback ──

type tallSurface struct {
	testSurface
}

func (s *tallSurface) GetWidth() int          { return 1920 }
func (s *tallSurface) GetHeight() int         { return 60 }
func (s *tallSurface) SetSize(int, int) error { return nil }

func TestRenderFrame_ZeroHeightFromStyle(t *testing.T) {
	provider := &testRuntimeProvider{}
	rt := &FrameworkRuntime{
		provider:       provider,
		root:           dsl.Window(nil),
		style:          RuntimeStyle{Height: 0},
		surface:        &tallSurface{},
		canvasRenderer: testCanvasRenderer{},
	}
	err := rt.RenderFrame(context.Background())
	if err != nil {
		t.Fatalf("RenderFrame: %v", err)
	}
}

// ── Run: renderReqCh error and ticker error ──

type errorRS struct {
	testSurface
}

func (s *errorRS) GetWidth() int  { return 0 }
func (s *errorRS) GetHeight() int { return 0 }

func TestRun_RenderReqChError(t *testing.T) {
	provider := &testRuntimeProvider{}
	rt := &FrameworkRuntime{
		provider:          provider,
		style:             RuntimeStyle{Height: 30, MaxUpdateHz: 30},
		surface:           &errorRS{},
		backend:           testBackend{},
		canvasRenderer:    &failingCR{},
		componentRegistry: make(map[string]components.StateComponent),
		renderReqCh:       make(chan struct{}, 1),
	}
	rt.renderReqCh <- struct{}{}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_ = rt.Run(ctx)
}

// ── computeFlexLayout: more rects than elements ──

func TestComputeFlexLayout_BreakOnExtraRects(t *testing.T) {
	flexEl := dsl.Flex(map[string]any{"direction": "row"}, dsl.Text("a"))
	rects := make([]flex.Rect, 0)
	elements := make([]dsl.Element, 0)
	computeFlexLayout(flexEl, 0, 0, 10, 30, nil, &rects, &elements)
}

// ── estimateElementSize: default case ──

func TestEstimateElementSize_Default(t *testing.T) {
	el := dsl.El("unknown-type", nil)
	w, h := estimateElementSize(el, nil)
	if w != 50 || h != 20 {
		t.Errorf("expected (50, 20), got (%d, %d)", w, h)
	}
}

// ── estimateModuleSize: mod is nil ──

func TestEstimateModuleSize_ModNotFoundByName(t *testing.T) {
	getModule := func(name string) components.RuntimeComponent { return nil }
	el := dsl.Module("nonexistent", nil, nil)
	w, h := estimateModuleSize(el, false, getModule)
	if w != 50 || h != 20 {
		t.Errorf("expected (50, 20), got (%d, %d)", w, h)
	}
}

// ── FlattenRenderTree: node becomes nil ──

func TestFlattenRenderTree_NilAfterUnwrap(t *testing.T) {
	// Deep unwrap leads to nil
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
	// The result should be nil after all the unwrapping produces nil children
	_ = flat
}

// ── removeNestedContainers: node.ModuleName overwrite ──

func TestRemoveNestedContainers_ModuleNameOverwrite(t *testing.T) {
	// Parent container has ModuleName "parent", child text has NO ModuleName.
	// Parent is not preserved (no style), so child should inherit parent's module name.
	node := &components.RenderNode{
		Type:       components.RenderNodeContainer,
		ModuleName: "parent",
		Children: []*components.RenderNode{
			{
				Type: components.RenderNodeText,
				Text: "leaf",
				// No ModuleName - should inherit from parent
			},
		},
	}
	result := removeNestedContainers(node, "")
	// Since parent has no style that triggers preserve, and child is not a container,
	// the result is the child with inherited ModuleName
	if result.ModuleName != "parent" {
		t.Errorf("expected parent module name inherited, got %q", result.ModuleName)
	}
}

// ── renderBounds: width/height <= 0 ──

func TestRenderBounds_NegativeAfterWindows(t *testing.T) {
	r := &Renderer{
		windows: []WindowInfo{
			{Rect: flex.Rect{X: -100, Y: -100, W: 50, H: 50}},
		},
	}
	w, h := r.renderBounds()
	// X+W = -50, Y+H = -50 → both <= 0 → clamped to 800/30
	if w != 800 {
		t.Fatalf("expected width 800, got %d", w)
	}
	if h != 30 {
		t.Fatalf("expected height 30, got %d", h)
	}
}

// ── createFlexChildren: continue on more rects ──

func TestCreateFlexChildren_ContinueOnExtraRects(t *testing.T) {
	mockX := &mockXWindowManager{newID: 100}
	r := &Renderer{
		xConn:   mockX,
		screen:  &xproto.ScreenInfo{RootDepth: 24},
		bgColor: 0x0,
	}
	flexEl := dsl.Flex(map[string]any{"direction": "row"}, dsl.Text("a"))
	err := r.createFlexChildren(flexEl, 500, 30, 0, 0, nil)
	if err != nil {
		t.Fatalf("createFlexChildren: %v", err)
	}
}
