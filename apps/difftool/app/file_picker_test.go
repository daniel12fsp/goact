package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"toolkit/core"
	"toolkit/signal"
)

func TestFilePickerCreation(t *testing.T) {
	sig := signal.New("")
	fp := NewFilePicker("/", 600, sig, "L")
	if fp == nil {
		t.Fatal("expected file picker")
	}
	if fp.Tree() == nil {
		t.Fatal("expected tree view")
	}
	data := fp.Tree().Data()
	if len(data) != 1 {
		t.Fatalf("expected 1 root node, got %d", len(data))
	}
	if data[0].ID != "/" {
		t.Fatalf("expected root ID '/', got %q", data[0].ID)
	}
}

func TestFilePickerSelectedID(t *testing.T) {
	sig := signal.New("")
	fp := NewFilePicker("/", 600, sig, "L")
	if id := fp.SelectedID(); id != "/" {
		t.Fatalf("expected root selection, got %q", id)
	}
	if path := fp.SelectedPath(); path != "/" {
		t.Fatalf("expected selected root path '/', got %q", path)
	}
}

func TestFilePickerEnterTogglesSelection(t *testing.T) {
	tmpDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmpDir, "visible.txt"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	sig := signal.New("")
	fp := NewFilePicker(tmpDir, 600, sig, "L")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := fp.Tree().Mount(ctx); err != nil {
		t.Fatalf("mount: %v", err)
	}
	defer fp.Tree().Unmount()

	// Expand root to see children.
	fp.Tree().Expand(tmpDir)

	waitForTotalLines(t, fp, 2)

	// Navigate down to the file.
	fp.MoveSelection(1)

	// Enter to select the file.
	fp.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "Enter"},
	})

	if sig.Get() == "" {
		t.Fatal("expected signal to be set after Enter on file")
	}

	// Enter again to deselect (toggle).
	fp.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "Enter"},
	})

	if sig.Get() != "" {
		t.Fatalf("expected signal to be cleared on toggle, got %q", sig.Get())
	}
}

func TestFilePickerEnterExpandsViaRightArrow(t *testing.T) {
	tmpDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmpDir, "visible.txt"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	sig := signal.New("")
	fp := NewFilePicker(tmpDir, 600, sig, "L")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := fp.Tree().Mount(ctx); err != nil {
		t.Fatalf("mount: %v", err)
	}
	defer fp.Tree().Unmount()

	// Right arrow expands the selected directory.
	fp.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "ArrowRight"},
	})

	waitForTotalLines(t, fp, 2)
	if !fp.Tree().IsExpanded(tmpDir) {
		t.Fatal("expected root to be expanded after pressing ArrowRight")
	}

	// Left arrow collapses.
	fp.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "ArrowLeft"},
	})

	if fp.Tree().IsExpanded(tmpDir) {
		t.Fatal("expected root to be collapsed after pressing ArrowLeft")
	}
}

func TestFilePickerArrowKeysMoveSelection(t *testing.T) {
	tmpDir := t.TempDir()
	childPath := filepath.Join(tmpDir, "visible.txt")
	if err := os.WriteFile(childPath, []byte("x"), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	sig := signal.New("")
	fp := NewFilePicker(tmpDir, 600, sig, "L")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := fp.Tree().Mount(ctx); err != nil {
		t.Fatalf("mount: %v", err)
	}
	defer fp.Tree().Unmount()

	fp.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "ArrowRight"},
	})
	waitForTotalLines(t, fp, 2)

	fp.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: keyArrowDown},
	})
	if got := fp.SelectedPath(); got != childPath {
		t.Fatalf("ArrowDown should move cursor to child file: got %q want %q", got, childPath)
	}

	fp.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: keyArrowUp},
	})
	if got := fp.SelectedPath(); got != tmpDir {
		t.Fatalf("ArrowUp should move cursor back to root: got %q want %q", got, tmpDir)
	}
}

func TestFilePickerLoadDirectoryHomeLikeTrailingSlash(t *testing.T) {
	tmpRoot := t.TempDir()
	homeLike := filepath.Join(tmpRoot, "pereira-pc")
	if err := os.MkdirAll(filepath.Join(homeLike, "code"), 0o755); err != nil {
		t.Fatalf("mkdir fixture: %v", err)
	}
	if err := os.WriteFile(filepath.Join(homeLike, "notes.txt"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	rootPath := homeLike + string(os.PathSeparator)
	sig := signal.New("")
	fp := NewFilePicker(rootPath, 600, sig, "L")
	nodes, err := fp.loadDirectory(rootPath, FileInfo{Path: rootPath, IsDir: true})
	if err != nil {
		t.Fatalf("loadDirectory error: %v", err)
	}

	found := map[string]bool{}
	for _, n := range nodes {
		found[n.Data.Name] = true
	}
	if !found["code"] || !found["notes.txt"] {
		t.Fatalf("expected home-like directory entries, got %#v", found)
	}
}

func waitForTotalLines(t *testing.T, fp *FilePicker, minLines int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if fp.Tree().TotalLines() >= minLines {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("expected at least %d visible tree lines, got %d", minLines, fp.Tree().TotalLines())
}

func TestFilePickerScroll(t *testing.T) {
	sig := signal.New("")
	fp := NewFilePicker("/", 600, sig, "L")
	initial := fp.Tree().GetScrollOffset()
	// Only root node visible, scroll clamped to 0.
	fp.ScrollBy(5)
	if fp.Tree().GetScrollOffset() != initial {
		t.Fatalf("expected offset %d (clamped), got %d", initial, fp.Tree().GetScrollOffset())
	}
}

func TestFilePickerLoadDirectory(t *testing.T) {
	sig := signal.New("")
	fp := NewFilePicker("testdata", 600, sig, "L")
	nodes, err := fp.loadDirectory("testdata", FileInfo{Path: "testdata", IsDir: true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(nodes) == 0 {
		t.Fatal("expected some file entries in testdata")
	}
	found := false
	for _, n := range nodes {
		if n.Data.Name == "file_a.txt" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected to find file_a.txt in testdata directory")
	}
}

func TestFilePickerLoadDirError(t *testing.T) {
	sig := signal.New("")
	fp := NewFilePicker("/", 600, sig, "L")
	_, err := fp.loadDirectory("nonexistent", FileInfo{Path: "/nonexistent", IsDir: true})
	if err == nil {
		t.Fatal("expected error for nonexistent directory")
	}
}

func TestFilePickerSelectedBadgeCommit(t *testing.T) {
	tmpDir := t.TempDir()
	os.WriteFile(filepath.Join(tmpDir, "file.txt"), []byte("x"), 0o644)

	leftSig := signal.New("")
	rightSig := signal.New("")
	leftFP := NewFilePicker(tmpDir, 600, leftSig, "L")
	rightFP := NewFilePicker(tmpDir, 600, rightSig, "R")

	// Expand and navigate to file in both pickers.
	leftFP.Tree().Expand(tmpDir)
	leftFP.MoveSelection(1)
	leftFP.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "Enter"},
	})

	if leftSig.Get() == "" {
		t.Fatal("expected left signal to be set")
	}

	rightFP.Tree().Expand(tmpDir)
	rightFP.MoveSelection(1)
	rightFP.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "Enter"},
	})

	if rightSig.Get() == "" {
		t.Fatal("expected right signal to be set")
	}
}
