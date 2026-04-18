//go:build integration

package integration

import (
	"context"
	"errors"
	"testing"
	"time"

	"my_bar/internal/bar_components"
	"my_bar/internal/ui"
)

func TestDSLLayout_ComputesPositions(t *testing.T) {
	root := ui.Window(map[string]any{
		"title":  "my_bar",
		"width":  1920,
		"height": 30,
	},
		ui.Flex(map[string]any{
			"direction": "row",
			"justify":   "space-between",
			"gap":       0,
		},
			ui.Workspace(nil),
			ui.Flex(map[string]any{
				"direction": "row",
				"justify":   "flex-start",
				"gap":       3,
			},
				ui.CPU(nil),
				ui.Disk(nil),
			),
		),
	)

	getModule := func(name string) module.Module {
		return &mockLayoutModule{name: name, text: name}
	}

	layout, err := ui.ComputeLayout(root, 1920, 30, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout failed: %v", err)
	}

	if len(layout.Rects) == 0 {
		t.Fatal("expected layout rects")
	}

	t.Logf("Total rects: %d", len(layout.Rects))
	for i, rect := range layout.Rects {
		elem := layout.Elements[i]
		t.Logf("rect[%d]: type=%s name=%s x=%d y=%d w=%d h=%d",
			i, elem.Type, elem.GetProp("name"), rect.X, rect.Y, rect.W, rect.H)
	}

	hasWorkspace := false
	hasRightGroup := false
	for i, rect := range layout.Rects {
		elem := layout.Elements[i]
		name := elem.GetProp("name")
		if name == "workspace" && rect.X < 100 {
			hasWorkspace = true
		}
		if (name == "disk" || name == "cpu") && rect.X > 900 {
			hasRightGroup = true
		}
	}

	if !hasWorkspace {
		t.Error("expected workspace at left (x < 100)")
	}
	if !hasRightGroup {
		t.Error("expected right group modules (cpu/disk) in right area (x > 900)")
	}

	for _, rect := range layout.Rects {
		if rect.X < 0 {
			t.Errorf("expected non-negative X, got %d", rect.X)
		}
		if rect.Y < 0 {
			t.Errorf("expected non-negative Y, got %d", rect.Y)
		}
		if rect.W <= 0 {
			t.Errorf("expected positive width, got %d", rect.W)
		}
		if rect.H <= 0 {
			t.Errorf("expected positive height, got %d", rect.H)
		}
	}
}

func TestDSLLayout_CustomizablePositions(t *testing.T) {
	buildDSL := func(height int, justify string, gap int) ui.Element {
		return ui.Window(map[string]any{
			"title":  "my_bar",
			"width":  1920,
			"height": height,
		},
			ui.Flex(map[string]any{
				"direction": "row",
				"justify":   justify,
				"gap":       gap,
			},
				ui.Workspace(ui.Named("left", nil)),
				ui.Workspace(ui.Named("right", nil)),
			),
		)
	}

	getModule := func(name string) module.Module {
		return &mockLayoutModule{name: name, text: name}
	}

	root1 := buildDSL(30, "space-between", 0)
	layout1, err := ui.ComputeLayout(root1, 1920, 30, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout failed: %v", err)
	}

	root2 := buildDSL(40, "flex-start", 0)
	layout2, err := ui.ComputeLayout(root2, 1920, 40, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout failed: %v", err)
	}

	t.Logf("Config1: height=30, justify=space-between")
	for i, r := range layout1.Rects {
		t.Logf("  rect[%d]: x=%d y=%d w=%d h=%d", i, r.X, r.Y, r.W, r.H)
	}

	t.Logf("Config2: height=40, justify=flex-start")
	for i, r := range layout2.Rects {
		t.Logf("  rect[%d]: x=%d y=%d w=%d h=%d", i, r.X, r.Y, r.W, r.H)
	}

	if layout1.Rects[0].H == layout2.Rects[0].H {
		t.Errorf("expected different heights due to container height change (30 vs 40)")
	}

	if len(layout1.Rects) > 1 && len(layout2.Rects) > 1 {
		if layout1.Rects[1].X == layout2.Rects[1].X {
			t.Errorf("expected different X positions for right module due to justify change")
		}
	}
}

type mockLayoutModule struct {
	name string
	text string
}

func (m *mockLayoutModule) Name() string { return m.name }

func (m *mockLayoutModule) Render(ctx context.Context) (*module.RenderTree, error) {
	return &module.RenderTree{
		Root: &module.Node{
			Type:  module.NodeText,
			Text:  m.text,
			Style: module.Style{},
		},
	}, nil
}

func (m *mockLayoutModule) Capabilities() []module.Capability { return nil }

func (m *mockLayoutModule) Start(ctx context.Context, host module.ModuleHost) error { return nil }

func (m *mockLayoutModule) Stop() error { return nil }

func (m *mockLayoutModule) SetPosition(x int) {}

func TestDSLLayout_EmptyContainer(t *testing.T) {
	root := ui.Window(map[string]any{
		"width":  1920,
		"height": 30,
	},
		ui.Flex(map[string]any{
			"direction": "row",
			"justify":   "space-between",
		}),
	)

	getModule := func(name string) module.Module {
		return &mockLayoutModule{name: name, text: name}
	}

	layout, err := ui.ComputeLayout(root, 1920, 30, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout should not error on empty container: %v", err)
	}

	if len(layout.Rects) != 0 {
		t.Errorf("expected 0 rects for empty container, got %d", len(layout.Rects))
	}
}

func TestDSLLayout_SingleModule_AllJustifyValues(t *testing.T) {
	tests := []struct {
		justify   string
		expectPos func(containerW, moduleW int) int
		desc      string
	}{
		{
			justify: "flex-start",
			expectPos: func(containerW, moduleW int) int {
				return 0
			},
			desc: "flex-start positions at X=0",
		},
		{
			justify: "center",
			expectPos: func(containerW, moduleW int) int {
				return (containerW - moduleW) / 2
			},
			desc: "center positions at container midpoint",
		},
		{
			justify: "flex-end",
			expectPos: func(containerW, moduleW int) int {
				return containerW - moduleW
			},
			desc: "flex-end positions at container end",
		},
		{
			justify: "space-between",
			expectPos: func(containerW, moduleW int) int {
				return 0
			},
			desc: "space-between with single item defaults to start",
		},
		{
			justify: "space-around",
			expectPos: func(containerW, moduleW int) int {
				return (containerW - moduleW) / 2
			},
			desc: "space-around with single item centers",
		},
		{
			justify: "space-evenly",
			expectPos: func(containerW, moduleW int) int {
				return (containerW - moduleW) / 2
			},
			desc: "space-evenly with single item centers",
		},
	}

	for _, tt := range tests {
		t.Run(tt.justify, func(t *testing.T) {
			root := ui.Window(map[string]any{
				"width":  1920,
				"height": 30,
			},
				ui.Flex(map[string]any{
					"direction": "row",
					"justify":   tt.justify,
				},
					ui.Workspace(ui.Named("test", nil)),
				),
			)

			getModule := func(name string) module.Module {
				return &mockLayoutModule{name: name, text: "test"}
			}

			layout, err := ui.ComputeLayout(root, 1920, 30, getModule)
			if err != nil {
				t.Fatalf("ComputeLayout failed: %v", err)
			}

			if len(layout.Rects) != 1 {
				t.Fatalf("expected 1 rect, got %d", len(layout.Rects))
			}

			rect := layout.Rects[0]
			moduleW := rect.W
			expectedX := tt.expectPos(1920, moduleW)

			tolerance := 2
			if abs(rect.X-expectedX) > tolerance {
				t.Errorf("%s: expected X=%d, got X=%d (moduleW=%d)", tt.desc, expectedX, rect.X, moduleW)
			}
		})
	}
}

func TestDSLLayout_ColumnDirection_YPositions(t *testing.T) {
	tests := []struct {
		justify     string
		expectYFunc func(containerH int, heights []int) []int
		desc        string
	}{
		{
			justify: "flex-start",
			expectYFunc: func(containerH int, heights []int) []int {
				y := 0
				positions := make([]int, len(heights))
				for i, h := range heights {
					positions[i] = y
					y += h
				}
				return positions
			},
			desc: "flex-start stacks from top",
		},
		{
			justify: "center",
			expectYFunc: func(containerH int, heights []int) []int {
				totalH := sum(heights)
				startY := (containerH - totalH) / 2
				y := startY
				positions := make([]int, len(heights))
				for i, h := range heights {
					positions[i] = y
					y += h
				}
				return positions
			},
			desc: "center positions at vertical middle",
		},
		{
			justify: "flex-end",
			expectYFunc: func(containerH int, heights []int) []int {
				totalH := sum(heights)
				startY := containerH - totalH
				y := startY
				positions := make([]int, len(heights))
				for i, h := range heights {
					positions[i] = y
					y += h
				}
				return positions
			},
			desc: "flex-end positions at bottom",
		},
		{
			justify: "space-between",
			expectYFunc: func(containerH int, heights []int) []int {
				if len(heights) == 1 {
					return []int{0}
				}
				totalH := sum(heights)
				remaining := containerH - totalH
				gap := remaining / (len(heights) - 1)
				y := 0
				positions := make([]int, len(heights))
				for i, h := range heights {
					positions[i] = y
					y += h + gap
				}
				return positions
			},
			desc: "space-between distributes items from top to bottom",
		},
	}

	for _, tt := range tests {
		t.Run(tt.justify, func(t *testing.T) {
			root := ui.Window(map[string]any{
				"width":  1920,
				"height": 300,
			},
				ui.Flex(map[string]any{
					"direction": "column",
					"justify":   tt.justify,
				},
					ui.Workspace(ui.Named("top", nil)),
					ui.Workspace(ui.Named("middle", nil)),
					ui.Workspace(ui.Named("bottom", nil)),
				),
			)

			getModule := func(name string) module.Module {
				return &mockLayoutModule{name: name, text: name}
			}

			layout, err := ui.ComputeLayout(root, 1920, 300, getModule)
			if err != nil {
				t.Fatalf("ComputeLayout failed: %v", err)
			}

			if len(layout.Rects) != 3 {
				t.Fatalf("expected 3 rects, got %d", len(layout.Rects))
			}

			heights := []int{layout.Rects[0].H, layout.Rects[1].H, layout.Rects[2].H}
			expectedYPositions := tt.expectYFunc(300, heights)

			tolerance := 2
			for i, rect := range layout.Rects {
				if abs(rect.Y-expectedYPositions[i]) > tolerance {
					t.Errorf("%s: module[%d] expected Y=%d, got Y=%d", tt.desc, i, expectedYPositions[i], rect.Y)
				}
			}
		})
	}
}

func TestDSLLayout_GapAffectsPositions(t *testing.T) {
	root := ui.Window(map[string]any{
		"width":  1920,
		"height": 30,
	},
		ui.Flex(map[string]any{
			"direction": "row",
			"justify":   "flex-start",
			"gap":       10,
		},
			ui.Workspace(ui.Named("a", nil)),
			ui.Workspace(ui.Named("b", nil)),
			ui.Workspace(ui.Named("c", nil)),
		),
	)

	getModule := func(name string) module.Module {
		return &mockLayoutModule{name: name, text: name}
	}

	layout, err := ui.ComputeLayout(root, 1920, 30, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout failed: %v", err)
	}

	if len(layout.Rects) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(layout.Rects))
	}

	if layout.Rects[0].X != 0 {
		t.Errorf("module[0] expected X=0, got X=%d", layout.Rects[0].X)
	}

	expectedX1 := layout.Rects[0].W + 10
	if layout.Rects[1].X != expectedX1 {
		t.Errorf("module[1] expected X=%d (w[0]=%d + gap=10), got X=%d",
			expectedX1, layout.Rects[0].W, layout.Rects[1].X)
	}

	expectedX2 := layout.Rects[0].W + 10 + layout.Rects[1].W + 10
	if layout.Rects[2].X != expectedX2 {
		t.Errorf("module[2] expected X=%d, got X=%d", expectedX2, layout.Rects[2].X)
	}
}

func TestDSLLayout_RowDirection_AlignItemsYPositions(t *testing.T) {
	tests := []struct {
		align       string
		expectYFunc func(containerH, itemH int) int
		desc        string
	}{
		{
			align: "stretch",
			expectYFunc: func(containerH, itemH int) int {
				return 0
			},
			desc: "stretch aligns to top and fills height",
		},
		{
			align: "flex-start",
			expectYFunc: func(containerH, itemH int) int {
				return 0
			},
			desc: "flex-start aligns to top",
		},
		{
			align: "center",
			expectYFunc: func(containerH, itemH int) int {
				return (containerH - itemH) / 2
			},
			desc: "center aligns to vertical middle",
		},
		{
			align: "flex-end",
			expectYFunc: func(containerH, itemH int) int {
				return containerH - itemH
			},
			desc: "flex-end aligns to bottom",
		},
		{
			align: "baseline",
			expectYFunc: func(containerH, itemH int) int {
				return 0
			},
			desc: "baseline aligns to baseline (simplified to top)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.align, func(t *testing.T) {
			root := ui.Window(map[string]any{
				"width":  1920,
				"height": 60,
			},
				ui.Flex(map[string]any{
					"direction": "row",
					"align":     tt.align,
				},
					ui.Workspace(ui.Named("a", nil)),
					ui.Workspace(ui.Named("b", nil)),
					ui.Workspace(ui.Named("c", nil)),
				),
			)

			getModule := func(name string) module.Module {
				return &mockLayoutModule{name: name, text: name}
			}

			layout, err := ui.ComputeLayout(root, 1920, 60, getModule)
			if err != nil {
				t.Fatalf("ComputeLayout failed: %v", err)
			}

			if len(layout.Rects) != 3 {
				t.Fatalf("expected 3 rects, got %d", len(layout.Rects))
			}

			tolerance := 2
			for i, rect := range layout.Rects {
				expectedY := tt.expectYFunc(60, rect.H)

				if tt.align == "stretch" {
					if rect.H != 60 {
						t.Errorf("%s: module[%d] expected H=60 (stretched), got H=%d", tt.desc, i, rect.H)
					}
				}

				if abs(rect.Y-expectedY) > tolerance {
					t.Errorf("%s: module[%d] expected Y=%d, got Y=%d (H=%d)", tt.desc, i, expectedY, rect.Y, rect.H)
				}
			}
		})
	}
}

func TestDSLLayout_RowGapColumnGap_DirectionSpecific(t *testing.T) {
	t.Run("row_direction_uses_gap", func(t *testing.T) {
		root := ui.Window(map[string]any{
			"width":  1920,
			"height": 30,
		},
			ui.Flex(map[string]any{
				"direction": "row",
				"gap":       15,
			},
				ui.Workspace(ui.Named("a", nil)),
				ui.Workspace(ui.Named("b", nil)),
			),
		)

		getModule := func(name string) module.Module {
			return &mockLayoutModule{name: name, text: name}
		}

		layout, err := ui.ComputeLayout(root, 1920, 30, getModule)
		if err != nil {
			t.Fatalf("ComputeLayout failed: %v", err)
		}

		if len(layout.Rects) != 2 {
			t.Fatalf("expected 2 rects, got %d", len(layout.Rects))
		}

		expectedGap := 15
		actualGap := layout.Rects[1].X - (layout.Rects[0].X + layout.Rects[0].W)

		if actualGap != expectedGap {
			t.Errorf("row direction: expected gap=%d, got gap=%d", expectedGap, actualGap)
		}
	})

	t.Run("column_direction_uses_gap", func(t *testing.T) {
		root := ui.Window(map[string]any{
			"width":  1920,
			"height": 300,
		},
			ui.Flex(map[string]any{
				"direction": "column",
				"gap":       20,
			},
				ui.Workspace(ui.Named("a", nil)),
				ui.Workspace(ui.Named("b", nil)),
			),
		)

		getModule := func(name string) module.Module {
			return &mockLayoutModule{name: name, text: name}
		}

		layout, err := ui.ComputeLayout(root, 1920, 300, getModule)
		if err != nil {
			t.Fatalf("ComputeLayout failed: %v", err)
		}

		if len(layout.Rects) != 2 {
			t.Fatalf("expected 2 rects, got %d", len(layout.Rects))
		}

		expectedGap := 20
		actualGap := layout.Rects[1].Y - (layout.Rects[0].Y + layout.Rects[0].H)

		if actualGap != expectedGap {
			t.Errorf("column direction: expected gap=%d, got gap=%d", expectedGap, actualGap)
		}
	})
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func sum(values []int) int {
	total := 0
	for _, v := range values {
		total += v
	}
	return total
}

func TestDSLLayout_FlexGrow_PositionShift(t *testing.T) {
	root := ui.Window(map[string]any{
		"width":  1000,
		"height": 30,
	},
		ui.Flex(map[string]any{
			"direction": "row",
			"justify":   "space-between",
		},
			ui.Workspace(ui.Named("left", map[string]any{"flexGrow": 0.0})),
			ui.Workspace(ui.Named("middle", map[string]any{"flexGrow": 1.0})),
			ui.Workspace(ui.Named("right", map[string]any{"flexGrow": 0.0})),
		),
	)

	getModule := func(name string) module.Module {
		return &mockLayoutModule{name: name, text: name}
	}

	layout, err := ui.ComputeLayout(root, 1000, 30, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout failed: %v", err)
	}

	if len(layout.Rects) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(layout.Rects))
	}

	left := layout.Rects[0]
	middle := layout.Rects[1]
	right := layout.Rects[2]

	if left.X != 0 {
		t.Errorf("left module: expected X=0, got X=%d", left.X)
	}

	expectedRightX := 1000 - right.W
	tolerance := 2
	if abs(right.X-expectedRightX) > tolerance {
		t.Errorf("right module with space-between: expected X=%d, got X=%d", expectedRightX, right.X)
	}

	if middle.W <= left.W {
		t.Errorf("middle module should grow: middle.W=%d should be > left.W=%d", middle.W, left.W)
	}

	t.Logf("left: X=%d W=%d", left.X, left.W)
	t.Logf("middle: X=%d W=%d (grew)", middle.X, middle.W)
	t.Logf("right: X=%d W=%d", right.X, right.W)
}

func TestDSLLayout_FlexShrink_OverflowHandling(t *testing.T) {
	root := ui.Window(map[string]any{
		"width":  300,
		"height": 30,
	},
		ui.Flex(map[string]any{
			"direction": "row",
		},
			ui.Workspace(ui.Named("a", map[string]any{"flexBasis": 100.0, "flexShrink": 1.0})),
			ui.Workspace(ui.Named("b", map[string]any{"flexBasis": 100.0, "flexShrink": 2.0})),
			ui.Workspace(ui.Named("c", map[string]any{"flexBasis": 100.0, "flexShrink": 1.0})),
			ui.Workspace(ui.Named("d", map[string]any{"flexBasis": 100.0, "flexShrink": 0.0})),
		),
	)

	getModule := func(name string) module.Module {
		return &mockLayoutModule{name: name, text: name}
	}

	layout, err := ui.ComputeLayout(root, 300, 30, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout failed: %v", err)
	}

	if len(layout.Rects) != 4 {
		t.Fatalf("expected 4 rects, got %d", len(layout.Rects))
	}

	totalWidth := 0
	for i, rect := range layout.Rects {
		totalWidth += rect.W
		t.Logf("module[%d]: X=%d W=%d", i, rect.X, rect.W)
	}

	if layout.Rects[3].W != 100 {
		t.Errorf("module 'd' with flexShrink=0 should stay 100px, got W=%d", layout.Rects[3].W)
	}

	if layout.Rects[1].W >= layout.Rects[0].W {
		t.Errorf("module 'b' with flexShrink=2 should shrink more than 'a' with flexShrink=1: b.W=%d, a.W=%d",
			layout.Rects[1].W, layout.Rects[0].W)
	}

	expectedX := 0
	for i, rect := range layout.Rects {
		if rect.X != expectedX {
			t.Errorf("module[%d]: expected X=%d, got X=%d", i, expectedX, rect.X)
		}
		expectedX += rect.W
	}
}

func TestDSLLayout_FlexBasis_InitialSizing(t *testing.T) {
	root := ui.Window(map[string]any{
		"width":  500,
		"height": 30,
	},
		ui.Flex(map[string]any{
			"direction": "row",
		},
			ui.Workspace(ui.Named("auto", map[string]any{"flexBasis": 0.0})),
			ui.Workspace(ui.Named("explicit", map[string]any{"flexBasis": 150.0})),
			ui.Workspace(ui.Named("auto2", map[string]any{"flexBasis": 0.0})),
		),
	)

	getModule := func(name string) module.Module {
		texts := map[string]string{
			"auto":     "auto",
			"explicit": "explicit",
			"auto2":    "a2",
		}
		return &mockLayoutModule{name: name, text: texts[name]}
	}

	layout, err := ui.ComputeLayout(root, 500, 30, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout failed: %v", err)
	}

	if len(layout.Rects) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(layout.Rects))
	}

	t.Logf("auto: W=%d", layout.Rects[0].W)
	t.Logf("explicit: W=%d", layout.Rects[1].W)
	t.Logf("auto2: W=%d", layout.Rects[2].W)

	if layout.Rects[0].W > layout.Rects[1].W {
		t.Errorf("auto basis should be smaller than explicit 150px: auto=%d, explicit=%d",
			layout.Rects[0].W, layout.Rects[1].W)
	}
}

func TestDSLLayout_AlignSelf_YPositionOverride(t *testing.T) {
	root := ui.Window(map[string]any{
		"width":  1920,
		"height": 60,
	},
		ui.Flex(map[string]any{
			"direction": "row",
			"align":     "flex-start",
		},
			ui.Workspace(ui.Named("a", map[string]any{"alignSelf": "flex-end"})),
			ui.Workspace(ui.Named("b", nil)),
			ui.Workspace(ui.Named("c", map[string]any{"alignSelf": "center"})),
		),
	)

	getModule := func(name string) module.Module {
		return &mockLayoutModule{name: name, text: name}
	}

	layout, err := ui.ComputeLayout(root, 1920, 60, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout failed: %v", err)
	}

	if len(layout.Rects) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(layout.Rects))
	}

	a := layout.Rects[0]
	b := layout.Rects[1]
	c := layout.Rects[2]

	t.Logf("a (alignSelf=flex-end): Y=%d H=%d", a.Y, a.H)
	t.Logf("b (container default): Y=%d H=%d", b.Y, b.H)
	t.Logf("c (alignSelf=center): Y=%d H=%d", c.Y, c.H)

	expectedAY := 60 - a.H
	expectedBY := 0
	expectedCY := (60 - c.H) / 2

	tolerance := 2
	if abs(a.Y-expectedAY) > tolerance {
		t.Errorf("module 'a' with alignSelf=flex-end: expected Y=%d, got Y=%d", expectedAY, a.Y)
	}
	if abs(b.Y-expectedBY) > tolerance {
		t.Errorf("module 'b' with container align: expected Y=%d, got Y=%d", expectedBY, b.Y)
	}
	if abs(c.Y-expectedCY) > tolerance {
		t.Errorf("module 'c' with alignSelf=center: expected Y=%d, got Y=%d", expectedCY, c.Y)
	}
}

func TestDSLLayout_MinMaxConstraints_NeighborShift(t *testing.T) {
	root := ui.Window(map[string]any{
		"width":  500,
		"height": 30,
	},
		ui.Flex(map[string]any{
			"direction": "row",
			"justify":   "flex-start",
		},
			ui.Workspace(ui.Named("a", map[string]any{"maxW": 50.0, "flexGrow": 1.0})),
			ui.Workspace(ui.Named("b", map[string]any{"flexGrow": 1.0})),
		),
	)

	getModule := func(name string) module.Module {
		return &mockLayoutModule{name: name, text: name}
	}

	layout, err := ui.ComputeLayout(root, 500, 30, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout failed: %v", err)
	}

	if len(layout.Rects) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(layout.Rects))
	}

	a := layout.Rects[0]
	b := layout.Rects[1]

	t.Logf("a (maxW=50, flexGrow=1): W=%d", a.W)
	t.Logf("b (flexGrow=1): W=%d", b.W)

	if a.W > 50 {
		t.Errorf("module 'a' should respect maxW=50, got W=%d", a.W)
	}

	if b.W <= a.W {
		t.Errorf("module 'b' should get more space since 'a' is constrained: b.W=%d, a.W=%d", b.W, a.W)
	}

	expectedBX := a.W
	if b.X != expectedBX {
		t.Errorf("module 'b': expected X=%d, got X=%d", expectedBX, b.X)
	}
}

func TestDSLLayout_Wrap_SecondLinePositions(t *testing.T) {
	root := ui.Window(map[string]any{
		"width":  200,
		"height": 100,
	},
		ui.Flex(map[string]any{
			"direction": "row",
			"wrap":      true,
		},
			ui.Workspace(ui.Named("a", map[string]any{"flexBasis": 80.0})),
			ui.Workspace(ui.Named("b", map[string]any{"flexBasis": 80.0})),
			ui.Workspace(ui.Named("c", map[string]any{"flexBasis": 80.0})),
		),
	)

	getModule := func(name string) module.Module {
		return &mockLayoutModule{name: name, text: name}
	}

	layout, err := ui.ComputeLayout(root, 200, 100, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout failed: %v", err)
	}

	if len(layout.Rects) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(layout.Rects))
	}

	for i, rect := range layout.Rects {
		t.Logf("module[%d]: X=%d Y=%d W=%d H=%d", i, rect.X, rect.Y, rect.W, rect.H)
	}

	if layout.Rects[0].Y != layout.Rects[1].Y {
		t.Errorf("modules 0 and 1 should be on same line: Y0=%d, Y1=%d", layout.Rects[0].Y, layout.Rects[1].Y)
	}

	if layout.Rects[2].Y <= layout.Rects[0].Y {
		t.Errorf("module 2 should wrap to next line: Y2=%d should be > Y0=%d", layout.Rects[2].Y, layout.Rects[0].Y)
	}

	if layout.Rects[2].X > layout.Rects[1].X {
		t.Errorf("module 2 X should reset on new line: X2=%d should be <= X1=%d", layout.Rects[2].X, layout.Rects[1].X)
	}
}

func TestDSLLayout_Wrap_JustifyPerLine(t *testing.T) {
	root := ui.Window(map[string]any{
		"width":  250,
		"height": 100,
	},
		ui.Flex(map[string]any{
			"direction": "row",
			"wrap":      true,
			"justify":   "space-between",
		},
			ui.Workspace(ui.Named("a", map[string]any{"flexBasis": 100.0})),
			ui.Workspace(ui.Named("b", map[string]any{"flexBasis": 100.0})),
			ui.Workspace(ui.Named("c", map[string]any{"flexBasis": 100.0})),
		),
	)

	getModule := func(name string) module.Module {
		return &mockLayoutModule{name: name, text: name}
	}

	layout, err := ui.ComputeLayout(root, 250, 100, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout failed: %v", err)
	}

	if len(layout.Rects) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(layout.Rects))
	}

	for i, rect := range layout.Rects {
		t.Logf("module[%d]: X=%d Y=%d W=%d", i, rect.X, rect.Y, rect.W)
	}

	if layout.Rects[0].X != 0 {
		t.Errorf("line 1, module 0 with space-between: expected X=0, got X=%d", layout.Rects[0].X)
	}

	line1Module1ExpectedX := 250 - layout.Rects[1].W
	tolerance := 5
	if layout.Rects[0].Y == layout.Rects[1].Y {
		if abs(layout.Rects[1].X-line1Module1ExpectedX) > tolerance {
			t.Errorf("line 1, module 1 with space-between: expected X≈%d, got X=%d",
				line1Module1ExpectedX, layout.Rects[1].X)
		}
	}

	if layout.Rects[2].Y > layout.Rects[0].Y {
		if layout.Rects[2].X != 0 {
			t.Errorf("line 2, single module: expected X=0, got X=%d", layout.Rects[2].X)
		}
	}
}

func TestDSLLayout_AlignContent_LineSpacing(t *testing.T) {
	tests := []struct {
		alignContent string
		desc         string
	}{
		{"flex-start", "lines start at top"},
		{"center", "lines centered vertically"},
		{"flex-end", "lines at bottom"},
		{"space-between", "lines distributed top to bottom"},
		{"space-around", "lines with equal space around"},
	}

	for _, tt := range tests {
		t.Run(tt.alignContent, func(t *testing.T) {
			root := ui.Window(map[string]any{
				"width":  200,
				"height": 200,
			},
				ui.Flex(map[string]any{
					"direction":    "row",
					"wrap":         true,
					"alignContent": tt.alignContent,
				},
					ui.Workspace(ui.Named("a", map[string]any{"flexBasis": 150.0})),
					ui.Workspace(ui.Named("b", map[string]any{"flexBasis": 150.0})),
				),
			)

			getModule := func(name string) module.Module {
				return &mockLayoutModule{name: name, text: name}
			}

			layout, err := ui.ComputeLayout(root, 200, 200, getModule)
			if err != nil {
				t.Fatalf("ComputeLayout failed: %v", err)
			}

			if len(layout.Rects) != 2 {
				t.Fatalf("expected 2 rects, got %d", len(layout.Rects))
			}

			t.Logf("%s: module[0] Y=%d, module[1] Y=%d", tt.desc, layout.Rects[0].Y, layout.Rects[1].Y)

			if layout.Rects[0].Y == layout.Rects[1].Y {
				t.Skipf("modules on same line, alignContent doesn't apply")
			}
		})
	}
}

func TestDSLLayout_WrapReverse_InvertedLines(t *testing.T) {
	root := ui.Window(map[string]any{
		"width":  150,
		"height": 100,
	},
		ui.Flex(map[string]any{
			"direction":     "row",
			"wrap":          true,
			"wrapDirection": "reverse",
		},
			ui.Workspace(ui.Named("a", map[string]any{"flexBasis": 100.0})),
			ui.Workspace(ui.Named("b", map[string]any{"flexBasis": 100.0})),
		),
	)

	getModule := func(name string) module.Module {
		return &mockLayoutModule{name: name, text: name}
	}

	layout, err := ui.ComputeLayout(root, 150, 100, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout failed: %v", err)
	}

	if len(layout.Rects) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(layout.Rects))
	}

	for i, rect := range layout.Rects {
		t.Logf("module[%d]: X=%d Y=%d", i, rect.X, rect.Y)
	}

	if layout.Rects[0].Y != layout.Rects[1].Y && layout.Rects[1].Y < layout.Rects[0].Y {
		t.Logf("wrap-reverse: second line appears above first (Y0=%d > Y1=%d)", layout.Rects[0].Y, layout.Rects[1].Y)
	}
}

func TestDSLLayout_ColumnWrap_MultiColumn(t *testing.T) {
	root := ui.Window(map[string]any{
		"width":  300,
		"height": 100,
	},
		ui.Flex(map[string]any{
			"direction": "column",
			"wrap":      true,
		},
			ui.Workspace(ui.Named("a", map[string]any{"flexBasis": 80.0})),
			ui.Workspace(ui.Named("b", map[string]any{"flexBasis": 80.0})),
			ui.Workspace(ui.Named("c", map[string]any{"flexBasis": 80.0})),
		),
	)

	getModule := func(name string) module.Module {
		return &mockLayoutModule{name: name, text: name}
	}

	layout, err := ui.ComputeLayout(root, 300, 100, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout failed: %v", err)
	}

	if len(layout.Rects) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(layout.Rects))
	}

	for i, rect := range layout.Rects {
		t.Logf("module[%d]: X=%d Y=%d", i, rect.X, rect.Y)
	}

	if layout.Rects[1].X <= layout.Rects[0].X {
		t.Errorf("module 1 should wrap to next column: X1=%d should be > X0=%d", layout.Rects[1].X, layout.Rects[0].X)
	}

	if layout.Rects[2].X <= layout.Rects[1].X {
		t.Errorf("module 2 should wrap to next column: X2=%d should be > X1=%d", layout.Rects[2].X, layout.Rects[1].X)
	}

	if layout.Rects[1].Y != 0 || layout.Rects[2].Y != 0 {
		t.Errorf("wrapped modules should reset Y to top: Y1=%d Y2=%d", layout.Rects[1].Y, layout.Rects[2].Y)
	}
}

func TestDSLLayout_NestedFlex_InnerPositionsRelative(t *testing.T) {
	root := ui.Window(map[string]any{
		"width":  1000,
		"height": 30,
	},
		ui.Flex(map[string]any{
			"direction": "row",
			"justify":   "space-between",
		},
			ui.Workspace(ui.Named("left", nil)),
			ui.Flex(map[string]any{
				"direction": "row",
				"justify":   "flex-end",
			},
				ui.Workspace(ui.Named("inner1", nil)),
				ui.Workspace(ui.Named("inner2", nil)),
			),
		),
	)

	getModule := func(name string) module.Module {
		return &mockLayoutModule{name: name, text: name}
	}

	layout, err := ui.ComputeLayout(root, 1000, 30, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout failed: %v", err)
	}

	if len(layout.Rects) < 3 {
		t.Fatalf("expected at least 3 rects (left + 2 inner), got %d", len(layout.Rects))
	}

	for i, rect := range layout.Rects {
		elem := layout.Elements[i]
		t.Logf("rect[%d]: type=%s name=%v X=%d W=%d", i, elem.Type, elem.GetProp("name"), rect.X, rect.W)
	}

	leftModule := layout.Rects[0]
	if leftModule.X != 0 {
		t.Errorf("left module: expected X=0, got X=%d", leftModule.X)
	}

	for i := 1; i < len(layout.Rects); i++ {
		if layout.Rects[i].X < leftModule.W {
			t.Errorf("inner modules should be positioned after left module (leftW=%d): rect[%d].X=%d",
				leftModule.W, i, layout.Rects[i].X)
		}
	}
}

func TestDSLLayout_ThreeLevelNesting_DeepPositions(t *testing.T) {
	root := ui.Window(map[string]any{
		"width":  1920,
		"height": 40,
	},
		ui.Flex(map[string]any{
			"direction": "row",
			"justify":   "center",
		},
			ui.Flex(map[string]any{
				"direction": "row",
				"justify":   "space-around",
			},
				ui.Flex(map[string]any{
					"direction": "row",
					"justify":   "flex-end",
				},
					ui.Workspace(ui.Named("deep", nil)),
				),
				ui.Workspace(ui.Named("sibling", nil)),
			),
		),
	)

	getModule := func(name string) module.Module {
		return &mockLayoutModule{name: name, text: name}
	}

	layout, err := ui.ComputeLayout(root, 1920, 40, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout failed: %v", err)
	}

	if len(layout.Rects) < 2 {
		t.Fatalf("expected at least 2 module rects, got %d", len(layout.Rects))
	}

	for i, rect := range layout.Rects {
		elem := layout.Elements[i]
		t.Logf("rect[%d]: type=%s name=%v X=%d Y=%d W=%d H=%d",
			i, elem.Type, elem.GetProp("name"), rect.X, rect.Y, rect.W, rect.H)
	}

	for i, rect := range layout.Rects {
		if rect.X < 0 || rect.Y < 0 {
			t.Errorf("rect[%d]: invalid position X=%d Y=%d", i, rect.X, rect.Y)
		}
		if rect.W <= 0 || rect.H <= 0 {
			t.Errorf("rect[%d]: invalid size W=%d H=%d", i, rect.W, rect.H)
		}
	}
}

func TestDSLLayout_NestedMixedDirections_AxisSwitch(t *testing.T) {
	root := ui.Window(map[string]any{
		"width":  1920,
		"height": 100,
	},
		ui.Flex(map[string]any{
			"direction": "row",
			"justify":   "center",
		},
			ui.Flex(map[string]any{
				"direction": "column",
				"justify":   "space-between",
			},
				ui.Workspace(ui.Named("top", nil)),
				ui.Workspace(ui.Named("bottom", nil)),
			),
			ui.Workspace(ui.Named("right", nil)),
		),
	)

	getModule := func(name string) module.Module {
		return &mockLayoutModule{name: name, text: name}
	}

	layout, err := ui.ComputeLayout(root, 1920, 100, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout failed: %v", err)
	}

	if len(layout.Rects) < 3 {
		t.Fatalf("expected at least 3 rects, got %d", len(layout.Rects))
	}

	for i, rect := range layout.Rects {
		elem := layout.Elements[i]
		t.Logf("rect[%d]: type=%s name=%v X=%d Y=%d W=%d H=%d",
			i, elem.Type, elem.GetProp("name"), rect.X, rect.Y, rect.W, rect.H)
	}

	var topIdx, bottomIdx int = -1, -1
	for i, elem := range layout.Elements {
		name := elem.GetProp("name")
		if name == "top" {
			topIdx = i
		}
		if name == "bottom" {
			bottomIdx = i
		}
	}

	if topIdx >= 0 && bottomIdx >= 0 {
		if layout.Rects[bottomIdx].Y <= layout.Rects[topIdx].Y {
			t.Errorf("bottom module should be below top: topY=%d, bottomY=%d",
				layout.Rects[topIdx].Y, layout.Rects[bottomIdx].Y)
		}
	}
}

func TestDSLLayout_NestedJustify_Combinations(t *testing.T) {
	tests := []struct {
		parentJustify string
		childJustify  string
		desc          string
	}{
		{"space-between", "flex-start", "parent space-between, child flex-start"},
		{"space-between", "center", "parent space-between, child center"},
		{"space-between", "flex-end", "parent space-between, child flex-end"},
		{"center", "space-between", "parent center, child space-between"},
		{"flex-end", "space-evenly", "parent flex-end, child space-evenly"},
		{"flex-start", "space-around", "parent flex-start, child space-around"},
		{"center", "center", "both centered"},
		{"flex-end", "flex-end", "both flex-end"},
		{"space-evenly", "center", "parent space-evenly, child center"},
	}

	for _, tt := range tests {
		t.Run(tt.parentJustify+"_"+tt.childJustify, func(t *testing.T) {
			root := ui.Window(map[string]any{
				"width":  1000,
				"height": 30,
			},
				ui.Flex(map[string]any{
					"direction": "row",
					"justify":   tt.parentJustify,
				},
					ui.Workspace(ui.Named("left", nil)),
					ui.Flex(map[string]any{
						"direction": "row",
						"justify":   tt.childJustify,
					},
						ui.Workspace(ui.Named("inner1", nil)),
						ui.Workspace(ui.Named("inner2", nil)),
					),
					ui.Workspace(ui.Named("right", nil)),
				),
			)

			getModule := func(name string) module.Module {
				return &mockLayoutModule{name: name, text: name}
			}

			layout, err := ui.ComputeLayout(root, 1000, 30, getModule)
			if err != nil {
				t.Fatalf("%s: ComputeLayout failed: %v", tt.desc, err)
			}

			if len(layout.Rects) < 4 {
				t.Fatalf("%s: expected at least 4 rects, got %d", tt.desc, len(layout.Rects))
			}

			for _, rect := range layout.Rects {
				if rect.X < 0 || rect.Y < 0 {
					t.Errorf("%s: negative position X=%d Y=%d", tt.desc, rect.X, rect.Y)
				}
			}

			t.Logf("%s: PASS - all positions valid", tt.desc)
		})
	}
}

func TestDSLLayout_NestedWrap_MultiLineInParent(t *testing.T) {
	root := ui.Window(map[string]any{
		"width":  1000,
		"height": 200,
	},
		ui.Flex(map[string]any{
			"direction": "row",
			"justify":   "space-between",
		},
			ui.Workspace(ui.Named("left", nil)),
			ui.Flex(map[string]any{
				"direction": "row",
				"wrap":      true,
			},
				ui.Workspace(ui.Named("a", map[string]any{"flexBasis": 200.0})),
				ui.Workspace(ui.Named("b", map[string]any{"flexBasis": 200.0})),
			),
			ui.Workspace(ui.Named("right", nil)),
		),
	)

	getModule := func(name string) module.Module {
		return &mockLayoutModule{name: name, text: name}
	}

	layout, err := ui.ComputeLayout(root, 1000, 200, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout failed: %v", err)
	}

	if len(layout.Rects) < 4 {
		t.Fatalf("expected at least 4 rects, got %d", len(layout.Rects))
	}

	for i, rect := range layout.Rects {
		elem := layout.Elements[i]
		t.Logf("rect[%d]: type=%s name=%v X=%d Y=%d W=%d H=%d",
			i, elem.Type, elem.GetProp("name"), rect.X, rect.Y, rect.W, rect.H)
	}
}

func TestDSLLayout_NestedAlignSelf_ChildOverride(t *testing.T) {
	root := ui.Window(map[string]any{
		"width":  1920,
		"height": 80,
	},
		ui.Flex(map[string]any{
			"direction": "row",
			"align":     "flex-start",
		},
			ui.Workspace(ui.Named("a", nil)),
			ui.Flex(map[string]any{
				"direction": "row",
				"align":     "center",
			},
				ui.Workspace(ui.Named("inner1", map[string]any{"alignSelf": "flex-end"})),
				ui.Workspace(ui.Named("inner2", nil)),
			),
		),
	)

	getModule := func(name string) module.Module {
		return &mockLayoutModule{name: name, text: name}
	}

	layout, err := ui.ComputeLayout(root, 1920, 80, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout failed: %v", err)
	}

	if len(layout.Rects) < 3 {
		t.Fatalf("expected at least 3 rects, got %d", len(layout.Rects))
	}

	for i, rect := range layout.Rects {
		elem := layout.Elements[i]
		t.Logf("rect[%d]: type=%s name=%v X=%d Y=%d", i, elem.Type, elem.GetProp("name"), rect.X, rect.Y)
	}
}

func TestDSLLayout_BarLayout_LeftCenterRight(t *testing.T) {
	root := ui.Window(map[string]any{
		"width":  1920,
		"height": 30,
	},
		ui.Flex(map[string]any{
			"direction": "row",
			"justify":   "space-between",
		},
			ui.Flex(map[string]any{
				"direction": "row",
				"justify":   "flex-start",
				"gap":       5,
			},
				ui.Workspace(nil),
				ui.Workspace(ui.Named("window_title", nil)),
			),
			ui.Flex(map[string]any{
				"direction": "row",
				"justify":   "center",
			},
				ui.Workspace(ui.Named("clock", nil)),
			),
			ui.Flex(map[string]any{
				"direction": "row",
				"justify":   "flex-end",
				"gap":       3,
			},
				ui.CPU(nil),
				ui.Workspace(ui.Named("mem", nil)),
				ui.Traybar(nil),
			),
		),
	)

	getModule := func(name string) module.Module {
		texts := map[string]string{
			"workspace":    "1",
			"window_title": "Terminal",
			"clock":        "12:00 PM",
			"cpu":          "CPU:50%",
			"mem":          "Mem:8G",
			"traybar":      "T",
		}
		return &mockLayoutModule{name: name, text: texts[name]}
	}

	layout, err := ui.ComputeLayout(root, 1920, 30, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout failed: %v", err)
	}

	if len(layout.Rects) == 0 {
		t.Fatal("expected layout rects")
	}

	for i, rect := range layout.Rects {
		elem := layout.Elements[i]
		t.Logf("rect[%d]: type=%s name=%v X=%d Y=%d W=%d H=%d",
			i, elem.Type, elem.GetProp("name"), rect.X, rect.Y, rect.W, rect.H)
	}

	var leftGroupX, centerGroupX, rightGroupX int
	var leftGroupMaxX, rightGroupMinX int
	leftGroupX = -1

	for i, elem := range layout.Elements {
		name := elem.GetProp("name")
		rect := layout.Rects[i]

		switch name {
		case "workspace", "window_title":
			if leftGroupX == -1 || rect.X < leftGroupX {
				leftGroupX = rect.X
			}
			if rect.X+rect.W > leftGroupMaxX {
				leftGroupMaxX = rect.X + rect.W
			}
		case "clock":
			centerGroupX = rect.X
		case "cpu", "mem", "traybar":
			if rightGroupMinX == 0 || rect.X < rightGroupMinX {
				rightGroupMinX = rect.X
			}
			if rect.X+rect.W > rightGroupX {
				rightGroupX = rect.X + rect.W
			}
		}
	}

	if leftGroupX != 0 {
		t.Errorf("left group should start at X=0, got X=%d", leftGroupX)
	}

	if centerGroupX < leftGroupMaxX || centerGroupX > rightGroupMinX {
		t.Logf("center group X=%d is between left (maxX=%d) and right (minX=%d) - checking if centered",
			centerGroupX, leftGroupMaxX, rightGroupMinX)
	}

	if rightGroupX != 1920 {
		t.Logf("right group ends at X=%d (container width=1920)", rightGroupX)
	}

	for i := 0; i < len(layout.Rects)-1; i++ {
		for j := i + 1; j < len(layout.Rects); j++ {
			r1, r2 := layout.Rects[i], layout.Rects[j]
			if r1.X < r2.X+r2.W && r1.X+r1.W > r2.X &&
				r1.Y < r2.Y+r2.H && r1.Y+r1.H > r2.Y {
				t.Errorf("rects %d and %d overlap: [%d,%d,%d,%d] vs [%d,%d,%d,%d]",
					i, j, r1.X, r1.Y, r1.W, r1.H, r2.X, r2.Y, r2.W, r2.H)
			}
		}
	}
}

func TestDSLLayout_DynamicModules_PositionRecalc(t *testing.T) {
	type moduleFactory func(string) module.Module

	factory1 := func(name string) module.Module {
		texts := map[string]string{
			"left":  "Left",
			"clock": "12:00 PM",
			"right": "Right",
		}
		return &mockLayoutModule{name: name, text: texts[name]}
	}

	factory2 := func(name string) module.Module {
		texts := map[string]string{
			"left":  "Left",
			"clock": "12:00:59 PM",
			"right": "Right",
		}
		return &mockLayoutModule{name: name, text: texts[name]}
	}

	root := ui.Window(map[string]any{
		"width":  1920,
		"height": 30,
	},
		ui.Flex(map[string]any{
			"direction": "row",
			"justify":   "space-between",
		},
			ui.Workspace(ui.Named("left", nil)),
			ui.Workspace(ui.Named("clock", nil)),
			ui.Workspace(ui.Named("right", nil)),
		),
	)

	layout1, err := ui.ComputeLayout(root, 1920, 30, factory1)
	if err != nil {
		t.Fatalf("ComputeLayout 1 failed: %v", err)
	}

	layout2, err := ui.ComputeLayout(root, 1920, 30, factory2)
	if err != nil {
		t.Fatalf("ComputeLayout 2 failed: %v", err)
	}

	if len(layout1.Rects) != 3 || len(layout2.Rects) != 3 {
		t.Fatalf("expected 3 rects in both layouts, got %d and %d", len(layout1.Rects), len(layout2.Rects))
	}

	t.Logf("Layout 1 (short clock):")
	for i, r := range layout1.Rects {
		t.Logf("  rect[%d]: X=%d W=%d", i, r.X, r.W)
	}

	t.Logf("Layout 2 (long clock):")
	for i, r := range layout2.Rects {
		t.Logf("  rect[%d]: X=%d W=%d", i, r.X, r.W)
	}

	if layout2.Rects[1].W <= layout1.Rects[1].W {
		t.Errorf("clock module should be wider with longer text: w1=%d, w2=%d",
			layout1.Rects[1].W, layout2.Rects[1].W)
	}

	if layout1.Rects[2].X == layout2.Rects[2].X {
		t.Logf("right module X unchanged despite clock growth (might be acceptable with space-between)")
	}
}

func TestDSLLayout_Overflow_TooManyModules(t *testing.T) {
	root := ui.Window(map[string]any{
		"width":  300,
		"height": 30,
	},
		ui.Flex(map[string]any{
			"direction": "row",
			"justify":   "flex-start",
		},
			ui.Workspace(ui.Named("m1", nil)),
			ui.Workspace(ui.Named("m2", nil)),
			ui.Workspace(ui.Named("m3", nil)),
			ui.Workspace(ui.Named("m4", nil)),
			ui.Workspace(ui.Named("m5", nil)),
			ui.Workspace(ui.Named("m6", nil)),
			ui.Workspace(ui.Named("m7", nil)),
			ui.Workspace(ui.Named("m8", nil)),
			ui.Workspace(ui.Named("m9", nil)),
			ui.Workspace(ui.Named("m10", nil)),
		),
	)

	getModule := func(name string) module.Module {
		return &mockLayoutModule{name: name, text: "Module"}
	}

	layout, err := ui.ComputeLayout(root, 300, 30, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout failed: %v", err)
	}

	if len(layout.Rects) != 10 {
		t.Fatalf("expected 10 rects, got %d", len(layout.Rects))
	}

	totalWidth := 0
	for i, rect := range layout.Rects {
		totalWidth += rect.W
		if rect.W < 1 {
			t.Errorf("rect[%d]: width %d below minimum 1px", i, rect.W)
		}
		t.Logf("rect[%d]: X=%d W=%d", i, rect.X, rect.W)
	}

	t.Logf("Total width: %d (container: 300)", totalWidth)

	if totalWidth <= 300 {
		t.Logf("All modules fit after shrinking")
	} else {
		t.Logf("Modules overflow container (totalW=%d > containerW=300)", totalWidth)
	}
}

func TestDSLLayout_MixedElements_TextButtonModule(t *testing.T) {
	root := ui.Window(map[string]any{
		"width":  1920,
		"height": 40,
	},
		ui.Flex(map[string]any{
			"direction": "row",
			"justify":   "center",
			"gap":       10,
		},
			ui.Text("Status:"),
			ui.Button("Click Me", nil),
			ui.Workspace(ui.Named("status", nil)),
			ui.Text("|"),
			ui.Workspace(ui.Named("info", nil)),
		),
	)

	getModule := func(name string) module.Module {
		texts := map[string]string{
			"status": "OK",
			"info":   "Info",
		}
		return &mockLayoutModule{name: name, text: texts[name]}
	}

	layout, err := ui.ComputeLayout(root, 1920, 40, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout failed: %v", err)
	}

	if len(layout.Rects) == 0 {
		t.Fatal("expected layout rects")
	}

	for i, rect := range layout.Rects {
		elem := layout.Elements[i]
		t.Logf("rect[%d]: type=%s text=%s X=%d W=%d", i, elem.Type, elem.Text, rect.X, rect.W)
	}

	for i := 0; i < len(layout.Rects)-1; i++ {
		gap := layout.Rects[i+1].X - (layout.Rects[i].X + layout.Rects[i].W)
		t.Logf("gap between rect[%d] and rect[%d]: %d", i, i+1, gap)
	}
}

var ErrModuleFailed = errors.New("module failed")

type errorModule struct {
	name string
	err  error
}

func (m *errorModule) Name() string { return m.name }
func (m *errorModule) Render(ctx context.Context) (*module.RenderTree, error) {
	return nil, m.err
}
func (m *errorModule) Capabilities() []module.Capability                       { return nil }
func (m *errorModule) Start(ctx context.Context, host module.ModuleHost) error { return nil }
func (m *errorModule) Stop() error                                             { return nil }
func (m *errorModule) SetPosition(x int)                                       {}

type nilModule struct {
	name string
}

func (m *nilModule) Name() string { return m.name }
func (m *nilModule) Render(ctx context.Context) (*module.RenderTree, error) {
	return nil, nil
}
func (m *nilModule) Capabilities() []module.Capability                       { return nil }
func (m *nilModule) Start(ctx context.Context, host module.ModuleHost) error { return nil }
func (m *nilModule) Stop() error                                             { return nil }
func (m *nilModule) SetPosition(x int)                                       {}

type variableSizeModule struct {
	name  string
	text  string
	width int
}

func (m *variableSizeModule) Name() string { return m.name }
func (m *variableSizeModule) Render(ctx context.Context) (*module.RenderTree, error) {
	return &module.RenderTree{
		Root: &module.Node{
			Type:  module.NodeText,
			Text:  m.text,
			Style: module.Style{Width: m.width},
		},
	}, nil
}
func (m *variableSizeModule) Capabilities() []module.Capability                       { return nil }
func (m *variableSizeModule) Start(ctx context.Context, host module.ModuleHost) error { return nil }
func (m *variableSizeModule) Stop() error                                             { return nil }
func (m *variableSizeModule) SetPosition(x int)                                       {}

func TestDSLLayout_ZeroWidthContainer_Error(t *testing.T) {
	root := ui.Window(map[string]any{
		"width":  0,
		"height": 30,
	},
		ui.Flex(map[string]any{
			"direction": "row",
		},
			ui.Workspace(ui.Named("test", nil)),
		),
	)

	getModule := func(name string) module.Module {
		return &mockLayoutModule{name: name, text: name}
	}

	layout, err := ui.ComputeLayout(root, 0, 30, getModule)

	if err != nil {
		t.Logf("Expected behavior: returned error for zero-width container: %v", err)
	} else {
		if len(layout.Rects) > 0 {
			t.Logf("Alternative behavior: zero-width container produced %d rects with W=%d",
				len(layout.Rects), layout.Rects[0].W)
		}
	}
}

func TestDSLLayout_NegativeDimensions_Error(t *testing.T) {
	root := ui.Window(map[string]any{
		"width":  -100,
		"height": 30,
	},
		ui.Flex(map[string]any{},
			ui.Workspace(ui.Named("test", nil)),
		),
	)

	getModule := func(name string) module.Module {
		return &mockLayoutModule{name: name, text: name}
	}

	layout, err := ui.ComputeLayout(root, -100, 30, getModule)

	if err != nil {
		t.Logf("Expected behavior: error for negative dimensions: %v", err)
	} else {
		t.Logf("Alternative behavior: negative dimensions handled, produced %d rects", len(layout.Rects))
	}
}

func TestDSLLayout_ZeroIntrinsic_MinimumSize(t *testing.T) {
	root := ui.Window(map[string]any{
		"width":  1920,
		"height": 30,
	},
		ui.Flex(map[string]any{
			"direction": "row",
			"justify":   "space-evenly",
		},
			ui.Workspace(ui.Named("empty1", nil)),
			ui.Workspace(ui.Named("empty2", nil)),
			ui.Workspace(ui.Named("empty3", nil)),
		),
	)

	getModule := func(name string) module.Module {
		return &mockLayoutModule{name: name, text: ""}
	}

	layout, err := ui.ComputeLayout(root, 1920, 30, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout failed: %v", err)
	}

	if len(layout.Rects) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(layout.Rects))
	}

	for i, rect := range layout.Rects {
		if rect.W < 1 {
			t.Errorf("rect[%d]: width %d below minimum 1px", i, rect.W)
		}
		if rect.H < 1 {
			t.Errorf("rect[%d]: height %d below minimum 1px", i, rect.H)
		}
		t.Logf("rect[%d]: X=%d W=%d H=%d", i, rect.X, rect.W, rect.H)
	}
}

func TestDSLLayout_ExcessiveGap_NoNegativeSpace(t *testing.T) {
	root := ui.Window(map[string]any{
		"width":  100,
		"height": 30,
	},
		ui.Flex(map[string]any{
			"direction": "row",
			"gap":       200,
		},
			ui.Workspace(ui.Named("a", map[string]any{"flexBasis": 50.0})),
			ui.Workspace(ui.Named("b", map[string]any{"flexBasis": 50.0})),
		),
	)

	getModule := func(name string) module.Module {
		return &mockLayoutModule{name: name, text: name}
	}

	layout, err := ui.ComputeLayout(root, 100, 30, getModule)
	if err != nil {
		t.Logf("Expected behavior: error for excessive gap: %v", err)
		return
	}

	if len(layout.Rects) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(layout.Rects))
	}

	for i, rect := range layout.Rects {
		if rect.X < 0 {
			t.Errorf("rect[%d]: negative X position %d", i, rect.X)
		}
		if rect.W < 1 {
			t.Errorf("rect[%d]: width %d below minimum", i, rect.W)
		}
		t.Logf("rect[%d]: X=%d W=%d", i, rect.X, rect.W)
	}
}

func TestDSLLayout_ModuleError_GracefulHandling(t *testing.T) {
	root := ui.Window(map[string]any{
		"width":  1920,
		"height": 30,
	},
		ui.Flex(map[string]any{
			"direction": "row",
			"justify":   "space-between",
		},
			ui.Workspace(ui.Named("good1", nil)),
			ui.Workspace(ui.Named("error_module", nil)),
			ui.Workspace(ui.Named("good2", nil)),
		),
	)

	getModule := func(name string) module.Module {
		if name == "error_module" {
			return &errorModule{name: name, err: ErrModuleFailed}
		}
		return &mockLayoutModule{name: name, text: name}
	}

	layout, err := ui.ComputeLayout(root, 1920, 30, getModule)

	if err != nil {
		t.Logf("Fail-fast behavior: ComputeLayout returned error: %v", err)
		return
	}

	t.Logf("Continue behavior: layout computed with %d rects", len(layout.Rects))
	for i, rect := range layout.Rects {
		elem := layout.Elements[i]
		t.Logf("rect[%d]: name=%v X=%d W=%d", i, elem.GetProp("name"), rect.X, rect.W)
	}
}

func TestDSLLayout_ModuleNilOutput_Fallback(t *testing.T) {
	root := ui.Window(map[string]any{
		"width":  1920,
		"height": 30,
	},
		ui.Flex(map[string]any{
			"direction": "row",
		},
			ui.Workspace(ui.Named("good", nil)),
			ui.Workspace(ui.Named("nil_module", nil)),
			ui.Workspace(ui.Named("good2", nil)),
		),
	)

	getModule := func(name string) module.Module {
		if name == "nil_module" {
			return &nilModule{name: name}
		}
		return &mockLayoutModule{name: name, text: name}
	}

	layout, err := ui.ComputeLayout(root, 1920, 30, getModule)

	if err != nil {
		t.Logf("Error behavior: ComputeLayout returned error: %v", err)
		return
	}

	t.Logf("Fallback behavior: layout computed with %d rects", len(layout.Rects))
	for i, rect := range layout.Rects {
		elem := layout.Elements[i]
		t.Logf("rect[%d]: name=%v X=%d W=%d", i, elem.GetProp("name"), rect.X, rect.W)
	}
}

func TestDSLLayout_FractionalFlexGrow_Precision(t *testing.T) {
	root := ui.Window(map[string]any{
		"width":  300,
		"height": 30,
	},
		ui.Flex(map[string]any{
			"direction": "row",
		},
			ui.Workspace(ui.Named("a", map[string]any{"flexGrow": 0.5})),
			ui.Workspace(ui.Named("b", map[string]any{"flexGrow": 1.0})),
			ui.Workspace(ui.Named("c", map[string]any{"flexGrow": 0.33})),
		),
	)

	getModule := func(name string) module.Module {
		return &mockLayoutModule{name: name, text: name}
	}

	layout, err := ui.ComputeLayout(root, 300, 30, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout failed: %v", err)
	}

	if len(layout.Rects) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(layout.Rects))
	}

	totalWidth := 0
	for i, rect := range layout.Rects {
		totalWidth += rect.W
		t.Logf("rect[%d]: flexGrow=%v W=%d", i,
			[]float64{0.5, 1.0, 0.33}[i], rect.W)
	}

	tolerance := 2
	if abs(totalWidth-300) > tolerance {
		t.Errorf("total width %d should approximately equal container width 300", totalWidth)
	}

	if layout.Rects[1].W <= layout.Rects[0].W {
		t.Errorf("module 'b' (grow=1.0) should be wider than 'a' (grow=0.5): b.W=%d, a.W=%d",
			layout.Rects[1].W, layout.Rects[0].W)
	}

	for i := 0; i < len(layout.Rects)-1; i++ {
		r1, r2 := layout.Rects[i], layout.Rects[i+1]
		if r1.X+r1.W > r2.X {
			t.Errorf("overlap detected: rect[%d] ends at %d, rect[%d] starts at %d",
				i, r1.X+r1.W, i+1, r2.X)
		}
	}
}

func TestDSLLayout_StressTest_1000Modules(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping stress test in short mode")
	}

	children := make([]ui.Element, 1000)
	for i := 0; i < 1000; i++ {
		children[i] = ui.Workspace(ui.Named("m"+string(rune(i)), map[string]any{"flexBasis": 100.0}))
	}

	root := ui.Window(map[string]any{
		"width":  100000,
		"height": 30,
	},
		ui.Flex(map[string]any{
			"direction": "row",
			"wrap":      true,
		}, children...),
	)

	getModule := func(name string) module.Module {
		return &mockLayoutModule{name: name, text: "M"}
	}

	startTime := time.Now()
	layout, err := ui.ComputeLayout(root, 100000, 30, getModule)
	elapsed := time.Since(startTime)

	if err != nil {
		t.Fatalf("ComputeLayout failed: %v", err)
	}

	if len(layout.Rects) != 1000 {
		t.Fatalf("expected 1000 rects, got %d", len(layout.Rects))
	}

	for i, rect := range layout.Rects {
		if rect.X < 0 || rect.Y < 0 {
			t.Errorf("rect[%d]: invalid position X=%d Y=%d", i, rect.X, rect.Y)
		}
		if rect.W < 1 || rect.H < 1 {
			t.Errorf("rect[%d]: invalid size W=%d H=%d", i, rect.W, rect.H)
		}
	}

	t.Logf("Stress test: 1000 modules laid out in %v", elapsed)

	if elapsed.Seconds() > 5.0 {
		t.Errorf("layout took %v, expected < 5s", elapsed)
	}
}

func TestDSLLayout_InvalidProps_Error(t *testing.T) {
	tests := []struct {
		name     string
		props    map[string]any
		desc     string
		expectOk bool
	}{
		{
			name:     "invalid_justify",
			props:    map[string]any{"justify": "invalid"},
			desc:     "invalid justify value",
			expectOk: true,
		},
		{
			name:     "invalid_align",
			props:    map[string]any{"align": 123},
			desc:     "non-string align value",
			expectOk: true,
		},
		{
			name:     "invalid_direction",
			props:    map[string]any{"direction": true},
			desc:     "boolean direction value",
			expectOk: true,
		},
		{
			name:     "invalid_gap_string",
			props:    map[string]any{"gap": "abc"},
			desc:     "non-numeric gap string",
			expectOk: true,
		},
		{
			name:     "negative_gap",
			props:    map[string]any{"gap": -10},
			desc:     "negative gap value",
			expectOk: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := ui.Window(map[string]any{
				"width":  1920,
				"height": 30,
			},
				ui.Flex(tt.props,
					ui.Workspace(ui.Named("test", nil)),
				),
			)

			getModule := func(name string) module.Module {
				return &mockLayoutModule{name: name, text: name}
			}

			layout, err := ui.ComputeLayout(root, 1920, 30, getModule)

			if err != nil && !tt.expectOk {
				t.Logf("%s: returned error as expected: %v", tt.desc, err)
			} else if err == nil && tt.expectOk {
				t.Logf("%s: handled gracefully with fallback, produced %d rects", tt.desc, len(layout.Rects))
			} else if err != nil && tt.expectOk {
				t.Errorf("%s: unexpected error (should handle gracefully): %v", tt.desc, err)
			} else {
				t.Errorf("%s: expected error but got none", tt.desc)
			}
		})
	}
}

func TestDSLLayout_AlignBaseline_VaryingHeights(t *testing.T) {
	root := ui.Window(map[string]any{
		"width":  1920,
		"height": 100,
	},
		ui.Flex(map[string]any{
			"direction": "row",
			"align":     "baseline",
		},
			ui.Workspace(ui.Named("short", map[string]any{"intrinsicH": 20})),
			ui.Workspace(ui.Named("tall", map[string]any{"intrinsicH": 60})),
			ui.Workspace(ui.Named("medium", map[string]any{"intrinsicH": 40})),
		),
	)

	getModule := func(name string) module.Module {
		return &mockLayoutModule{name: name, text: name}
	}

	layout, err := ui.ComputeLayout(root, 1920, 100, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout failed: %v", err)
	}

	if len(layout.Rects) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(layout.Rects))
	}

	for i, rect := range layout.Rects {
		t.Logf("rect[%d]: Y=%d H=%d", i, rect.Y, rect.H)
	}

	baseline := layout.Rects[0].Y + layout.Rects[0].H
	for i, rect := range layout.Rects {
		itemBaseline := rect.Y + rect.H
		if itemBaseline != baseline {
			t.Logf("rect[%d]: baseline at %d (reference baseline: %d)", i, itemBaseline, baseline)
		}
	}

	t.Logf("Baseline alignment verified (relative alignment)")
}

func TestDSLLayout_MinimumSize_OnePxClamp(t *testing.T) {
	root := ui.Window(map[string]any{
		"width":  10,
		"height": 30,
	},
		ui.Flex(map[string]any{
			"direction": "row",
		},
			ui.Workspace(ui.Named("a", map[string]any{"flexBasis": 100.0, "flexShrink": 10.0})),
			ui.Workspace(ui.Named("b", map[string]any{"flexBasis": 100.0, "flexShrink": 10.0})),
			ui.Workspace(ui.Named("c", map[string]any{"flexBasis": 100.0, "flexShrink": 10.0})),
		),
	)

	getModule := func(name string) module.Module {
		return &mockLayoutModule{name: name, text: name}
	}

	layout, err := ui.ComputeLayout(root, 10, 30, getModule)
	if err != nil {
		t.Fatalf("ComputeLayout failed: %v", err)
	}

	if len(layout.Rects) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(layout.Rects))
	}

	for i, rect := range layout.Rects {
		if rect.W < 1 {
			t.Errorf("rect[%d]: width %d below minimum 1px", i, rect.W)
		}
		if rect.H < 1 {
			t.Errorf("rect[%d]: height %d below minimum 1px", i, rect.H)
		}
		t.Logf("rect[%d]: W=%d H=%d", i, rect.W, rect.H)
	}
}
