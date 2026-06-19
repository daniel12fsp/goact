package app_test

import (
	"os"
	"path/filepath"
	"testing"

	searchtower "toolkit/apps/searchtower/app"
)

func TestPathMode_LoadEntries_EmptyHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	history, _ := searchtower.NewPathHistory()
	pm, err := searchtower.NewPathMode(history)
	if err != nil {
		t.Fatalf("NewPathMode: %v", err)
	}

	entries, err := pm.LoadEntries("cmd1", home)
	if err != nil {
		t.Fatalf("LoadEntries: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("expected 0 entries from empty temp dir, got %d", len(entries))
	}
}

func TestPathMode_LoadEntries_HistoryFirst(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	// Create some directories to use as history entries.
	docs := filepath.Join(home, "docs")
	os.Mkdir(docs, 0755)
	projects := filepath.Join(home, "projects")
	os.Mkdir(projects, 0755)

	history, _ := searchtower.NewPathHistory()
	history.Add("cmd1", projects)
	history.Add("cmd1", docs)

	pm, err := searchtower.NewPathMode(history)
	if err != nil {
		t.Fatalf("NewPathMode: %v", err)
	}

	// LoadEntries with home dir — history entries should appear first.
	entries, err := pm.LoadEntries("cmd1", home)
	if err != nil {
		t.Fatalf("LoadEntries: %v", err)
	}
	// Should have 2 history entries (docs, projects) + 0 cache entries.
	// History returns most recent first, so "docs" (added last) is first.
	if len(entries) != 2 {
		t.Fatalf("expected 2 history entries, got %d: %v", len(entries), entries)
	}
	if entries[0].Label != "docs" && entries[0].Label != "docs/" {
		t.Errorf("entries[0].Label = %q, want docs (most recent)", entries[0].Label)
	}
}

func TestPathMode_LoadEntries_WithFiles(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	// Create files and dirs.
	os.Mkdir(filepath.Join(home, "mydir"), 0755)
	os.WriteFile(filepath.Join(home, "afile.txt"), []byte("x"), 0644)

	history, _ := searchtower.NewPathHistory()
	history.Add("cmd1", filepath.Join(home, "projects")) // bogus history — won't exist

	pm, err := searchtower.NewPathMode(history)
	if err != nil {
		t.Fatalf("NewPathMode: %v", err)
	}

	entries, err := pm.LoadEntries("cmd1", home)
	if err != nil {
		t.Fatalf("LoadEntries: %v", err)
	}
	// History entry "projects" doesn't exist on disk, but pathToEntry still works.
	// So we get history + 2 dir entries (mydir/, afile.txt).
	if len(entries) < 3 {
		t.Fatalf("expected at least 3 entries, got %d", len(entries))
	}
	// Verify dir entries are present.
	hasMydir := false
	hasAfile := false
	for _, e := range entries {
		if e.Label == "mydir/" {
			hasMydir = true
		}
		if e.Label == "afile.txt" {
			hasAfile = true
		}
	}
	if !hasMydir {
		t.Error("missing mydir/ entry")
	}
	if !hasAfile {
		t.Error("missing afile.txt entry")
	}
}

func TestPathMode_LoadEntries_PrefixFilter(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	os.WriteFile(filepath.Join(home, "apple.txt"), []byte("a"), 0644)
	os.WriteFile(filepath.Join(home, "apricot.txt"), []byte("b"), 0644)
	os.WriteFile(filepath.Join(home, "banana.txt"), []byte("c"), 0644)

	history, _ := searchtower.NewPathHistory()
	pm, _ := searchtower.NewPathMode(history)

	// Resolve with prefix "ap" — should return only apple.txt and apricot.txt.
	entries, err := pm.LoadEntries("cmd1", filepath.Join(home, "ap"))
	if err != nil {
		t.Fatalf("LoadEntries: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries with prefix 'ap', got %d: %v", len(entries), entries)
	}
	names := make(map[string]bool)
	for _, e := range entries {
		names[e.Label] = true
	}
	if !names["apple.txt"] || !names["apricot.txt"] {
		t.Errorf("unexpected entries: %v", names)
	}
}

func TestPathMode_SaveHistory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	history, _ := searchtower.NewPathHistory()
	pm, _ := searchtower.NewPathMode(history)

	pm.SaveHistory("cmd1", filepath.Join(home, "projects"))
	pm.SaveHistory("cmd1", filepath.Join(home, "docs"))

	h2, _ := searchtower.NewPathHistory()
	paths := h2.Get("cmd1")
	if len(paths) != 2 {
		t.Fatalf("expected 2 paths after reload, got %d: %v", len(paths), paths)
	}
	expected := filepath.Join(home, "docs")
	if paths[0] != expected {
		t.Errorf("paths[0] = %q, want %q (most recent)", paths[0], expected)
	}
}

func TestPathMode_CurrentDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	history, _ := searchtower.NewPathHistory()
	pm, _ := searchtower.NewPathMode(history)

	dir := pm.CurrentDir(filepath.Join(home, "sub"))
	if dir != home {
		t.Errorf("CurrentDir = %q, want %q", dir, home)
	}

	dir = pm.CurrentDir(home)
	if dir != home {
		t.Errorf("CurrentDir = %q, want %q", dir, home)
	}
}
