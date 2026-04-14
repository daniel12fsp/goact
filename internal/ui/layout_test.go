package ui

import (
	"context"
	"testing"

	"my_bar/internal/flex"
	"my_bar/internal/module"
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
		Module("workspace", nil),
	)

	getModule := func(name string) module.Module {
		return &mockModuleForTest{}
	}

	items, _ := collectFlexItems(flexEl, getModule)

	if len(items) != 1 {
		t.Errorf("expected 1 item, got %d", len(items))
	}
}

type mockModuleForTest struct{}

func (m *mockModuleForTest) Name() string                      { return "mock" }
func (m *mockModuleForTest) Capabilities() []module.Capability { return nil }
func (m *mockModuleForTest) Output(ctx context.Context) (*module.RenderTree, error) {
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
