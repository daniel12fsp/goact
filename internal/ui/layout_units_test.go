package ui

import (
	"testing"

	module "my_bar/internal/bar/components"
)

func TestComputeTopLevelLayoutUnits(t *testing.T) {
	root := BarUI()
	trees := []*module.RenderTree{
		{Root: &module.Node{Type: module.NodeText, Text: "workspace"}},
		{Root: &module.Node{Type: module.NodeText, Text: "Click Me"}},
		{Root: &module.Node{Type: module.NodeText, Text: "group"}},
	}

	units := ComputeTopLevelLayoutUnits(root, trees, 1200, 30, func(n *module.Node) int {
		if n == nil {
			return 0
		}
		if n.Type == module.NodeText {
			return len(n.Text) * 8
		}
		return 50
	})

	if len(units) != 3 {
		t.Fatalf("expected 3 units, got %d", len(units))
	}

	if units[2].XOffset <= units[1].XOffset {
		t.Fatalf("expected right group after button, got x2=%d x1=%d", units[2].XOffset, units[1].XOffset)
	}
}
