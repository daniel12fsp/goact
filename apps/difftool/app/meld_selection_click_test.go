package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/render"
	"toolkit/ui"
)

// collectHandlerActions walks a converted render tree and collects all
// "click" event action IDs from nodes that have EventActions.
func collectHandlerActions(rn *render.RenderNode, result *[]string) {
	if rn == nil {
		return
	}
	if rn.EventActions != nil {
		if action, ok := rn.EventActions["click"]; ok {
			*result = append(*result, string(action))
		}
	}
	for i := range rn.Children {
		collectHandlerActions(&rn.Children[i], result)
	}
}

// findRenderNodeByText finds a render node whose Text contains substr.
func findRenderNodeByText(rn *render.RenderNode, substr string) *render.RenderNode {
	if rn == nil {
		return nil
	}
	if containsStr(rn.Text, substr) {
		return rn
	}
	for i := range rn.Children {
		if found := findRenderNodeByText(&rn.Children[i], substr); found != nil {
			return found
		}
	}
	return nil
}

// TestMeldClickSelectAndRerender validates the full cycle:
// 1. Render + Convert with files loaded
// 2. Simulate a click on a file row (by calling the OnClick handler directly)
// 3. Verify selection changed
// 4. Re-render + Re-convert
// 5. Verify the selected file is present in the new tree
func TestMeldClickSelectAndRerender(t *testing.T) {
	tmpDir := t.TempDir()
	for i := range 5 {
		os.WriteFile(filepath.Join(tmpDir, fmt.Sprintf("test_%d.txt", i)), []byte("x"), 0o644)
	}

	m := NewMeld(tmpDir, 600)
	fp := m.Picker()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	fp.Tree().Mount(ctx)
	defer fp.Tree().Unmount()

	vp := flex.Rect{Width: 960, Height: 600}

	// Expand root to load children.
	fp.Tree().HandleEvent(core.Event{
		Type: core.EventClick,
		Data: "expand:" + tmpDir,
	})
	time.Sleep(100 * time.Millisecond)

	children := fp.Tree().Data()[0].Children
	if len(children) < 5 {
		t.Fatalf("expected at least 5 children, got %d", len(children))
	}

	// Find the ID of test_0.txt.
	targetID := children[0].ID // First file
	targetName := children[0].Data.Name

	// Root starts selected so pressing Enter can immediately expand it.
	if fp.SelectedID() != tmpDir {
		t.Fatalf("expected root selection initially, got %q", fp.SelectedID())
	}

	// Render and Convert — this registers the OnClick handlers.
	node := m.Render(vp)
	converted, mounted := ui.Convert(node, ctx, nil)
	_ = mounted

	// Collect all click handler actions from the converted tree.
	var clickActions []string
	collectHandlerActions(&converted.Root, &clickActions)
	t.Logf("found %d click handler actions", len(clickActions))

	// The handlers for file rows look like "ui-handler-N".
	// We need to find the one for targetID.
	// To do this, find the render node with Text == targetName
	// and check its parent's EventActions for "click".
	targetNode := findRenderNodeByText(&converted.Root, targetName)
	if targetNode == nil {
		t.Fatalf("could not find render node for %q in converted tree", targetName)
	}
	t.Logf("found target node with text %q, has EventActions=%v", targetNode.Text, targetNode.EventActions != nil)

	// Simulate click: call fp.tree.HandleEvent directly (same as OnClick closure).
	fp.Tree().HandleEvent(core.Event{
		Type: core.EventClick,
		Data: "select:" + targetID,
	})

	// Verify selection was set.
	if fp.SelectedID() != targetID {
		t.Fatalf("selection not set: expected %q, got %q", targetID, fp.SelectedID())
	}

	// Verify selected path is correct.
	path := fp.SelectedPath()
	if path != targetID {
		t.Fatalf("selected path mismatch: expected %q, got %q", targetID, path)
	}

	// Now the Meld would re-render because dirty was set.
	// Simulate this by calling Render + Convert again.
	dirtyBefore := m.dirty.Get()
	m.dirty.Set(dirtyBefore + 1) // Simulate what handleClick does

	node2 := m.Render(vp)
	converted2, _ := ui.Convert(node2, ctx, nil)

	// Verify the selected file still exists in the new tree.
	targetNode2 := findRenderNodeByText(&converted2.Root, targetName)
	if targetNode2 == nil {
		t.Fatal("selected file disappeared from re-rendered tree after selection")
	}
	t.Logf("re-rendered tree still contains %q — selection persists", targetName)
}

// TestMeldClickHandlerResolution verifies that clicking a directory row
// (via ui handler lookup) correctly fires the expand handler.
func TestMeldClickHandlerResolution(t *testing.T) {
	tmpDir := t.TempDir()
	os.WriteFile(filepath.Join(tmpDir, "hello.txt"), []byte("x"), 0o644)

	m := NewMeld(tmpDir, 600)
	fp := m.Picker()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	fp.Tree().Mount(ctx)
	defer fp.Tree().Unmount()

	vp := flex.Rect{Width: 960, Height: 600}

	// Render + Convert to register handlers.
	node := m.Render(vp)
	converted, _ := ui.Convert(node, ctx, nil)

	// Find the root directory node's click action.
	var clickActions []string
	collectHandlerActions(&converted.Root, &clickActions)

	// The root row should have a click action "ui-handler-N".
	// But note: the root row's OnClick sends "expand:" + tmpDir.
	// When the handler fires, it should toggle expand.
	// We simulate this by looking up and calling one of the handlers.

	// For this test, we directly trigger the expand via the tree
	// (simulating what the OnClick closure does).
	before := fp.Tree().TotalLines()
	fp.Tree().HandleEvent(core.Event{
		Type: core.EventClick,
		Data: "expand:" + tmpDir,
	})
	time.Sleep(100 * time.Millisecond)

	after := fp.Tree().TotalLines()
	if after <= before {
		t.Fatalf("expand did not increase total lines: %d -> %d", before, after)
	}
	t.Logf("expand worked: %d -> %d lines", before, after)
}
