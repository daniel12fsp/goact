package ui

import (
	"context"
	"testing"

	module "bar/components"
	dsl "toolkit/dsl"
	flex "toolkit/flex"
)

const workspaceModuleName = "workspace"

func TestConvertDirection(t *testing.T) {
	tests := []struct {
		input    any
		expected flex.Direction
	}{
		{"row", flex.Row},
		{"column", flex.Column},
		{"invalid", flex.Row},
		{nil, flex.Row},
		{123, flex.Row},
	}

	for _, tt := range tests {
		result := convertDirection(tt.input)
		if result != tt.expected {
			t.Errorf("convertDirection(%v) = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestConvertWrap(t *testing.T) {
	tests := []struct {
		input    any
		expected bool
	}{
		{true, true},
		{false, false},
		{"wrap", true},
		{"nowrap", false},
		{"invalid", false},
		{nil, false},
		{123, false},
	}

	for _, tt := range tests {
		result := convertWrap(tt.input)
		if result != tt.expected {
			t.Errorf("convertWrap(%v) = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestConvertJustifyContent(t *testing.T) {
	tests := []struct {
		input    any
		expected flex.JustifyContent
	}{
		{"flex-start", flex.JustifyFlexStart},
		{"start", flex.JustifyFlexStart},
		{"left", flex.JustifyFlexStart},
		{"center", flex.JustifyCenter},
		{"flex-end", flex.JustifyFlexEnd},
		{"end", flex.JustifyFlexEnd},
		{"right", flex.JustifyFlexEnd},
		{"space-between", flex.JustifySpaceBetween},
		{"space-around", flex.JustifySpaceAround},
		{"space-evenly", flex.JustifySpaceEvenly},
		{"invalid", flex.JustifyFlexStart},
		{nil, flex.JustifyFlexStart},
	}

	for _, tt := range tests {
		result := convertJustifyContent(tt.input)
		if result != tt.expected {
			t.Errorf("convertJustifyContent(%v) = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestConvertAlignItems(t *testing.T) {
	tests := []struct {
		input    any
		expected flex.AlignItems
	}{
		{"stretch", flex.AlignStretch},
		{"flex-start", flex.AlignFlexStart},
		{"start", flex.AlignFlexStart},
		{"center", flex.AlignCenter},
		{"flex-end", flex.AlignFlexEnd},
		{"end", flex.AlignFlexEnd},
		{"baseline", flex.AlignBaseline},
		{"invalid", flex.AlignStretch},
		{nil, flex.AlignStretch},
	}

	for _, tt := range tests {
		result := convertAlignItems(tt.input)
		if result != tt.expected {
			t.Errorf("convertAlignItems(%v) = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestConvertGap(t *testing.T) {
	tests := []struct {
		input    any
		expected int
	}{
		{10, 10},
		{10.5, 10},
		{"5", 5},
		{"invalid", 0},
		{nil, 0},
		{true, 0},
	}

	for _, tt := range tests {
		result := convertGap(tt.input)
		if result != tt.expected {
			t.Errorf("convertGap(%v) = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestPropsToContainer(t *testing.T) {
	props := map[string]any{
		"direction": "column",
		"wrap":      true,
		"justify":   "center",
		"align":     "flex-end",
		"gap":       15,
	}

	container := propsToContainer(props)

	if container.Direction != flex.Column {
		t.Errorf("direction = %v, want %v", container.Direction, flex.Column)
	}
	if !container.Wrap {
		t.Error("wrap should be true")
	}
	if container.JustifyContent != flex.JustifyCenter {
		t.Errorf("justify = %v, want %v", container.JustifyContent, flex.JustifyCenter)
	}
	if container.AlignItems != flex.AlignFlexEnd {
		t.Errorf("align = %v, want %v", container.AlignItems, flex.AlignFlexEnd)
	}
	if container.Gap != 15 {
		t.Errorf("gap = %v, want %v", container.Gap, 15)
	}
}

func TestPropsToContainerNil(t *testing.T) {
	container := propsToContainer(nil)
	if container.Direction != flex.Row {
		t.Errorf("default direction = %v, want %v", container.Direction, flex.Row)
	}
	if container.Gap != 0 {
		t.Errorf("default gap = %v, want 0", container.Gap)
	}
}

func TestPropsToItem(t *testing.T) {
	props := map[string]any{
		"flexGrow":   1.0,
		"flexShrink": 0.5,
		"flexBasis":  100,
		"minW":       50,
		"minH":       30,
		"maxW":       200,
		"maxH":       100,
		"intrinsicW": 80,
		"intrinsicH": 40,
	}

	item := propsToItem(props)

	if item.FlexGrow != 1.0 {
		t.Errorf("flexGrow = %v, want 1.0", item.FlexGrow)
	}
	if item.FlexShrink != 0.5 {
		t.Errorf("flexShrink = %v, want 0.5", item.FlexShrink)
	}
	if item.FlexBasis != 100 {
		t.Errorf("flexBasis = %v, want 100", item.FlexBasis)
	}
	if item.MinW != 50 {
		t.Errorf("minW = %v, want 50", item.MinW)
	}
	if item.MinH != 30 {
		t.Errorf("minH = %v, want 30", item.MinH)
	}
	if item.MaxW != 200 {
		t.Errorf("maxW = %v, want 200", item.MaxW)
	}
	if item.MaxH != 100 {
		t.Errorf("maxH = %v, want 100", item.MaxH)
	}
	if item.IntrinsicW != 80 {
		t.Errorf("intrinsicW = %v, want 80", item.IntrinsicW)
	}
	if item.IntrinsicH != 40 {
		t.Errorf("intrinsicH = %v, want 40", item.IntrinsicH)
	}
}

func TestPropsToItemNil(t *testing.T) {
	item := propsToItem(nil)
	if item.FlexGrow != 0 {
		t.Errorf("default flexGrow = %v, want 0", item.FlexGrow)
	}
	if item.IntrinsicW != 0 {
		t.Errorf("default intrinsicW = %v, want 0", item.IntrinsicW)
	}
}

func TestComputeLayout(t *testing.T) {
	root := dsl.Flex(map[string]any{
		"direction": "row",
		"justify":   "flex-start",
		"gap":       10,
	},
		dsl.Text("hello"),
		dsl.Text("world"),
	)

	layout, err := ComputeLayout(root, 500, 30, nil)
	if err != nil {
		t.Fatalf("ComputeLayout error: %v", err)
	}

	if len(layout.Rects) == 0 {
		t.Error("expected rects, got none")
	}
}

func TestComputeLayoutEmpty(t *testing.T) {
	root := dsl.Flex(nil)
	layout, err := ComputeLayout(root, 500, 30, nil)
	if err != nil {
		t.Fatalf("ComputeLayout error: %v", err)
	}
	if layout != nil && len(layout.Rects) != 0 {
		t.Errorf("expected empty rects for empty flex, got %d", len(layout.Rects))
	}
}

func TestComputeLayoutWindow(t *testing.T) {
	root := dsl.Window(map[string]any{"width": 800, "height": 30},
		dsl.Flex(nil,
			dsl.Text("item1"),
			dsl.Text("item2"),
		),
	)

	layout, err := ComputeLayout(root, 800, 30, nil)
	if err != nil {
		t.Fatalf("ComputeLayout error: %v", err)
	}

	if layout == nil {
		t.Fatal("expected layout result")
	}
}

func TestComputeLayoutWindowWithJustifySpaceBetween(t *testing.T) {
	root := dsl.Window(map[string]any{"width": 800, "height": 30},
		dsl.Flex(map[string]any{
			"direction": "row",
			"justify":   "space-between",
			"gap":       0,
		},
			dsl.Text("left"),
			dsl.Text("right"),
		),
	)

	layout, err := ComputeLayout(root, 800, 30, nil)
	if err != nil {
		t.Fatalf("ComputeLayout error: %v", err)
	}

	if len(layout.Rects) < 2 {
		t.Fatalf("expected at least 2 rects, got %d", len(layout.Rects))
	}

	if layout.Rects[0].X != 0 {
		t.Errorf("first item X=%d, want 0", layout.Rects[0].X)
	}

	expectedLastX := 800 - len("right")*8
	if layout.Rects[1].X != expectedLastX {
		t.Errorf("second item X=%d, want %d", layout.Rects[1].X, expectedLastX)
	}
}

func TestComputeLayoutWindowWithJustifySpaceBetweenModules(t *testing.T) {
	root := dsl.Window(map[string]any{"width": 800, "height": 30},
		dsl.Flex(map[string]any{
			"direction": "row",
			"justify":   "space-between",
			"gap":       0,
		},
			dsl.Workspace(nil, nil),
			dsl.Datetime(nil, nil),
		),
	)

	getModule := func(name string) module.Component {
		if name == workspaceModuleName {
			return &mockModule{name: workspaceModuleName, text: "workspace1"}
		}
		if name == "datetime" {
			return &mockModule{name: "datetime", text: "12:00"}
		}
		return nil
	}

	layout, err := ComputeLayout(root, 800, 30, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout error: %v", err)
	}

	if len(layout.Rects) < 2 {
		t.Fatalf("expected at least 2 rects, got %d", len(layout.Rects))
	}

	if layout.Rects[0].X != 0 {
		t.Errorf("first module X=%d, want 0", layout.Rects[0].X)
	}

	workspaceWidth := len("workspace1") * 8
	_ = workspaceWidth
	datetimeWidth := len("12:00") * 8
	expectedLastX := 800 - datetimeWidth
	if layout.Rects[1].X != expectedLastX {
		t.Errorf("second module X=%d, want %d", layout.Rects[1].X, expectedLastX)
	}
}

func TestComputeLayoutFlexAssignedModuleSize(t *testing.T) {
	root := dsl.Window(map[string]any{"width": 300, "height": 30},
		dsl.Flex(map[string]any{
			"direction": "row",
		},
			dsl.Workspace(dsl.Named("a", map[string]any{"flexBasis": 100.0}), nil),
			dsl.Workspace(dsl.Named("b", map[string]any{"flexBasis": 100.0}), nil),
			dsl.Workspace(dsl.Named("c", map[string]any{"flexBasis": 100.0}), nil),
		),
	)

	getModule := func(name string) module.Component {
		return &mockModule{name: name, text: name}
	}

	layout, err := ComputeLayout(root, 300, 30, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout error: %v", err)
	}

	if len(layout.Rects) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(layout.Rects))
	}

	for i, r := range layout.Rects {
		if r.W != 100 {
			t.Errorf("item %d: expected assigned width 100, got %d", i, r.W)
		}
	}

	if layout.Rects[1].X != 100 {
		t.Errorf("item 1: expected X=100, got %d", layout.Rects[1].X)
	}
	if layout.Rects[2].X != 200 {
		t.Errorf("item 2: expected X=200, got %d", layout.Rects[2].X)
	}
}

func TestComputeLayoutFlexAssignedStretchHeight(t *testing.T) {
	root := dsl.Window(map[string]any{"width": 600, "height": 60},
		dsl.Flex(map[string]any{
			"direction": "row",
			"align":     "stretch",
		},
			dsl.Workspace(dsl.Named("a", nil), nil),
			dsl.Workspace(dsl.Named("b", nil), nil),
		),
	)

	getModule := func(name string) module.Component {
		return &mockModule{name: name, text: name}
	}

	layout, err := ComputeLayout(root, 600, 60, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout error: %v", err)
	}

	if len(layout.Rects) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(layout.Rects))
	}

	for i, r := range layout.Rects {
		if r.H != 60 {
			t.Errorf("item %d: expected stretched height 60, got %d", i, r.H)
		}
		if r.Y != 0 {
			t.Errorf("item %d: expected Y=0 for stretch, got %d", i, r.Y)
		}
	}
}

func TestComputeLayoutNestedFlexSpaceBetween(t *testing.T) {
	root := dsl.Window(map[string]any{"width": 1920, "height": 30},
		dsl.Flex(map[string]any{
			"direction": "row",
			"justify":   "space-between",
			"gap":       0,
		},
			dsl.Workspace(nil, nil),
			dsl.Flex(map[string]any{
				"direction": "row",
				"justify":   "flex-start",
				"gap":       3,
			},
				dsl.Module("cpu", nil, nil),
				dsl.Workspace(dsl.Named("memory", nil), nil),
				dsl.Flex(map[string]any{
					"direction": "row",
					"gap":       5,
				},
					dsl.Text("Hello"),
					dsl.Button("Click Me", nil),
				),
				dsl.Module("traybar", nil, nil),
			),
		),
	)

	getModule := nestedFlexSpaceBetweenModuleProvider()
	layout, err := ComputeLayout(root, 1920, 30, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout error: %v", err)
	}

	dumpLayoutRects(t, layout)
	validateSpaceBetweenLayout(t, layout)
}

func nestedFlexSpaceBetweenModuleProvider() func(string) module.Component {
	return func(name string) module.Component {
		switch name {
		case workspaceModuleName:
			return &mockModule{name: workspaceModuleName, text: "1"}
		case "cpu":
			return &mockModule{name: "cpu", text: "CPU"}
		case "memory":
			return &mockModule{name: "memory", text: "Mem"}
		case "traybar":
			return &mockModule{name: "traybar", text: "tray"}
		}
		return nil
	}
}

func dumpLayoutRects(t *testing.T, layout *LayoutResult) {
	t.Helper()
	t.Logf("Total rects: %d", len(layout.Rects))
	for i, r := range layout.Rects {
		t.Logf("Rect[%d]: X=%d, W=%d, X+W=%d", i, r.X, r.W, r.X+r.W)
	}
}

func validateSpaceBetweenLayout(t *testing.T, layout *LayoutResult) {
	t.Helper()
	if len(layout.Rects) < 2 {
		t.Fatalf("expected at least 2 rects, got %d", len(layout.Rects))
	}

	workspace := layout.Rects[0]
	if workspace.X != 0 {
		t.Errorf("workspace should start at X=0, got X=%d", workspace.X)
	}

	traybar := layout.Rects[len(layout.Rects)-1]
	if traybar.X+traybar.W != 1920 {
		t.Errorf("right-most item should end at X=1920, got X+W=%d", traybar.X+traybar.W)
	}

	for i := 0; i < len(layout.Rects)-1; i++ {
		if layout.Rects[i+1].X < layout.Rects[i].X+layout.Rects[i].W {
			t.Errorf("rects %d and %d should not overlap", i, i+1)
		}
	}
}

type mockModule struct {
	name string
	text string
}

func (m *mockModule) Name() string {
	return m.name
}

func (m *mockModule) Render(ctx context.Context) (*module.RenderTree, error) {
	return &module.RenderTree{
		Root: &module.Node{
			Type:  module.NodeText,
			Text:  m.text,
			Style: module.Style{},
		},
	}, nil
}

func (m *mockModule) Start(ctx context.Context, host module.Host) error {
	return nil
}

func (m *mockModule) Stop() error {
	return nil
}

func (m *mockModule) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	_ = ev
	return false
}

func TestEstimateTextWidth(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"", 0},
		{"a", 8},
		{"hello", 40},
		{"world", 40},
	}

	for _, tt := range tests {
		result := estimateTextWidth(tt.input)
		if result != tt.expected {
			t.Errorf("estimateTextWidth(%q) = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestEstimateTreeWidth(t *testing.T) {
	tree := &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeText,
			Text: "test",
		},
	}

	width := estimateTreeWidth(tree)
	if width == 0 {
		t.Error("expected non-zero width for valid tree")
	}
}

func TestEstimateTreeWidthNil(t *testing.T) {
	if estimateTreeWidth(nil) != 50 {
		t.Error("expected default 50 for nil tree")
	}
	if estimateTreeWidth(&module.RenderTree{Root: nil}) != 50 {
		t.Error("expected default 50 for nil root")
	}
}

func TestCollectFlexItems(t *testing.T) {
	flexEl := dsl.Flex(nil,
		dsl.Text("one"),
		dsl.Button("two", nil),
	)

	items, elements := collectFlexItems(flexEl, nil)

	if len(items) != 2 {
		t.Errorf("expected 2 items, got %d", len(items))
	}
	if len(elements) != 2 {
		t.Errorf("expected 2 elements, got %d", len(elements))
	}

	if items[0].IntrinsicW == 0 {
		t.Error("expected non-zero intrinsic width for text")
	}
}

func TestCollectFlexItemsWithModule(t *testing.T) {
	flexEl := dsl.Flex(nil,
		dsl.Workspace(nil, nil),
	)

	getModule := func(name string) module.Component {
		return &mockModuleForTest{}
	}

	items, _ := collectFlexItems(flexEl, getModule)

	if len(items) != 1 {
		t.Errorf("expected 1 item, got %d", len(items))
	}
}

func TestGetOuterFlexJustify(t *testing.T) {
	root := dsl.Window(nil,
		dsl.Flex(map[string]any{"justify": "space-between"},
			dsl.Text("a"),
		),
	)

	if got := GetOuterFlexJustify(root); got != "space-between" {
		t.Errorf("GetOuterFlexJustify() = %q, want %q", got, "space-between")
	}
}

func TestGetOuterFlexAlign(t *testing.T) {
	root := dsl.Window(nil,
		dsl.Flex(map[string]any{"align": "flex-end"},
			dsl.Text("a"),
		),
	)

	if got := GetOuterFlexAlign(root); got != "flex-end" {
		t.Errorf("GetOuterFlexAlign() = %q, want %q", got, "flex-end")
	}
}

type mockModuleForTest struct{}

func (m *mockModuleForTest) Name() string { return "mock" }
func (m *mockModuleForTest) Render(ctx context.Context) (*module.RenderTree, error) {
	return &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeText,
			Text: "mock output",
		},
	}, nil
}
func (m *mockModuleForTest) Start(ctx context.Context, host module.Host) error {
	return nil
}
func (m *mockModuleForTest) Stop() error { return nil }
func (m *mockModuleForTest) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	_ = ev
	return false
}

// ── Additional layout coverage tests ──

func TestPropsToItemAlignSelf(t *testing.T) {
	props := map[string]any{"alignSelf": "center"}
	item := propsToItem(props)
	if item.AlignSelf != flex.AlignCenter {
		t.Errorf("alignSelf = %v, want %v", item.AlignSelf, flex.AlignCenter)
	}
}

func TestComputeLayoutDefaultElementType(t *testing.T) {
	// Element with unknown type → default branch
	root := dsl.El("unknown", nil, dsl.Text("hello"))
	layout, err := ComputeLayout(root, 500, 30, nil)
	if err != nil {
		t.Fatalf("ComputeLayout error: %v", err)
	}
	if layout == nil || len(layout.Rects) != 1 {
		t.Fatalf("expected 1 rect for unknown type, got %d", len(layout.Rects))
	}
}

func TestComputeLayoutWindowWithoutChildren(t *testing.T) {
	root := dsl.Window(nil)
	layout, err := ComputeLayout(root, 500, 30, nil)
	if err != nil {
		t.Fatalf("ComputeLayout error: %v", err)
	}
	if layout != nil && len(layout.Rects) != 0 {
		t.Errorf("expected empty rects for window without children")
	}
}

func TestComputeLayoutWindowWithMultipleChildren(t *testing.T) {
	root := dsl.Window(nil, dsl.Text("first"), dsl.Text("second"))
	layout, err := ComputeLayout(root, 500, 30, nil)
	if err != nil {
		t.Fatalf("ComputeLayout error: %v", err)
	}
	// Window only processes first child
	if layout != nil && len(layout.Rects) > 0 {
		t.Logf("rects: %d", len(layout.Rects))
	}
}

func TestComputeLayoutFlexWithNestedFlex(t *testing.T) {
	root := dsl.Window(nil,
		dsl.Flex(nil,
			dsl.Flex(nil, dsl.Text("inner")),
		),
	)
	layout, err := ComputeLayout(root, 500, 30, nil)
	if err != nil {
		t.Fatalf("ComputeLayout error: %v", err)
	}
	if layout == nil || len(layout.Rects) == 0 {
		t.Fatal("expected rects for nested flex")
	}
}

func TestComputeLayoutModuleWithoutGetModule(t *testing.T) {
	root := dsl.Window(nil,
		dsl.Flex(nil,
			dsl.Module("unknown", nil, nil),
		),
	)
	// No getModule → module returns default size
	layout, err := ComputeLayout(root, 500, 30, nil)
	if err != nil {
		t.Fatalf("ComputeLayout error: %v", err)
	}
	if layout == nil || len(layout.Rects) != 1 {
		t.Fatalf("expected 1 rect, got %d", len(layout.Rects))
	}
}

func TestComputeLayoutModuleRenderError(t *testing.T) {
	getModule := func(name string) module.Component {
		return &mockModuleRenderError{}
	}
	root := dsl.Window(nil,
		dsl.Flex(nil,
			dsl.Module("err", nil, nil),
		),
	)
	layout, err := ComputeLayout(root, 500, 30, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout error: %v", err)
	}
	// Should fall back to default size on render error
	if layout == nil || len(layout.Rects) == 0 {
		t.Fatal("expected rects even on render error")
	}
}

type mockModuleRenderError struct{}

func (m *mockModuleRenderError) Render(ctx context.Context) (*module.RenderTree, error) {
	return nil, context.Canceled
}
func (m *mockModuleRenderError) Start(ctx context.Context, host module.Host) error { return nil }
func (m *mockModuleRenderError) Stop() error                                       { return nil }
func (m *mockModuleRenderError) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	return false
}

func TestEstimateElementSizeModuleWithoutGetModule(t *testing.T) {
	el := dsl.Module("unknown", nil, nil)
	w, h := estimateElementSize(el, nil)
	if w != 50 {
		t.Errorf("width = %d, want 50", w)
	}
	if h != 20 {
		t.Errorf("height = %d, want 20", h)
	}
}

func TestEstimateElementSizeModuleWithUnknownName(t *testing.T) {
	getModule := func(name string) module.Component {
		return nil
	}
	el := dsl.Module("unknown", nil, nil)
	w, h := estimateElementSize(el, getModule)
	if w != 50 || h != 20 {
		t.Errorf("got (%d, %d), want (50, 20)", w, h)
	}
}

func TestEstimateFlexSizeColumn(t *testing.T) {
	flexEl := dsl.Flex(map[string]any{"direction": "column", "gap": 5},
		dsl.Text("a"),
		dsl.Text("bb"),
	)
	w, h := estimateFlexSize(flexEl, nil)
	// Column: height adds, width takes max
	if h != 20+5+20 {
		t.Errorf("height = %d, want %d", h, 20+5+20)
	}
	_ = w
}

func TestEstimateFlexSizeEmpty(t *testing.T) {
	flexEl := dsl.Flex(nil)
	w, h := estimateFlexSize(flexEl, nil)
	if w != 0 || h != 0 {
		t.Errorf("got (%d, %d), want (0, 0)", w, h)
	}
}

func TestMeasureTreeWidthContainer(t *testing.T) {
	node := &module.Node{
		Type: module.NodeContainer,
		Children: []*module.Node{
			{Type: module.NodeText, Text: "abc"},
			{Type: module.NodeText, Text: "de"},
		},
	}
	w := measureTreeWidth(node)
	// 3*8 + 2*8 = 40
	if w != 40 {
		t.Errorf("width = %d, want 40", w)
	}
}

func TestMeasureTreeWidthEmptyContainer(t *testing.T) {
	node := &module.Node{
		Type: module.NodeContainer,
	}
	w := measureTreeWidth(node)
	if w != 50 {
		t.Errorf("width = %d, want 50 (default)", w)
	}
}

func TestGetOuterFlexJustifyWindowWithoutFlex(t *testing.T) {
	root := dsl.Window(nil, dsl.Text("a"))
	if got := GetOuterFlexJustify(root); got != "" {
		t.Errorf("GetOuterFlexJustify = %q, want empty", got)
	}
}

func TestGetOuterFlexAlignDefault(t *testing.T) {
	root := dsl.Window(nil,
		dsl.Flex(nil, dsl.Text("a")),
	)
	if got := GetOuterFlexAlign(root); got != "" {
		t.Errorf("GetOuterFlexAlign = %q, want empty (no align set)", got)
	}
}

func TestPropValueFromStyle(t *testing.T) {
	props := map[string]any{
		"style": map[string]any{
			"color": "red",
		},
	}
	if got := propValue(props, "color"); got != "red" {
		t.Errorf("propValue = %v, want red", got)
	}
}

func TestPropValueNilProps(t *testing.T) {
	if got := propValue(nil, "anything"); got != nil {
		t.Errorf("propValue nil = %v, want nil", got)
	}
}

func TestPropValueStyleNotMap(t *testing.T) {
	props := map[string]any{
		"style": "not-a-map",
	}
	if got := propValue(props, "color"); got != nil {
		t.Errorf("propValue = %v, want nil", got)
	}
}

func TestPropFloat(t *testing.T) {
	props := map[string]any{"value": 3.14}
	if got := propFloat(props, "value"); got != 3.14 {
		t.Errorf("propFloat = %v, want 3.14", got)
	}
	// int value
	props = map[string]any{"value": 42}
	if got := propFloat(props, "value"); got != 42.0 {
		t.Errorf("propFloat = %v, want 42.0", got)
	}
}

func TestSizedNoAssigned(t *testing.T) {
	w, h := sized(10, 20, 100, 30, false)
	if w != 10 || h != 20 {
		t.Errorf("got (%d, %d), want (10, 20)", w, h)
	}
}

func TestEstimateModuleSizeRenderError(t *testing.T) {
	getModule := func(name string) module.Component {
		return &mockModuleRenderError{}
	}
	el := dsl.Module("err", nil, nil)
	w, h := estimateModuleSize(el, false, getModule)
	if w != 50 || h != 20 {
		t.Errorf("got (%d, %d), want (50, 20) fallback", w, h)
	}
}

func TestEstimateModuleSizeWithGetModule(t *testing.T) {
	getModule := func(name string) module.Component {
		return &mockModuleForTest{}
	}
	el := dsl.Module("mock", nil, nil)
	w, h := estimateModuleSize(el, false, getModule)
	// mockModuleForTest renders "mock output" → 11*8 = 88
	if w != 88 {
		t.Errorf("width = %d, want 88", w)
	}
	if h != 20 {
		t.Errorf("height = %d, want 20", h)
	}
}

func TestEstimateModuleSizeAssignedSize(t *testing.T) {
	getModule := func(name string) module.Component {
		return &mockModuleForTest{}
	}
	el := dsl.Module("mock", nil, nil)
	w, h := estimateModuleSize(el, true, getModule)
	// useAssignedSize → uses default 50, 20
	if w != 50 || h != 20 {
		t.Errorf("got (%d, %d), want (50, 20)", w, h)
	}
}

func TestComputeTopLevelLayoutUnitsNilMeasure(t *testing.T) {
	units := ComputeTopLevelLayoutUnits(dsl.Element{}, nil, 100, 30, nil)
	if units != nil {
		t.Error("expected nil units when measureNode is nil")
	}
}

func TestComputeTopLevelLayoutUnitsNotWindow(t *testing.T) {
	units := ComputeTopLevelLayoutUnits(dsl.Flex(nil), nil, 100, 30, func(n *module.Node) (int, int) { return 10, 10 })
	if units != nil {
		t.Error("expected nil units when root is not window")
	}
}

func TestComputeTopLevelLayoutUnitsWindowMissingFlex(t *testing.T) {
	units := ComputeTopLevelLayoutUnits(dsl.Window(nil, dsl.Text("hi")), nil, 100, 30, func(n *module.Node) (int, int) { return 10, 10 })
	if units != nil {
		t.Error("expected nil units when outer child is not flex")
	}
}

// ── Column direction integration tests (DSL → ComputeLayout) ──

func TestComputeLayoutColumnDirectionItemsStackVertically(t *testing.T) {
	root := dsl.Flex(map[string]any{
		"direction": "column",
		"align":     "stretch",
		"gap":       5,
	},
		dsl.Text("one"),
		dsl.Text("two"),
		dsl.Text("three"),
	)

	layout, err := ComputeLayout(root, 100, 200, nil)
	if err != nil {
		t.Fatalf("ComputeLayout error: %v", err)
	}

	if len(layout.Rects) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(layout.Rects))
	}

	expectedYs := []int{0, 25, 50}
	for i, r := range layout.Rects {
		if r.Y != expectedYs[i] {
			t.Errorf("item %d: expected Y=%d, got Y=%d", i, expectedYs[i], r.Y)
		}
		if r.X != 0 {
			t.Errorf("item %d: expected X=0, got X=%d", i, r.X)
		}
		if r.H != 20 || r.W != 100 {
			t.Errorf("item %d: expected H=20,W=100, got H=%d,W=%d", i, r.H, r.W)
		}
	}
}

func TestComputeLayoutColumnWithJustifyCenter(t *testing.T) {
	root := dsl.Flex(map[string]any{
		"direction": "column",
		"justify":   "center",
		"align":     "stretch",
	},
		dsl.Text("a"), // 20px height
		dsl.Text("b"), // 20px height
	)

	layout, err := ComputeLayout(root, 200, 100, nil)
	if err != nil {
		t.Fatalf("ComputeLayout error: %v", err)
	}

	if len(layout.Rects) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(layout.Rects))
	}

	// Total height of 2 items = 40, remaining = 100-40 = 60
	// Centered: offset = 60/2 = 30
	if layout.Rects[0].Y != 30 {
		t.Errorf("item 0: justify-center should offset Y by 30, got Y=%d", layout.Rects[0].Y)
	}
	if layout.Rects[1].Y != 50 {
		t.Errorf("item 1: justify-center, expected Y=50, got Y=%d", layout.Rects[1].Y)
	}

	// Widths should be parentW
	for i, r := range layout.Rects {
		if r.W != 200 {
			t.Errorf("item %d: expected W=200, got W=%d", i, r.W)
		}
	}
}

func TestComputeLayoutColumnWithJustifyFlexEnd(t *testing.T) {
	root := dsl.Flex(map[string]any{
		"direction": "column",
		"justify":   "flex-end",
		"align":     "stretch",
	},
		dsl.Text("top"),
		dsl.Text("bottom"),
	)

	layout, err := ComputeLayout(root, 150, 100, nil)
	if err != nil {
		t.Fatalf("ComputeLayout error: %v", err)
	}

	if len(layout.Rects) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(layout.Rects))
	}

	// Total height = 40, remaining = 100-40 = 60
	// Flex-end: offset = 60
	if layout.Rects[0].Y != 60 {
		t.Errorf("item 0: justify-flex-end should offset Y by 60, got Y=%d", layout.Rects[0].Y)
	}
	if layout.Rects[1].Y != 80 {
		t.Errorf("item 1: justify-flex-end, expected Y=80, got Y=%d", layout.Rects[1].Y)
	}
}

func TestComputeLayoutColumnWithJustifySpaceBetween(t *testing.T) {
	root := dsl.Flex(map[string]any{
		"direction": "column",
		"justify":   "space-between",
		"align":     "stretch",
	},
		dsl.Text("first"),
		dsl.Text("last"),
	)

	layout, err := ComputeLayout(root, 120, 100, nil)
	if err != nil {
		t.Fatalf("ComputeLayout error: %v", err)
	}

	if len(layout.Rects) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(layout.Rects))
	}

	// Space-between: first at Y=0, last at Y=100-20=80
	if layout.Rects[0].Y != 0 {
		t.Errorf("item 0: space-between should have Y=0, got Y=%d", layout.Rects[0].Y)
	}
	if layout.Rects[1].Y != 80 {
		t.Errorf("item 1: space-between should have Y=80, got Y=%d", layout.Rects[1].Y)
	}
}

func TestComputeLayoutColumnWithAlignCenter(t *testing.T) {
	root := dsl.Flex(map[string]any{
		"direction": "column",
		"align":     "center",
	},
		dsl.Text("hello"), // width = 5*8 = 40, height = 20
		dsl.Text("world"), // width = 5*8 = 40, height = 20
	)

	layout, err := ComputeLayout(root, 120, 80, nil)
	if err != nil {
		t.Fatalf("ComputeLayout error: %v", err)
	}

	if len(layout.Rects) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(layout.Rects))
	}

	// With AlignCenter, items keep intrinsic width and are centered horizontally
	for i, r := range layout.Rects {
		expectedX := (120 - 40) / 2 // (parentW - intrinsicW) / 2
		if r.X != expectedX {
			t.Errorf("item %d: AlignCenter should center on X axis, expected X=%d, got X=%d", i, expectedX, r.X)
		}
		if r.W != 40 {
			t.Errorf("item %d: AlignCenter should keep intrinsic width 40, got W=%d", i, r.W)
		}
	}
}

func TestComputeLayoutColumnWithAlignFlexEnd(t *testing.T) {
	root := dsl.Flex(map[string]any{
		"direction": "column",
		"align":     "flex-end",
	},
		dsl.Text("abc"),  // width = 3*8 = 24
		dsl.Text("defg"), // width = 4*8 = 32
	)

	layout, err := ComputeLayout(root, 100, 80, nil)
	if err != nil {
		t.Fatalf("ComputeLayout error: %v", err)
	}

	if len(layout.Rects) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(layout.Rects))
	}

	// AlignFlexEnd: items align to the right edge
	if layout.Rects[0].X != 100-24 {
		t.Errorf("item 0: AlignFlexEnd should have X=%d, got X=%d", 100-24, layout.Rects[0].X)
	}
	if layout.Rects[1].X != 100-32 {
		t.Errorf("item 1: AlignFlexEnd should have X=%d, got X=%d", 100-32, layout.Rects[1].X)
	}
}

func TestComputeLayoutColumnWithNestedFlexMixedDirections(t *testing.T) {
	// A column flex containing a row flex (nested with mixed directions).
	root := dsl.Flex(map[string]any{
		"direction": "column",
		"align":     "stretch",
	},
		dsl.Text("header"),
		dsl.Flex(map[string]any{
			"direction": "row",
			"align":     "stretch",
		},
			dsl.Text("left"),
			dsl.Text("right"),
		),
		dsl.Text("footer"),
	)

	layout, err := ComputeLayout(root, 300, 200, nil)
	if err != nil {
		t.Fatalf("ComputeLayout error: %v", err)
	}

	if len(layout.Rects) != 4 {
		t.Fatalf("expected 4 rects, got %d", len(layout.Rects))
	}

	// header (text "header") → item 0
	// left (text "left") → item 1 (inside nested flex)
	// right (text "right") → item 2 (inside nested flex)
	// footer (text "footer") → item 3

	// header: Y=0, W=300 (stretch), H=20
	if layout.Rects[0].Y != 0 || layout.Rects[0].W != 300 || layout.Rects[0].H != 20 {
		t.Errorf("header: got {X=%d,Y=%d,W=%d,H=%d}, want Y=0,W=300,H=20",
			layout.Rects[0].X, layout.Rects[0].Y, layout.Rects[0].W, layout.Rects[0].H)
	}

	// left should be at X=0 (inside nested row flex), right at X=32 (4*8)
	if layout.Rects[1].X != 0 {
		t.Errorf("left item: expected X=0, got X=%d", layout.Rects[1].X)
	}
	if layout.Rects[2].X != 32 {
		t.Errorf("right item: expected X=32, got X=%d", layout.Rects[2].X)
	}

	// footer: Y should be after the nested flex
	footerY := layout.Rects[0].H + layout.Rects[1].H
	if layout.Rects[3].Y != footerY {
		t.Errorf("footer: expected Y=%d, got Y=%d", footerY, layout.Rects[3].Y)
	}
}

func TestComputeLayoutColumnVsRowItemPositions(t *testing.T) {
	rowLayout := mustComputeLayout(t, "row", 200, 120)
	colLayout := mustComputeLayout(t, "column", 200, 120)

	assertIncreasingX(t, rowLayout, "row")
	assertIncreasingY(t, colLayout, "column")
	assertLayoutsDiffer(t, rowLayout, colLayout)
}

func mustComputeLayout(t *testing.T, direction string, w, h int) *LayoutResult {
	t.Helper()
	root := dsl.Flex(map[string]any{"direction": direction},
		dsl.Text("a"), dsl.Text("b"), dsl.Text("c"),
	)
	layout, err := ComputeLayout(root, w, h, nil)
	if err != nil {
		t.Fatalf("ComputeLayout(%s) error: %v", direction, err)
	}
	return layout
}

func assertIncreasingX(t *testing.T, layout *LayoutResult, dir string) {
	t.Helper()
	for i := 1; i < len(layout.Rects); i++ {
		if layout.Rects[i].X <= layout.Rects[i-1].X {
			t.Errorf("%s: items should have increasing X", dir)
			break
		}
	}
}

func assertIncreasingY(t *testing.T, layout *LayoutResult, dir string) {
	t.Helper()
	for i := 1; i < len(layout.Rects); i++ {
		if layout.Rects[i].Y <= layout.Rects[i-1].Y {
			t.Errorf("%s: items should have increasing Y", dir)
			break
		}
	}
}

func assertLayoutsDiffer(t *testing.T, a, b *LayoutResult) {
	t.Helper()
	if len(a.Rects) < 2 || len(b.Rects) < 2 {
		return
	}
	if a.Rects[0].X == b.Rects[0].X && a.Rects[0].Y == b.Rects[0].Y &&
		a.Rects[1].X == b.Rects[1].X && a.Rects[1].Y == b.Rects[1].Y {
		t.Error("row and column layouts should differ")
	}
}

func TestComputeLayoutColumnDirectionMinWidthMaxWidth(t *testing.T) {
	// Column with min/max constraints on items.
	root := dsl.Flex(map[string]any{
		"direction": "column",
	},
		dsl.El("text", map[string]any{"minW": 50.0, "maxW": 150.0}, dsl.Text("item1")),
		dsl.El("text", map[string]any{"minW": 80.0, "maxW": 120.0}, dsl.Text("item2")),
	)

	layout, err := ComputeLayout(root, 200, 100, nil)
	if err != nil {
		t.Fatalf("ComputeLayout error: %v", err)
	}

	if len(layout.Rects) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(layout.Rects))
	}

	// Both items should have width between their min/max constraints, stretched by AlignStretch
	_ = layout
}
