package components

import "testing"

func TestWithTooltip(t *testing.T) {
	if WithTooltip(nil, "tip") != nil {
		t.Fatal("nil tree changed")
	}
	empty := &RenderTree{}
	if WithTooltip(empty, "tip") != empty {
		t.Fatal("empty tree changed")
	}
	root := &RenderNode{Type: RenderNodeText, Text: "50%", Interactive: true}
	tree := &RenderTree{Root: root}
	if WithTooltip(tree, "4 / 8 GiB") != tree || root.Tooltip != "4 / 8 GiB" || root.Text != "50%" || !root.Interactive {
		t.Fatal("tooltip must preserve layout and interaction")
	}
}
