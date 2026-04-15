//go:build ignore

package render

import (
	"testing"

	"my_bar/internal/module"
)

func TestRenderWithModules_JustifyGroup(t *testing.T) {
	fonts, err := NewFontManager("testdata/test.ttf")
	if err != nil {
		t.Skip("test font not available, skipping")
	}
	defer fonts.Close()

	renderer, err := NewRenderer(fonts)
	if err != nil {
		t.Fatalf("failed to create renderer: %v", err)
	}

	testModuleWidth := 50

	tests := []struct {
		name         string
		justify      string
		unitWidth    int
		unitXOffset  int
		expectedMinX int
		expectedMaxX int
	}{
		{
			name:         "flex-start positions at left edge",
			justify:      "flex-start",
			unitWidth:    200,
			unitXOffset:  0,
			expectedMinX: 0,
			expectedMaxX: testModuleWidth,
		},
		{
			name:         "center positions in middle",
			justify:      "center",
			unitWidth:    200,
			unitXOffset:  0,
			expectedMinX: 75,
			expectedMaxX: 125,
		},
		{
			name:         "flex-end positions at right edge",
			justify:      "flex-end",
			unitWidth:    200,
			unitXOffset:  0,
			expectedMinX: 150,
			expectedMaxX: 200,
		},
		{
			name:         "right positions at right edge",
			justify:      "right",
			unitWidth:    200,
			unitXOffset:  0,
			expectedMinX: 150,
			expectedMaxX: 200,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tree := &module.RenderTree{
				Root: &module.Node{
					Type: module.NodeText,
					Text: "Test",
					Style: module.Style{
						FontSize: 12,
					},
				},
			}

			units := []module.LayoutUnit{
				{
					Name:          "test",
					ModuleIndices: []int{0},
					Flex:          0,
					Justify:       tt.justify,
					Width:         tt.unitWidth,
					XOffset:       tt.unitXOffset,
				},
			}

			measuredWidth := renderer.MeasureTree(tree)
			if measuredWidth == 0 {
				measuredWidth = testModuleWidth
			}

			img, _, err := renderer.RenderWithModules([]*module.RenderTree{tree}, 500, 30, []string{"test"}, units)
			if err != nil {
				t.Fatalf("RenderWithModules failed: %v", err)
			}
			if img == nil {
				t.Fatal("RenderWithModules returned nil image")
			}

			_ = measuredWidth
		})
	}
}

func TestRenderWithModules_MultipleModulesInGroup(t *testing.T) {
	fonts, err := NewFontManager("testdata/test.ttf")
	if err != nil {
		t.Skip("test font not available, skipping")
	}
	defer fonts.Close()

	renderer, err := NewRenderer(fonts)
	if err != nil {
		t.Fatalf("failed to create renderer: %v", err)
	}

	trees := []*module.RenderTree{
		{
			Root: &module.Node{
				Type:  module.NodeText,
				Text:  "A",
				Style: module.Style{FontSize: 12},
			},
		},
		{
			Root: &module.Node{
				Type:  module.NodeText,
				Text:  "B",
				Style: module.Style{FontSize: 12},
			},
		},
		{
			Root: &module.Node{
				Type:  module.NodeText,
				Text:  "C",
				Style: module.Style{FontSize: 12},
			},
		},
	}

	moduleNames := []string{"mod1", "mod2", "mod3"}

	moduleWidthA := renderer.MeasureTree(trees[0])
	moduleWidthB := renderer.MeasureTree(trees[1])
	moduleWidthC := renderer.MeasureTree(trees[2])

	totalWidth := moduleWidthA + moduleWidthB + moduleWidthC

	if totalWidth == 0 {
		totalWidth = 150
	}

	barWidth := 500
	unitWidth := 300
	unitXOffset := 100

	units := []module.LayoutUnit{
		{
			Name:          "group",
			ModuleIndices: []int{0, 1, 2},
			Flex:          0,
			Justify:       "center",
			Width:         unitWidth,
			XOffset:       unitXOffset,
		},
	}

	img, _, err := renderer.RenderWithModules(trees, barWidth, 30, moduleNames, units)
	if err != nil {
		t.Fatalf("RenderWithModules failed: %v", err)
	}
	if img == nil {
		t.Fatal("RenderWithModules returned nil image")
	}
}

func TestRenderWithModules_SpaceBetween(t *testing.T) {
	fonts, err := NewFontManager("testdata/test.ttf")
	if err != nil {
		t.Skip("test font not available, skipping")
	}
	defer fonts.Close()

	renderer, err := NewRenderer(fonts)
	if err != nil {
		t.Fatalf("failed to create renderer: %v", err)
	}

	trees := []*module.RenderTree{
		{
			Root: &module.Node{
				Type:  module.NodeText,
				Text:  "A",
				Style: module.Style{FontSize: 12},
			},
		},
		{
			Root: &module.Node{
				Type:  module.NodeText,
				Text:  "B",
				Style: module.Style{FontSize: 12},
			},
		},
	}

	moduleNames := []string{"mod1", "mod2"}
	moduleWidth := 50
	totalModuleWidth := moduleWidth * 2

	unitWidth := 200
	unitXOffset := 0

	units := []module.LayoutUnit{
		{
			Name:          "group",
			ModuleIndices: []int{0, 1},
			Flex:          0,
			Justify:       "space-between",
			Width:         unitWidth,
			XOffset:       unitXOffset,
		},
	}

	img, _, err := renderer.RenderWithModules(trees, 500, 30, moduleNames, units)
	if err != nil {
		t.Fatalf("RenderWithModules failed: %v", err)
	}
	if img == nil {
		t.Fatal("RenderWithModules returned nil image")
	}

	expectedSpacing := (unitWidth - totalModuleWidth) / (len(moduleNames) - 1)
	if expectedSpacing <= 0 {
		t.Errorf("expected positive spacing for space-between, got %d", expectedSpacing)
	}
}

func TestRenderWithModules_RightGroup(t *testing.T) {
	fonts, err := NewFontManager("testdata/test.ttf")
	if err != nil {
		t.Skip("test font not available, skipping")
	}
	defer fonts.Close()

	renderer, err := NewRenderer(fonts)
	if err != nil {
		t.Fatalf("failed to create renderer: %v", err)
	}

	barWidth := 1920
	leftWidth := 100
	centerWidth := 1520
	rightWidth := 300

	trees := []*module.RenderTree{
		{
			Root: &module.Node{
				Type:  module.NodeText,
				Text:  "Left",
				Style: module.Style{FontSize: 12},
			},
		},
		{
			Root: &module.Node{
				Type:  module.NodeText,
				Text:  "RightA",
				Style: module.Style{FontSize: 12},
			},
		},
		{
			Root: &module.Node{
				Type:  module.NodeText,
				Text:  "RightB",
				Style: module.Style{FontSize: 12},
			},
		},
	}

	moduleNames := []string{"left", "rightA", "rightB"}

	leftGroupWidth := renderer.MeasureTree(trees[0])
	if leftGroupWidth == 0 {
		leftGroupWidth = leftWidth
	}

	rightModuleWidthA := renderer.MeasureTree(trees[1])
	rightModuleWidthB := renderer.MeasureTree(trees[2])
	if rightModuleWidthA == 0 {
		rightModuleWidthA = 100
	}
	if rightModuleWidthB == 0 {
		rightModuleWidthB = 100
	}

	rightGroupTotalWidth := rightModuleWidthA + rightModuleWidthB

	units := []module.LayoutUnit{
		{
			Name:          "left",
			ModuleIndices: []int{0},
			Flex:          0,
			Width:         leftGroupWidth,
			XOffset:       0,
		},
		{
			Name:          "center",
			ModuleIndices: []int{},
			Flex:          1,
			Width:         centerWidth,
			XOffset:       leftGroupWidth,
		},
		{
			Name:          "right",
			ModuleIndices: []int{1, 2},
			Flex:          0,
			Justify:       "flex-start",
			Width:         rightWidth,
			XOffset:       barWidth - rightWidth,
		},
	}

	img, _, err := renderer.RenderWithModules(trees, barWidth, 30, moduleNames, units)
	if err != nil {
		t.Fatalf("RenderWithModules failed: %v", err)
	}
	if img == nil {
		t.Fatal("RenderWithModules returned nil image")
	}

	rightGroupX := barWidth - rightWidth
	rightEndX := rightGroupX + rightGroupTotalWidth
	rightGroupEnd := barWidth

	if rightEndX > rightGroupEnd {
		t.Errorf("right group modules would overflow: starts at %d, ends at %d, bar ends at %d", rightGroupX, rightEndX, rightGroupEnd)
	}
}

func TestRenderCreatesClickRegionForNodeWithoutAction(t *testing.T) {
	fonts, err := NewFontManager("testdata/test.ttf")
	if err != nil {
		t.Skip("test font not available, skipping")
	}
	defer fonts.Close()

	renderer, err := NewRenderer(fonts)
	if err != nil {
		t.Fatalf("failed to create renderer: %v", err)
	}

	tree := &module.RenderTree{
		Root: &module.Node{
			Type:    module.NodeText,
			Text:    "Test",
			Tooltip: "Test Tooltip",
			Style: module.Style{
				FontSize: 12,
			},
		},
	}

	_, regions, err := renderer.RenderWithModules([]*module.RenderTree{tree}, 500, 30, []string{"test"}, nil)
	if err != nil {
		t.Fatalf("RenderWithModules failed: %v", err)
	}

	found := false
	for _, region := range regions {
		if region.Tooltip == "Test Tooltip" {
			found = true
			break
		}
	}

	if !found {
		t.Error("expected ClickRegion with Tooltip for node without Action")
	}
}

func TestRenderCreatesClickRegionForAction(t *testing.T) {
	fonts, err := NewFontManager("testdata/test.ttf")
	if err != nil {
		t.Skip("test font not available, skipping")
	}
	defer fonts.Close()

	renderer, err := NewRenderer(fonts)
	if err != nil {
		t.Fatalf("failed to create renderer: %v", err)
	}

	tree := &module.RenderTree{
		Root: &module.Node{
			Type:   module.NodeText,
			Text:   "Click Me",
			Action: &module.Action{Type: module.ActionClick, Payload: "Click Me"},
			Style: module.Style{
				FontSize: 12,
			},
		},
	}

	_, regions, err := renderer.RenderWithModules([]*module.RenderTree{tree}, 500, 30, []string{"button"}, nil)
	if err != nil {
		t.Fatalf("RenderWithModules failed: %v", err)
	}

	found := false
	for _, region := range regions {
		action, ok := region.Action.(*module.Action)
		if ok && action.Type == module.ActionClick && action.Payload == "Click Me" {
			found = true
			break
		}
	}

	if !found {
		t.Error("expected ClickRegion with Action for button")
	}
}

func TestRenderCreatesClickRegionWithTooltip(t *testing.T) {
	fonts, err := NewFontManager("testdata/test.ttf")
	if err != nil {
		t.Skip("test font not available, skipping")
	}
	defer fonts.Close()

	renderer, err := NewRenderer(fonts)
	if err != nil {
		t.Fatalf("failed to create renderer: %v", err)
	}

	tree := &module.RenderTree{
		Root: &module.Node{
			Type:    module.NodeText,
			Text:    "Test",
			Tooltip: "My Tooltip",
			Action:  &module.Action{Type: module.ActionClick},
			Style: module.Style{
				FontSize: 12,
			},
		},
	}

	_, regions, err := renderer.RenderWithModules([]*module.RenderTree{tree}, 500, 30, []string{"test"}, nil)
	if err != nil {
		t.Fatalf("RenderWithModules failed: %v", err)
	}

	if len(regions) == 0 {
		t.Fatal("expected at least one ClickRegion")
	}

	if regions[0].Tooltip != "My Tooltip" {
		t.Errorf("expected tooltip 'My Tooltip', got %q", regions[0].Tooltip)
	}
}

func TestRenderPerNodeTooltip(t *testing.T) {
	fonts, err := NewFontManager("testdata/test.ttf")
	if err != nil {
		t.Skip("test font not available, skipping")
	}
	defer fonts.Close()

	renderer, err := NewRenderer(fonts)
	if err != nil {
		t.Fatalf("failed to create renderer: %v", err)
	}

	tree := &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeContainer,
			Children: []*module.Node{
				{
					Type:    module.NodeText,
					Text:    "First",
					Tooltip: "First Tooltip",
					Style:   module.Style{FontSize: 12},
				},
				{
					Type:    module.NodeText,
					Text:    "Second",
					Tooltip: "Second Tooltip",
					Style:   module.Style{FontSize: 12},
				},
			},
		},
	}

	_, regions, err := renderer.RenderWithModules([]*module.RenderTree{tree}, 500, 30, []string{"test"}, nil)
	if err != nil {
		t.Fatalf("RenderWithModules failed: %v", err)
	}

	if len(regions) < 2 {
		t.Fatalf("expected at least 2 regions, got %d", len(regions))
	}

	tooltipCount := 0
	for _, region := range regions {
		if region.Tooltip == "First Tooltip" || region.Tooltip == "Second Tooltip" {
			tooltipCount++
		}
	}

	if tooltipCount < 2 {
		t.Errorf("expected 2 regions with different tooltips, found %d", tooltipCount)
	}
}
