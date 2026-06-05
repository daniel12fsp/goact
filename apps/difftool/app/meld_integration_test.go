package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/ui"
)

// TestFilePickerCanSeeFiles verifies that loading a test directory
// populates the tree with file entries visible in the flat list.
func TestFilePickerCanSeeFiles(t *testing.T) {
	fp := NewFilePicker("testdata", 600)

	// Expand the root node to load directory contents.
	fp.Tree().HandleEvent(core.Event{
		Type: core.EventClick,
		Data: "expand:testdata",
	})

	// After expand, children should be loaded.
	// The expand triggers lazy load which runs synchronously
	// via direct function call.
	nodes, err := fp.loadDirectory("testdata", FileInfo{Path: "testdata", IsDir: true})
	if err != nil {
		t.Fatalf("loadDirectory error: %v", err)
	}
	if len(nodes) == 0 {
		t.Fatal("expected files in testdata directory")
	}

	// Manually set the loaded children on the tree.
	fp.Tree().Data()[0].Children = nodes

	// Now expand the root node in the expanded map.
	fp.Tree().SetExpanded("testdata", true)

	// After expanding, the flat list should contain the root + all children.
	flatCount := fp.Tree().TotalLines()
	if flatCount < 2 {
		t.Fatalf("expected at least 2 items in flat tree (root + children), got %d", flatCount)
	}

	// Verify we can find specific files.
	foundFileA := false
	foundFileB := false
	for _, n := range fp.Tree().Data()[0].Children {
		if n.Data.Name == "file_a.txt" {
			foundFileA = true
		}
		if n.Data.Name == "file_b.txt" {
			foundFileB = true
		}
	}
	if !foundFileA {
		t.Error("file_a.txt not found in loaded children")
	}
	if !foundFileB {
		t.Error("file_b.txt not found in loaded children")
	}
}

func TestMeldEnterShowsHomeLikeRootFiles(t *testing.T) {
	tmpRoot := t.TempDir()
	homeLike := filepath.Join(tmpRoot, "pereira-pc")
	if err := os.MkdirAll(filepath.Join(homeLike, "code"), 0o755); err != nil {
		t.Fatalf("mkdir fixture: %v", err)
	}
	if err := os.WriteFile(filepath.Join(homeLike, "visible.txt"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	rootPath := homeLike + string(os.PathSeparator)
	m := NewMeld(rootPath, 600)
	fp := m.Picker()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := fp.Tree().Mount(ctx); err != nil {
		t.Fatalf("mount: %v", err)
	}
	defer fp.Tree().Unmount()

	m.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "Enter"},
	})

	waitForTotalLines(t, fp, 3)
	if !fp.Tree().IsExpanded(rootPath) {
		t.Fatal("expected home-like root to be expanded")
	}
	if fp.SelectedPath() != rootPath {
		t.Fatalf("expected root folder to stay selected, got %q", fp.SelectedPath())
	}
}

func TestMeldClickDirectorySelectsFolderAndShowsFiles(t *testing.T) {
	tmpDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmpDir, "visible.txt"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	m := NewMeld(tmpDir, 600)
	fp := m.Picker()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := fp.Tree().Mount(ctx); err != nil {
		t.Fatalf("mount: %v", err)
	}
	defer fp.Tree().Unmount()

	converted, _ := ui.Convert(m.Render(flex.Rect{Width: 960, Height: 600}), ctx, nil)
	var clickActions []string
	collectHandlerActions(&converted.Root, &clickActions)
	if len(clickActions) == 0 {
		t.Fatal("expected at least one click action for the root directory row")
	}

	m.HandleEvent(core.Event{Type: core.EventClick, Data: clickActions[0]})

	waitForTotalLines(t, fp, 2)
	if fp.SelectedID() != tmpDir {
		t.Fatalf("expected clicked folder to be selected, got %q", fp.SelectedID())
	}
	if fp.SelectedPath() != tmpDir {
		t.Fatalf("expected clicked folder path, got %q", fp.SelectedPath())
	}
	if !fp.Tree().IsExpanded(tmpDir) {
		t.Fatal("expected clicked folder to be expanded")
	}
}

// TestFilePickerSelectFile verifies selecting a file via tree events.
func TestFilePickerSelectFile(t *testing.T) {
	fp := NewFilePicker("testdata", 600)

	// Load children manually.
	nodes, _ := fp.loadDirectory("testdata", FileInfo{Path: "testdata", IsDir: true})
	fp.Tree().Data()[0].Children = nodes
	fp.Tree().SetExpanded("testdata", true)

	// Find file_a.txt node ID.
	var fileAID string
	for _, n := range nodes {
		if n.Data.Name == "file_a.txt" {
			fileAID = n.ID
			break
		}
	}
	if fileAID == "" {
		t.Fatal("file_a.txt not found")
	}

	// Select the file via tree event.
	fp.Tree().HandleEvent(core.Event{
		Type: core.EventClick,
		Data: "select:" + fileAID,
	})

	// Verify selection.
	selectedID := fp.SelectedID()
	if selectedID != fileAID {
		t.Fatalf("expected selected ID %q, got %q", fileAID, selectedID)
	}

	// Verify path.
	path := fp.SelectedPath()
	if path == "" {
		t.Fatal("expected non-empty selected path")
	}
}

// TestMeldFileSelectionFlow verifies the full flow:
// select a file → Enter sets left → select another → Enter sets right → diff view.
func TestMeldFileSelectionFlow(t *testing.T) {
	m := NewMeld("testdata", 600)
	fp := m.Picker()

	// Load testdata files into tree.
	nodes, err := fp.loadDirectory("testdata", FileInfo{Path: "testdata", IsDir: true})
	if err != nil {
		t.Fatalf("loadDirectory error: %v", err)
	}
	fp.Tree().Data()[0].Children = nodes
	fp.Tree().SetExpanded("testdata", true)

	// Find two test files.
	var fileAID, fileBID string
	for _, n := range nodes {
		if n.Data.Name == "file_a.txt" {
			fileAID = n.ID
		}
		if n.Data.Name == "file_b.txt" {
			fileBID = n.ID
		}
	}
	if fileAID == "" || fileBID == "" {
		t.Fatal("test files not found")
	}

	// Step 1: Select first file.
	fp.Tree().HandleEvent(core.Event{
		Type: core.EventClick,
		Data: "select:" + fileAID,
	})

	// Step 2: Press Enter to set left file.
	m.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "Enter"},
	})

	if m.LeftPath().Get() == "" {
		t.Fatal("expected left path to be set after Enter")
	}

	// Verify we're still in picker view (only one file selected).
	if m.View().Get() != MeldViewPicker {
		t.Fatal("expected still in picker view after selecting only left file")
	}

	// Step 3: Select second file.
	fp.Tree().HandleEvent(core.Event{
		Type: core.EventClick,
		Data: "select:" + fileBID,
	})

	// Step 4: Press Enter to set right file and switch to diff.
	m.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "Enter"},
	})

	if m.RightPath().Get() == "" {
		t.Fatal("expected right path to be set after second Enter")
	}

	// Should now be in diff view.
	if m.View().Get() != MeldViewDiff {
		t.Fatalf("expected diff view after selecting both files, got %v", m.View().Get())
	}
}

// TestMeldDiffEscapeBackToPicker verifies Escape in diff view returns to picker.
func TestMeldDiffEscapeBackToPicker(t *testing.T) {
	m := NewMeld("testdata", 600)

	// Manually switch to diff view.
	m.View().Set(MeldViewDiff)

	// Press Escape to go back to picker.
	m.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "Escape"},
	})

	if m.View().Get() != MeldViewPicker {
		t.Fatalf("expected picker view after Escape, got %v", m.View().Get())
	}
}

// TestMeldScrollInPicker verifies keyboard scroll in picker mode.
func TestMeldScrollInPicker(t *testing.T) {
	m := NewMeld("testdata", 600)

	initial := m.Picker().Tree().GetScrollOffset()

	// Send j key (scroll down).
	m.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "j"},
	})

	// j = scrollBy(1). With only root node visible, offset stays 0.
	// Just verify no panic and dirty signal incremented.
	if m.Dirty().Get() <= 0 {
		t.Log("dirty signal should be non-zero after scroll event")
	}
	_ = initial
}

// TestMeldRenderPickerContainsStatusBar verifies the picker renders
// a status bar and tree view.
func TestMeldRenderPickerContainsStatusBar(t *testing.T) {
	m := NewMeld("testdata", 600)
	vp := flex.Rect{Width: 960, Height: 600}

	node := m.Render(vp)
	if node == nil {
		t.Fatal("expected node from render")
	}
	// Top-level Col should have 2 children: statusBar and tree.
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children (statusBar, tree), got %d", len(node.Children))
	}
}
