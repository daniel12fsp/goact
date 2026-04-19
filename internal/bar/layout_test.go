package bar

import (
	"testing"

	module "my_bar/internal/bar/bar_components"
	flex "my_bar/internal/ui_toolkit/flex"
)

func TestFlexAdapter_FixedWidth(t *testing.T) {
	units := []module.LayoutUnit{
		{Name: "workspace", ModuleIndices: []int{0}, Flex: 0},
		{Name: "datetime", ModuleIndices: []int{1}, Flex: 0},
		{Name: "traybar", ModuleIndices: []int{2}, Flex: 0},
	}
	widths := []int{100, 150, 200}
	barWidth := 1920

	result := computeFlexLayout(units, widths, barWidth, 30, "flex-start", "stretch")

	if len(result) != 3 {
		t.Fatalf("expected 3 units, got %d", len(result))
	}
	if result[0].Width != 100 {
		t.Errorf("workspace width should be 100, got %d", result[0].Width)
	}
	if result[1].Width != 150 {
		t.Errorf("datetime width should be 150, got %d", result[1].Width)
	}
	if result[2].Width != 200 {
		t.Errorf("traybar width should be 200, got %d", result[2].Width)
	}
}

func TestFlexAdapter_MixedFlex(t *testing.T) {
	units := []module.LayoutUnit{
		{Name: "left", ModuleIndices: []int{0, 1}, Flex: 0},
		{Name: "center", ModuleIndices: []int{2}, Flex: 1},
		{Name: "right", ModuleIndices: []int{3}, Flex: 0},
	}
	widths := []int{100, 50, 0, 120}
	barWidth := 500

	result := computeFlexLayout(units, widths, barWidth, 30, "flex-start", "stretch")

	if len(result) != 3 {
		t.Fatalf("expected 3 units, got %d", len(result))
	}

	leftWidth := result[0].Width
	if leftWidth != 150 {
		t.Errorf("left group should have width 150 (100+50), got %d", leftWidth)
	}

	centerWidth := result[1].Width
	if centerWidth <= 0 {
		t.Errorf("center group should have positive width, got %d", centerWidth)
	}

	rightWidth := result[2].Width
	if rightWidth != 120 {
		t.Errorf("right group should have width 120, got %d", rightWidth)
	}
}

func TestFlexAdapter_MultipleFlex(t *testing.T) {
	units := []module.LayoutUnit{
		{Name: "left", ModuleIndices: []int{0}, Flex: 1},
		{Name: "center", ModuleIndices: []int{1}, Flex: 2},
		{Name: "right", ModuleIndices: []int{2}, Flex: 1},
	}
	widths := []int{50, 50, 50}
	barWidth := 400

	result := computeFlexLayout(units, widths, barWidth, 30, "flex-start", "stretch")

	if len(result) != 3 {
		t.Fatalf("expected 3 units, got %d", len(result))
	}

	totalWidth := 0
	for _, u := range result {
		totalWidth += u.Width
	}
	if totalWidth < barWidth-1 || totalWidth > barWidth {
		t.Errorf("total width should approximately equal barWidth %d, got %d", barWidth, totalWidth)
	}
}

func TestFlexAdapter_FlexAndFixed(t *testing.T) {
	units := []module.LayoutUnit{
		{Name: "left", ModuleIndices: []int{0}, Flex: 1},
		{Name: "right", ModuleIndices: []int{1}, Flex: 0},
	}

	widths := []int{100, 50}
	result := computeFlexLayout(units, widths, 300, 30, "flex-start", "stretch")

	if len(result) != 2 {
		t.Fatalf("expected 2 units, got %d", len(result))
	}

	if result[0].Width <= 0 {
		t.Errorf("flex unit should have positive width, got %d", result[0].Width)
	}

	if result[1].Width != 50 {
		t.Errorf("fixed unit should keep its width, expected 50, got %d", result[1].Width)
	}
}

func TestConvertContainer(t *testing.T) {
	tests := []struct {
		justify     string
		align       string
		wantJustify flex.JustifyContent
		wantAlign   flex.AlignItems
	}{
		{"flex-start", "stretch", flex.JustifyFlexStart, flex.AlignStretch},
		{"center", "center", flex.JustifyCenter, flex.AlignCenter},
		{"flex-end", "flex-end", flex.JustifyFlexEnd, flex.AlignFlexEnd},
		{"space-between", "stretch", flex.JustifySpaceBetween, flex.AlignStretch},
		{"space-around", "baseline", flex.JustifySpaceAround, flex.AlignBaseline},
		{"unknown", "unknown", flex.JustifyFlexStart, flex.AlignStretch},
	}

	for _, tt := range tests {
		result := convertContainer(tt.justify, tt.align)
		if result.JustifyContent != tt.wantJustify {
			t.Errorf("justify %q: got %d, want %d", tt.justify, result.JustifyContent, tt.wantJustify)
		}
		if result.AlignItems != tt.wantAlign {
			t.Errorf("align %q: got %d, want %d", tt.align, result.AlignItems, tt.wantAlign)
		}
	}
}

func TestHasExplicitPosition(t *testing.T) {
	if hasExplicitPosition([]module.LayoutUnit{{Position: ""}, {Position: "unknown"}}) {
		t.Fatalf("expected no explicit position")
	}

	if !hasExplicitPosition([]module.LayoutUnit{{Position: "left"}}) {
		t.Fatalf("expected explicit position to be detected")
	}
}

func TestPositionUnitsByPosition_NoExplicitPositionPreservesFlexOffsets(t *testing.T) {
	b := &Bar{}

	units := []module.LayoutUnit{
		{Name: "left", ModuleIndices: []int{0}, Flex: 0, Position: ""},
		{Name: "center", ModuleIndices: []int{1}, Flex: 1, Position: ""},
		{Name: "right", ModuleIndices: []int{2}, Flex: 0, Position: ""},
	}
	widths := []int{100, 0, 150}

	flexUnits := computeFlexLayout(units, widths, 500, 30, "flex-start", "center")
	got := b.positionUnitsByPosition(flexUnits, 500)

	if len(got) != 3 {
		t.Fatalf("expected 3 units, got %d", len(got))
	}
	if got[0].XOffset != 0 {
		t.Errorf("left x offset should stay 0, got %d", got[0].XOffset)
	}
	if got[1].XOffset != 100 {
		t.Errorf("center x offset should stay 100, got %d", got[1].XOffset)
	}
	if got[2].XOffset != 350 {
		t.Errorf("right x offset should stay 350, got %d", got[2].XOffset)
	}
}

func TestPositionUnitsByPosition_ExplicitPositionsOverrideOffsets(t *testing.T) {
	b := &Bar{}

	units := []module.LayoutUnit{
		{Name: "left", Width: 100, Position: "left", XOffset: 10},
		{Name: "center", Width: 200, Position: "center", XOffset: 20},
		{Name: "right", Width: 150, Position: "right", XOffset: 30},
	}

	got := b.positionUnitsByPosition(units, 1000)

	if got[0].XOffset != 0 {
		t.Errorf("left should be at x=0, got %d", got[0].XOffset)
	}
	if got[1].XOffset != 120 {
		t.Errorf("center should be at x=120, got %d", got[1].XOffset)
	}
	if got[2].XOffset != 850 {
		t.Errorf("right should be at x=850, got %d", got[2].XOffset)
	}
}

func TestCollectModuleNames_RecursesGroups(t *testing.T) {
	items := []orderItem{
		{name: "workspace"},
		{name: "text"},
		{
			isGroup: true,
			children: []orderItem{
				{name: "cpu"},
				{name: "button"},
				{
					isGroup: true,
					children: []orderItem{
						{name: "ram"},
					},
				},
			},
		},
	}

	var got []string
	collectModuleNames(items, &got)

	if len(got) != 3 {
		t.Fatalf("expected 3 module names, got %d (%v)", len(got), got)
	}
	if got[0] != "workspace" || got[1] != "cpu" || got[2] != "ram" {
		t.Fatalf("unexpected module order: %v", got)
	}
}
