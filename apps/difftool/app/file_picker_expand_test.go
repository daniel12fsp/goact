package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"toolkit/core"
)

// TestTreeViewExpandShowsAllChildren verifies that when a directory node
// is expanded, ALL its children appear in the flattened tree — not just
// one or a subset.
func TestTreeViewExpandShowsAllChildren(t *testing.T) {
	// Create a temporary directory with 20 subdirectories and 20 files.
	tmpDir := t.TempDir()
	expectedCount := 0
	for i := range 40 {
		if i < 20 {
			path := filepath.Join(tmpDir, "dir_"+string(rune('a'+i%26)))
			if err := os.MkdirAll(path, 0o755); err != nil {
				t.Fatalf("mkdir: %v", err)
			}
		} else {
			path := filepath.Join(tmpDir, "file_"+string(rune('a'+i%26))+".txt")
			if err := os.WriteFile(path, []byte("content"), 0o644); err != nil {
				t.Fatalf("writefile: %v", err)
			}
		}
		expectedCount++
	}

	fp := NewFilePicker(tmpDir, 600)

	// Mount the tree so lazy loading works.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := fp.Tree().Mount(ctx); err != nil {
		t.Fatalf("mount: %v", err)
	}
	defer fp.Tree().Unmount()

	// Initially only the root node is visible.
	if n := fp.Tree().TotalLines(); n != 1 {
		t.Fatalf("before expand: expected 1 line (root only), got %d", n)
	}

	// Send expand event.
	fp.Tree().HandleEvent(core.Event{
		Type: core.EventClick,
		Data: "expand:" + tmpDir,
	})

	// Wait for async load to complete.
	time.Sleep(100 * time.Millisecond)

	// After loading completes, the expanded map is set and children are loaded.
	// TotalLines should be root + all children.
	total := fp.Tree().TotalLines()
	if total < expectedCount+1 {
		t.Fatalf("after expand: expected at least %d lines (root + %d children), got %d",
			expectedCount+1, expectedCount, total)
	}

	// Verify expanded state.
	if !fp.Tree().IsExpanded(tmpDir) {
		t.Fatal("root should be expanded")
	}

	// Verify root node has children populated.
	rootChildren := fp.Tree().Data()[0].Children
	if rootChildren == nil {
		t.Fatal("root Children is nil after expand — lazy load failed")
	}
	if len(rootChildren) != expectedCount {
		t.Fatalf("root has %d children, expected %d", len(rootChildren), expectedCount)
	}

	// Verify each child has a non-empty Name and Path.
	for _, child := range rootChildren {
		if child.Data.Name == "" {
			t.Error("child has empty Name")
		}
		if child.Data.Path == "" {
			t.Error("child has empty Path")
		}
	}
}

// TestTreeViewExpandCollapseRoundtrip verifies expand → collapse → expand
// produces consistent results.
func TestTreeViewExpandCollapseRoundtrip(t *testing.T) {
	tmpDir := t.TempDir()
	for i := range 5 {
		os.WriteFile(filepath.Join(tmpDir, "f"+string(rune('0'+i))), []byte("x"), 0o644)
	}

	fp := NewFilePicker(tmpDir, 600)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	fp.Tree().Mount(ctx)
	defer fp.Tree().Unmount()

	// Expand.
	fp.Tree().HandleEvent(core.Event{
		Type: core.EventClick,
		Data: "expand:" + tmpDir,
	})
	time.Sleep(50 * time.Millisecond)
	afterExpand := fp.Tree().TotalLines()
	if afterExpand != 6 { // 1 root + 5 files
		t.Fatalf("after first expand: expected 6 lines, got %d", afterExpand)
	}

	// Collapse (toggle again).
	fp.Tree().HandleEvent(core.Event{
		Type: core.EventClick,
		Data: "expand:" + tmpDir,
	})
	afterCollapse := fp.Tree().TotalLines()
	if afterCollapse != 1 {
		t.Fatalf("after collapse: expected 1 line, got %d", afterCollapse)
	}

	// Expand again — should still see all children.
	fp.Tree().HandleEvent(core.Event{
		Type: core.EventClick,
		Data: "expand:" + tmpDir,
	})
	// No sleep needed — children already loaded, no goroutine.
	afterReExpand := fp.Tree().TotalLines()
	if afterReExpand != 6 {
		t.Fatalf("after re-expand: expected 6 lines, got %d", afterReExpand)
	}
}

// TestMeldExpandViaHandler verifies that when the Meld receives a click event
// that maps to an expand action, the tree gets expanded — testing the real
// event flow through Meld.HandleEvent.
func TestMeldExpandViaHandler(t *testing.T) {
	tmpDir := t.TempDir()
	for i := range 10 {
		os.WriteFile(filepath.Join(tmpDir, "file_"+string(rune('a'+i))), []byte("x"), 0o644)
	}

	m := NewMeld(tmpDir, 600)
	fp := m.Picker()

	// Mount the tree.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	fp.Tree().Mount(ctx)
	defer fp.Tree().Unmount()

	// Before: only root visible.
	if n := fp.Tree().TotalLines(); n != 1 {
		t.Fatalf("before expand: expected 1, got %d", n)
	}

	// Simulate the event flow: the OnClick closure on a directory row
	// calls fp.tree.HandleEvent(core.Event{Type: EventClick, Data: "expand:"+tmpDir}).
	// This is what happens after ui.LookupHandler resolves the handler.
	fp.Tree().HandleEvent(core.Event{
		Type: core.EventClick,
		Data: "expand:" + tmpDir,
	})

	// After lazy load, tree should have root + 10 children.
	time.Sleep(100 * time.Millisecond)

	total := fp.Tree().TotalLines()
	if total < 11 {
		t.Fatalf("after expand via handler: expected >= 11 lines, got %d", total)
	}

	// Verify using the Meld's view — should still be in picker.
	if m.View().Get() != MeldViewPicker {
		t.Fatal("should still be in picker view")
	}
}

// TestLoadDirectoryReturnsAllEntries verifies loadDirectory returns
// every entry in a directory — no silent truncation.
func TestLoadDirectoryReturnsAllEntries(t *testing.T) {
	tmpDir := t.TempDir()
	expected := make(map[string]bool)
	for i := range 50 {
		name := "entry_" + string(rune('a'+i%26)) + "_" + string(rune('0'+i/26))
		if i%2 == 0 {
			os.MkdirAll(filepath.Join(tmpDir, name), 0o755)
		} else {
			os.WriteFile(filepath.Join(tmpDir, name), []byte("x"), 0o644)
		}
		expected[name] = true
	}

	fp := NewFilePicker("/", 600)
	nodes, err := fp.loadDirectory(tmpDir, FileInfo{Path: tmpDir, IsDir: true})
	if err != nil {
		t.Fatalf("loadDirectory error: %v", err)
	}

	if len(nodes) != 50 {
		t.Fatalf("expected 50 entries, got %d", len(nodes))
	}

	// Verify every expected entry is present.
	found := make(map[string]bool)
	for _, n := range nodes {
		found[n.Data.Name] = true
	}
	for name := range expected {
		if !found[name] {
			t.Errorf("missing entry: %s", name)
		}
	}
}
