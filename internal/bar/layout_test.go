package bar

import (
	"testing"

	"my_bar/internal/config"
	"my_bar/internal/flex"
	"my_bar/internal/bar_components"
)

func TestBuildLayoutUnits_NoGroups(t *testing.T) {
	b := &Bar{
		config: &config.Config{
			Modules: config.ModulesConfig{
				Order: []string{"workspace", "datetime", "traybar"},
			},
		},
		parsedOrder: []orderItem{
			{name: "workspace", flex: 0},
			{name: "datetime", flex: 0},
			{name: "traybar", flex: 0},
		},
	}

	moduleNames := []string{"workspace", "datetime", "traybar"}
	moduleFlexValues := []int{0, 0, 0}
	units := b.buildLayoutUnits(moduleNames, moduleFlexValues)

	if len(units) != 3 {
		t.Errorf("expected 3 units, got %d", len(units))
	}

	if units[0].Name != "workspace" {
		t.Errorf("expected first unit to be workspace, got %s", units[0].Name)
	}
	if units[1].Name != "datetime" {
		t.Errorf("expected second unit to be datetime, got %s", units[1].Name)
	}
	if units[2].Name != "traybar" {
		t.Errorf("expected third unit to be traybar, got %s", units[2].Name)
	}

	for i, unit := range units {
		if len(unit.ModuleIndices) != 1 {
			t.Errorf("unit %d should have 1 module index, got %d", i, len(unit.ModuleIndices))
		}
		if unit.Flex != 0 {
			t.Errorf("unit %d should have flex=0 by default, got %d", i, unit.Flex)
		}
	}
}

func TestBuildLayoutUnits_ModuleFlex(t *testing.T) {
	b := &Bar{
		config: &config.Config{
			Modules: config.ModulesConfig{
				Order: []string{"workspace", "space", "datetime"},
			},
		},
		parsedOrder: []orderItem{
			{name: "workspace", flex: 0},
			{name: "space", flex: 1},
			{name: "datetime", flex: 0},
		},
	}

	moduleNames := []string{"workspace", "space", "datetime"}
	moduleFlexValues := []int{0, 1, 0}
	units := b.buildLayoutUnits(moduleNames, moduleFlexValues)

	if len(units) != 3 {
		t.Errorf("expected 3 units, got %d", len(units))
	}

	if units[0].Flex != 0 {
		t.Errorf("workspace should have flex=0, got %d", units[0].Flex)
	}
	if units[1].Flex != 1 {
		t.Errorf("space should have flex=1, got %d", units[1].Flex)
	}
	if units[2].Flex != 0 {
		t.Errorf("datetime should have flex=0, got %d", units[2].Flex)
	}
}

func TestCalculateFlexLayout_FixedWidth(t *testing.T) {
	b := &Bar{}

	units := []module.LayoutUnit{
		{Name: "workspace", ModuleIndices: []int{0}, Flex: 0},
		{Name: "datetime", ModuleIndices: []int{1}, Flex: 0},
		{Name: "traybar", ModuleIndices: []int{2}, Flex: 0},
	}
	widths := []int{100, 150, 200}
	barWidth := 1920

	result := b.calculateFlexLayout(units, widths, barWidth)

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

func TestCalculateFlexLayout_MixedFlex(t *testing.T) {
	b := &Bar{}

	units := []module.LayoutUnit{
		{Name: "left", ModuleIndices: []int{0, 1}, Flex: 0},
		{Name: "center", ModuleIndices: []int{2}, Flex: 1},
		{Name: "right", ModuleIndices: []int{3}, Flex: 0},
	}
	widths := []int{100, 50, 0, 120}
	barWidth := 500

	result := b.calculateFlexLayout(units, widths, barWidth)

	leftWidth := result[0].Width
	if leftWidth != 150 {
		t.Errorf("left group should have width 150 (100+50), got %d", leftWidth)
	}

	centerWidth := result[1].Width
	if centerWidth <= 0 {
		t.Errorf("center group should have positive width, got %d", centerWidth)
	}

	totalFixed := 150 + 120
	remaining := barWidth - totalFixed
	if centerWidth != remaining {
		t.Errorf("center group should get all remaining space (%d), got %d", remaining, centerWidth)
	}

	rightWidth := result[2].Width
	if rightWidth != 120 {
		t.Errorf("right group should have width 120, got %d", rightWidth)
	}
}

func TestCalculateFlexLayout_MultipleFlex(t *testing.T) {
	b := &Bar{}

	units := []module.LayoutUnit{
		{Name: "left", ModuleIndices: []int{0}, Flex: 1},
		{Name: "center", ModuleIndices: []int{1}, Flex: 2},
		{Name: "right", ModuleIndices: []int{2}, Flex: 1},
	}
	widths := []int{0, 0, 0}
	barWidth := 400

	result := b.calculateFlexLayout(units, widths, barWidth)

	if result[0].Width != 100 {
		t.Errorf("left should get 100px (1/4 of 400), got %d", result[0].Width)
	}
	if result[1].Width != 200 {
		t.Errorf("center should get 200px (2/4 of 400), got %d", result[1].Width)
	}
	if result[2].Width != 100 {
		t.Errorf("right should get 100px (1/4 of 400), got %d", result[2].Width)
	}
}

func TestPositionUnits(t *testing.T) {
	b := &Bar{}

	units := []module.LayoutUnit{
		{Name: "left", Width: 100, Flex: 0},
		{Name: "center", Width: 200, Flex: 1},
		{Name: "right", Width: 150, Flex: 0},
	}

	result := b.positionUnits(units, 1920, 30, "flex-start")

	if result[0].XOffset != 0 {
		t.Errorf("left should start at x=0, got %d", result[0].XOffset)
	}
	if result[1].XOffset != 100 {
		t.Errorf("center should start at x=100, got %d", result[1].XOffset)
	}
	if result[2].XOffset != 300 {
		t.Errorf("right should start at x=300, got %d", result[2].XOffset)
	}
}

func TestPositionUnits_SpaceBetween(t *testing.T) {
	b := &Bar{}

	units := []module.LayoutUnit{
		{Name: "left", Width: 100, Flex: 0},
		{Name: "center", Width: 200, Flex: 0},
		{Name: "right", Width: 150, Flex: 0},
	}

	result := b.positionUnits(units, 1000, 30, "space-between")

	totalWidth := 100 + 200 + 150
	spacing := (1000 - totalWidth) / 2

	if result[0].XOffset != 0 {
		t.Errorf("left should start at x=0, got %d", result[0].XOffset)
	}
	if result[1].XOffset != 100+spacing {
		t.Errorf("center should start at x=%d, got %d", 100+spacing, result[1].XOffset)
	}
	if result[2].XOffset != 100+spacing+200+spacing {
		t.Errorf("right should start at x=%d, got %d", 100+spacing+200+spacing, result[2].XOffset)
	}
}

func TestPositionUnits_Center(t *testing.T) {
	b := &Bar{}

	units := []module.LayoutUnit{
		{Name: "left", Width: 100, Flex: 0},
		{Name: "right", Width: 100, Flex: 0},
	}

	result := b.positionUnits(units, 1000, 30, "center")

	startX := (1000 - 200) / 2
	if result[0].XOffset != startX {
		t.Errorf("left should start at x=%d, got %d", startX, result[0].XOffset)
	}
	if result[1].XOffset != startX+100 {
		t.Errorf("right should start at x=%d, got %d", startX+100, result[1].XOffset)
	}
}

func TestPositionUnits_FlexEnd(t *testing.T) {
	b := &Bar{}

	units := []module.LayoutUnit{
		{Name: "left", Width: 100, Flex: 0},
		{Name: "right", Width: 100, Flex: 0},
	}

	result := b.positionUnits(units, 1000, 30, "flex-end")

	if result[0].XOffset != 800 {
		t.Errorf("left should start at x=800, got %d", result[0].XOffset)
	}
	if result[1].XOffset != 900 {
		t.Errorf("right should start at x=900, got %d", result[1].XOffset)
	}
}

func TestPositionUnits_SpaceAround(t *testing.T) {
	b := &Bar{}

	units := []module.LayoutUnit{
		{Name: "left", Width: 100, Flex: 0},
		{Name: "right", Width: 100, Flex: 0},
	}

	result := b.positionUnits(units, 500, 30, "space-around")

	spacing := (500 - 200) / 2
	startX := spacing / 2
	if result[0].XOffset != startX {
		t.Errorf("left should start at x=%d, got %d", startX, result[0].XOffset)
	}
	if result[1].XOffset != startX+100+spacing {
		t.Errorf("right should start at x=%d, got %d", startX+100+spacing, result[1].XOffset)
	}
}

func TestPositionUnits_SpaceEvenly(t *testing.T) {
	b := &Bar{}

	units := []module.LayoutUnit{
		{Name: "left", Width: 100, Flex: 0},
		{Name: "right", Width: 100, Flex: 0},
	}

	result := b.positionUnits(units, 500, 30, "space-evenly")

	spacing := (500 - 200) / 3
	startX := spacing
	if result[0].XOffset != startX {
		t.Errorf("left should start at x=%d, got %d", startX, result[0].XOffset)
	}
	if result[1].XOffset != startX+100+spacing {
		t.Errorf("right should start at x=%d, got %d", startX+100+spacing, result[1].XOffset)
	}
}

func TestPositionUnits_WithFlexIgnored(t *testing.T) {
	b := &Bar{}

	units := []module.LayoutUnit{
		{Name: "left", Width: 100, Flex: 1},
		{Name: "center", Width: 200, Flex: 1},
		{Name: "right", Width: 150, Flex: 1},
	}

	result := b.positionUnits(units, 1000, 30, "space-between")

	if result[0].XOffset != 0 {
		t.Errorf("with flex>0, space-between should fallback to flex-start, got x=%d", result[0].XOffset)
	}
}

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

	totalWidth := result[0].Width + result[1].Width + result[2].Width
	if totalWidth != barWidth {
		t.Logf("total width: got %d, expected %d (flex fills remaining)", totalWidth, barWidth)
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

	totalFlex := units[0].Flex + units[1].Flex + units[2].Flex
	if totalFlex != 4 {
		t.Errorf("total flex should be 4, got %d", totalFlex)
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

func TestCalculateModulePositions_GroupedUnitUsesCumulativeWidths(t *testing.T) {
	units := []module.LayoutUnit{
		{
			Name:          "group",
			ModuleIndices: []int{0, 2, 3},
			XOffset:       100,
		},
	}
	moduleWidths := []int{20, 999, 30, 40}

	positions := calculateModulePositions(units, moduleWidths)

	if len(positions) != 3 {
		t.Fatalf("expected 3 positions, got %d", len(positions))
	}

	if positions[0].Index != 0 || positions[0].X != 100 {
		t.Errorf("module 0 position = (%d, %d), want (0, 100)", positions[0].Index, positions[0].X)
	}
	if positions[1].Index != 2 || positions[1].X != 120 {
		t.Errorf("module 2 position = (%d, %d), want (2, 120)", positions[1].Index, positions[1].X)
	}
	if positions[2].Index != 3 || positions[2].X != 150 {
		t.Errorf("module 3 position = (%d, %d), want (3, 150)", positions[2].Index, positions[2].X)
	}
}

func TestCalculateModulePositions_MultipleUnitsUseTheirOwnOffsets(t *testing.T) {
	units := []module.LayoutUnit{
		{
			Name:          "left-group",
			ModuleIndices: []int{0, 1},
			XOffset:       0,
		},
		{
			Name:          "right",
			ModuleIndices: []int{2},
			XOffset:       300,
		},
	}
	moduleWidths := []int{100, 50, 80}

	positions := calculateModulePositions(units, moduleWidths)

	if len(positions) != 3 {
		t.Fatalf("expected 3 positions, got %d", len(positions))
	}

	if positions[0].Index != 0 || positions[0].X != 0 {
		t.Errorf("module 0 position = (%d, %d), want (0, 0)", positions[0].Index, positions[0].X)
	}
	if positions[1].Index != 1 || positions[1].X != 100 {
		t.Errorf("module 1 position = (%d, %d), want (1, 100)", positions[1].Index, positions[1].X)
	}
	if positions[2].Index != 2 || positions[2].X != 300 {
		t.Errorf("module 2 position = (%d, %d), want (2, 300)", positions[2].Index, positions[2].X)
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
