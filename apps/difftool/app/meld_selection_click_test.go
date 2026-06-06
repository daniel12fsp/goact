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
// 2. Simulate a click on a file row
// 3. Verify selection changed
// 4. Re-render + Re-convert
// 5. Verify the selected file is present in the new tree
func TestMeldClickSelectAndRerender(t *testing.T) {
	tmpDir := t.TempDir()
	for i := range 5 {
		os.WriteFile(filepath.Join(tmpDir, fmt.Sprintf("test_%d.txt", i)), []byte("x"), 0o644)
	}

	m := NewMeld(tmpDir, 600)
	fp := m.LeftPicker()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	fp.Tree().Mount(ctx)
	defer fp.Tree().Unmount()

	vp := flex.Rect{Width: 960, Height: 600}

	// Expand root to load children.
	fp.Tree().Expand(tmpDir)
	time.Sleep(100 * time.Millisecond)

	children := fp.Tree().Data()[0].Children
	if len(children) < 5 {
		t.Fatalf("expected at least 5 children, got %d", len(children))
	}

	targetID := children[0].ID
	targetName := children[0].Data.Name

	if fp.SelectedID() != tmpDir {
		t.Fatalf("expected root selection initially, got %q", fp.SelectedID())
	}

	// Render and Convert.
	node := m.Render(vp)
	converted, mounted := ui.Convert(node, ctx, nil)
	_ = mounted

	var clickActions []string
	collectHandlerActions(&converted.Root, &clickActions)
	t.Logf("found %d click handler actions", len(clickActions))

	targetNode := findRenderNodeByText(&converted.Root, targetName)
	if targetNode == nil {
		t.Fatalf("could not find render node for %q in converted tree", targetName)
	}

	// Simulate click: select the target node in TreeView.
	fp.Tree().HandleEvent(core.Event{
		Type: core.EventClick,
		Data: "select:" + targetID,
	})

	if fp.SelectedID() != targetID {
		t.Fatalf("selection not set: expected %q, got %q", targetID, fp.SelectedID())
	}

	path := fp.SelectedPath()
	if path != targetID {
		t.Fatalf("selected path mismatch: expected %q, got %q", targetID, path)
	}

	// Re-render.
	fp.MarkDirty()
	node2 := m.Render(vp)
	converted2, _ := ui.Convert(node2, ctx, nil)

	targetNode2 := findRenderNodeByText(&converted2.Root, targetName)
	if targetNode2 == nil {
		t.Fatal("selected file disappeared from re-rendered tree after selection")
	}
}

// TestMeldClickHandlerResolution verifies that clicking a directory row
// fires the handler correctly.
func TestMeldClickHandlerResolution(t *testing.T) {
	tmpDir := t.TempDir()
	os.WriteFile(filepath.Join(tmpDir, "hello.txt"), []byte("x"), 0o644)

	m := NewMeld(tmpDir, 600)
	fp := m.RightPicker() // Test right pane too.

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	fp.Tree().Mount(ctx)
	defer fp.Tree().Unmount()

	vp := flex.Rect{Width: 960, Height: 600}

	node := m.Render(vp)
	converted, _ := ui.Convert(node, ctx, nil)

	var clickActions []string
	collectHandlerActions(&converted.Root, &clickActions)

	before := fp.Tree().TotalLines()
	// Expand via tree method directly (simulating OnClick closure).
	fp.Tree().Expand(tmpDir)
	time.Sleep(100 * time.Millisecond)

	after := fp.Tree().TotalLines()
	if after <= before {
		t.Fatalf("expand did not increase total lines: %d -> %d", before, after)
	}
}

// TestMeldEnterOnFileCommitsSelection verifies that Enter on a file
// (when pathSignal is empty) sets the signal to that file's path.
func TestMeldEnterOnFileCommitsSelection(t *testing.T) {
	tmpDir := t.TempDir()
	os.WriteFile(filepath.Join(tmpDir, "target.txt"), []byte("hello"), 0o644)

	m := NewMeld(tmpDir, 600)
	fp := m.LeftPicker()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	fp.Tree().Mount(ctx)
	defer fp.Tree().Unmount()

	// Expand root and navigate to the file.
	fp.Tree().Expand(tmpDir)
	time.Sleep(50 * time.Millisecond)
	fp.ScrollBy(1) // Move to file.

	if m.LeftPath().Get() != "" {
		t.Fatal("left path should be empty initially")
	}

	// Enter on the file should commit it via FilePicker (which calls onKey,
	// and since only one path is set, onKey returns false → FilePicker handles it).
	fp.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "Enter"},
	})

	if m.LeftPath().Get() == "" {
		t.Fatal("expected left path to be set after Enter on file")
	}
}
