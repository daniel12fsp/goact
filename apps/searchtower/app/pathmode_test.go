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

func TestPathMode_LoadEntries_ReturnsAllNoPrefixFilter(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	os.WriteFile(filepath.Join(home, "apple.txt"), []byte("a"), 0644)
	os.WriteFile(filepath.Join(home, "apricot.txt"), []byte("b"), 0644)
	os.WriteFile(filepath.Join(home, "banana.txt"), []byte("c"), 0644)

	history, _ := searchtower.NewPathHistory()
	pm, _ := searchtower.NewPathMode(history)

	// LoadEntries no longer applies prefix filtering — returns all entries.
	// Callers apply Filter separately.
	entries, err := pm.LoadEntries("cmd1", filepath.Join(home, "ap"))
	if err != nil {
		t.Fatalf("LoadEntries: %v", err)
	}
	if len(entries) != 3 {
		t.Fatalf("expected 3 entries (no prefix filter), got %d: %v", len(entries), entries)
	}

	// Applying Filter with prefix "ap" returns only apple.txt and apricot.txt.
	filtered := searchtower.Filter("ap", entries)
	if len(filtered) != 2 {
		t.Fatalf("expected 2 entries after Filter with prefix 'ap', got %d", len(filtered))
	}
	names := make(map[string]bool)
	for _, e := range filtered {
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

func TestPathMode_Complete_SingleMatch(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	os.Mkdir(filepath.Join(home, "projects"), 0755)
	os.WriteFile(filepath.Join(home, "notes.txt"), []byte("x"), 0644)

	history, _ := searchtower.NewPathHistory()
	pm, _ := searchtower.NewPathMode(history)

	// Single directory match: should complete with trailing "/", shortened.
	result, err := pm.Complete(filepath.Join(home, "proj"))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	expected := "~/projects/"
	if result.Completed != expected {
		t.Errorf("Completed = %q, want %q", result.Completed, expected)
	}
	if !result.Changed {
		t.Error("expected Changed=true for completion")
	}
	if len(result.Matches) != 1 {
		t.Fatalf("expected 1 match, got %d", len(result.Matches))
	}
	if result.Matches[0].Label != "projects/" {
		t.Errorf("match label = %q, want %q", result.Matches[0].Label, "projects/")
	}

	// Single file match: complete without trailing "/", shortened.
	result, err = pm.Complete(filepath.Join(home, "note"))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	expectedFile := "~/notes.txt"
	if result.Completed != expectedFile {
		t.Errorf("Completed = %q, want %q", result.Completed, expectedFile)
	}
	if !result.Changed {
		t.Error("expected Changed=true")
	}
}

func TestPathMode_Complete_MultiMatchCommonPrefix(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	os.Mkdir(filepath.Join(home, "documents"), 0755)
	os.Mkdir(filepath.Join(home, "downloads"), 0755)
	os.WriteFile(filepath.Join(home, "dockerfile"), []byte("x"), 0644)
	os.WriteFile(filepath.Join(home, "other.txt"), []byte("y"), 0644)

	history, _ := searchtower.NewPathHistory()
	pm, _ := searchtower.NewPathMode(history)

	// Prefix "do" matches documents/, downloads/, dockerfile.
	// Common prefix: "do" (same as typed) → no change.
	result, err := pm.Complete(filepath.Join(home, "do"))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if result.Changed {
		t.Error("expected Changed=false when common prefix equals typed prefix")
	}
	if len(result.Matches) != 3 {
		t.Fatalf("expected 3 matches, got %d", len(result.Matches))
	}

	// Prefix "doc" matches documents/, dockerfile.
	// Common prefix: "doc" (same as typed) → no change.
	result, err = pm.Complete(filepath.Join(home, "doc"))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if result.Changed {
		t.Error("expected Changed=false when common prefix equals typed prefix")
	}
	if len(result.Matches) != 2 {
		t.Fatalf("expected 2 matches, got %d", len(result.Matches))
	}

	// Prefix "down" matches only downloads/ → single match, complete, shortened.
	result, err = pm.Complete(filepath.Join(home, "down"))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	expected := "~/downloads/"
	if result.Completed != expected {
		t.Errorf("Completed = %q, want %q", result.Completed, expected)
	}
	if !result.Changed {
		t.Error("expected Changed=true")
	}
}

func TestPathMode_Complete_NoMatch(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	os.Mkdir(filepath.Join(home, "stuff"), 0755)

	history, _ := searchtower.NewPathHistory()
	pm, _ := searchtower.NewPathMode(history)

	result, err := pm.Complete(filepath.Join(home, "zzz"))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if result.Changed {
		t.Error("expected Changed=false for no-match")
	}
	if len(result.Matches) != 0 {
		t.Errorf("expected 0 matches, got %d", len(result.Matches))
	}
}

func TestPathMode_Complete_EmptyInput(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	os.Mkdir(filepath.Join(home, "alpha"), 0755)
	os.Mkdir(filepath.Join(home, "beta"), 0755)

	history, _ := searchtower.NewPathHistory()
	pm, _ := searchtower.NewPathMode(history)

	// Empty input → home dir, no prefix → all entries, no common prefix
	// beyond "", so Changed=false, Matches has all entries.
	result, err := pm.Complete("")
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if result.Changed {
		t.Error("expected Changed=false for empty input")
	}
	if len(result.Matches) < 2 {
		t.Errorf("expected at least 2 matches, got %d", len(result.Matches))
	}
}

func TestPathMode_Complete_AlreadyComplete(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	os.Mkdir(filepath.Join(home, "docs"), 0755)

	history, _ := searchtower.NewPathHistory()
	pm, _ := searchtower.NewPathMode(history)

	// Typing the exact dir name without trailing "/".
	result, err := pm.Complete(filepath.Join(home, "docs"))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	expected := "~/docs/"
	if result.Completed != expected {
		t.Errorf("Completed = %q, want %q", result.Completed, expected)
	}
	if !result.Changed {
		t.Error("expected Changed=true (added trailing /)")
	}

	// Typing with trailing "/" already.
	result, err = pm.Complete(filepath.Join(home, "docs") + "/")
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	// Already complete with / — list contents, no change.
	if result.Changed {
		t.Error("expected Changed=false when already complete with /")
	}
}

func TestPathMode_Complete_NonExistentDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	history, _ := searchtower.NewPathHistory()
	pm, _ := searchtower.NewPathMode(history)

	// Directory doesn't exist and parent has no matching entry.
	result, err := pm.Complete(filepath.Join(home, "nope", "thing"))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if result.Changed {
		t.Error("expected Changed=false for non-existent dir")
	}
	if len(result.Matches) != 0 {
		t.Errorf("expected 0 matches, got %d", len(result.Matches))
	}
}

func TestPathMode_Complete_MultiComponent_SingleMatch(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	os.Mkdir(filepath.Join(home, "code"), 0755)
	os.Mkdir(filepath.Join(home, "code", "business"), 0755)

	history, _ := searchtower.NewPathHistory()
	pm, _ := searchtower.NewPathMode(history)

	// ~/c/b → should complete cod/b → ~/code/b.
	result, err := pm.Complete(filepath.Join(home, "c", "b"))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if !result.Changed {
		t.Error("expected Changed=true for multi-component completion")
	}
	expected := "~/code/b"
	if result.Completed != expected {
		t.Errorf("Completed = %q, want %q", result.Completed, expected)
	}
	if len(result.Matches) != 1 {
		t.Fatalf("expected 1 match, got %d", len(result.Matches))
	}
	if result.Matches[0].Label != "code/" {
		t.Errorf("match label = %q, want code/", result.Matches[0].Label)
	}
}

func TestPathMode_Complete_MultiComponent_TwoLevels(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	os.Mkdir(filepath.Join(home, "src"), 0755)
	os.Mkdir(filepath.Join(home, "src", "go"), 0755)
	os.Mkdir(filepath.Join(home, "src", "go", "pkg"), 0755)

	history, _ := searchtower.NewPathHistory()
	pm, _ := searchtower.NewPathMode(history)

	// ~/s/g/p → completes s to src/ → ~/src/g/p.
	result, err := pm.Complete(filepath.Join(home, "s", "g", "p"))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if !result.Changed {
		t.Error("expected Changed=true")
	}
	expected := "~/src/g/p"
	if result.Completed != expected {
		t.Errorf("Completed = %q, want %q", result.Completed, expected)
	}
}

func TestPathMode_Complete_MultiComponent_NoMatch(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	os.Mkdir(filepath.Join(home, "stuff"), 0755)

	history, _ := searchtower.NewPathHistory()
	pm, _ := searchtower.NewPathMode(history)

	// ~/x/y — no x under home, so no completion.
	result, err := pm.Complete(filepath.Join(home, "x", "y"))
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if result.Changed {
		t.Error("expected Changed=false when first missing component has no match")
	}
	if len(result.Matches) != 0 {
		t.Errorf("expected 0 matches, got %d", len(result.Matches))
	}
}
