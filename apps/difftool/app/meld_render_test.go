package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/render"
	"toolkit/ui"
)

// countRenderNodes counts text-bearing RenderNodes in the converted render tree.
func countRenderNodes(rn *render.RenderNode) int {
	if rn == nil {
		return 0
	}
	count := 0
	for i := range rn.Children {
		count += countRenderNodes(&rn.Children[i])
	}
	if rn.Text != "" {
		count++
	}
	return count
}

// findRenderText recursively searches a render tree for a node whose Text contains substr.
func findRenderText(rn *render.RenderNode, substr string) bool {
	if rn == nil {
		return false
	}
	if containsStr(rn.Text, substr) {
		return true
	}
	for i := range rn.Children {
		if findRenderText(&rn.Children[i], substr) {
			return true
		}
	}
	return false
}

func containsStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// findTextContent recursively searches a ui.Node tree for a text node containing substr.
func findTextContent(n *ui.Node, substr string) bool {
	if n == nil {
		return false
	}
	for _, child := range n.Children {
		cn, ok := child.(*ui.Node)
		if !ok {
			continue
		}
		if cn.Kind == ui.KindText {
			if tp, ok := cn.Props.(*ui.TextProps); ok {
				if containsStr(tp.Content, substr) {
					return true
				}
			}
		}
		if findTextContent(cn, substr) {
			return true
		}
	}
	return false
}

// TestMeldRenderThroughConvert verifies that the full rendering pipeline
// (Render → Convert) produces visible tree items after an expand.
func TestMeldRenderThroughConvert(t *testing.T) {
	tmpDir := t.TempDir()
	for i := range 10 {
		os.WriteFile(filepath.Join(tmpDir, "file_"+string(rune('a'+i))), []byte("x"), 0o644)
	}

	m := NewMeld(tmpDir, 600)
	fp := m.Picker()

	// Mount the tree (framework does this via ui.Convert).
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	fp.Tree().Mount(ctx)
	defer fp.Tree().Unmount()

	vp := flex.Rect{Width: 960, Height: 600}

	// Before expand: convert and count rendered nodes.
	node := m.Render(vp)
	beforeTree, _ := ui.Convert(node, ctx, nil)
	beforeCount := countRenderNodes(&beforeTree.Root)
	t.Logf("render nodes before expand: %d", beforeCount)
	if beforeCount < 2 {
		t.Fatalf("expected at least 2 render nodes (status bar + root), got %d", beforeCount)
	}

	// Expand.
	fp.Tree().HandleEvent(core.Event{
		Type: core.EventClick,
		Data: "expand:" + tmpDir,
	})
	time.Sleep(100 * time.Millisecond)

	// Verify children are loaded.
	if fp.Tree().Data()[0].Children == nil {
		t.Fatal("children not loaded after expand")
	}
	if len(fp.Tree().Data()[0].Children) != 10 {
		t.Fatalf("expected 10 children, got %d", len(fp.Tree().Data()[0].Children))
	}

	// Verify expanded state.
	if !fp.Tree().IsExpanded(tmpDir) {
		t.Fatal("root should be expanded after expand event")
	}

	// Verify total lines in tree.
	totalLines := fp.Tree().TotalLines()
	t.Logf("total lines in tree: %d", totalLines)
	if totalLines < 11 {
		t.Fatalf("expected at least 11 lines (root + 10 children), got %d", totalLines)
	}

	// Render again after expand — convert and count.
	node2 := m.Render(vp)
	afterTree, _ := ui.Convert(node2, ctx, nil)
	afterCount := countRenderNodes(&afterTree.Root)
	t.Logf("render nodes after expand: %d", afterCount)

	// Should have more render nodes now (children are rendered).
	if afterCount < beforeCount+5 {
		t.Fatalf("expected significantly more render nodes after expand (got %d vs %d)",
			afterCount, beforeCount)
	}

	// Verify specific file names appear in the converted render tree.
	for i := range 5 {
		name := "file_" + string(rune('a'+i))
		if !findRenderText(&afterTree.Root, name) {
			t.Errorf("file %q not found in converted render tree after expand", name)
		}
	}
}

// TestMeldStatusBarShowsSelection verifies that selecting files updates
// the status bar text.
func TestMeldStatusBarShowsSelection(t *testing.T) {
	m := NewMeld("/", 600)
	vp := flex.Rect{Width: 960, Height: 600}

	// Before selection.
	node := m.Render(vp)
	if !findTextContent(node, "Select left file") {
		t.Error("status bar should show 'Select left file'")
	}

	// Set left path.
	m.LeftPath().Set("/tmp/a.txt")
	node = m.Render(vp)
	if !findTextContent(node, "/tmp/a.txt") {
		t.Error("status bar should show left path")
	}
	if !findTextContent(node, "Select right file") {
		t.Error("status bar should prompt for right file after left is set")
	}

	// Set right path.
	m.RightPath().Set("/tmp/b.txt")
	node = m.Render(vp)
	if !findTextContent(node, "Right:") {
		t.Error("status bar should show 'Right:' when both files set")
	}
}

// TestMeldDiffViewRendersHeader verifies the diff view renders file names
// in the header bar.
func TestMeldDiffViewRendersHeader(t *testing.T) {
	m := NewMeld("/", 600)

	// Set up files and switch to diff.
	m.LeftPath().Set("/tmp/a.txt")
	m.RightPath().Set("/tmp/b.txt")
	m.View().Set(MeldViewDiff)

	vp := flex.Rect{Width: 960, Height: 600}
	node := m.Render(vp)

	if !findTextContent(node, "/tmp/a.txt") {
		t.Error("diff header should show left file name")
	}
	if !findTextContent(node, "/tmp/b.txt") {
		t.Error("diff header should show right file name")
	}
	if !findTextContent(node, "vs") {
		t.Error("diff header should show 'vs'")
	}
}
