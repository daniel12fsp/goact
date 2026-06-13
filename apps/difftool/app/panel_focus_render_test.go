package app

import (
	"context"
	"testing"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/ui"
)

func TestFocusedPaneStatusDrivesSinglePanelBorder(t *testing.T) {
	m, err := New(Config{LeftPath: "testdata/file_a.txt", RightPath: "testdata/file_b.txt"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	vp := flex.Rect{Width: 1280, Height: 720}
	tree, _ := ui.Convert(m.Render(vp), context.Background(), nil, nil)
	_, regions := layout.LayoutNode(&tree.Root, vp)

	hits := make([]core.HitResult, len(regions))
	pipeline := core.NewEventPipeline()
	for i, r := range regions {
		hits[i] = core.HitResult{Target: r.InstanceKey, Region: r}
		if hits[i].Target != "" && r.AutoFocus {
			pipeline.SetAutoFocusTarget(hits[i].Target, true)
		}
	}
	pipeline.UpdateTree(hits)
	pipeline.PropagateStatus(&tree.Root)

	left := findRenderNodeByKey(&tree.Root, diffPaneLeftKey)
	right := findRenderNodeByKey(&tree.Root, diffPaneRightKey)
	if left == nil || right == nil {
		t.Fatalf("pane render nodes missing: left=%v right=%v", left != nil, right != nil)
	}
	if left.FocusedStyle == "" || left.FocusVisibleStyle == "" {
		t.Fatal("left pane missing focus border styles")
	}
	if left.NodeStatus&render.StatusFocused == 0 {
		t.Fatal("left pane is not marked focused")
	}
	if right.NodeStatus&render.StatusFocused != 0 {
		t.Fatal("right pane should not be marked focused")
	}
	if right.NodeStatus&render.StatusFocusVisible != 0 {
		t.Fatal("right pane should not get focus-visible border while left is focused")
	}

	ops := layout.BuildDrawOps(layoutOnlyNodes(&tree.Root, vp))
	if !hasFocusedPaneBorderOp(ops, diffPaneLeftKey) {
		t.Fatal("focused left pane border op not found")
	}
	if hasFocusedPaneBorderOp(ops, diffPaneRightKey) {
		t.Fatal("unfocused right pane has focused border op")
	}

	pipeline.Process([]core.Event{{Type: core.EventKeyDown, Data: core.KeyEventData{Key: "Tab"}}}, render.InstanceKey("meld"))
	tree, _ = ui.Convert(m.Render(vp), context.Background(), nil, nil)
	pipeline.PropagateStatus(&tree.Root)
	right = findRenderNodeByKey(&tree.Root, diffPaneRightKey)
	if right == nil {
		t.Fatal("right pane render node missing after Tab")
	}
	left = findRenderNodeByKey(&tree.Root, diffPaneLeftKey)
	if left == nil {
		t.Fatal("left pane render node missing after Tab")
	}
	if left.NodeStatus&render.StatusFocused != 0 {
		t.Fatal("left pane kept focused status after Tab moved focus away")
	}
	if left.NodeStatus&render.StatusFocusVisible != 0 {
		t.Fatal("left pane kept focus-visible status after Tab moved focus away")
	}
	if right.NodeStatus&render.StatusFocusVisible == 0 {
		t.Fatal("Tab did not mark right pane focus-visible for border rendering")
	}
	ops = layout.BuildDrawOps(layoutOnlyNodes(&tree.Root, vp))
	if hasFocusedPaneBorderOp(ops, diffPaneLeftKey) {
		t.Fatal("left pane kept focused border op after Tab moved focus away")
	}
	if !hasFocusedPaneBorderOp(ops, diffPaneRightKey) {
		t.Fatal("focused right pane border op not found after Tab")
	}
}

func findRenderNodeByKey(n *render.RenderNode, key string) *render.RenderNode {
	if n == nil {
		return nil
	}
	if string(n.InstanceKey) == key {
		return n
	}
	for i := range n.Children {
		if found := findRenderNodeByKey(&n.Children[i], key); found != nil {
			return found
		}
	}
	return nil
}

func layoutOnlyNodes(root *render.RenderNode, vp flex.Rect) []layout.PositionedNode {
	nodes, _ := layout.LayoutNode(root, vp)
	return nodes
}

func hasFocusedPaneBorderOp(ops []layout.DrawOp, key string) bool {
	for _, op := range ops {
		if op.Kind != layout.DrawOpBorder || string(op.InstanceKey) != key {
			continue
		}
		if op.NodeStatus&render.StatusFocused != 0 {
			return true
		}
	}
	return false
}
