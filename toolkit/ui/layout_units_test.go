package ui

import (
	"testing"

	uicomponent "toolkit/ui/components"
)

func TestComputeTopLevelLayoutUnits(t *testing.T) {
	root := BarUI()
	trees := []*uicomponent.RenderTree{
		{Root: &uicomponent.RenderNode{Type: uicomponent.RenderNodeText, Text: "workspace"}},
		{Root: &uicomponent.RenderNode{Type: uicomponent.RenderNodeText, Text: "Click Me"}},
		{Root: &uicomponent.RenderNode{Type: uicomponent.RenderNodeText, Text: "group"}},
	}

	units := ComputeTopLevelLayoutUnits(root, trees, 1200, 30, func(n *uicomponent.RenderNode) (int, int) {
		if n == nil {
			return 0, 0
		}
		if n.Type == uicomponent.RenderNodeText {
			return len(n.Text) * 8, 16
		}
		return 50, 20
	})

	if len(units) != 3 {
		t.Fatalf("expected 3 units, got %d", len(units))
	}

	if units[2].XOffset <= units[1].XOffset {
		t.Fatalf("expected right group after button, got x2=%d x1=%d", units[2].XOffset, units[1].XOffset)
	}
}
