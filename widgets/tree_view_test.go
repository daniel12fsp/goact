package widgets

import (
	"fmt"
	"testing"

	"toolkit/core"
	"toolkit/ui"
)

func TestTreeViewRenderScrolledWindowStartsAtOffset(t *testing.T) {
	tv := NewTreeView[string](72, renderStringTreeNode, nil)
	tv.SetData(makeStringTreeNodes(8))
	tv.SetScrollOffset(3)

	node := tv.Render(nil)
	texts := collectTreeViewText(node)
	if len(texts) < 3 {
		t.Fatalf("expected at least 3 rendered rows, got %d (%v)", len(texts), texts)
	}
	if texts[0] != "item-03" {
		t.Fatalf("first rendered row = %q, want item-03; texts=%v", texts[0], texts)
	}
}

func TestTreeViewScrollHandlesRawPointerScrollEvents(t *testing.T) {
	tv := NewTreeView[string](72, renderStringTreeNode, nil)
	tv.SetData(makeStringTreeNodes(8))

	tv.HandleEvent(core.Event{
		Type: core.EventScroll,
		Data: core.PointerEventData{Button: 5},
	})
	if got := tv.GetScrollOffset(); got != 1 {
		t.Fatalf("scroll down offset = %d, want 1", got)
	}

	tv.HandleEvent(core.Event{
		Type: core.EventScroll,
		Data: core.PointerEventData{Button: 4},
	})
	if got := tv.GetScrollOffset(); got != 0 {
		t.Fatalf("scroll up offset = %d, want 0", got)
	}
}

func TestTreeViewRenderShowsScrollbarOnOverflow(t *testing.T) {
	tv := NewTreeView[string](72, renderStringTreeNode, nil)
	tv.SetData(makeStringTreeNodes(8))

	node := tv.Render(nil)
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
