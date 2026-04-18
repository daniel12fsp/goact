package ui

import (
	"context"
	"testing"

	"my_bar/internal/flex"
	"my_bar/internal/bar_components"
)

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
	root := Flex(map[string]any{
		"direction": "row",
		"justify":   "flex-start",
		"gap":       10,
	},
		Text("hello"),
		Text("world"),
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
	root := Flex(nil)
	layout, err := ComputeLayout(root, 500, 30, nil)
	if err != nil {
		t.Fatalf("ComputeLayout error: %v", err)
	}
	if layout != nil && len(layout.Rects) != 0 {
		t.Errorf("expected empty rects for empty flex, got %d", len(layout.Rects))
	}
}

func TestComputeLayoutWindow(t *testing.T) {
	root := Window(map[string]any{"width": 800, "height": 30},
		Flex(nil,
			Text("item1"),
			Text("item2"),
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
	root := Window(map[string]any{"width": 800, "height": 30},
		Flex(map[string]any{
			"direction": "row",
			"justify":   "space-between",
			"gap":       0,
		},
			Text("left"),
			Text("right"),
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
	root := Window(map[string]any{"width": 800, "height": 30},
		Flex(map[string]any{
			"direction": "row",
			"justify":   "space-between",
			"gap":       0,
		},
			Workspace(nil),
			Datetime(nil),
		),
	)

	getModule := func(name string) module.Module {
		if name == "workspace" {
			return &mockModule{name: "workspace", text: "workspace1"}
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
	root := Window(map[string]any{"width": 300, "height": 30},
		Flex(map[string]any{
			"direction": "row",
		},
			Workspace(Named("a", map[string]any{"flexBasis": 100.0})),
			Workspace(Named("b", map[string]any{"flexBasis": 100.0})),
			Workspace(Named("c", map[string]any{"flexBasis": 100.0})),
		),
	)

	getModule := func(name string) module.Module {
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
	root := Window(map[string]any{"width": 600, "height": 60},
		Flex(map[string]any{
			"direction": "row",
			"align":     "stretch",
		},
			Workspace(Named("a", nil)),
			Workspace(Named("b", nil)),
		),
	)

	getModule := func(name string) module.Module {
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
	root := Window(map[string]any{"width": 1920, "height": 30},
		Flex(map[string]any{
			"direction": "row",
			"justify":   "space-between",
			"gap":       0,
		},
			Workspace(nil),
			Flex(map[string]any{
				"direction": "row",
				"justify":   "flex-start",
				"gap":       3,
			},
				CPU(nil),
				Workspace(Named("memory", nil)),
				Flex(map[string]any{
					"direction": "row",
					"gap":       5,
				},
					Text("Hello"),
					Button("Click Me", nil),
				),
				Traybar(nil),
			),
		),
	)

	getModule := func(name string) module.Module {
		switch name {
		case "workspace":
			return &mockModule{name: "workspace", text: "1"}
		case "cpu":
			return &mockModule{name: "cpu", text: "CPU"}
		case "memory":
			return &mockModule{name: "memory", text: "Mem"}
		case "traybar":
			return &mockModule{name: "traybar", text: "tray"}
		}
		return nil
	}

	layout, err := ComputeLayout(root, 1920, 30, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout error: %v", err)
	}

	t.Logf("Total rects: %d", len(layout.Rects))
	for i, r := range layout.Rects {
		t.Logf("Rect[%d]: X=%d, W=%d, X+W=%d", i, r.X, r.W, r.X+r.W)
	}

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

func (m *mockModule) Capabilities() []module.Capability {
	return nil
}

func (m *mockModule) Start(ctx context.Context, host module.ModuleHost) error {
	return nil
}

func (m *mockModule) Stop() error {
	return nil
}

func (m *mockModule) SetPosition(x int) {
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
	flexEl := Flex(nil,
		Text("one"),
		Button("two", nil),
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
	flexEl := Flex(nil,
		Workspace(nil),
	)

	getModule := func(name string) module.Module {
		return &mockModuleForTest{}
	}

	items, _ := collectFlexItems(flexEl, getModule)

	if len(items) != 1 {
		t.Errorf("expected 1 item, got %d", len(items))
	}
}

func TestGetOuterFlexJustify(t *testing.T) {
	root := Window(nil,
		Flex(map[string]any{"justify": "space-between"},
			Text("a"),
		),
	)

	if got := GetOuterFlexJustify(root); got != "space-between" {
		t.Errorf("GetOuterFlexJustify() = %q, want %q", got, "space-between")
	}
}

func TestGetOuterFlexAlign(t *testing.T) {
	root := Window(nil,
		Flex(map[string]any{"align": "flex-end"},
			Text("a"),
		),
	)

	if got := GetOuterFlexAlign(root); got != "flex-end" {
		t.Errorf("GetOuterFlexAlign() = %q, want %q", got, "flex-end")
	}
}

type mockModuleForTest struct{}

func (m *mockModuleForTest) Name() string                      { return "mock" }
func (m *mockModuleForTest) Capabilities() []module.Capability { return nil }
func (m *mockModuleForTest) Render(ctx context.Context) (*module.RenderTree, error) {
	return &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeText,
			Text: "mock output",
		},
	}, nil
}
func (m *mockModuleForTest) Start(ctx context.Context, host module.ModuleHost) error {
	return nil
}
func (m *mockModuleForTest) Stop() error       { return nil }
func (m *mockModuleForTest) SetPosition(x int) {}
func (m *mockModuleForTest) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	_ = ev
	return false
}
