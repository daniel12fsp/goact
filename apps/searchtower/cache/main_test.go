package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	cacheDir := filepath.Join(home, cacheDirName())
	if err := os.MkdirAll(cacheDir, 0700); err != nil {
		t.Fatal(err)
	}
	return home
}

// cacheDirName returns the relative path segment for testing.
func cacheDirName() string {
	// Match the runtime path: .cache/searchtower
	return filepath.Join(".cache", "searchtower")
}

func createFileSimple(t *testing.T, path string) {
	t.Helper()
	if strings.HasSuffix(path, string(filepath.Separator)) {
		// Directory.
		if err := os.MkdirAll(path, 0755); err != nil {
			t.Fatal(err)
		}
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestCache_Update_EmptyHome(t *testing.T) {
	home := setupHome(t)
	if err := update(home); err != nil {
		t.Fatalf("update: %v", err)
	}
	entries := loadCache(cacheFilePath(home))
	if len(entries) > 0 {
		t.Errorf("expected empty cache for empty home, got %d entries", len(entries))
	}
}

func TestCache_Update_WithFiles(t *testing.T) {
	home := setupHome(t)
	createFileSimple(t, filepath.Join(home, "projects"))          // directory
	createFileSimple(t, filepath.Join(home, "src", "main.go"))    // file
	createFileSimple(t, filepath.Join(home, "docs", "readme.md")) // file

	if err := update(home); err != nil {
		t.Fatalf("update: %v", err)
	}

	entries := loadCache(cacheFilePath(home))
	if len(entries) < 3 {
		t.Fatalf("expected >= 3 entries, got %d", len(entries))
	}

	paths := make(map[string]bool)
	for _, e := range entries {
		paths[e.Path] = true
	}
	for _, want := range []string{
		filepath.Join(home, "projects"),
		filepath.Join(home, "src", "main.go"),
		filepath.Join(home, "docs", "readme.md"),
	} {
		if !paths[want] {
			t.Errorf("missing expected path: %s", want)
		}
	}
}

func TestCache_Update_IgnorePatterns(t *testing.T) {
	home := setupHome(t)
	createFileSimple(t, filepath.Join(home, "projects"))
	createFileSimple(t, filepath.Join(home, "node_modules", "pkg"))
	createFileSimple(t, filepath.Join(home, ".git", "config"))
	createFileSimple(t, filepath.Join(home, ".cache", "stuff"))

	if err := update(home); err != nil {
		t.Fatalf("update: %v", err)
	}

	entries := loadCache(cacheFilePath(home))
	for _, e := range entries {
		// No entry should be under ignored directories.
		parts := strings.Split(strings.TrimPrefix(e.Path, home+string(filepath.Separator)), string(filepath.Separator))
		for _, part := range parts {
			if ignorePatterns[part] {
				t.Errorf("entry %q should be ignored (part %q)", e.Path, part)
			}
		}
	}
}

func TestCache_Query_Exact(t *testing.T) {
	home := setupHome(t)
	createFileSimple(t, filepath.Join(home, "projects"))
	createFileSimple(t, filepath.Join(home, "documents"))
	createFileSimple(t, filepath.Join(home, "downloads"))

	if err := update(home); err != nil {
		t.Fatalf("update: %v", err)
	}

	// Read results by calling query and capturing stdout.
	results := runQuery(t, home, "proj")
	if len(results) < 1 {
		t.Fatal("expected at least 1 result for 'proj'")
	}
	if results[0].Path != filepath.Join(home, "projects") {
		t.Errorf("first result = %q, want projects", results[0].Path)
	}
}

func TestCache_Query_Empty(t *testing.T) {
	home := setupHome(t)
	createFileSimple(t, filepath.Join(home, "a"))
	createFileSimple(t, filepath.Join(home, "b"))

	if err := update(home); err != nil {
		t.Fatalf("update: %v", err)
	}

	results := runQuery(t, home, "")
	if len(results) != 2 {
		t.Errorf("expected 2 results for empty query, got %d", len(results))
	}
}

func TestCache_Query_NoMatch(t *testing.T) {
	home := setupHome(t)
	createFileSimple(t, filepath.Join(home, "projects"))

	if err := update(home); err != nil {
		t.Fatalf("update: %v", err)
	}

	results := runQuery(t, home, "xyzzy_nonexistent")
	if len(results) != 0 {
		t.Errorf("expected 0 results, got %d", len(results))
	}
}

func TestTokenize(t *testing.T) {
	tokens := tokenize("hello world  test")
	if len(tokens) != 3 {
		t.Fatalf("expected 3 tokens, got %d: %v", len(tokens), tokens)
	}
	if tokens[0] != "hello" || tokens[1] != "world" || tokens[2] != "test" {
		t.Errorf("tokens = %v, want [hello world test]", tokens)
	}
}

func TestMatchPath(t *testing.T) {
	// Positive matches.
	if s := matchPath([]string{"proj"}, "/home/user/projects/main.go"); s < 0 {
		t.Errorf("'proj' should match '/home/user/projects/main.go', got score %d", s)
	}
	if s := matchPath([]string{"main"}, "/home/user/projects/main.go"); s < 0 {
		t.Errorf("'main' should match, got score %d", s)
	}
	if s := matchPath([]string{"user", "proj"}, "/home/user/projects/main.go"); s < 0 {
		t.Errorf("'user proj' should match, got score %d", s)
	}

	// Negative match.
	if s := matchPath([]string{"xyz"}, "/home/user/projects"); s >= 0 {
		t.Errorf("'xyz' should NOT match, got score %d", s)
	}
}

func TestWriteAndLoadCache(t *testing.T) {
	home := setupHome(t)
	entries := []cacheEntry{
		{Path: filepath.Join(home, "a"), ModTime: 100, IsDir: false},
		{Path: filepath.Join(home, "b"), ModTime: 200, IsDir: true},
	}

	path := cacheFilePath(home)
	if err := writeAtomic(path, entries); err != nil {
		t.Fatalf("writeAtomic: %v", err)
	}

	loaded := loadCache(path)
	if len(loaded) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(loaded))
	}
	if loaded[0].Path != entries[0].Path || loaded[0].ModTime != entries[0].ModTime {
		t.Errorf("entry 0 mismatch: %+v vs %+v", loaded[0], entries[0])
	}
}

func TestShouldIgnoreName(t *testing.T) {
	for _, name := range []string{"node_modules", ".git", "lost+found", ".cache", ".Trash"} {
		if !shouldIgnoreName(name) {
			t.Errorf("shouldIgnoreName(%q) = false, want true", name)
		}
	}
	if shouldIgnoreName("projects") {
		t.Error("shouldIgnoreName(projects) = true, want false")
	}
}

// runQuery exercises the query logic and returns parsed results.
func runQuery(t *testing.T, home, filter string) []cacheEntry {
	t.Helper()
	entries := loadCache(cacheFilePath(home))

	if filter == "" {
		return entries
	}

	tokens := tokenize(filter)
	var scored []scoredEntry
	for _, e := range entries {
		score := matchPath(tokens, e.Path)
		if score >= 0 {
			scored = append(scored, scoredEntry{entry: e, score: score})
		}
	}

	// Sort (copy of query logic).
	for i := 0; i < len(scored); i++ {
		for j := i + 1; j < len(scored); j++ {
			if scored[i].score < scored[j].score ||
				(scored[i].score == scored[j].score && scored[i].entry.Path > scored[j].entry.Path) {
				scored[i], scored[j] = scored[j], scored[i]
			}
		}
	}

	result := make([]cacheEntry, len(scored))
	for i, s := range scored {
		result[i] = s.entry
	}
	return result
}
