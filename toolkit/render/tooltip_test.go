package render

import (
	"testing"
	"toolkit/ui/components"
)

func TestCanvasPreservesTooltipRegions(t *testing.T) {
	r := newTestRenderer()
	node := &components.RenderNode{Type: components.RenderNodeContainer, Tooltip: "RAM: 4 / 8 GiB", Children: []*components.RenderNode{{Type: components.RenderNodeText, Text: "50%"}}}
	_, regions, err := r.Image([]*components.RenderTree{{Root: node}}, 200, 32, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, region := range regions {
		if region.Tooltip == node.Tooltip {
			if region.Interactive {
				t.Fatal("tooltip should not make metric clickable")
			}
			return
		}
	}
	t.Fatal("tooltip was dropped from rendered hover regions")
}
