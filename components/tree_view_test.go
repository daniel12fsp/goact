package components

import (
	"fmt"
	"testing"

	"toolkit/flex"
	"toolkit/ui"
)

func TestTreeViewRenderScrolledWindowStartsAtOffset(t *testing.T) {
	cfg := TreeViewConfig[string]{
		Viewport:  flex.Rect{Width: 0, Height: 72},
		RowHeight: 24,
		RenderFn:  renderStringTreeNode,
	}
	_, state := TreeView(cfg)
	state.SetData(makeStringTreeNodes(8))
	state.SetScrollOffset(3)

	cfg.State = state
	node, _ := TreeView(cfg)

	texts := collectTreeViewText(node)
	if len(texts) < 3 {
		t.Fatalf("expected at least 3 rendered rows, got %d (%v)", len(texts), texts)
	}
	if texts[0] != "item-03" {
		t.Fatalf("first rendered row = %q, want item-03; texts=%v", texts[0], texts)
	}
}

func TestTreeViewScrollBy(t *testing.T) {
	cfg := TreeViewConfig[string]{
		Viewport:  flex.Rect{Width: 0, Height: 72},
		RowHeight: 24,
		RenderFn:  renderStringTreeNode,
	}
	_, state := TreeView(cfg)
	state.SetData(makeStringTreeNodes(8))

	state.ScrollBy(1)
	if got := state.ScrollOffset(); got != 1 {
		t.Fatalf("scroll down offset = %d, want 1", got)
	}

	state.ScrollBy(-1)
	if got := state.ScrollOffset(); got != 0 {
		t.Fatalf("scroll up offset = %d, want 0", got)
	}
}

func TestTreeViewRenderShowsScrollbarOnOverflow(t *testing.T) {
	cfg := TreeViewConfig[string]{
		Viewport:  flex.Rect{Width: 0, Height: 72},
		RowHeight: 24,
		RenderFn:  renderStringTreeNode,
	}
	_, state := TreeView(cfg)
	state.SetData(makeStringTreeNodes(8))

	cfg.State = state
	node, _ := TreeView(cfg)

	if node.Kind != ui.KindRow {
		t.Fatalf("overflow tree root kind = %v, want row containing content + scrollbar", node.Kind)
	}
	if !hasInstanceKey(node, "tree-view:scrollbar:thumb") {
		t.Fatal("expected visible scrollbar thumb when tree overflows")
	}
}

func renderStringTreeNode(node TreeNode[string], _ int, _, _ bool) *ui.Node {
	return ui.Row([]ui.Option{ui.ItemHeight(24)},
		ui.Text(node.Data),
	)
}

func makeStringTreeNodes(n int) []*TreeNode[string] {
	nodes := make([]*TreeNode[string], 0, n)
	for i := range n {
		name := fmt.Sprintf("item-%02d", i)
		nodes = append(nodes, &TreeNode[string]{ID: name, Data: name, Children: []*TreeNode[string]{}})
	}
	return nodes
}

func collectTreeViewText(node *ui.Node) []string {
	if node == nil {
		return nil
	}
	var out []string
	if node.Kind == ui.KindText {
		if tp, ok := node.Props.(*ui.TextProps); ok {
			out = append(out, tp.Content)
		}
	}
	for _, child := range node.Children {
		cn, ok := child.(*ui.Node)
		if !ok {
			continue
		}
		out = append(out, collectTreeViewText(cn)...)
	}
	return out
}

func hasInstanceKey(node *ui.Node, key ui.InstanceKey) bool {
	if node == nil {
		return false
	}
	if node.InstanceKey == key {
		return true
	}
	for _, child := range node.Children {
		cn, ok := child.(*ui.Node)
		if ok && hasInstanceKey(cn, key) {
			return true
		}
	}
	return false
}
