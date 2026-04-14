package bar

import (
	"testing"

	"my_bar/internal/config"
	"my_bar/internal/flex"
	"my_bar/internal/module"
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

func TestBuildLayoutUnits_WithGroups(t *testing.T) {
	b := &Bar{
		config: &config.Config{
			Modules: config.ModulesConfig{
				Order: []string{"modules.groups.left", "modules.groups.center", "modules.groups.right"},
				Groups: map[string]config.GroupConfig{
					"left": {
						Modules: []string{"workspace", "disk", "cpu"},
						Flex:    0,
					},
					"center": {
						Modules:        []string{"ram", "battery"},
						Flex:           1,
						JustifyContent: "center",
					},
					"right": {
						Modules: []string{"volume", "datetime", "traybar"},
						Flex:    0,
					},
				},
			},
		},
		parsedOrder: []orderItem{
			{name: "left", flex: 0},
			{name: "center", flex: 1, justify: "center"},
			{name: "right", flex: 0},
		},
	}

	moduleNames := []string{"workspace", "disk", "cpu", "ram", "battery", "volume", "datetime", "traybar"}
	moduleFlexValues := []int{0, 0, 0, 0, 0, 0, 0, 0}
	units := b.buildLayoutUnits(moduleNames, moduleFlexValues)

	if len(units) != 3 {
		t.Errorf("expected 3 units (groups), got %d", len(units))
	}

	if units[0].Name != "left" {
		t.Errorf("expected first unit to be left group, got %s", units[0].Name)
	}
	if len(units[0].ModuleIndices) != 3 {
		t.Errorf("left group should have 3 modules, got %d", len(units[0].ModuleIndices))
	}
	if units[0].Flex != 0 {
		t.Errorf("left group should have flex=0, got %d", units[0].Flex)
	}

	if units[1].Name != "center" {
		t.Errorf("expected second unit to be center group, got %s", units[1].Name)
	}
	if units[1].Flex != 1 {
		t.Errorf("center group should have flex=1, got %d", units[1].Flex)
	}
	if units[1].Justify != "center" {
		t.Errorf("center group should have justify=center, got %s", units[1].Justify)
	}

	if units[2].Name != "right" {
		t.Errorf("expected third unit to be right group, got %s", units[2].Name)
	}
}

func TestBuildLayoutUnits_OrderWithGroups(t *testing.T) {
	b := &Bar{
		config: &config.Config{
			Modules: config.ModulesConfig{
				Order: []string{"modules.groups.left", "space", "modules.groups.center", "modules.groups.right", "microphone", "space"},
				Groups: map[string]config.GroupConfig{
					"left": {
						Modules: []string{"workspace", "disk", "cpu"},
						Flex:    0,
					},
					"center": {
						Modules:        []string{"ram", "battery"},
						Flex:           1,
						JustifyContent: "center",
					},
					"right": {
						Modules: []string{"volume", "datetime", "traybar"},
						Flex:    0,
					},
				},
			},
		},
		parsedOrder: []orderItem{
			{name: "left", flex: 0},
			{name: "space", flex: 1},
			{name: "center", flex: 1, justify: "center"},
			{name: "right", flex: 0},
			{name: "microphone", flex: 0},
			{name: "space", flex: 1},
		},
	}

	moduleNames := []string{"workspace", "disk", "cpu", "space", "ram", "battery", "volume", "datetime", "traybar", "microphone", "space"}
	moduleFlexValues := []int{0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 1}
	units := b.buildLayoutUnits(moduleNames, moduleFlexValues)

	expectedUnits := []struct {
		name    string
		count   int
		flex    int
		justify string
	}{
		{"left", 3, 0, ""},
		{"space", 1, 1, ""},
		{"center", 2, 1, "center"},
		{"right", 3, 0, ""},
		{"microphone", 1, 0, ""},
		{"space", 1, 1, ""},
	}

	if len(units) != len(expectedUnits) {
		t.Errorf("expected %d units, got %d", len(expectedUnits), len(units))
		for i, u := range units {
			t.Logf("unit %d: %s (indices: %v)", i, u.Name, u.ModuleIndices)
		}
	}

	for i, expected := range expectedUnits {
		if i >= len(units) {
			t.Errorf("missing unit %d: %s", i, expected.name)
			continue
		}

		if units[i].Name != expected.name {
			t.Errorf("unit %d: expected name %s, got %s", i, expected.name, units[i].Name)
		}

		if len(units[i].ModuleIndices) != expected.count {
			t.Errorf("unit %d (%s): expected %d modules, got %d", i, units[i].Name, expected.count, len(units[i].ModuleIndices))
		}

		if expected.flex > 0 && units[i].Flex != expected.flex {
			t.Errorf("unit %d (%s): expected flex %d, got %d", i, units[i].Name, expected.flex, units[i].Flex)
		}

		if expected.justify != "" && units[i].Justify != expected.justify {
			t.Errorf("unit %d (%s): expected justify %s, got %s", i, units[i].Name, expected.justify, units[i].Justify)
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

	result := b.positionUnits(units, 1920, "flex-start")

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

	result := b.positionUnits(units, 1000, "space-between")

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

	result := b.positionUnits(units, 1000, "center")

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

	result := b.positionUnits(units, 1000, "flex-end")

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

	result := b.positionUnits(units, 500, "space-around")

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

	result := b.positionUnits(units, 500, "space-evenly")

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

	result := b.positionUnits(units, 1000, "space-between")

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

	result := computeFlexLayout(units, widths, barWidth, "flex-start")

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

	result := computeFlexLayout(units, widths, barWidth, "flex-start")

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

	result := computeFlexLayout(units, widths, barWidth, "flex-start")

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
	result := computeFlexLayout(units, widths, 300, "flex-start")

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
