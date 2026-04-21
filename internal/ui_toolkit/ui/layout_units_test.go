package ui

import (
	"testing"

	uicomponent "my_bar/internal/ui_toolkit/ui/components"
)

func TestComputeTopLevelLayoutUnits(t *testing.T) {
	root := BarUI()
	trees := []*uicomponent.RenderTree{
		{Root: &uicomponent.RenderNode{Type: uicomponent.RenderNodeText, Text: "workspace"}},
		{Root: &uicomponent.RenderNode{Type: uicomponent.RenderNodeText, Text: "Click Me"}},
		{Root: &uicomponent.RenderNode{Type: uicomponent.RenderNodeText, Text: "group"}},
	}

	units := ComputeTopLevelLayoutUnits(root, trees, 1200, 30, func(n *uicomponent.RenderNode) int {
		if n == nil {
			return 0
		}
		if n.Type == uicomponent.RenderNodeText {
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
