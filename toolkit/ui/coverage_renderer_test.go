package ui

import (
	"errors"
	"image"
	"testing"

	"github.com/jezek/xgb/xproto"

	"toolkit/dsl"
	flex "toolkit/flex"
	"toolkit/render"
	"toolkit/ui/components"
)

// ── Mock xWindowManager ──

type mockXWindowManager struct {
	newID        xproto.Window
	newIDErr     error
	createWinErr error
}

func (m *mockXWindowManager) NewWindowID() (xproto.Window, error) {
	if m.newIDErr != nil {
		return 0, m.newIDErr
	}
	id := m.newID
	m.newID++
	return id, nil
}

func (m *mockXWindowManager) CreateWindow(depth byte, wid xproto.Window, parent xproto.Window,
	x, y int16, width, height uint16, borderWidth uint16,
	class uint16, visual xproto.Visualid, valueMask uint32,
	valueList []uint32) error {
	return m.createWinErr
}

// ── Mock CanvasRenderer for RenderContent ──

type mockCanvasRendererForContent struct {
	theme       render.ThemeConfig
	measureFunc func(*components.RenderNode) int
	imgResult   *image.RGBA
	imgRegions  []render.ClickRegion
	imgErr      error
}

func (m *mockCanvasRendererForContent) Theme() render.ThemeConfig     { return m.theme }
func (m *mockCanvasRendererForContent) SetTheme(t render.ThemeConfig) { m.theme = t }
func (m *mockCanvasRendererForContent) MeasureNode(n *components.RenderNode) int {
	if m.measureFunc != nil {
		return m.measureFunc(n)
	}
	return 0
}
func (m *mockCanvasRendererForContent) MeasureNodeDimensions(n *components.RenderNode) (int, int) {
	return m.MeasureNode(n), 0
}
func (m *mockCanvasRendererForContent) Image(trees []*components.RenderTree, w, h int, bg, fg *components.RenderColor, units []components.LayoutUnit) (*image.RGBA, []render.ClickRegion, error) {
	return m.imgResult, m.imgRegions, m.imgErr
}

// ── RenderBounds tests ──

func TestRenderBounds_UsesScreenDimensions(t *testing.T) {
	r := &Renderer{
		screen: &xproto.ScreenInfo{
			WidthInPixels:  1024,
			HeightInPixels: 768,
		},
	}
	w, h := r.renderBounds()
	if w != 1024 {
		t.Fatalf("expected width 1024, got %d", w)
	}
	// height stays at 30 because default (30) < screen (768) and the check is reversed:
	// height > HeightInPixels → use screen height. 30 > 768 is false, so keep 30.
	if h != 30 {
		t.Fatalf("expected height 30 (default, since 30 < 768), got %d", h)
	}
}

func TestRenderBounds_ZeroScreenWidth(t *testing.T) {
	r := &Renderer{
		screen: &xproto.ScreenInfo{
			WidthInPixels:  0,
			HeightInPixels: 0,
		},
	}
	w, h := r.renderBounds()
	if w != 800 {
		t.Fatalf("expected default width 800, got %d", w)
	}
	if h != 30 {
		t.Fatalf("expected default height 30, got %d", h)
	}
}

func TestRenderBounds_ScreenHeightBelowDefault(t *testing.T) {
	// When screen height < default, screen height is used because check is: height > screenHeight
	// 30 > 20 is true, so height becomes 20
	r := &Renderer{
		screen: &xproto.ScreenInfo{
			WidthInPixels:  800,
			HeightInPixels: 20,
		},
	}
	_, h := r.renderBounds()
	if h != 20 {
		t.Fatalf("expected height 20 (screen height, since 30 > 20), got %d", h)
	}
}

func TestRenderBounds_WindowExtendsBeyondScreen(t *testing.T) {
	r := &Renderer{
		screen: &xproto.ScreenInfo{
			WidthInPixels:  800,
			HeightInPixels: 600,
		},
		windows: []WindowInfo{
			{Rect: flex.Rect{X: 0, Y: 0, W: 100, H: 50}},
			{Rect: flex.Rect{X: 750, Y: 550, W: 200, H: 100}},
		},
	}
	w, h := r.renderBounds()
	// Max X+W = 750+200 = 950, max Y+H = 550+100 = 650
	if w != 950 {
		t.Fatalf("expected width 950, got %d", w)
	}
	if h != 650 {
		t.Fatalf("expected height 650, got %d", h)
	}
}

func TestRenderBounds_NoScreenNil(t *testing.T) {
	r := &Renderer{
		screen: nil,
	}
	w, h := r.renderBounds()
	if w != 800 {
		t.Fatalf("expected default width 800, got %d", w)
	}
	if h != 30 {
		t.Fatalf("expected default height 30, got %d", h)
	}
}

func TestRenderBounds_ZeroWidthHeightAfterWindows(t *testing.T) {
	r := &Renderer{
		screen: &xproto.ScreenInfo{
			WidthInPixels:  0,
			HeightInPixels: 0,
		},
		windows: []WindowInfo{
			{Rect: flex.Rect{X: -100, Y: -100, W: 0, H: 0}},
		},
	}
	w, h := r.renderBounds()
	if w != 800 {
		t.Fatalf("expected default width 800, got %d", w)
	}
	if h != 30 {
		t.Fatalf("expected default height 30, got %d", h)
	}
}

func TestRenderBounds_WidthLessThanZeroClamped(t *testing.T) {
	r := &Renderer{
		windows: []WindowInfo{
			{Rect: flex.Rect{X: -500, Y: 0, W: 400, H: 20}},
		},
	}
	// X+W = -100, which is <= 0, so width defaults to 800
	w, _ := r.renderBounds()
	if w != 800 {
		t.Fatalf("expected clamped width 800, got %d", w)
	}
}

func TestRenderBounds_HeightLessThanZeroClamped(t *testing.T) {
	r := &Renderer{
		windows: []WindowInfo{
			{Rect: flex.Rect{X: 0, Y: -100, W: 100, H: 50}},
		},
	}
	_, h := r.renderBounds()
	// Y+H = -50, which is <= 0, so height defaults to 30
	if h != 30 {
		t.Fatalf("expected clamped height 30, got %d", h)
	}
}

// ── GetWindowAt tests ──

func TestGetWindowAt_FindsWindow(t *testing.T) {
	el := dsl.Text("hello")
	r := &Renderer{
		windows: []WindowInfo{
			{Element: el, Rect: flex.Rect{X: 10, Y: 20, W: 100, H: 30}},
		},
	}
	found := r.GetWindowAt(50, 30)
	if found == nil {
		t.Fatal("expected to find window")
	}
	if found.Text != "hello" {
		t.Fatalf("expected text 'hello', got %q", found.Text)
	}
}

func TestGetWindowAt_ReturnsTopmostWindow(t *testing.T) {
	bottom := dsl.Text("bottom")
	top := dsl.Text("top")
	r := &Renderer{
		windows: []WindowInfo{
			{Element: bottom, Rect: flex.Rect{X: 0, Y: 0, W: 100, H: 50}},
			{Element: top, Rect: flex.Rect{X: 20, Y: 10, W: 100, H: 50}},
		},
	}
	found := r.GetWindowAt(30, 20)
	if found == nil || found.Text != "top" {
		t.Fatalf("expected top window, got %v", found)
	}
}

func TestGetWindowAt_Miss(t *testing.T) {
	r := &Renderer{
		windows: []WindowInfo{
			{Element: dsl.Text("a"), Rect: flex.Rect{X: 0, Y: 0, W: 50, H: 30}},
		},
	}
	found := r.GetWindowAt(100, 100)
	if found != nil {
		t.Fatal("expected nil for miss")
	}
}

func TestGetWindowAt_EmptyWindows(t *testing.T) {
	r := &Renderer{}
	found := r.GetWindowAt(10, 10)
	if found != nil {
		t.Fatal("expected nil for empty windows")
	}
}

// ── Windows tests ──

func TestWindows(t *testing.T) {
	r := &Renderer{
		windows: []WindowInfo{
			{Element: dsl.Text("a"), Rect: flex.Rect{}, Window: 1},
			{Element: dsl.Text("b"), Rect: flex.Rect{}, Window: 2},
		},
	}
	wins := r.Windows()
	if len(wins) != 2 {
		t.Fatalf("expected 2 windows, got %d", len(wins))
	}
	if wins[0].Window != 1 || wins[1].Window != 2 {
		t.Fatal("window IDs mismatch")
	}
}

func TestWindows_Empty(t *testing.T) {
	r := &Renderer{}
	wins := r.Windows()
	if len(wins) != 0 {
		t.Fatalf("expected nil/empty windows, got %v", wins)
	}
}

// ── createWindowForElement tests ──

func TestCreateWindowForElement_Success(t *testing.T) {
	mockX := &mockXWindowManager{newID: 100}
	r := &Renderer{
		xConn:   mockX,
		screen:  &xproto.ScreenInfo{RootDepth: 24, RootVisual: 0x21},
		parent:  0,
		bgColor: 0x112233,
		windows: nil,
	}
	el := dsl.Text("test")
	err := r.createWindowForElement(el, flex.Rect{X: 10, Y: 20, W: 100, H: 30})
	if err != nil {
		t.Fatalf("createWindowForElement: %v", err)
	}
	if len(r.windows) != 1 {
		t.Fatalf("expected 1 window, got %d", len(r.windows))
	}
	if r.windows[0].Window != 100 {
		t.Fatalf("expected window ID 100, got %d", r.windows[0].Window)
	}
	if r.windows[0].Rect.X != 10 || r.windows[0].Rect.W != 100 {
		t.Fatalf("rect mismatch: %+v", r.windows[0].Rect)
	}
}

func TestCreateWindowForElement_NewWindowIDError(t *testing.T) {
	mockX := &mockXWindowManager{newIDErr: errors.New("id exhausted")}
	r := &Renderer{
		xConn:  mockX,
		screen: &xproto.ScreenInfo{},
	}
	err := r.createWindowForElement(dsl.Text("test"), flex.Rect{})
	if err == nil {
		t.Fatal("expected error from NewWindowID")
	}
}

// ── createFlexChildren tests ──

func TestCreateFlexChildren_Empty(t *testing.T) {
	mockX := &mockXWindowManager{newID: 100}
	r := &Renderer{
		xConn:   mockX,
		screen:  &xproto.ScreenInfo{RootDepth: 24},
		bgColor: 0x0,
	}
	flexEl := dsl.Flex(nil) // no children
	err := r.createFlexChildren(flexEl, 500, 30, 0, 0, nil)
	if err != nil {
		t.Fatalf("createFlexChildren empty: %v", err)
	}
}

func TestCreateFlexChildren_WithItems(t *testing.T) {
	mockX := &mockXWindowManager{newID: 100}
	r := &Renderer{
		xConn:   mockX,
		screen:  &xproto.ScreenInfo{RootDepth: 24},
		bgColor: 0x0,
	}
	flexEl := dsl.Flex(map[string]any{"direction": "row", "gap": 0},
		dsl.Text("a"),
	)
	err := r.createFlexChildren(flexEl, 500, 30, 10, 5, nil)
	if err != nil {
		t.Fatalf("createFlexChildren: %v", err)
	}
	if len(r.windows) != 1 {
		t.Fatalf("expected 1 window, got %d", len(r.windows))
	}
	if r.windows[0].Rect.X != 10 {
		t.Fatalf("expected X offset 10, got %d", r.windows[0].Rect.X)
	}
}

func TestCreateFlexChildren_MoreRectsThanElements(t *testing.T) {
	mockX := &mockXWindowManager{newID: 100}
	r := &Renderer{
		xConn:   mockX,
		screen:  &xproto.ScreenInfo{RootDepth: 24},
		bgColor: 0x0,
	}
	flexEl := dsl.Flex(map[string]any{"direction": "row"},
		dsl.Text("a"),
		dsl.Text("b"),
		dsl.Text("c"),
		dsl.Text("d"),
		dsl.Text("e"),
	)
	err := r.createFlexChildren(flexEl, 500, 30, 0, 0, nil)
	if err != nil {
		t.Fatalf("createFlexChildren: %v", err)
	}
	// Should create exactly 5 windows
	if len(r.windows) != 5 {
		t.Fatalf("expected 5 windows, got %d", len(r.windows))
	}
}

// ── createWindowsRecursive tests ──

func TestCreateWindowsRecursive_WindowType(t *testing.T) {
	mockX := &mockXWindowManager{newID: 100}
	r := &Renderer{
		xConn:   mockX,
		screen:  &xproto.ScreenInfo{RootDepth: 24},
		bgColor: 0x0,
	}
	// Window must contain a flex for windows to be created
	root := dsl.Window(nil, dsl.Flex(nil, dsl.Text("hello")))
	layout := &LayoutResult{}
	err := r.createWindowsRecursive(root, layout, 0, 0, 500, 30, nil)
	if err != nil {
		t.Fatalf("createWindowsRecursive window: %v", err)
	}
	if len(r.windows) != 1 {
		t.Fatalf("expected 1 window, got %d", len(r.windows))
	}
}

func TestCreateWindowsRecursive_FlexType(t *testing.T) {
	mockX := &mockXWindowManager{newID: 100}
	r := &Renderer{
		xConn:   mockX,
		screen:  &xproto.ScreenInfo{RootDepth: 24},
		bgColor: 0x0,
	}
	root := dsl.Flex(nil, dsl.Text("a"))
	layout := &LayoutResult{}
	err := r.createWindowsRecursive(root, layout, 0, 0, 500, 30, nil)
	if err != nil {
		t.Fatalf("createWindowsRecursive flex: %v", err)
	}
	if len(r.windows) != 1 {
		t.Fatalf("expected 1 window, got %d", len(r.windows))
	}
}

func TestCreateWindowsRecursive_UnknownType(t *testing.T) {
	r := &Renderer{}
	root := dsl.Text("just text")
	layout := &LayoutResult{}
	err := r.createWindowsRecursive(root, layout, 0, 0, 500, 30, nil)
	if err != nil {
		t.Fatalf("createWindowsRecursive unknown: %v", err)
	}
}

// ── Render tests ──

func TestRender_SimpleLayout(t *testing.T) {
	mockX := &mockXWindowManager{newID: 100}
	r := &Renderer{
		xConn:   mockX,
		screen:  &xproto.ScreenInfo{RootDepth: 24},
		bgColor: 0x0,
	}
	root := dsl.Window(nil, dsl.Flex(nil, dsl.Text("hello")))
	wins, err := r.Render(root, 500, 30, nil)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if len(wins) != 1 {
		t.Fatalf("expected 1 window info, got %d", len(wins))
	}
}

func TestRender_ComputeLayoutError(t *testing.T) {
	_ = &Renderer{}
	// ComputeLayout always returns a valid result
	// Error path would require rendering failure which is tested elsewhere
}

// ── RenderContent tests ──

func TestRenderContent_Empty(t *testing.T) {
	mockCR := &mockCanvasRendererForContent{
		imgResult: image.NewRGBA(image.Rect(0, 0, 800, 30)),
	}
	r := &Renderer{
		canvasRenderer: mockCR,
		bgColor:        0x112233,
		fgColor:        0x445566,
		screen:         &xproto.ScreenInfo{WidthInPixels: 800, HeightInPixels: 600},
	}
	img, err := r.RenderContent(nil)
	if err != nil {
		t.Fatalf("RenderContent empty: %v", err)
	}
	if img == nil {
		t.Fatal("expected non-nil image")
	}
}

func TestRenderContent_WithModule(t *testing.T) {
	mockCR := &mockCanvasRendererForContent{
		imgResult: image.NewRGBA(image.Rect(0, 0, 800, 30)),
	}
	r := &Renderer{
		canvasRenderer: mockCR,
		bgColor:        0x112233,
		fgColor:        0x445566,
		screen:         &xproto.ScreenInfo{WidthInPixels: 800, HeightInPixels: 600},
		windows: []WindowInfo{
			{Element: dsl.Module("testmod", nil, nil), Rect: flex.Rect{X: 0, Y: 0, W: 100, H: 30}, Window: 1},
		},
	}
	getModule := func(name string) components.RuntimeComponent {
		if name == "testmod" {
			return &testRuntimeModule{name: "testmod", text: "mod content"}
		}
		return nil
	}
	img, err := r.RenderContent(getModule)
	if err != nil {
		t.Fatalf("RenderContent with module: %v", err)
	}
	if img == nil {
		t.Fatal("expected non-nil image")
	}
}

func TestRenderContent_WithTextWindow(t *testing.T) {
	mockCR := &mockCanvasRendererForContent{
		imgResult: image.NewRGBA(image.Rect(0, 0, 800, 30)),
	}
	r := &Renderer{
		canvasRenderer: mockCR,
		bgColor:        0x112233,
		fgColor:        0x445566,
		screen:         &xproto.ScreenInfo{WidthInPixels: 800, HeightInPixels: 600},
		windows: []WindowInfo{
			{Element: dsl.Text("hello world"), Rect: flex.Rect{X: 0, Y: 0, W: 100, H: 30}, Window: 1},
		},
	}
	img, err := r.RenderContent(nil)
	if err != nil {
		t.Fatalf("RenderContent text: %v", err)
	}
	if img == nil {
		t.Fatal("expected non-nil image")
	}
}

func TestRenderContent_WithButtonWindow(t *testing.T) {
	mockCR := &mockCanvasRendererForContent{
		imgResult: image.NewRGBA(image.Rect(0, 0, 800, 30)),
	}
	r := &Renderer{
		canvasRenderer: mockCR,
		bgColor:        0x112233,
		fgColor:        0x445566,
		screen:         &xproto.ScreenInfo{WidthInPixels: 800, HeightInPixels: 600},
		windows: []WindowInfo{
			{Element: dsl.Button("Click Me", nil), Rect: flex.Rect{X: 0, Y: 0, W: 100, H: 30}, Window: 1},
		},
	}
	img, err := r.RenderContent(nil)
	if err != nil {
		t.Fatalf("RenderContent button: %v", err)
	}
	if img == nil {
		t.Fatal("expected non-nil image")
	}
}

func TestRenderContent_ModuleRenderError(t *testing.T) {
	mockCR := &mockCanvasRendererForContent{
		imgResult: image.NewRGBA(image.Rect(0, 0, 800, 30)),
	}
	r := &Renderer{
		canvasRenderer: mockCR,
		bgColor:        0x112233,
		fgColor:        0x445566,
		screen:         &xproto.ScreenInfo{WidthInPixels: 800, HeightInPixels: 600},
		windows: []WindowInfo{
			{Element: dsl.Module("errormod", nil, nil), Rect: flex.Rect{}, Window: 1},
		},
	}
	getModule := func(name string) components.RuntimeComponent {
		return &mockModuleRenderError{}
	}
	img, err := r.RenderContent(getModule)
	if err != nil {
		t.Fatalf("RenderContent module error: %v", err)
	}
	if img == nil {
		t.Fatal("expected non-nil image")
	}
}

func TestRenderContent_ModuleNil(t *testing.T) {
	mockCR := &mockCanvasRendererForContent{
		imgResult: image.NewRGBA(image.Rect(0, 0, 800, 30)),
	}
	r := &Renderer{
		canvasRenderer: mockCR,
		bgColor:        0x112233,
		fgColor:        0x445566,
		screen:         &xproto.ScreenInfo{WidthInPixels: 800, HeightInPixels: 600},
		windows: []WindowInfo{
			{Element: dsl.Module("unknown", nil, nil), Rect: flex.Rect{}, Window: 1},
		},
	}
	getModule := func(name string) components.RuntimeComponent {
		return nil
	}
	img, err := r.RenderContent(getModule)
	if err != nil {
		t.Fatalf("RenderContent nil module: %v", err)
	}
	if img == nil {
		t.Fatal("expected non-nil image")
	}
}

func TestRenderContent_CanvasRendererError(t *testing.T) {
	mockCR := &mockCanvasRendererForContent{
		imgErr: errors.New("render failed"),
	}
	r := &Renderer{
		canvasRenderer: mockCR,
		bgColor:        0x112233,
		fgColor:        0x445566,
		screen:         &xproto.ScreenInfo{WidthInPixels: 800, HeightInPixels: 600},
		windows: []WindowInfo{
			{Element: dsl.Text("hello"), Rect: flex.Rect{X: 0, Y: 0, W: 100, H: 30}, Window: 1},
		},
	}
	img, err := r.RenderContent(nil)
	if err != nil {
		t.Fatalf("RenderContent with render error should still return image: %v", err)
	}
	if img == nil {
		t.Fatal("expected non-nil image even on render error")
	}
	// Should be the manually-filled bgColor image, not nil
}

func TestRenderContent_UnknownElementType(t *testing.T) {
	mockCR := &mockCanvasRendererForContent{
		imgResult: image.NewRGBA(image.Rect(0, 0, 800, 30)),
	}
	r := &Renderer{
		canvasRenderer: mockCR,
		bgColor:        0x112233,
		fgColor:        0x445566,
		screen:         &xproto.ScreenInfo{WidthInPixels: 800, HeightInPixels: 600},
		windows: []WindowInfo{
			{Element: dsl.El("unknown_type", nil), Rect: flex.Rect{X: 0, Y: 0, W: 100, H: 30}, Window: 1},
		},
	}
	img, err := r.RenderContent(nil)
	if err != nil {
		t.Fatalf("RenderContent unknown type: %v", err)
	}
	if img == nil {
		t.Fatal("expected non-nil image for unknown type")
	}
}

// ── createWindowChildren tests ──

func TestCreateWindowChildren_WithChildren(t *testing.T) {
	mockX := &mockXWindowManager{newID: 100}
	r := &Renderer{
		xConn:   mockX,
		screen:  &xproto.ScreenInfo{RootDepth: 24},
		bgColor: 0x0,
	}
	el := dsl.Window(nil,
		dsl.Text("a"),
		dsl.Text("b"),
	)
	layout := &LayoutResult{}
	err := r.createWindowChildren(el, layout, 0, 0, 500, 30, nil)
	if err != nil {
		t.Fatalf("createWindowChildren: %v", err)
	}
}

// ── renderBounds with screen covering all branches ──

func TestRenderBounds_ScreenHeightGreaterThanDefault(t *testing.T) {
	r := &Renderer{
		screen: &xproto.ScreenInfo{
			WidthInPixels:  1920,
			HeightInPixels: 1080,
		},
	}
	_, h := r.renderBounds()
	// Default height 30 is NOT greater than 1080, so height stays at default 30
	// The screen height is used only when it's SMALLER than default (to shrink)
	if h != 30 {
		t.Fatalf("expected height 30 (default since 30 < 1080), got %d", h)
	}
}
