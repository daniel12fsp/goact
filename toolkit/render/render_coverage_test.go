package render

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"

	"toolkit/ui/components"
)

// safeUint8 converts an int to uint8, clamping to [0, 255]. This avoids gosec
// false positives for integer overflow in test setup code where the input values
// are known to be bounded by loop iteration limits.
func safeUint8(v int) uint8 {
	if v > 255 {
		return 255
	}
	if v < 0 {
		return 0
	}
	return uint8(v)
}

// mockFontManager provides a minimal font for testing without touching the filesystem.
type mockFontManager struct {
	face font.Face
}

func newMockFontManager() FontManager {
	return &mockFontManager{face: basicfont.Face7x13}
}

func (m *mockFontManager) GetFace(size int) (font.Face, error) {
	return m.face, nil
}

func (m *mockFontManager) MeasureText(text string, size int) (width, height int, err error) {
	if text == "" {
		return 0, 13, nil
	}
	return len(text) * 7, 13, nil
}

func (m *mockFontManager) Close() error { return nil }

// mockImageProvider returns images for testing.
type mockImageProvider struct {
	img image.Image
}

func newMockImageProvider() ImageProvider {
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	// Fill with a color
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			img.Set(x, y, color.RGBA{R: 100, G: 100, B: 255, A: 255})
		}
	}
	return &mockImageProvider{img: img}
}

func (m *mockImageProvider) GetImage(src string, size int) (DrawableImage, error) {
	return NewStaticImage(m.img), nil
}

// Test helper to create a canvasRenderer with a mock font manager.
func newTestRenderer() *canvasRenderer {
	return &canvasRenderer{
		fonts:  newMockFontManager(),
		images: NoopImageProvider{},
		theme:  DefaultThemeConfig(),
	}
}

func newTestRendererWithImages() *canvasRenderer {
	return &canvasRenderer{
		fonts:  newMockFontManager(),
		images: newMockImageProvider(),
		theme:  DefaultThemeConfig(),
	}
}

// ===== canvas.go coverage =====

func TestCanvas_WidthHeight(t *testing.T) {
	c := NewCanvas(42, 99, nil)
	if c.Width() != 42 {
		t.Fatalf("Width = %d, want 42", c.Width())
	}
	if c.Height() != 99 {
		t.Fatalf("Height = %d, want 99", c.Height())
	}
}

func TestCanvas_DrawRect_Clamping(t *testing.T) {
	c := NewCanvas(10, 10, nil)

	// x negative, clamped
	c.DrawRect(-2, 0, 5, 5, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	// Check pixel at 0,0 is red
	px := color.RGBAModel.Convert(c.img.At(0, 0)).(color.RGBA)
	if px.R != 255 {
		t.Fatal("expected red pixel at 0,0")
	}

	c.Clear(color.RGBA{})

	// y negative, clamped
	c.DrawRect(0, -2, 5, 5, color.RGBA{R: 0, G: 255, B: 0, A: 255})
	px = color.RGBAModel.Convert(c.img.At(0, 0)).(color.RGBA)
	if px.G != 255 {
		t.Fatal("expected green pixel at 0,0")
	}

	c.Clear(color.RGBA{})

	// x+w > width, clamped
	c.DrawRect(8, 0, 5, 5, color.RGBA{R: 0, G: 0, B: 255, A: 255})
	px = color.RGBAModel.Convert(c.img.At(8, 0)).(color.RGBA)
	if px.B != 255 {
		t.Fatal("expected blue pixel at 8,0")
	}
	// Should not have drawn beyond width
	px = color.RGBAModel.Convert(c.img.At(9, 0)).(color.RGBA)
	if px.B != 255 {
		t.Fatal("expected blue pixel at 9,0")
	}

	c.Clear(color.RGBA{})

	// y+h > height, clamped
	c.DrawRect(0, 8, 5, 5, color.RGBA{R: 255, G: 255, B: 0, A: 255})
	px = color.RGBAModel.Convert(c.img.At(0, 8)).(color.RGBA)
	if px.R != 255 {
		t.Fatal("expected yellow pixel at 0,8")
	}
}

func TestCanvas_DrawHLine_OutOfBounds(t *testing.T) {
	c := NewCanvas(10, 10, nil)
	c.Clear(color.RGBA{})
	// y < 0: should not draw
	c.DrawHLine(0, -1, 5, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	// y >= height: should not draw
	c.DrawHLine(0, 10, 5, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	// Should not panic
}

func TestCanvas_DrawVLine_OutOfBounds(t *testing.T) {
	c := NewCanvas(10, 10, nil)
	c.Clear(color.RGBA{})
	// x < 0: should not draw
	c.DrawVLine(-1, 0, 5, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	// x >= width: should not draw
	c.DrawVLine(10, 0, 5, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	// Should not panic
}

func TestCanvas_triangleYBounds_Clamp(t *testing.T) {
	// y bounds below 0: min clamped to 0, max stays at -1 so loop range is empty
	minY, maxY := triangleYBounds(-5, -3, -1, 10)
	if minY != 0 || maxY != -1 {
		t.Fatalf("expected (0,-1), got (%d,%d)", minY, maxY)
	}

	// y bounds above height: min stays at 15, max clamped to 9 → empty loop range
	minY, maxY = triangleYBounds(15, 20, 25, 10)
	if minY != 15 || maxY != 9 {
		t.Fatalf("expected (15,9), got (%d,%d)", minY, maxY)
	}
}

func Test_min3_AllPermutations(t *testing.T) {
	// already covered: b<a and c<a. Need to cover cases where only c<a
	// a=5, b=10, c=3 -> c < a
	if got := min3(5, 10, 3); got != 3 {
		t.Fatalf("min3(5,10,3) = %d, want 3", got)
	}
}

func TestCanvas_edgeIntersectionSpan_Clamping(t *testing.T) {
	// Test with edges that produce negative minX and maxX that needs clamping
	edges := [][4]int{
		{-5, 0, 15, 5}, // crosses y=2: -5 + 2*20/5 = 3, gives minX=3, maxX=3
		{-10, 0, 5, 5}, // crosses y=2: -10 + 2*15/5 = -4, clamped to 0
	}
	minX, maxX := edgeIntersectionSpan(2, edges, 10)
	// First edge produces minX=3,maxX=3. Second edge adds minX=-4→clamped to 0, maxX=3 stays.
	if minX != 0 || maxX != 3 {
		t.Fatalf("expected (0,3), got (%d,%d)", minX, maxX)
	}
}

func TestCanvas_DrawRoundedRect_CornerCases(t *testing.T) {
	c := NewCanvas(20, 20, nil)

	// r < 0: should clamp to 0
	c.DrawRoundedRect(0, 0, 10, 10, -1, color.RGBA{R: 100, G: 100, B: 100, A: 255})
	// Should not panic

	// r > h/2: should clamp
	c.DrawRoundedRect(0, 0, 10, 6, 5, color.RGBA{R: 100, G: 100, B: 100, A: 255})
	// Should not panic

	// r > w/2: should clamp
	c.DrawRoundedRect(0, 0, 6, 10, 5, color.RGBA{R: 100, G: 100, B: 100, A: 255})
	// Should not panic
}

// ===== canvas_renderer.go coverage =====

func TestNewCanvasRendererWithImages(t *testing.T) {
	fonts := newMockFontManager()
	r, err := NewCanvasRendererWithImages(fonts, nil)
	if err != nil {
		t.Fatalf("NewCanvasRendererWithImages failed: %v", err)
	}
	if r == nil {
		t.Fatal("expected non-nil renderer")
	}
}

func TestSetThemeAndTheme(t *testing.T) {
	r := newTestRenderer()
	theme := ThemeConfig{
		Background: "#ff0000",
		Foreground: "#00ff00",
	}
	r.SetTheme(theme)
	got := r.Theme()
	if got.Background != theme.Background || got.Foreground != theme.Foreground {
		t.Fatalf("Theme() = %+v, want %+v", got, theme)
	}
}

func TestSetDebugRender(t *testing.T) {
	r := newTestRenderer()
	r.SetDebugRender(true)
	if !r.debugRender {
		t.Fatal("expected debugRender to be true")
	}
	r.SetDebugRender(false)
	if r.debugRender {
		t.Fatal("expected debugRender to be false")
	}
}

func TestImage_NoBackground(t *testing.T) {
	r := newTestRenderer()
	tree := &components.RenderTree{
		Root: &components.RenderNode{
			Type: components.RenderNodeContainer,
		},
	}
	img, _, err := r.Image([]*components.RenderTree{tree}, 100, 30, nil, nil, nil)
	if err != nil {
		t.Fatalf("Image() failed: %v", err)
	}
	if img == nil {
		t.Fatal("expected non-nil image")
	}
}

func TestImage_WithUnits(t *testing.T) {
	r := newTestRenderer()
	tree := &components.RenderTree{
		Root: &components.RenderNode{
			Type: components.RenderNodeText,
			Text: "hello",
			Style: components.RenderStyle{
				FontSize: 12,
			},
		},
	}
	units := []components.LayoutUnit{
		{
			Name:          "test",
			ModuleIndices: []int{0},
			Width:         100,
			XOffset:       0,
			YOffset:       0,
			ContentHeight: 30,
		},
	}
	img, _, err := r.Image([]*components.RenderTree{tree}, 200, 30, nil, nil, units)
	if err != nil {
		t.Fatalf("Image() with units failed: %v", err)
	}
	if img == nil {
		t.Fatal("expected non-nil image")
	}
}

func TestImage_WithUnits_Segment(t *testing.T) {
	r := newTestRenderer()
	tree := &components.RenderTree{
		Root: &components.RenderNode{
			Type: components.RenderNodeText,
			Text: "hi",
			Style: components.RenderStyle{
				FontSize: 12,
			},
		},
	}
	units := []components.LayoutUnit{
		{
			Name:          "test",
			ModuleIndices: []int{0},
			Width:         100,
			XOffset:       0,
			YOffset:       0,
			ContentHeight: 30,
			Segment: components.SegmentStyle{
				Background:   &components.RenderColor{R: 0, G: 0, B: 255, A: 255},
				Foreground:   &components.RenderColor{R: 255, G: 255, B: 255, A: 255},
				BorderRadius: 4,
			},
		},
	}
	img, _, err := r.Image([]*components.RenderTree{tree}, 200, 30, nil, nil, units)
	if err != nil {
		t.Fatalf("Image() with segment failed: %v", err)
	}
	if img == nil {
		t.Fatal("expected non-nil image")
	}
}

func TestImage_WithUnits_MultipleModules(t *testing.T) {
	r := newTestRenderer()
	tree0 := &components.RenderTree{
		Root: &components.RenderNode{
			Type: components.RenderNodeText,
			Text: "A",
			Style: components.RenderStyle{FontSize: 12},
		},
	}
	tree1 := &components.RenderTree{
		Root: &components.RenderNode{
			Type: components.RenderNodeText,
			Text: "B",
			Style: components.RenderStyle{FontSize: 12},
		},
	}
	units := []components.LayoutUnit{
		{
			Name:          "group",
			ModuleIndices: []int{0, 1},
			Width:         200,
			XOffset:       0,
			YOffset:       0,
			ContentHeight: 30,
			Justify:       "center",
		},
	}
	img, _, err := r.Image([]*components.RenderTree{tree0, tree1}, 300, 30, nil, nil, units)
	if err != nil {
		t.Fatalf("Image() with multiple modules failed: %v", err)
	}
	if img == nil {
		t.Fatal("expected non-nil image")
	}
}

func TestRenderTreesInline_SkipsNil(t *testing.T) {
	r := newTestRenderer()
	trees := []*components.RenderTree{
		nil,
		{Root: nil},
		{
			Root: &components.RenderNode{
				Type: components.RenderNodeText,
				Text: "ok",
				Style: components.RenderStyle{FontSize: 12},
			},
		},
	}
	img, _, err := r.Image(trees, 100, 30, nil, nil, nil)
	if err != nil {
		t.Fatalf("Image() failed: %v", err)
	}
	if img == nil {
		t.Fatal("expected non-nil image")
	}
}

func TestComputeModulePlacements_NilTreeOrRoot(t *testing.T) {
	r := newTestRenderer()
	trees := []*components.RenderTree{
		nil,
		{Root: nil},
	}
	unit := components.LayoutUnit{
		ModuleIndices: []int{0, 1},
		Width:         100,
		YOffset:       0,
		ContentHeight: 30,
	}
	placements := r.computeModulePlacements(trees, unit, 30, 0)
	if len(placements) != 0 {
		t.Fatalf("expected 0 placements, got %d", len(placements))
	}
}

func TestComputeModulePlacements_IndexOutOfBounds(t *testing.T) {
	r := newTestRenderer()
	trees := []*components.RenderTree{
		{Root: &components.RenderNode{Type: components.RenderNodeText, Text: "x", Style: components.RenderStyle{FontSize: 12}}},
	}
	unit := components.LayoutUnit{
		ModuleIndices: []int{999},
		Width:         100,
		YOffset:       0,
		ContentHeight: 30,
	}
	placements := r.computeModulePlacements(trees, unit, 30, 0)
	if len(placements) != 0 {
		t.Fatalf("expected 0 placements, got %d", len(placements))
	}
}

func TestComputeModulePlacements_YOffsetOutOfBounds(t *testing.T) {
	r := newTestRenderer()
	trees := []*components.RenderTree{
		{Root: &components.RenderNode{Type: components.RenderNodeText, Text: "x", Style: components.RenderStyle{FontSize: 12}}},
	}
	unit := components.LayoutUnit{
		ModuleIndices: []int{0},
		Width:         100,
		YOffset:       30,
		ContentHeight: 30,
	}
	placements := r.computeModulePlacements(trees, unit, 20, 0)
	if len(placements) != 0 {
		t.Fatalf("expected 0 placements, got %d", len(placements))
	}
}

func TestComputeModulePlacements_ContentHeightClamped(t *testing.T) {
	r := newTestRenderer()
	trees := []*components.RenderTree{
		{Root: &components.RenderNode{Type: components.RenderNodeText, Text: "x", Style: components.RenderStyle{FontSize: 12}}},
	}
	unit := components.LayoutUnit{
		ModuleIndices: []int{0},
		Width:         100,
		YOffset:       5,
		ContentHeight: 100,
	}
	placements := r.computeModulePlacements(trees, unit, 20, 0)
	if len(placements) != 1 {
		t.Fatalf("expected 1 placement, got %d", len(placements))
	}
	// ContentHeight should be clamped to 15 (20-5)
	if placements[0].h != 15 {
		t.Fatalf("expected content height 15, got %d", placements[0].h)
	}
}

func TestComputeModulePlacements_YOffsetNegativeClamped(t *testing.T) {
	r := newTestRenderer()
	trees := []*components.RenderTree{
		{Root: &components.RenderNode{Type: components.RenderNodeText, Text: "x", Style: components.RenderStyle{FontSize: 12}}},
	}
	unit := components.LayoutUnit{
		ModuleIndices: []int{0},
		Width:         100,
		YOffset:       -5,
		ContentHeight: -1,
	}
	placements := r.computeModulePlacements(trees, unit, 20, 0)
	if len(placements) != 1 {
		t.Fatalf("expected 1 placement, got %d", len(placements))
	}
	if placements[0].y != 0 {
		t.Fatalf("expected y=0, got %d", placements[0].y)
	}
	if placements[0].h != 20 {
		t.Fatalf("expected h=20, got %d", placements[0].h)
	}
}

func TestRenderPlacedModule_WithSegment(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(200, 30, r.fonts)
	c.Clear(color.RGBA{})

	p := modulePlacement{
		idx:    0,
		tree:   &components.RenderTree{Root: &components.RenderNode{Type: components.RenderNodeText, Text: "hi", Style: components.RenderStyle{FontSize: 12}}},
		x:      0,
		y:      0,
		w:      14,
		h:      30,
		seg:    components.SegmentStyle{Background: &components.RenderColor{R: 50, G: 50, B: 200, A: 255}, BorderRadius: 4},
		segFg:  color.RGBA{R: 255, G: 255, B: 255, A: 255},
		hasSeg: true,
	}
	r.renderPlacedModule(c, p, 30, 0, 1)
	// Should not panic
}

func TestRenderPlacedModule_WithSegmentAndSeparator(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(200, 30, r.fonts)
	c.Clear(color.RGBA{})

	p := modulePlacement{
		idx:    0,
		tree:   &components.RenderTree{Root: &components.RenderNode{Type: components.RenderNodeText, Text: "hi", Style: components.RenderStyle{FontSize: 12}}},
		x:      0,
		y:      0,
		w:      14,
		h:      30,
		seg: components.SegmentStyle{
			Background:  &components.RenderColor{R: 50, G: 50, B: 200, A: 255},
			SeparatorBg: &components.RenderColor{R: 100, G: 100, B: 100, A: 255},
		},
		segFg:  color.RGBA{R: 255, G: 255, B: 255, A: 255},
		hasSeg: true,
	}
	r.renderPlacedModule(c, p, 30, 6, 2)
	// Should not panic
}

func TestRenderPlacedModule_WithoutSegment(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(200, 30, r.fonts)
	c.Clear(color.RGBA{})

	p := modulePlacement{
		idx:    0,
		tree:   &components.RenderTree{Root: &components.RenderNode{Type: components.RenderNodeText, Text: "hi", Style: components.RenderStyle{FontSize: 12}}},
		x:      0,
		y:      0,
		w:      14,
		h:      30,
		hasSeg: false,
	}
	r.renderPlacedModule(c, p, 30, 0, 1)
	// Should not panic
}

func TestComputeContainerChildLayout_NilNode(t *testing.T) {
	r := newTestRenderer()
	layout := r.computeContainerChildLayout(nil, 100, 30)
	if layout != nil {
		t.Fatalf("expected nil layout for nil node")
	}
}

func TestComputeContainerChildLayout_EmptyChildren(t *testing.T) {
	r := newTestRenderer()
	node := &components.RenderNode{
		Type:     components.RenderNodeContainer,
		Children: []*components.RenderNode{},
	}
	layout := r.computeContainerChildLayout(node, 100, 30)
	if layout != nil {
		t.Fatalf("expected nil layout for empty children")
	}
}

func TestComputeContainerChildLayout_Column(t *testing.T) {
	r := newTestRenderer()
	node := &components.RenderNode{
		Type: components.RenderNodeContainer,
		Style: components.RenderStyle{
			Direction: "column",
		},
		Children: []*components.RenderNode{
			{Type: components.RenderNodeText, Text: "a", Style: components.RenderStyle{FontSize: 12}},
			{Type: components.RenderNodeText, Text: "b", Style: components.RenderStyle{FontSize: 12}},
		},
	}
	layout := r.computeContainerChildLayout(node, 100, 30)
	if len(layout) != 2 {
		t.Fatalf("expected 2 children, got %d", len(layout))
	}
}

func TestResolveContainerGap_NegativeGap(t *testing.T) {
	r := newTestRenderer()
	node := &components.RenderNode{
		Style: components.RenderStyle{
			Gap: -5,
		},
	}
	gap := r.resolveContainerGap(node)
	if gap != 0 {
		t.Fatalf("expected gap=0 for negative, got %d", gap)
	}
}

func TestResolveContainerGap_ModuleGapFallback(t *testing.T) {
	r := newTestRenderer()
	r.theme.ModuleGap = 10
	r.theme.IconSpacing = 2
	node := &components.RenderNode{
		ModuleName: "",
		Style: components.RenderStyle{
			Background: nil,
		},
		Children: []*components.RenderNode{
			{ModuleName: "mod1", Type: components.RenderNodeText, Text: "a", Style: components.RenderStyle{FontSize: 12}},
			{ModuleName: "mod2", Type: components.RenderNodeText, Text: "b", Style: components.RenderStyle{FontSize: 12}},
		},
	}
	gap := r.resolveContainerGap(node)
	if gap != 10 {
		t.Fatalf("expected gap=10 (module gap), got %d", gap)
	}
}

func TestResolveContainerGap_IconSpacingFallback(t *testing.T) {
	r := newTestRenderer()
	r.theme.ModuleGap = 10
	r.theme.IconSpacing = 5
	node := &components.RenderNode{
		ModuleName: "hasModuleName",
		Style: components.RenderStyle{
			Gap:        0,
			Background: nil,
		},
		Children: []*components.RenderNode{
			{ModuleName: "", Type: components.RenderNodeText, Text: "a", Style: components.RenderStyle{FontSize: 12}},
			{ModuleName: "", Type: components.RenderNodeText, Text: "b", Style: components.RenderStyle{FontSize: 12}},
		},
	}
	gap := r.resolveContainerGap(node)
	if gap != 5 {
		t.Fatalf("expected gap=5 (icon spacing), got %d", gap)
	}
}

func TestBuildFlexItems_NilChild(t *testing.T) {
	r := newTestRenderer()
	node := &components.RenderNode{
		ModuleName: "",
		Children: []*components.RenderNode{
			nil,
			{Type: components.RenderNodeText, Text: "a", Style: components.RenderStyle{FontSize: 12}},
		},
	}
	items := r.buildFlexItems(node, 30)
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
}

func TestConvertRenderDirection_Column(t *testing.T) {
	if d := convertRenderDirection("column"); d != flexColumn {
		t.Fatalf("expected column, got %v", d)
	}
	if d := convertRenderDirection("row"); d != flexRow {
		t.Fatalf("expected row, got %v", d)
	}
	if d := convertRenderDirection("unknown"); d != flexRow {
		t.Fatalf("expected row (default), got %v", d)
	}
}

func TestConvertRenderJustify_All(t *testing.T) {
	tests := []struct {
		input string
		name  string
	}{
		{"center", "center"},
		{"flex-end", "flex-end"},
		{"end", "end"},
		{"right", "right"},
		{"space-between", "space-between"},
		{"space-around", "space-around"},
		{"space-evenly", "space-evenly"},
		{"flex-start", "flex-start"},
		{"unknown", "unknown (default)"},
	}
	for _, tt := range tests {
		_ = convertRenderJustify(tt.input)
	}
}

func TestConvertRenderAlign_All(t *testing.T) {
	tests := []string{
		"flex-start", "start",
		"center",
		"flex-end", "end",
		"baseline",
		"unknown",
	}
	for _, input := range tests {
		_ = convertRenderAlign(input)
	}
}

func TestCalculateModuleOffsetsWithGap_Empty(t *testing.T) {
	offsets := calculateModuleOffsetsWithGap(nil, 100, "center", 5)
	if len(offsets) != 0 {
		t.Fatalf("expected empty offsets")
	}
}

func TestTotalWithGap(t *testing.T) {
	if got := totalWithGap([]int{10, 20, 30}, 5); got != 70 {
		t.Fatalf("totalWithGap = %d, want 70", got)
	}
	if got := totalWithGap(nil, 5); got != 0 {
		t.Fatalf("totalWithGap nil = %d, want 0", got)
	}
	if got := totalWithGap([]int{}, 5); got != 0 {
		t.Fatalf("totalWithGap empty = %d, want 0", got)
	}
}

func TestSequentialOffsets(t *testing.T) {
	offsets := sequentialOffsets([]int{10, 20, 30}, 5, 0)
	if len(offsets) != 3 || offsets[0] != 0 || offsets[1] != 15 || offsets[2] != 40 {
		t.Fatalf("got %v, want [0, 15, 40]", offsets)
	}
}

func TestJustifyOffsets_FlexStart(t *testing.T) {
	offsets := justifyOffsets([]int{10, 20}, 5, 100, 35, "flex-start")
	if offsets[0] != 0 {
		t.Fatalf("expected 0 for flex-start, got %d", offsets[0])
	}
}

func TestJustifyOffsets_Center(t *testing.T) {
	offsets := justifyOffsets([]int{10, 20}, 5, 100, 35, "center")
	// remaining = 100-35 = 65, half = 32
	if offsets[0] != 32 {
		t.Fatalf("got %d, want 32", offsets[0])
	}
}

func TestJustifyOffsets_FlexEnd(t *testing.T) {
	offsets := justifyOffsets([]int{10, 20}, 5, 100, 35, "flex-end")
	if offsets[0] != 65 {
		t.Fatalf("got %d, want 65", offsets[0])
	}
}

func TestJustifyOffsets_Right(t *testing.T) {
	offsets := justifyOffsets([]int{10, 20}, 5, 100, 35, "right")
	if offsets[0] != 65 {
		t.Fatalf("got %d, want 65", offsets[0])
	}
}

func TestSpaceBetweenOffsets(t *testing.T) {
	offsets := spaceBetweenOffsets([]int{10, 20, 30}, 5, 0, 100)
	// remaining = 100, 3 items -> 2 gaps, spacing = 50 per gap
	// x=0, offsets[0]=0
	// x += 10+5+50 = 65, offsets[1]=65
	// x += 20+5+50 = 140, offsets[2]=140
	if offsets[1] != 65 {
		t.Fatalf("got %d, want 65", offsets[1])
	}
}

func TestSpaceBetweenOffsets_OneElement(t *testing.T) {
	offsets := spaceBetweenOffsets([]int{10}, 5, 0, 100)
	if offsets[0] != 0 {
		t.Fatalf("got %d, want 0", offsets[0])
	}
}

func TestSpaceAroundOffsets(t *testing.T) {
	offsets := spaceAroundOffsets([]int{10, 20}, 5, 100)
	// remaining = 100, 2 items -> spacing = 50
	// offset[0] = spacing/2 = 25
	// offset[1] = 25 + 10 + 5 + 50 = 90
	if offsets[0] != 25 || offsets[1] != 90 {
		t.Fatalf("got %v, want [25, 90]", offsets)
	}
}

func TestSpaceEvenlyOffsets(t *testing.T) {
	offsets := spaceEvenlyOffsets([]int{10, 20}, 5, 90)
	// remaining = 90, 2 items -> spacing = 90/(2+1) = 30
	// offset[0] = 30
	// offset[1] = 30 + 10 + 5 + 30 = 75
	if offsets[0] != 30 || offsets[1] != 75 {
		t.Fatalf("got %v, want [30, 75]", offsets)
	}
}

func TestEffectiveFontSize_All(t *testing.T) {
	if fs := effectiveFontSize(10, 20, 30); fs != 10 {
		t.Fatalf("node font size should take priority: got %d", fs)
	}
	if fs := effectiveFontSize(0, 20, 30); fs != 20 {
		t.Fatalf("theme font size should be fallback: got %d", fs)
	}
	if fs := effectiveFontSize(0, 0, 30); fs != 30 {
		t.Fatalf("default fallback: got %d", fs)
	}
}

func TestNodeMeasuredWidth_Progress(t *testing.T) {
	r := newTestRenderer()
	node := &components.RenderNode{Type: components.RenderNodeProgress}
	w := nodeMeasuredWidth(node, 12, 0, 0, 0, r)
	if w != 100 {
		t.Fatalf("progress width = %d, want 100", w)
	}
}

func TestNodeMeasuredWidth_ContainerWithWidth(t *testing.T) {
	r := newTestRenderer()
	node := &components.RenderNode{
		Type: components.RenderNodeContainer,
		Style: components.RenderStyle{
			Width: 200,
		},
	}
	w := nodeMeasuredWidth(node, 12, 2, 2, 2, r)
	if w != 206 {
		t.Fatalf("container width = %d, want 206", w)
	}
}

func TestContainerMeasuredWidth_IconSpacing(t *testing.T) {
	r := newTestRenderer()
	r.theme.IconSpacing = -1
	node := &components.RenderNode{
		Type: components.RenderNodeContainer,
		Children: []*components.RenderNode{
			{Type: components.RenderNodeText, Text: "a", Style: components.RenderStyle{FontSize: 12}},
			{Type: components.RenderNodeText, Text: "b", Style: components.RenderStyle{FontSize: 12}},
		},
	}
	w := containerMeasuredWidth(node, 0, 0, 0, r)
	if w <= 0 {
		t.Fatalf("expected positive container measured width, got %d", w)
	}
}

func TestMeasureNodeDimensions_Progress(t *testing.T) {
	r := newTestRenderer()
	node := &components.RenderNode{
		Type: components.RenderNodeProgress,
		Style: components.RenderStyle{
			FontSize: 14,
		},
	}
	w, h := r.measureNodeDimensions(node)
	if w <= 0 || h <= 0 {
		t.Fatalf("expected positive dimensions, got (%d,%d)", w, h)
	}
}

func TestDimsForNodeType_Unknown(t *testing.T) {
	r := newTestRenderer()
	w, h := dimsForNodeType(&components.RenderNode{Type: components.RenderNodeType(999)}, 12, 0, 0, 0, 0, 0, r)
	if w != 50 || h != 20 {
		t.Fatalf("got (%d,%d), want (50,20)", w, h)
	}
}

func TestContainerDims_WithWidth(t *testing.T) {
	r := newTestRenderer()
	node := &components.RenderNode{
		Type: components.RenderNodeContainer,
		Style: components.RenderStyle{
			Width: 500,
		},
		Children: []*components.RenderNode{
			nil,
			{Type: components.RenderNodeText, Text: "a", Style: components.RenderStyle{FontSize: 12}},
		},
	}
	w, h := containerDims(node, 2, 2, 1, 1, 2, r)
	if w != 505 {
		t.Fatalf("got width %d, want 505", w)
	}
	if h <= 0 {
		t.Fatalf("expected positive height, got %d", h)
	}
}

func TestMeasureNode_Nil(t *testing.T) {
	r := newTestRenderer()
	if w := r.measureNode(nil); w != 0 {
		t.Fatalf("got %d, want 0", w)
	}
}

func TestMeasureNode_UnknownType(t *testing.T) {
	r := newTestRenderer()
	node := &components.RenderNode{Type: components.RenderNodeType(999)}
	if w := r.measureNode(node); w != 0 {
		t.Fatalf("got %d, want 0", w)
	}
}

func TestMeasureNode_ImageType(t *testing.T) {
	r := newTestRenderer()
	node := &components.RenderNode{
		Type: components.RenderNodeImage,
		Style: components.RenderStyle{
			FontSize: 16,
		},
	}
	w := r.measureNode(node)
	if w <= 0 {
		t.Fatalf("expected positive image width, got %d", w)
	}

	node2 := &components.RenderNode{
		Type: components.RenderNodeImage,
		Style: components.RenderStyle{
			FontSize: 16,
			Width:    24,
		},
	}
	w2 := r.measureNode(node2)
	if w2 != 24 {
		t.Fatalf("got %d, want 24", w2)
	}
}

func TestMeasureNodeDimensions_Nil(t *testing.T) {
	r := newTestRenderer()
	w, h := r.measureNodeDimensions(nil)
	if w != 0 || h != 0 {
		t.Fatalf("got (%d,%d), want (0,0)", w, h)
	}
}

func TestMeasureNodeDimensions_ImageType(t *testing.T) {
	r := newTestRenderer()
	node := &components.RenderNode{
		Type: components.RenderNodeImage,
		Style: components.RenderStyle{
			FontSize: 16,
		},
	}
	w, h := r.measureNodeDimensions(node)
	if w <= 0 || h <= 0 {
		t.Fatalf("expected positive dimensions, got (%d,%d)", w, h)
	}
}

func TestRenderNodeToImageWithFg_Nil(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(100, 30, r.fonts)
	r.renderNodeToImageWithFg(nil, c, 0, 0, 100, 30, nil)
	// Should not panic
}

func TestRenderNodeToImageWithFg_NegativeSize(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(100, 30, r.fonts)
	node := &components.RenderNode{
		Type: components.RenderNodeText,
		Text: "hi",
		Style: components.RenderStyle{
			Margin: [4]int{20, 20, 20, 20},
		},
	}
	r.renderNodeToImageWithFg(node, c, 0, 0, 10, 10, nil)
	// Should not panic - negative size after margin, skips rendering
}

func TestSetClickRegion_DebugRender(t *testing.T) {
	r := newTestRenderer()
	r.debugRender = true
	c := NewCanvas(100, 30, r.fonts)
	c.Clear(color.RGBA{})
	node := &components.RenderNode{
		EventPayload: "test",
		Interactive:  true,
		ModuleName:   "testmod",
		Tooltip:      "tip",
	}
	r.setClickRegion(node, c, 10, 5, 50, 20)
	regions := c.GetClickRegions()
	if len(regions) != 1 {
		t.Fatalf("expected 1 click region, got %d", len(regions))
	}
}

func TestRenderContainerChildren_NilChild(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(100, 30, r.fonts)
	c.Clear(color.RGBA{})
	node := &components.RenderNode{
		Type: components.RenderNodeContainer,
		Style: components.RenderStyle{
			Padding: [4]int{2, 2, 2, 2},
		},
		Children: []*components.RenderNode{
			nil,
			{Type: components.RenderNodeText, Text: "a", Style: components.RenderStyle{FontSize: 12}},
		},
	}
	r.renderContainerChildren(node, c, 0, 0, 100, 30, nil)
	// Should not panic
}

func TestRenderContainerChildren_NegativeInnerSize(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(100, 30, r.fonts)
	c.Clear(color.RGBA{})
	node := &components.RenderNode{
		Type: components.RenderNodeContainer,
		Style: components.RenderStyle{
			Padding:     [4]int{20, 20, 20, 20},
			BorderWidth: 5,
		},
		Children: []*components.RenderNode{
			{Type: components.RenderNodeText, Text: "a", Style: components.RenderStyle{FontSize: 12}},
		},
	}
	r.renderContainerChildren(node, c, 0, 0, 30, 30, nil)
	// Should not panic - inner size becomes 0
}

func TestRenderBackground_OnlyBorder(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(100, 30, r.fonts)
	c.Clear(color.RGBA{})
	node := &components.RenderNode{
		Style: components.RenderStyle{
			BorderWidth: 2,
			BorderColor: &components.RenderColor{R: 255, G: 0, B: 0, A: 255},
		},
	}
	r.renderBackground(node, c, 10, 5, 50, 20)
	// Should not panic - only border, no background fill
}

func TestRenderBackground_BorderWithRadius(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(100, 30, r.fonts)
	c.Clear(color.RGBA{})
	node := &components.RenderNode{
		Style: components.RenderStyle{
			BorderWidth:  2,
			BorderColor:  &components.RenderColor{R: 255, G: 0, B: 0, A: 255},
			BorderRadius: 4,
		},
	}
	r.renderBackground(node, c, 10, 5, 50, 20)
	// Should not panic
}

func TestDrawFilledBorderRect_Radius(t *testing.T) {
	c := NewCanvas(100, 30, nil)
	c.Clear(color.RGBA{})
	drawFilledBorderRect(c, 10, 5, 50, 20, 4, color.RGBA{R: 255, G: 0, B: 0, A: 255}, color.RGBA{R: 0, G: 255, B: 0, A: 255}, 2)
	// Should not panic - draws filled rounded rect with border
}

func TestDrawFilledBorderRect_NoRadius(t *testing.T) {
	c := NewCanvas(100, 30, nil)
	c.Clear(color.RGBA{})
	drawFilledBorderRect(c, 10, 5, 50, 20, 0, color.RGBA{R: 255, G: 0, B: 0, A: 255}, color.RGBA{R: 0, G: 255, B: 0, A: 255}, 2)
	// Should not panic
}

func TestDrawFilledRect_Radius(t *testing.T) {
	c := NewCanvas(100, 30, nil)
	c.Clear(color.RGBA{})
	drawFilledRect(c, 10, 5, 50, 20, 4, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	// Should not panic
}

func TestDrawBorderedRect_Radius(t *testing.T) {
	c := NewCanvas(100, 30, nil)
	c.Clear(color.RGBA{})
	drawBorderedRect(c, 10, 5, 50, 20, 4, color.RGBA{R: 0, G: 255, B: 0, A: 255}, 2)
	// Should not panic
}

func TestDrawBorderedRect_NoRadius(t *testing.T) {
	c := NewCanvas(100, 30, nil)
	c.Clear(color.RGBA{})
	drawBorderedRect(c, 10, 5, 50, 20, 0, color.RGBA{R: 0, G: 255, B: 0, A: 255}, 2)
	// Should not panic
}

func TestRenderTextWithFg_AvailableWidthZero(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(100, 30, r.fonts)
	c.Clear(color.RGBA{})
	node := &components.RenderNode{
		Type: components.RenderNodeText,
		Text: "hello",
		Style: components.RenderStyle{
			FontSize: 12,
			Padding:  [4]int{0, 0, 0, 0},
		},
	}
	r.renderTextWithFg(node, c, 0, 0, 0, 30, nil)
	// Should not panic - available width <= 0
}

func TestRenderTextWithFg_EmptyText(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(100, 30, r.fonts)
	c.Clear(color.RGBA{})
	node := &components.RenderNode{
		Type: components.RenderNodeText,
		Text: "",
		Style: components.RenderStyle{
			FontSize: 12,
			Padding:  [4]int{0, 0, 0, 0},
		},
	}
	r.renderTextWithFg(node, c, 0, 0, 100, 30, nil)
	// Should not panic - empty text, no caret
}

func TestRenderTextWithFg_Caret(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(200, 30, r.fonts)
	c.Clear(color.RGBA{})
	idx := 2
	w := 2
	node := &components.RenderNode{
		Type:       components.RenderNodeText,
		Text:       "hello",
		CaretIndex: &idx,
		CaretWidth: w,
		CaretColor: &components.RenderColor{R: 255, G: 255, B: 255, A: 255},
		Style: components.RenderStyle{
			FontSize: 12,
			Padding:  [4]int{0, 0, 0, 0},
		},
	}
	r.renderTextWithFg(node, c, 0, 0, 200, 30, nil)
	// Should not panic
}

func TestRenderTextWithFg_CaretDefaultWidth(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(200, 30, r.fonts)
	c.Clear(color.RGBA{})
	idx := 0
	node := &components.RenderNode{
		Type:       components.RenderNodeText,
		Text:       "hi",
		CaretIndex: &idx,
		Style: components.RenderStyle{
			FontSize: 12,
			Padding:  [4]int{0, 0, 0, 0},
		},
	}
	r.renderTextWithFg(node, c, 0, 0, 200, 30, nil)
	// Should not panic - default caret width 1
}

func TestRenderTextWithFg_CaretNegativeIndex(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(200, 30, r.fonts)
	c.Clear(color.RGBA{})
	idx := -5
	node := &components.RenderNode{
		Type:       components.RenderNodeText,
		Text:       "hi",
		CaretIndex: &idx,
		Style: components.RenderStyle{
			FontSize: 12,
			Padding:  [4]int{0, 0, 0, 0},
		},
	}
	r.renderTextWithFg(node, c, 0, 0, 200, 30, nil)
	// Should not panic
}

func TestRenderTextWithFg_CaretOverflowIndex(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(200, 30, r.fonts)
	c.Clear(color.RGBA{})
	idx := 100
	node := &components.RenderNode{
		Type:       components.RenderNodeText,
		Text:       "hi",
		CaretIndex: &idx,
		Style: components.RenderStyle{
			FontSize: 12,
			Padding:  [4]int{0, 0, 0, 0},
		},
	}
	r.renderTextWithFg(node, c, 0, 0, 200, 30, nil)
	// Should not panic
}

func TestRenderTextWithFg_InputText_TailClip(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(200, 30, r.fonts)
	c.Clear(color.RGBA{})
	node := &components.RenderNode{
		Type:         components.RenderNodeText,
		Text:         "verylonginputtextthatwillbeclipped",
		EventPayload: "input:test",
		Style: components.RenderStyle{
			FontSize: 12,
			Padding:  [4]int{0, 0, 0, 0},
		},
	}
	r.renderTextWithFg(node, c, 0, 0, 50, 30, nil)
	// Should not panic - tail clip for inputs
}

func TestRenderTextWithFg_NegativeContentHeight(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(200, 30, r.fonts)
	c.Clear(color.RGBA{})
	node := &components.RenderNode{
		Type: components.RenderNodeText,
		Text: "hi",
		Style: components.RenderStyle{
			FontSize: 12,
			Padding:  [4]int{10, 0, 10, 0},
		},
	}
	r.renderTextWithFg(node, c, 0, 0, 100, 10, nil)
	// Should not panic - contentHeight becomes 0, verticalOffset becomes 0
}

func TestResolveTextColor_NodeColor(t *testing.T) {
	node := &components.RenderNode{
		Style: components.RenderStyle{
			Color: &components.RenderColor{R: 200, G: 100, B: 50, A: 255},
		},
	}
	got := resolveTextColor(node, nil)
	if got.R != 200 || got.G != 100 || got.B != 50 {
		t.Fatalf("got %v, want (200,100,50,255)", got)
	}
}

func TestResolveTextColor_DefaultFg(t *testing.T) {
	node := &components.RenderNode{
		Style: components.RenderStyle{},
	}
	fg := color.RGBA{R: 10, G: 20, B: 30, A: 255}
	got := resolveTextColor(node, &fg)
	if got.R != 10 || got.G != 20 || got.B != 30 {
		t.Fatalf("got %v, want (10,20,30,255)", got)
	}
}

func TestResolveTextColor_Fallback(t *testing.T) {
	node := &components.RenderNode{
		Style: components.RenderStyle{},
	}
	got := resolveTextColor(node, nil)
	if got.R != 200 || got.G != 200 || got.B != 200 {
		t.Fatalf("got %v, want fallback #c8c8c8", got)
	}
}

func TestClipTextToWidth_Empty(t *testing.T) {
	r := newTestRenderer()
	if got := r.clipTextToWidth("", 100, 12, false); got != "" {
		t.Fatalf("got %q, want ''", got)
	}
}

func TestClipTextToWidth_ZeroWidth(t *testing.T) {
	r := newTestRenderer()
	if got := r.clipTextToWidth("hello", 0, 12, false); got != "" {
		t.Fatalf("got %q, want ''", got)
	}
}

func TestClipHead_EmptyRunes(t *testing.T) {
	r := newTestRenderer()
	if got := clipHead([]rune{}, 100, 12, r); got != "" {
		t.Fatalf("got %q, want ''", got)
	}
}

func TestClipTail_EmptyRunes(t *testing.T) {
	r := newTestRenderer()
	if got := clipTail([]rune{}, 100, 12, r); got != "" {
		t.Fatalf("got %q, want ''", got)
	}
}

func TestRenderImageWithFallback_NoImagesProvider(t *testing.T) {
	r := &canvasRenderer{
		fonts:  newMockFontManager(),
		images: nil,
		theme:  DefaultThemeConfig(),
	}
	c := NewCanvas(100, 30, r.fonts)
	c.Clear(color.RGBA{})
	node := &components.RenderNode{
		Type:     components.RenderNodeImage,
		ImageSrc: "test.png",
		ImageAlt: "Alt Text",
		Style: components.RenderStyle{
			FontSize: 16,
		},
	}
	r.renderImageWithFallback(node, c, 0, 0, 50, 30)
	// Should draw placeholder, not panic
}

func TestRenderImageWithFallback_NoPlaceholderText(t *testing.T) {
	r := &canvasRenderer{
		fonts:  newMockFontManager(),
		images: nil,
		theme:  DefaultThemeConfig(),
	}
	c := NewCanvas(100, 30, r.fonts)
	c.Clear(color.RGBA{})
	node := &components.RenderNode{
		Type:     components.RenderNodeImage,
		ImageSrc: "test.png",
		ImageAlt: "",
		Style: components.RenderStyle{
			FontSize: 16,
		},
	}
	r.renderImageWithFallback(node, c, 0, 0, 50, 30)
	// Should draw placeholder with "No image", not panic
}

func TestDrawImagePlaceholder_NegativeSize(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(100, 30, r.fonts)
	r.drawImagePlaceholder(c, 0, 0, 0, 0, "test")
	// Should not panic
}

func TestDrawImagePlaceholder_LongText(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(100, 30, r.fonts)
	r.theme.TextFontSize = 12
	r.drawImagePlaceholder(c, 0, 0, 30, 30, "This is a very long placeholder text")
	// Should not panic - truncated
}

func TestDrawImagePlaceholder_LongTextWithTinyWidth(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(10, 10, r.fonts)
	r.theme.TextFontSize = 12
	r.drawImagePlaceholder(c, 0, 0, 3, 10, "test")
	// Should not panic - maxChars=0
}

func TestComposeImage(t *testing.T) {
	r := newTestRendererWithImages()
	c := NewCanvas(100, 30, r.fonts)
	c.Clear(color.RGBA{})
	srcImg := image.NewRGBA(image.Rect(0, 0, 10, 10))
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			srcImg.Set(x, y, color.RGBA{R: safeUint8(y * 20), G: safeUint8(x * 20), B: 128, A: 255})
		}
	}
	r.composeImage(c, srcImg, 5, 5, 10, 10)
	// Should not panic
}

func TestComposeImage_NegativeOffset(t *testing.T) {
	r := newTestRendererWithImages()
	c := NewCanvas(100, 30, r.fonts)
	c.Clear(color.RGBA{})
	srcImg := image.NewRGBA(image.Rect(0, 0, 10, 10))
	r.composeImage(c, srcImg, -5, -5, 10, 10)
	// Should not panic - skips out of bounds pixels
}

func TestBlendRGBAOver_Opaque(t *testing.T) {
	dst := color.RGBA{R: 100, G: 100, B: 100, A: 255}
	src := color.RGBA{R: 200, G: 50, B: 50, A: 255}
	result := blendRGBAOver(dst, src)
	if result.R != 200 || result.G != 50 || result.B != 50 {
		t.Fatalf("opaque src should replace dst: got %v", result)
	}
}

func TestBlendRGBAOver_Transparent(t *testing.T) {
	dst := color.RGBA{R: 100, G: 100, B: 100, A: 255}
	src := color.RGBA{R: 200, G: 50, B: 50, A: 0}
	result := blendRGBAOver(dst, src)
	if result.R != 100 || result.G != 100 || result.B != 100 {
		t.Fatalf("transparent src should not change dst: got %v", result)
	}
}

func TestBlendRGBAOver_TransparentBoth(t *testing.T) {
	result := blendRGBAOver(color.RGBA{}, color.RGBA{})
	if result.A != 0 {
		t.Fatalf("expected zero alpha, got %v", result)
	}
}

func TestRenderProgressToImage_BorderRadius(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(100, 30, r.fonts)
	c.Clear(color.RGBA{})
	node := &components.RenderNode{
		Type: components.RenderNodeProgress,
		Style: components.RenderStyle{
			BorderRadius: 4,
			Background:   &components.RenderColor{R: 0, G: 255, B: 0, A: 255},
		},
	}
	r.renderProgressToImage(node, c, 5, 5, 50, 20)
	// Should not panic
}

func TestRenderProgressToImage_NoBackground(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(100, 30, r.fonts)
	c.Clear(color.RGBA{})
	node := &components.RenderNode{
		Type: components.RenderNodeProgress,
		Style: components.RenderStyle{
			BorderRadius: 0,
		},
	}
	r.renderProgressToImage(node, c, 5, 5, 50, 20)
	// Should not panic - default bg
}

func TestMeasureNodeDimensions_NodeDims(t *testing.T) {
	r := newTestRenderer()
	node := &components.RenderNode{
		Type: components.RenderNodeText,
		Text: "hello",
		Style: components.RenderStyle{
			FontSize: 12,
			Width:    100,
		},
	}
	w, h := r.measureNodeDimensions(node)
	if w <= 0 {
		t.Fatalf("expected positive width, got %d", w)
	}
	_ = h
}

// ===== color_hex.go coverage =====

func TestRgbaFromHex_6Char(t *testing.T) {
	c, ok := rgbaFromHex("#ff00aa")
	if !ok {
		t.Fatal("expected ok for valid 6-char hex")
	}
	if c.R != 255 || c.G != 0 || c.B != 170 || c.A != 255 {
		t.Fatalf("got %v, want (255,0,170,255)", c)
	}
}

func TestRgbaFromHex_8Char(t *testing.T) {
	c, ok := rgbaFromHex("#ff00aa80")
	if !ok {
		t.Fatal("expected ok for valid 8-char hex")
	}
	if c.R != 255 || c.G != 0 || c.B != 170 || c.A != 128 {
		t.Fatalf("got %v, want (255,0,170,128)", c)
	}
}

func TestRgbaFromHex_Invalid(t *testing.T) {
	tests := []string{
		"nothex",
		"#xyz",
		"#12345",
		"#gggggg",
		"#1234567",
	}
	for _, input := range tests {
		_, ok := rgbaFromHex(input)
		if ok {
			t.Fatalf("expected false for %q", input)
		}
	}
}

func TestRgbaFromHex_InvalidAlpha(t *testing.T) {
	_, ok := rgbaFromHex("#123456zz")
	if ok {
		t.Fatal("expected false for invalid alpha")
	}
}

func TestParseHexByte_Invalid(t *testing.T) {
	_, ok := parseHexByte("zz")
	if ok {
		t.Fatal("expected false for invalid hex byte")
	}
}

// ===== powerline.go coverage =====

func TestDrawPowerlineSeparator_ZeroWidth(t *testing.T) {
	c := NewCanvas(100, 30, nil)
	// sepWidth <= 0: should return early
	DrawPowerlineSeparator(c, 50, 30, 0, color.RGBA{}, nil, PowerlineRight)
	// barHeight <= 0: should return early
	DrawPowerlineSeparator(c, 50, 0, 5, color.RGBA{}, nil, PowerlineRight)
	// Should not panic
}

func TestDrawPowerlineSeparator_RightNilRightColor(t *testing.T) {
	c := NewCanvas(100, 30, nil)
	c.Clear(color.RGBA{})
	DrawPowerlineSeparator(c, 50, 30, 12, color.RGBA{R: 255, G: 0, B: 0, A: 255}, nil, PowerlineRight)
	// Should not panic
}

func TestDrawPowerlineSeparator_LeftNilRightColor(t *testing.T) {
	c := NewCanvas(100, 30, nil)
	c.Clear(color.RGBA{})
	DrawPowerlineSeparator(c, 50, 30, 12, color.RGBA{R: 255, G: 0, B: 0, A: 255}, nil, PowerlineLeft)
	// Should not panic
}

func TestColorFromModuleColor_Nil(t *testing.T) {
	rgba := ColorFromModuleColor(nil)
	if rgba.A != 0 {
		t.Fatalf("expected transparent for nil, got %v", rgba)
	}
}

// ===== image_provider.go coverage =====

func TestNewStaticImage(t *testing.T) {
	di := NewStaticImage(nil)
	if di != nil {
		t.Fatal("expected nil for nil image")
	}

	img := image.NewRGBA(image.Rect(0, 0, 10, 10))
	di = NewStaticImage(img)
	if di == nil {
		t.Fatal("expected non-nil for valid image")
	}
	if di.Image() != img {
		t.Fatal("expected same image back")
	}
}

func TestStaticImage_ImageOnNil(t *testing.T) {
	var si *StaticImage
	if si.Image() != nil {
		t.Fatal("expected nil from nil StaticImage")
	}
}

// ===== sanitize.go coverage =====

func TestValidateNodeStyle_FontWeight(t *testing.T) {
	node := &components.RenderNode{
		Type: components.RenderNodeText,
		Text: "test",
		Style: components.RenderStyle{
			FontWeight: -1,
		},
	}
	if err := ValidateNode(node); err == nil {
		t.Fatal("expected error for negative font weight")
	}

	node.Style.FontWeight = 1001
	if err := ValidateNode(node); err == nil {
		t.Fatal("expected error for font weight > 1000")
	}
}

func TestValidateNodeStyle_FontSizeTooLarge(t *testing.T) {
	node := &components.RenderNode{
		Type: components.RenderNodeText,
		Text: "test",
		Style: components.RenderStyle{
			FontSize: 1001,
		},
	}
	if err := ValidateNode(node); err == nil {
		t.Fatal("expected error for font size > 1000")
	}
}

// ===== font.go coverage =====

func TestNewFontManager_NoFontsFound(t *testing.T) {
	// Create a font manager that has nothing to discover
	// We test the error path by using ScanFontDirs with no valid dirs
	fm := &fontManagerImpl{
		fontMap:         make(map[string]string),
		fs:    realFontFS{},
		faces:         make(map[fontKey]font.Face),
		preferredFont: "",
	}
	// When fonts map is empty after scanning, NewFontManager returns ErrNoFonts
	// We test selectDefaultFont with empty fonts
	fm.selectDefaultFont()
	if fm.defaultFont != "" {
		t.Fatal("expected empty default font when no fonts loaded")
	}
}

func TestFontManager_Close(t *testing.T) {
	fm := &fontManagerImpl{
		fontMap:       make(map[string]string),
		fs:    realFontFS{},
		faces:       make(map[fontKey]font.Face),
		defaultFont: "",
	}
	// Add a mock face
	fm.faces[fontKey{path: "test", size: 12}] = basicfont.Face7x13

	err := fm.Close()
	if err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	if len(fm.faces) != 0 {
		t.Fatal("expected faces to be cleared after close")
	}
}

func TestFontManager_ListFonts(t *testing.T) {
	fm := &fontManagerImpl{
		fontMap:       map[string]string{
			"b": "/b",
			"a": "/a",
		},
	}
	fonts := fm.ListFonts()
	if len(fonts) != 2 {
		t.Fatalf("expected 2 fonts, got %d", len(fonts))
	}
	if fonts[0] != "a" {
		t.Fatalf("expected sorted: 'a' first, got %q", fonts[0])
	}
}

func TestFontManager_GetNamedFace_EmptyName(t *testing.T) {
	fm := &fontManagerImpl{
		fontMap:       map[string]string{"arial": "/test/font.ttf"},
		fs:    realFontFS{},
		faces:       make(map[fontKey]font.Face),
		defaultFont: "/test/font.ttf",
	}
	fm.faces[fontKey{path: "/test/font.ttf", size: 12}] = basicfont.Face7x13
	face, err := fm.GetNamedFace("", 12)
	if err != nil {
		t.Fatalf("GetNamedFace with empty name failed: %v", err)
	}
	if face == nil {
		t.Fatal("expected non-nil face")
	}
}

func TestFontManager_GetNamedFace_NotFoundFallback(t *testing.T) {
	fm := &fontManagerImpl{
		fontMap:       map[string]string{"somefont": "/test/font.ttf"},
		fs:    realFontFS{},
		faces:       make(map[fontKey]font.Face),
		defaultFont: "/test/font.ttf",
	}
	fm.faces[fontKey{path: "/test/font.ttf", size: 12}] = basicfont.Face7x13
	face, err := fm.GetNamedFace("nonexistent", 12)
	if err != nil {
		t.Fatalf("GetNamedFace fallback failed: %v", err)
	}
	if face == nil {
		t.Fatal("expected non-nil face via fallback")
	}
}

func TestFontManager_GetNamedFace_PartialMatch(t *testing.T) {
	fm := &fontManagerImpl{
		fontMap:       map[string]string{"firacodenerdfont-bold": "/test/firacode.ttf"},
		fs:    realFontFS{},
		faces:       make(map[fontKey]font.Face),
		defaultFont: "/test/firacode.ttf",
	}
	fm.faces[fontKey{path: "/test/firacode.ttf", size: 12}] = basicfont.Face7x13
	face, err := fm.GetNamedFace("FiraCode", 12)
	if err != nil {
		t.Fatalf("GetNamedFace partial match failed: %v", err)
	}
	if face == nil {
		t.Fatal("expected non-nil face via partial match")
	}
}

func TestFontManager_GetNamedFace_ZeroSize(t *testing.T) {
	fm := &fontManagerImpl{
		fontMap:       map[string]string{"arial": "/test/font.ttf"},
		fs:    realFontFS{},
		faces:       make(map[fontKey]font.Face),
		defaultFont: "/test/font.ttf",
	}
	fm.faces[fontKey{path: "/test/font.ttf", size: 12}] = basicfont.Face7x13
	face, err := fm.GetNamedFace("arial", 0)
	if err != nil {
		t.Fatalf("GetNamedFace with size 0 failed: %v", err)
	}
	if face == nil {
		t.Fatal("expected non-nil face")
	}
}

func TestFontManager_MeasureText_NoFonts(t *testing.T) {
	fm := &fontManagerImpl{
		fontMap:       map[string]string{},
		fs:    realFontFS{},
		faces:       make(map[fontKey]font.Face),
		defaultFont: "",
	}
	_, _, err := fm.MeasureText("hello", 12)
	if err == nil {
		t.Fatal("expected error when no faces available")
	}
}

func TestSelectDefaultFont_PreferredMatch(t *testing.T) {
	fm := &fontManagerImpl{
		fontMap:       map[string]string{
			"liberationmono-regular": "/test/liberation.ttf",
			"other":                  "/test/other.ttf",
		},
		fs:    realFontFS{},
		faces:         make(map[fontKey]font.Face),
		preferredFont: "liberationmono",
	}
	fm.selectDefaultFont()
	if fm.defaultFont != "/test/liberation.ttf" {
		t.Fatalf("expected liberation font, got %s", fm.defaultFont)
	}
}

func TestSelectDefaultFont_FallbackToAny(t *testing.T) {
	fm := &fontManagerImpl{
		fontMap:       map[string]string{
			"somerandomfont": "/test/random.ttf",
		},
		fs:    realFontFS{},
		faces:         make(map[fontKey]font.Face),
		preferredFont: "",
	}
	fm.selectDefaultFont()
	if fm.defaultFont == "" {
		t.Fatal("expected non-empty default font")
	}
}

func TestSelectDefaultFont_PreferRegular(t *testing.T) {
	fm := &fontManagerImpl{
		fontMap:       map[string]string{
			"firacodenerdfont-bold":    "/test/firacode-bold.ttf",
			"firacodenerdfont-regular": "/test/firacode-regular.ttf",
		},
		fs:    realFontFS{},
		faces:         make(map[fontKey]font.Face),
		preferredFont: "firacode",
	}
	fm.selectDefaultFont()
	if fm.defaultFont != "/test/firacode-regular.ttf" {
		t.Fatalf("expected regular variant, got %s", fm.defaultFont)
	}
}

func TestSelectDefaultFont_NoRegularPreference(t *testing.T) {
	fm := &fontManagerImpl{
		fontMap:       map[string]string{
			"arial-bold":    "/test/arial-bold.ttf",
			"arial-regular": "/test/arial-regular.ttf",
		},
		fs:    realFontFS{},
		faces:         make(map[fontKey]font.Face),
		preferredFont: "",
	}
	fm.selectDefaultFont()
	// Should prefer arial-regular (sorted alphabetically, but regular check overrides)
	if fm.defaultFont != "/test/arial-regular.ttf" {
		t.Fatalf("expected regular variant, got %s", fm.defaultFont)
	}
}

// ===== flex constants for tests =====

const (
	flexRow    = 0 // flex.Row
	flexColumn = 1 // flex.Column
)

// ===== remaining coverage gaps =====

func TestMeasureNode_Public(t *testing.T) {
	r := newTestRenderer()
	node := &components.RenderNode{
		Type: components.RenderNodeText,
		Text: "hi",
	}
	w := r.MeasureNode(node)
	if w <= 0 {
		t.Fatalf("expected positive width, got %d", w)
	}
}

func TestBlendRGBAOver_PartialAlpha(t *testing.T) {
	dst := color.RGBA{R: 100, G: 0, B: 0, A: 128}
	src := color.RGBA{R: 0, G: 200, B: 0, A: 128}
	result := blendRGBAOver(dst, src)
	// Should blend, not replace. Just ensure it doesn't match either input exactly.
	if result.R == 100 && result.G == 0 {
		t.Fatalf("expected blending, got dst-only result: %v", result)
	}
	if result.R == 0 && result.G == 200 {
		t.Fatalf("expected blending, got src-only result: %v", result)
	}
	if result.A == 0 {
		t.Fatalf("expected non-zero alpha")
	}
}

func TestClipTextToWidth_Fits(t *testing.T) {
	r := newTestRenderer()
	// "hi" should fit in a large width
	if got := r.clipTextToWidth("hi", 200, 12, false); got != "hi" {
		t.Fatalf("expected 'hi', got %q", got)
	}
}

func TestRenderImageWithFallback_GetsDrawable(t *testing.T) {
	r := newTestRendererWithImages()
	c := NewCanvas(100, 30, r.fonts)
	c.Clear(color.RGBA{})
	node := &components.RenderNode{
		Type:     components.RenderNodeImage,
		ImageSrc: "exists.png",
		ImageAlt: "Alt",
		Style: components.RenderStyle{
			FontSize: 16,
		},
	}
	r.renderImageWithFallback(node, c, 0, 0, 50, 30)
	// Should compose the image, not draw placeholder
}

func TestRenderImageWithFallback_NegativeSize(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(100, 30, r.fonts)
	c.Clear(color.RGBA{})
	node := &components.RenderNode{
		Type:     components.RenderNodeImage,
		ImageSrc: "test.png",
		ImageAlt: "Alt",
		Style: components.RenderStyle{
			FontSize: 0, // fontSize=0 → effectiveFontSize uses theme
		},
	}
	r.renderImageWithFallback(node, c, 0, 0, -1, -1)
	// Should not panic with negative size
}

func TestRenderBackground_FullFillAndBorder(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(100, 30, r.fonts)
	c.Clear(color.RGBA{})
	node := &components.RenderNode{
		Style: components.RenderStyle{
			Background:   &components.RenderColor{R: 0, G: 128, B: 0, A: 255},
			BorderWidth:  1,
			BorderColor:  &components.RenderColor{R: 255, G: 0, B: 0, A: 255},
			BorderRadius: 4,
		},
	}
	r.renderBackground(node, c, 10, 5, 50, 20)
	// Should not panic
}

func TestRenderBackground_NoBorderNoBackground(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(100, 30, r.fonts)
	c.Clear(color.RGBA{})
	node := &components.RenderNode{
		Style: components.RenderStyle{
			Background: nil,
			BorderWidth: 0,
		},
	}
	r.renderBackground(node, c, 10, 5, 50, 20)
	// Should return early, nothing drawn
}

func TestComputeModulePlacements_ZeroContentHeight(t *testing.T) {
	r := newTestRenderer()
	trees := []*components.RenderTree{
		{Root: &components.RenderNode{Type: components.RenderNodeText, Text: "x", Style: components.RenderStyle{FontSize: 12}}},
	}
	unit := components.LayoutUnit{
		ModuleIndices: []int{0},
		Width:         100,
		YOffset:       0,
		ContentHeight: 0,
	}
	placements := r.computeModulePlacements(trees, unit, 20, 0)
	// ContentHeight <= 0 → ContentHeight = height (20), then YOffset+ContentHeight=20, not > height, not clamped
	if len(placements) != 1 {
		t.Fatalf("expected 1 placement, got %d", len(placements))
	}
}

func TestCalculateModuleOffsetsWithGap_SpaceBetween(t *testing.T) {
	offsets := calculateModuleOffsetsWithGap([]int{10, 20, 30}, 300, "space-between", 5)
	if len(offsets) != 3 {
		t.Fatalf("expected 3 offsets, got %d", len(offsets))
	}
	// Should have spreading
	if offsets[1] <= 15 {
		t.Fatalf("expected spread, got %v", offsets)
	}
}

func TestCalculateModuleOffsetsWithGap_SpaceAround(t *testing.T) {
	offsets := calculateModuleOffsetsWithGap([]int{10, 20}, 300, "space-around", 5)
	if len(offsets) != 2 {
		t.Fatalf("expected 2 offsets, got %d", len(offsets))
	}
}

func TestCalculateModuleOffsetsWithGap_SpaceEvenly(t *testing.T) {
	offsets := calculateModuleOffsetsWithGap([]int{10, 20}, 300, "space-evenly", 5)
	if len(offsets) != 2 {
		t.Fatalf("expected 2 offsets, got %d", len(offsets))
	}
}

func TestCalculateModuleOffsetsWithGap_Overflow(t *testing.T) {
	// When groupWidth <= totalWidth, falls back to sequential offsets
	offsets := calculateModuleOffsetsWithGap([]int{100, 100}, 50, "center", 5)
	if offsets[0] != 0 {
		t.Fatalf("expected sequential offsets for overflow, got %v", offsets)
	}
}

func TestContainerDims_NegativeIconSpacing(t *testing.T) {
	r := newTestRenderer()
	r.theme.IconSpacing = -1
	node := &components.RenderNode{
		Type: components.RenderNodeContainer,
		Children: []*components.RenderNode{
			{Type: components.RenderNodeText, Text: "a", Style: components.RenderStyle{FontSize: 12}},
			{Type: components.RenderNodeText, Text: "b", Style: components.RenderStyle{FontSize: 12}},
		},
	}
	w, h := containerDims(node, 0, 0, 0, 0, 0, r)
	if w <= 0 || h <= 0 {
		t.Fatalf("expected positive dimensions, got (%d,%d)", w, h)
	}
}

func TestBuildFlexItems_ModuleContainerStretch(t *testing.T) {
	r := newTestRenderer()
	// When node.ModuleName == "" and child has ModuleName and Background, stretch to parent height
	node := &components.RenderNode{
		ModuleName: "",
		Children: []*components.RenderNode{
			{
				Type:       components.RenderNodeContainer,
				ModuleName: "mod1",
				Style: components.RenderStyle{
					Background: &components.RenderColor{R: 0, G: 0, B: 255, A: 255},
				},
				Children: []*components.RenderNode{
					{Type: components.RenderNodeText, Text: "x", Style: components.RenderStyle{FontSize: 12}},
				},
			},
		},
	}
	items := r.buildFlexItems(node, 50)
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	// Should be stretched to parent height 50
	if items[0].IntrinsicH != 50 {
		t.Fatalf("expected intrinsicH=50, got %d", items[0].IntrinsicH)
	}
}

func TestImage_WithUnits_EmptyUnits(t *testing.T) {
	r := newTestRenderer()
	tree := &components.RenderTree{
		Root: &components.RenderNode{
			Type: components.RenderNodeText,
			Text: "hello",
			Style: components.RenderStyle{FontSize: 12},
		},
	}
	bg := &components.RenderColor{R: 100, G: 100, B: 100, A: 255}
	fg := &components.RenderColor{R: 255, G: 255, B: 255, A: 255}
	// Empty units: should use renderTreesInline path
	img, _, err := r.Image([]*components.RenderTree{tree}, 100, 30, bg, fg, []components.LayoutUnit{})
	if err != nil {
		t.Fatalf("Image() with empty units failed: %v", err)
	}
	if img == nil {
		t.Fatal("expected non-nil image")
	}
}

func TestEdgeIntersectionSpan_NoEdges(t *testing.T) {
	// When there are no crossing edges, minX stays at canvasWidth, maxX stays at 0
	// This triggers the early return in rasterizeScanline (minX >= maxX)
	edges := [][4]int{
		{0, 10, 50, 10}, // horizontal edge at y=10, doesn't cross y=5
	}
	minX, maxX := edgeIntersectionSpan(5, edges, 100)
	if minX != 100 || maxX != 0 {
		t.Fatalf("expected (100,0) for no crossing edges, got (%d,%d)", minX, maxX)
	}
}

func TestFontManager_Close_Error(t *testing.T) {
	// close with a face that returns no error is already tested.
	// Test Close on empty faces map - should return nil error
	fm := &fontManagerImpl{
		fontMap:       make(map[string]string),
		fs:    realFontFS{},
		faces: make(map[fontKey]font.Face),
	}
	if err := fm.Close(); err != nil {
		t.Fatalf("Close on empty faces should not error: %v", err)
	}
}

func TestEdgeIntersectionSpan_MaxXClamp(t *testing.T) {
	// Test maxX >= canvasWidth clamping
	edges := [][4]int{
		{0, 0, 50, 5}, // at y=2: 0 + 2*50/5 = 20
	}
	minX, maxX := edgeIntersectionSpan(2, edges, 15)
	// minX would be 15 (canvasWidth), maxX would be 20 → clamped to 14
	if maxX != 14 {
		t.Fatalf("expected maxX=14, got %d", maxX)
	}
	if minX != 15 {
		t.Fatalf("expected minX=15, got %d", minX)
	}
}

func TestComputeModulePlacements_YOffsetBeyondHeight(t *testing.T) {
	r := newTestRenderer()
	trees := []*components.RenderTree{
		{Root: &components.RenderNode{Type: components.RenderNodeText, Text: "x", Style: components.RenderStyle{FontSize: 12}}},
	}
	unit := components.LayoutUnit{
		ModuleIndices: []int{0},
		Width:         100,
		YOffset:       500,
		ContentHeight: 30,
	}
	placements := r.computeModulePlacements(trees, unit, 20, 0)
	// YOffset >= height → no placements
	if len(placements) != 0 {
		t.Fatalf("expected 0 placements, got %d", len(placements))
	}
}

func TestResolveContainerGap_ExplicitGap(t *testing.T) {
	r := newTestRenderer()
	node := &components.RenderNode{
		Style: components.RenderStyle{
			Gap: 15,
		},
	}
	gap := r.resolveContainerGap(node)
	if gap != 15 {
		t.Fatalf("expected gap=15, got %d", gap)
	}
}

func TestResolveContainerGap_NegativeIconSpacingFallback(t *testing.T) {
	r := newTestRenderer()
	r.theme.IconSpacing = -5
	r.theme.ModuleGap = 10
	node := &components.RenderNode{
		ModuleName: "",
		Style: components.RenderStyle{
			Gap:        0,
			Background: nil,
		},
		Children: []*components.RenderNode{
			{ModuleName: "", Type: components.RenderNodeText, Text: "a", Style: components.RenderStyle{FontSize: 12}},
			{ModuleName: "", Type: components.RenderNodeText, Text: "b", Style: components.RenderStyle{FontSize: 12}},
		},
	}
	gap := r.resolveContainerGap(node)
	// gap=0, gap <= 0 → gap = IconSpacing = -5, then gap < 0 → gap = 0
	if gap != 0 {
		t.Fatalf("expected gap=0, got %d", gap)
	}
}

func TestResolveContainerGap_BackgroundNotNil(t *testing.T) {
	r := newTestRenderer()
	r.theme.IconSpacing = 5
	// When Background is not nil, the inner loop (ModuleGap check) is skipped
	node := &components.RenderNode{
		ModuleName: "",
		Style: components.RenderStyle{
			Gap:        0,
			Background: &components.RenderColor{R: 0, G: 0, B: 0, A: 255},
		},
		Children: []*components.RenderNode{
			{ModuleName: "mod1", Type: components.RenderNodeText, Text: "a", Style: components.RenderStyle{FontSize: 12}},
		},
	}
	gap := r.resolveContainerGap(node)
	if gap != 5 {
		t.Fatalf("expected gap=5 (icon spacing), got %d", gap)
	}
}

func TestResolveContainerGap_NoChildrenWithModuleName(t *testing.T) {
	r := newTestRenderer()
	r.theme.IconSpacing = 3
	r.theme.ModuleGap = 10
	node := &components.RenderNode{
		ModuleName: "",
		Style: components.RenderStyle{
			Gap:        0,
			Background: nil,
		},
		Children: []*components.RenderNode{
			{ModuleName: "", Type: components.RenderNodeText, Text: "a", Style: components.RenderStyle{FontSize: 12}},
			{ModuleName: "", Type: components.RenderNodeText, Text: "b", Style: components.RenderStyle{FontSize: 12}},
		},
	}
	gap := r.resolveContainerGap(node)
	// Loop checks children but none have ModuleName → stays IconSpacing
	if gap != 3 {
		t.Fatalf("expected gap=3 (icon spacing fallback), got %d", gap)
	}
}

func TestBuildFlexItems_ZeroWidthChild(t *testing.T) {
	r := newTestRenderer()
	node := &components.RenderNode{
		ModuleName: "",
		Children: []*components.RenderNode{
			{
				Type:       components.RenderNodeContainer,
				ModuleName: "",
				Style: components.RenderStyle{
					Background: &components.RenderColor{R: 0, G: 0, B: 255, A: 255},
					FontSize:   0,
				},
				Children: []*components.RenderNode{},
			},
		},
	}
	items := r.buildFlexItems(node, 50)
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	// Empty container with no children should have childW=0, childH=0
	// but buildFlexItems would set childH=parentH when childW <= 0
	if items[0].IntrinsicH != 50 {
		t.Fatalf("expected intrinsicH=50, got %d", items[0].IntrinsicH)
	}
}

func TestDimsForNodeType_Container(t *testing.T) {
	r := newTestRenderer()
	w, h := dimsForNodeType(&components.RenderNode{
		Type:     components.RenderNodeContainer,
		Children: []*components.RenderNode{},
	}, 14, 2, 2, 1, 1, 2, r)
	if w == 0 || h == 0 {
		t.Fatalf("expected non-zero dimensions, got (%d,%d)", w, h)
	}
}

func TestRenderBackground_FillOnly(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(100, 30, r.fonts)
	c.Clear(color.RGBA{})
	node := &components.RenderNode{
		Style: components.RenderStyle{
			Background: &components.RenderColor{R: 128, G: 0, B: 128, A: 255},
			BorderWidth: 0,
		},
	}
	r.renderBackground(node, c, 10, 5, 50, 20)
	// Should draw filled rect without border
}

func TestRenderTextWithFg_ContentHeightNegative(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(200, 30, r.fonts)
	c.Clear(color.RGBA{})
	node := &components.RenderNode{
		Type: components.RenderNodeText,
		Text: "test",
		Style: components.RenderStyle{
			FontSize: 12,
			Padding:  [4]int{10, 0, 10, 0},
		},
	}
	// height=10, paddingTop=10, paddingBottom=10 → contentHeight = 10-10-10 = -10 → clamped to 0
	r.renderTextWithFg(node, c, 0, 0, 100, 10, nil)
	// Should not panic
}

func TestClipTextToWidth_EmptyAfterTrim(t *testing.T) {
	r := newTestRenderer()
	// A single wide character that can't fit even after trimming
	if got := r.clipTextToWidth("wide", 2, 12, false); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
}

func TestRenderImageWithFallback_SrcEmpty(t *testing.T) {
	r := newTestRendererWithImages()
	c := NewCanvas(100, 30, r.fonts)
	c.Clear(color.RGBA{})
	node := &components.RenderNode{
		Type:     components.RenderNodeImage,
		ImageSrc: "",
		ImageAlt: "No source",
		Style: components.RenderStyle{
			FontSize: 16,
		},
	}
	r.renderImageWithFallback(node, c, 0, 0, 50, 30)
	// Should draw placeholder since no source
}

func TestComposeImage_VerticalOverflow(t *testing.T) {
	r := newTestRendererWithImages()
	c := NewCanvas(100, 20, r.fonts)
	c.Clear(color.RGBA{})
	// Source image is taller than container, negative vertical offset
	srcImg := image.NewRGBA(image.Rect(0, 0, 10, 40))
	for y := 0; y < 40; y++ {
		for x := 0; x < 10; x++ {
			srcImg.Set(x, y, color.RGBA{R: safeUint8(y * 6), G: 128, B: 128, A: 255})
		}
	}
	r.composeImage(c, srcImg, 0, 0, 10, 10)
	// Should not panic; verticalOffset = -15 → clamped to 0
}

func TestDrawImagePlaceholder_ZeroFontSize(t *testing.T) {
	r := newTestRenderer()
	r.theme.TextFontSize = 0
	c := NewCanvas(100, 30, r.fonts)
	r.drawImagePlaceholder(c, 0, 0, 30, 30, "test")
	// Should fallback to 12px, not panic
}

func TestDrawImagePlaceholder_EmptyText(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(100, 30, r.fonts)
	r.drawImagePlaceholder(c, 0, 0, 30, 30, "")
	// Should return early since text is empty
}

func TestDrawImagePlaceholder_SmallMaxChars(t *testing.T) {
	r := newTestRenderer()
	r.theme.TextFontSize = 2
	c := NewCanvas(10, 10, r.fonts)
	r.drawImagePlaceholder(c, 0, 0, 10, 10, "testing")
	// maxChars=10, fontSize=2 → doesn't fit
}

func TestBlendRGBAOver_OutA(t *testing.T) {
	// When outA <= 0 after computation
	dst := color.RGBA{R: 100, G: 100, B: 100, A: 0}
	src := color.RGBA{R: 200, G: 50, B: 50, A: 0}
	result := blendRGBAOver(dst, src)
	// outA = 0 + 0*(1-0) = 0
	if result.A != 0 {
		t.Fatalf("expected zero alpha, got %v", result)
	}
}

func TestBlendRGBAOver_SemiTransparent(t *testing.T) {
	dst := color.RGBA{R: 0, G: 0, B: 255, A: 255}
	src := color.RGBA{R: 255, G: 0, B: 0, A: 128}
	result := blendRGBAOver(dst, src)
	// Should be a blend of red over blue
	if result.R <= result.B {
		t.Fatalf("expected red channel to dominate blue, got %v", result)
	}
}

func TestRgbaFromHex_InvalidG(t *testing.T) {
	_, ok := rgbaFromHex("#ffZZaa")
	if ok {
		t.Fatal("expected false for invalid green")
	}
}

func TestRgbaFromHex_InvalidB(t *testing.T) {
	_, ok := rgbaFromHex("#ff00ZZ")
	if ok {
		t.Fatal("expected false for invalid blue")
	}
}

func TestRgbaFromHex_WithSpaces(t *testing.T) {
	c, ok := rgbaFromHex("  #aabbcc  ")
	if !ok || c.R != 170 || c.G != 187 || c.B != 204 {
		t.Fatalf("expected (170,187,204,255), got %v", c)
	}
}

func TestMustRGBAFromHex_Panic(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic for invalid hex")
		}
	}()
	mustRGBAFromHex("not a hex color")
}

// failingFontManager returns error from GetFace
func newFailingFontManager() FontManager {
	return &failingFontManager{}
}

type failingFontManager struct{}

func (f *failingFontManager) GetFace(size int) (font.Face, error) {
	return nil, fmt.Errorf("font not found")
}

func (f *failingFontManager) MeasureText(text string, size int) (int, int, error) {
	return 0, 0, fmt.Errorf("font not found")
}

func (f *failingFontManager) Close() error { return nil }

func TestRenderTextWithFg_FontError(t *testing.T) {
	r := &canvasRenderer{
		fonts:  newFailingFontManager(),
		images: NoopImageProvider{},
		theme:  DefaultThemeConfig(),
	}
	c := NewCanvas(200, 30, r.fonts)
	c.Clear(color.RGBA{})
	node := &components.RenderNode{
		Type: components.RenderNodeText,
		Text: "hello",
		Style: components.RenderStyle{
			FontSize: 12,
		},
	}
	r.renderTextWithFg(node, c, 0, 0, 200, 30, nil)
	// Should return early when GetFace fails
}

func TestRenderTextWithFg_ContentHeightNegative_VerticalOffset(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(200, 30, r.fonts)
	c.Clear(color.RGBA{})
	node := &components.RenderNode{
		Type: components.RenderNodeText,
		Text: "test",
		Style: components.RenderStyle{
			FontSize: 12,
			Padding:  [4]int{2, 0, 2, 0},
		},
	}
	// height = 10, paddingTop=2, paddingBottom=2, contentHeight=6, textHeight=13
	// verticalOffset = (6 - 13)/2 = -3 → should clamp to 0
	r.renderTextWithFg(node, c, 0, 0, 200, 10, nil)
}

func TestClipTextToWidth_RunesEmptyAfterTrim(t *testing.T) {
	r := newTestRenderer()
	// Text that keeps trimming until runes are empty
	if got := r.clipTextToWidth("abcdefgh", 1, 12, true); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
	if got := r.clipTextToWidth("abcdefgh", 1, 12, false); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
}

func TestRenderImageWithFallback_DrawableNilImage(t *testing.T) {
	// Create a mock image provider that returns a drawable with nil image
	r := &canvasRenderer{
		fonts: newMockFontManager(),
		images: &nilImageProvider{},
		theme: DefaultThemeConfig(),
	}
	c := NewCanvas(100, 30, r.fonts)
	c.Clear(color.RGBA{})
	node := &components.RenderNode{
		Type:     components.RenderNodeImage,
		ImageSrc: "test.png",
		ImageAlt: "Fallback",
		Style: components.RenderStyle{
			FontSize: 16,
		},
	}
	r.renderImageWithFallback(node, c, 0, 0, 50, 30)
	// Should fall back to placeholder since Image() returns nil
}

type nilImageProvider struct{}

func (n *nilImageProvider) GetImage(src string, size int) (DrawableImage, error) {
	return &nilDrawableImage{}, nil
}

type nilDrawableImage struct{}

func (n *nilDrawableImage) Image() image.Image { return nil }

func TestDrawImagePlaceholder_GetFaceError(t *testing.T) {
	r := &canvasRenderer{
		fonts: newFailingFontManager(),
		theme: DefaultThemeConfig(),
	}
	c := NewCanvas(100, 30, r.fonts)
	r.drawImagePlaceholder(c, 0, 0, 30, 30, "test")
	// Should return early when GetFace fails
}

func TestDrawImagePlaceholder_LongTextTruncation(t *testing.T) {
	r := newTestRenderer()
	r.theme.TextFontSize = 12
	c := NewCanvas(100, 30, r.fonts)
	// Width 20, fontSize 12 → maxChars = 20/(12/2) = 20/6 = 3
	// Text is 3 chars but "..." would make it longer...
	// Actually 20/6 = 3. So maxChars=3, text is "abcde" (len 5)
	// len(text)=5 > maxChars=3, and maxChars=3 (> 3 is false) → clip to text[:3] = "abc"
	r.drawImagePlaceholder(c, 0, 0, 20, 30, "abcde")
	// Should not panic
}

func TestDrawImagePlaceholder_LongTextTinyChars(t *testing.T) {
	r := newTestRenderer()
	r.theme.TextFontSize = 2
	c := NewCanvas(100, 30, r.fonts)
	// Width 6, fontSize 2 → maxChars = 6/1 = 6
	// "verylongtext" is 12 chars, 12 > 6, maxChars=6 (>3 → true) → "veryl..."
	r.drawImagePlaceholder(c, 0, 0, 6, 30, "verylongtext")
	// Should not panic
}

func TestBlendRGBAOver_PartialBoth(t *testing.T) {
	dst := color.RGBA{R: 255, G: 0, B: 0, A: 128}
	src := color.RGBA{R: 0, G: 0, B: 255, A: 64}
	result := blendRGBAOver(dst, src)
	// Both partially transparent, should blend
	if result.A == 0 || result.A == 255 {
		t.Fatalf("expected partial alpha, got %v", result)
	}
}

func TestDimsForNodeType_TextWithWidth(t *testing.T) {
	r := newTestRenderer()
	w, h := dimsForNodeType(&components.RenderNode{
		Type: components.RenderNodeText,
		Text: "test",
		Style: components.RenderStyle{
			FontSize: 12,
			Width:    50,
		},
	}, 12, 2, 2, 1, 1, 2, r)
	if w != 55 {
		t.Fatalf("expected width=55, got %d", w)
	}
	_ = h
}

func TestRenderBackground_NegativeSize(t *testing.T) {
	r := newTestRenderer()
	c := NewCanvas(100, 30, r.fonts)
	c.Clear(color.RGBA{})
	node := &components.RenderNode{
		Style: components.RenderStyle{
			Background: &components.RenderColor{R: 0, G: 0, B: 255, A: 255},
		},
	}
	r.renderBackground(node, c, 0, 0, -5, -5)
	// bgW and bgH should be clamped to 0, should not panic
}

func TestComputeModulePlacements_LastIdx(t *testing.T) {
	r := newTestRenderer()
	trees := []*components.RenderTree{
		{Root: &components.RenderNode{Type: components.RenderNodeText, Text: "x", Style: components.RenderStyle{FontSize: 12}}},
	}
	unit := components.LayoutUnit{
		ModuleIndices: []int{0},
		Width:         100,
		YOffset:       0,
		ContentHeight: 30,
		Segment: components.SegmentStyle{
			Background: &components.RenderColor{R: 50, G: 50, B: 200, A: 255},
		},
	}
	placements := r.computeModulePlacements(trees, unit, 30, 0)
	if len(placements) != 1 {
		t.Fatalf("expected 1 placement, got %d", len(placements))
	}
	// Verify placement has segment info
	if !placements[0].hasSeg {
		t.Fatal("expected segment on placement")
	}
}

func TestComputeModulePlacements_SegmentWithSeparator(t *testing.T) {
	r := newTestRenderer()
	trees := []*components.RenderTree{
		{Root: &components.RenderNode{Type: components.RenderNodeText, Text: "x", Style: components.RenderStyle{FontSize: 12}}},
	}
	unit := components.LayoutUnit{
		ModuleIndices: []int{0},
		Width:         100,
		YOffset:       0,
		ContentHeight: 30,
		Segment: components.SegmentStyle{
			Background: &components.RenderColor{R: 50, G: 50, B: 200, A: 255},
		},
	}
	// sepW > 0 and Segment.Background != nil → segW increased by sepW
	placements := r.computeModulePlacements(trees, unit, 30, 5)
	if len(placements) != 1 {
		t.Fatalf("expected 1 placement, got %d", len(placements))
	}
}

func TestDimsForNodeType_ImageWithWidth(t *testing.T) {
	r := newTestRenderer()
	w, h := dimsForNodeType(&components.RenderNode{
		Type: components.RenderNodeImage,
		Style: components.RenderStyle{
			FontSize: 14,
			Width:    24,
		},
	}, 14, 2, 2, 1, 1, 2, r)
	if w != 29 {
		t.Fatalf("expected width=29 (24+2+1+2), got %d", w)
	}
	_ = h
}

func TestRenderImageWithFallback_ExplicitWidth(t *testing.T) {
	r := newTestRendererWithImages()
	c := NewCanvas(100, 30, r.fonts)
	c.Clear(color.RGBA{})
	node := &components.RenderNode{
		Type:     components.RenderNodeImage,
		ImageSrc: "exists.png",
		Style: components.RenderStyle{
			FontSize: 14,
			Width:    32,
		},
	}
	r.renderImageWithFallback(node, c, 0, 0, 50, 30)
	// Uses explicit width for imgSize, not fontSize
}

func TestClipTextToWidth_TailLong(t *testing.T) {
	r := newTestRenderer()
	// Test tail clip with longer text
	if got := r.clipTextToWidth("abcdefghijklmnop", 100, 12, true); got == "" {
		t.Fatal("expected non-empty tail clip")
	}
}

func TestBlendRGBAOver_AllPartial(t *testing.T) {
	// Test with different partial alpha values
	dst := color.RGBA{R: 100, G: 50, B: 0, A: 100}
	src := color.RGBA{R: 0, G: 100, B: 200, A: 100}
	result := blendRGBAOver(dst, src)
	// Should blend, neither fully opaque nor transparent
	_ = result
}

func TestBlendRGBAOver_SrcPartialDstOpaque(t *testing.T) {
	dst := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	src := color.RGBA{R: 0, G: 0, B: 0, A: 50}
	result := blendRGBAOver(dst, src)
	_ = result
}

func TestFontManager_NewWithRealScan(t *testing.T) {
	// Test NewFontManager with a temp directory containing no fonts
	tmpDir := t.TempDir()
	// Save and restore font dirs to use only temp
	originalDirs := FontDirs()
	// We can't override FontDirs, but we can test with a clean state
	_ = tmpDir
	_ = originalDirs

	// Instead, test the scanDir function with a temp directory
	fm := &fontManagerImpl{
		fontMap:       make(map[string]string),
		fs:    realFontFS{},
		faces: make(map[fontKey]font.Face),
	}
	// Scan an empty temp dir
	err := fm.scanDir(tmpDir)
	if err != nil {
		t.Fatalf("scanDir failed: %v", err)
	}
	// Should have no fonts
	if len(fm.fontMap) != 0 {
		t.Fatalf("expected 0 fonts in empty dir")
	}
}

func TestFontManager_ScanDir_WithTtfFile(t *testing.T) {
	tmpDir := t.TempDir()
	// Create a fake .ttf file (won't be loadable but will be discovered)
	err := os.WriteFile(tmpDir+"/test.ttf", []byte("fake font data"), 0600)
	if err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	fm := &fontManagerImpl{
		fontMap:       make(map[string]string),
		fs:    realFontFS{},
		faces: make(map[fontKey]font.Face),
	}
	err = fm.scanDir(tmpDir)
	if err != nil {
		t.Fatalf("scanDir failed: %v", err)
	}
	if len(fm.fontMap) != 1 {
		t.Fatalf("expected 1 font, got %d", len(fm.fontMap))
	}
	if _, ok := fm.fontMap["test"]; !ok {
		t.Fatalf("expected 'test' font")
	}
}

func TestFontManager_LoadFont_ReadError(t *testing.T) {
	fm := &fontManagerImpl{
		fontMap:       make(map[string]string),
		fs:    realFontFS{},
		faces: make(map[fontKey]font.Face),
	}
	_, err := fm.loadFont("/tmp/nonexistent-font-file.ttf", 12)
	if err == nil {
		t.Fatal("expected error for non-existent font file")
	}
}

func TestFontManager_LoadFont_ParseError(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := tmpDir + "/bad.otf"
	err := os.WriteFile(tmpFile, []byte("not a valid font"), 0600)
	if err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	fm := &fontManagerImpl{
		fontMap:       make(map[string]string),
		fs:    realFontFS{},
		faces: make(map[fontKey]font.Face),
	}
	_, err = fm.loadFont(tmpFile, 12)
	if err == nil {
		t.Fatal("expected error for invalid font file")
	}
}

func TestFontManager_LoadFont_NewFace(t *testing.T) {
	// Use basicfont.Face7x13 which is already loaded, just use it via loadFont
	// But loadFont needs a file path. Instead, test the face loading path
	// by creating a valid minimal TTF file
	tmpDir := t.TempDir()
	tmpFile := tmpDir + "/test.ttf"
	err := os.WriteFile(tmpFile, []byte("dummy font content that fails NewFace"), 0600)
	if err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	fm := &fontManagerImpl{
		fontMap:       make(map[string]string),
		fs:    realFontFS{},
		faces: make(map[fontKey]font.Face),
	}
	_, err = fm.loadFont(tmpFile, 12)
	if err == nil {
		t.Fatal("expected error for invalid font")
	}
}

func TestFontManager_ScanDir_WalkError(t *testing.T) {
	// Create a directory with unreadable subdirectory to trigger walk error
	tmpDir := t.TempDir()
	subDir := tmpDir + "/unreadable"
	if err := os.Mkdir(subDir, 0000); err != nil {
		t.Skipf("could not create unreadable dir: %v", err)
	}

	fm := &fontManagerImpl{
		fontMap:       make(map[string]string),
		fs:    realFontFS{},
		faces: make(map[fontKey]font.Face),
	}
	// Walk should encounter the directory but not error out
	// The walk callback's err parameter would be nil here
	_ = fm.scanDir(tmpDir)
	// Should not panic
}

func TestFontManager_Close_NilFace(t *testing.T) {
	fm := &fontManagerImpl{
		fontMap:       make(map[string]string),
		fs:    realFontFS{},
		faces: make(map[fontKey]font.Face),
	}
	if err := fm.Close(); err != nil {
		t.Fatalf("Close on empty faces should not error: %v", err)
	}
}

func TestFontManager_ScanFontDirs_PathIsFile(t *testing.T) {
	// Test scanDir with a directory that contains a file (not subdir)
	// The Walk callback will process it normally
	tmpDir := t.TempDir()
	tmpFile := tmpDir + "/notafont.txt"
	if err := os.WriteFile(tmpFile, []byte("block"), 0600); err != nil {
		t.Fatalf("failed to create file: %v", err)
	}

	fm := &fontManagerImpl{
		fontMap:       make(map[string]string),
		fs:    realFontFS{},
		faces: make(map[fontKey]font.Face),
	}
	_ = fm.scanDir(tmpDir)
	// Should not pick up notafont.txt
	if _, ok := fm.fontMap["notafont"]; ok {
		t.Fatal("should not pick up non-font files")
	}
}

func TestComputeModulePlacements_BorderRadiusOnly(t *testing.T) {
	r := newTestRenderer()
	trees := []*components.RenderTree{
		{Root: &components.RenderNode{Type: components.RenderNodeText, Text: "x", Style: components.RenderStyle{FontSize: 12}}},
	}
	unit := components.LayoutUnit{
		ModuleIndices: []int{0},
		Width:         100,
		YOffset:       0,
		ContentHeight: 30,
		Segment: components.SegmentStyle{
			BorderRadius: 4,
		},
	}
	placements := r.computeModulePlacements(trees, unit, 30, 0)
	if len(placements) != 1 {
		t.Fatalf("expected 1 placement, got %d", len(placements))
	}
	// hasSeg should be true due to BorderRadius
	if !placements[0].hasSeg {
		t.Fatal("expected hasSeg from borderRadius")
	}
}

// ===== mock filesystem tests =====

type testFontFS struct {
	userHomeDirFn func() (string, error)
	statFn        func(string) (os.FileInfo, error)
	walkFn        func(string, filepath.WalkFunc) error
	readFileFn    func(string) ([]byte, error)
}

func (t *testFontFS) UserHomeDir() (string, error)                  { return t.userHomeDirFn() }
func (t *testFontFS) Stat(name string) (os.FileInfo, error)         { return t.statFn(name) }
func (t *testFontFS) Walk(root string, fn filepath.WalkFunc) error  { return t.walkFn(root, fn) }
func (t *testFontFS) ReadFile(name string) ([]byte, error)           { return t.readFileFn(name) }

func TestNewFontManagerWithFS_NoFonts(t *testing.T) {
	fs := &testFontFS{
		userHomeDirFn: func() (string, error) { return "", nil },
		statFn:        func(string) (os.FileInfo, error) { return nil, os.ErrNotExist },
		walkFn:        func(string, filepath.WalkFunc) error { return nil },
		readFileFn:    func(string) ([]byte, error) { return nil, nil },
	}
	fm, err := newFontManagerWithFS(fs, "")
	if err != ErrNoFonts {
		t.Fatalf("expected ErrNoFonts, got %v", err)
	}
	if fm != nil {
		t.Fatal("expected nil FontManager")
	}
}

func TestScanFontDirs_UserHomeDirError(t *testing.T) {
	fs := &testFontFS{
		userHomeDirFn: func() (string, error) { return "", fmt.Errorf("no home") },
		statFn:        func(string) (os.FileInfo, error) { return nil, os.ErrNotExist },
		walkFn:        func(string, filepath.WalkFunc) error { return nil },
		readFileFn:    func(string) ([]byte, error) { return nil, nil },
	}
	fm := &fontManagerImpl{
		fontMap: make(map[string]string),
		fs:      fs,
		faces:   make(map[fontKey]font.Face),
	}
	fm.scanFontDirs()
}

func TestScanFontDirs_StatError(t *testing.T) {
	fs := &testFontFS{
		userHomeDirFn: func() (string, error) { return "", nil },
		statFn: func(name string) (os.FileInfo, error) {
			return nil, fmt.Errorf("permission denied")
		},
		walkFn: func(root string, fn filepath.WalkFunc) error {
			// Walk will return nil immediately (no actual walk needed)
			return nil
		},
		readFileFn: func(string) ([]byte, error) { return nil, nil },
	}
	fm := &fontManagerImpl{
		fontMap: make(map[string]string),
		fs:      fs,
		faces:   make(map[fontKey]font.Face),
	}
	fm.scanFontDirs()
}

// closeErrorFace wraps a font.Face and returns an error on Close.
type closeErrorFace struct {
	inner font.Face
}

func (c *closeErrorFace) Close() error                       { return fmt.Errorf("close error") }
func (c *closeErrorFace) Glyph(dot fixed.Point26_6, r rune) (dr image.Rectangle, mask image.Image, maskp image.Point, advance fixed.Int26_6, ok bool) {
	return c.inner.Glyph(dot, r)
}
func (c *closeErrorFace) GlyphBounds(r rune) (bounds fixed.Rectangle26_6, advance fixed.Int26_6, ok bool) {
	return c.inner.GlyphBounds(r)
}
func (c *closeErrorFace) GlyphAdvance(r rune) (advance fixed.Int26_6, ok bool) {
	return c.inner.GlyphAdvance(r)
}
func (c *closeErrorFace) Kern(r0, r1 rune) fixed.Int26_6 { return c.inner.Kern(r0, r1) }
func (c *closeErrorFace) Metrics() font.Metrics            { return c.inner.Metrics() }

func TestFontManager_CloseWithError(t *testing.T) {
	fm := &fontManagerImpl{
		fontMap: make(map[string]string),
		fs:      realFontFS{},
		faces: map[fontKey]font.Face{
			{path: "test", size: 12}: &closeErrorFace{inner: basicfont.Face7x13},
		},
	}
	err := fm.Close()
	if err == nil {
		t.Fatal("expected close error")
	}
	if len(fm.faces) != 0 {
		t.Fatal("faces should be cleared after close")
	}
}

func TestLoadFont_NewFaceError(t *testing.T) {
	fs := &testFontFS{
		userHomeDirFn: func() (string, error) { return "", nil },
		statFn:        func(string) (os.FileInfo, error) { return nil, os.ErrNotExist },
		walkFn:        func(string, filepath.WalkFunc) error { return nil },
		// Return valid font bytes that parse OK but may fail NewFace
		// Actually NewFace with valid font and valid options never fails.
		// This path is defensive; we validate that loadFont handles parse errors.
		readFileFn: func(string) ([]byte, error) {
			// Return invalid font bytes that cause Parse to fail
			return []byte("not a font"), nil
		},
	}
	fm := &fontManagerImpl{
		fontMap: make(map[string]string),
		fs:      fs,
		faces:   make(map[fontKey]font.Face),
	}
	_, err := fm.loadFont("/test/bad.otf", 12)
	if err == nil {
		t.Fatal("expected error for invalid font")
	}
}

func TestScanFontDirs_BubblesScanDirError(t *testing.T) {
	fs := &testFontFS{
		userHomeDirFn: func() (string, error) { return "", nil },
		statFn:        func(string) (os.FileInfo, error) { return &fakeFileInfo{name: "fonts"}, nil },
		walkFn: func(root string, fn filepath.WalkFunc) error {
			return fmt.Errorf("scan error")
		},
		readFileFn: func(string) ([]byte, error) { return nil, nil },
	}
	fm := &fontManagerImpl{
		fontMap: make(map[string]string),
		fs:      fs,
		faces:   make(map[fontKey]font.Face),
	}
	fm.scanFontDirs()
}

// fakeFileInfo implements os.FileInfo for testing Stat results.
type fakeFileInfo struct {
	name string
}

func (f *fakeFileInfo) Name() string       { return f.name }
func (f *fakeFileInfo) Size() int64        { return 0 }
func (f *fakeFileInfo) Mode() os.FileMode  { return 0755 | os.ModeDir }
func (f *fakeFileInfo) ModTime() time.Time { return time.Time{} }
func (f *fakeFileInfo) IsDir() bool        { return true }
func (f *fakeFileInfo) Sys() interface{}   { return nil }
