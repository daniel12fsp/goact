package tabs

import (
	"os"
	"path/filepath"
	"testing"

	"search_tower/fuzzy"
)

func TestPathTabSource_ScanPathExecutables(t *testing.T) {
	dir := t.TempDir()
	createExecutable(t, dir, "firefox")
	createExecutable(t, dir, "code")
	// Non-executable file should be skipped
	createNonExecutable(t, dir, "readme.txt")

	items := scanPathExecutables([]string{dir})
	if len(items) != 2 {
		t.Fatalf("items len = %d, want 2", len(items))
	}

	names := make(map[string]bool)
	for _, item := range items {
		names[item.Label] = true
	}
	if !names["firefox"] || !names["code"] {
		t.Fatalf("expected firefox and code in items: %+v", items)
	}
}

func TestPathTabSource_DedupAcrossPathDirs(t *testing.T) {
	dir1 := t.TempDir()
	dir2 := t.TempDir()
	createExecutable(t, dir1, "firefox")
	createExecutable(t, dir2, "firefox") // duplicate name

	items := scanPathExecutables([]string{dir1, dir2})
	if len(items) != 1 {
		t.Fatalf("items len = %d, want 1 (deduped)", len(items))
	}
	if items[0].Label != "firefox" {
		t.Fatalf("label = %q, want firefox", items[0].Label)
	}
	// Exec should be from first directory encountered
	if items[0].Exec != filepath.Join(dir1, "firefox") {
		t.Fatalf("exec = %q, want %q", items[0].Exec, filepath.Join(dir1, "firefox"))
	}
}

func TestPathTabSource_EmptyPathReturnsNil(t *testing.T) {
	t.Setenv("PATH", "")
	paths := runSearchPaths()
	if paths != nil {
		t.Fatalf("paths = %v, want nil", paths)
	}

	items := scanPathExecutables(nil)
	if items != nil {
		t.Fatalf("items = %v, want nil", items)
	}
}

func TestPathTabSource_SkipsDirectories(t *testing.T) {
	dir := t.TempDir()
	subDir := filepath.Join(dir, "subdir")
	if err := os.Mkdir(subDir, 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	createExecutable(t, dir, "app")

	items := scanPathExecutables([]string{dir})
	if len(items) != 1 {
		t.Fatalf("items len = %d, want 1 (subdir skipped)", len(items))
	}
}

func TestPathTabSource_SkipsNonExistentDir(t *testing.T) {
	items := scanPathExecutables([]string{filepath.Join(t.TempDir(), "nonexistent")})
	if items != nil {
		t.Fatalf("items = %v, want nil for nonexistent dir", items)
	}
}

func TestPathTabSource_GetItems(t *testing.T) {
	dir := t.TempDir()
	createExecutable(t, dir, "firefox")
	t.Setenv("PATH", dir)
	s := NewPathTabSource(nil)

	items := s.GetItems()
	if len(items) != 1 {
		t.Fatalf("items len = %d, want 1", len(items))
	}
	if items[0].Label != "firefox" {
		t.Fatalf("label = %q, want firefox", items[0].Label)
	}
}

func TestPathTabSource_FilterMatchesByName(t *testing.T) {
	dir := t.TempDir()
	createExecutable(t, dir, "firefox")
	createExecutable(t, dir, "firewalld")
	createExecutable(t, dir, "code")
	t.Setenv("PATH", dir)
	s := NewPathTabSource(nil)

	results := s.Filter("fire")
	if len(results) != 2 {
		t.Fatalf("results len = %d, want 2", len(results))
	}
}

func TestPathTabSource_FilterMatchSpans(t *testing.T) {
	dir := t.TempDir()
	createExecutable(t, dir, "firefox")
	createExecutable(t, dir, "code")
	t.Setenv("PATH", dir)
	s := NewPathTabSource(nil)

	// "fox" should match "firefox" at positions 4,5,6
	results := s.Filter("fox")
	if len(results) != 1 {
		t.Fatalf("results len = %d, want 1", len(results))
	}
	if results[0].Label != "firefox" {
		t.Fatalf("label = %q, want firefox", results[0].Label)
	}
	if len(results[0].Matches) < 1 {
		t.Fatal("expected match spans")
	}
	// "fox" matches at positions 4,5,6 in "firefox"
	span := results[0].Matches[0]
	if span.Start != 4 || span.End != 7 {
		t.Fatalf("span = [%d,%d), want [4,7)", span.Start, span.End)
	}
}

func TestPathTabSource_FilterEmptyQueryReturnsAll(t *testing.T) {
	dir := t.TempDir()
	createExecutable(t, dir, "a")
	createExecutable(t, dir, "b")
	t.Setenv("PATH", dir)
	s := NewPathTabSource(nil)

	results := s.Filter("")
	if len(results) != 2 {
		t.Fatalf("results len = %d, want 2", len(results))
	}
}

func TestPathTabSource_FilterNoMatchReturnsEmpty(t *testing.T) {
	dir := t.TempDir()
	createExecutable(t, dir, "firefox")
	t.Setenv("PATH", dir)
	s := NewPathTabSource(nil)

	results := s.Filter("zzz_nonexistent_zzz")
	if len(results) != 0 {
		t.Fatalf("results len = %d, want 0", len(results))
	}
}

func TestPathTabSource_FilterCaseInsensitive(t *testing.T) {
	dir := t.TempDir()
	createExecutable(t, dir, "Firefox")
	t.Setenv("PATH", dir)
	s := NewPathTabSource(nil)

	results := s.Filter("firefox")
	if len(results) != 1 {
		t.Fatalf("results len = %d, want 1", len(results))
	}
}

func TestPathTabSource_OnSelectInvokesLauncher(t *testing.T) {
	dir := t.TempDir()
	createExecutable(t, dir, "firefox")
	t.Setenv("PATH", dir)

	launched := ""
	s := NewPathTabSource(func(exec string) error {
		launched = exec
		return nil
	})

	items := s.GetItems()
	if len(items) != 1 {
		t.Fatalf("items len = %d, want 1", len(items))
	}
	s.OnSelect(items[0])
	if launched != filepath.Join(dir, "firefox") {
		t.Fatalf("launched = %q, want %q", launched, filepath.Join(dir, "firefox"))
	}
}

func TestPathTabSource_OnSelectNilLauncher(t *testing.T) {
	dir := t.TempDir()
	createExecutable(t, dir, "firefox")
	t.Setenv("PATH", dir)
	s := NewPathTabSource(nil)

	items := s.GetItems()
	if len(items) != 1 {
		t.Fatalf("items len = %d, want 1", len(items))
	}
	// Must not panic with nil launcher
	s.OnSelect(items[0])
}

func TestPathTabSource_OnSelectEmptyExecUsesID(t *testing.T) {
	launched := ""
	s := &PathTabSource{
		items: []TabItem{{ID: "helper", Label: "Helper", Exec: ""}},
		launcher: func(exec string) error {
			launched = exec
			return nil
		},
		matcher: fuzzy.New(0),
	}

	items := s.GetItems()
	s.OnSelect(items[0])
	if launched != "helper" {
		t.Fatalf("launched = %q, want helper", launched)
	}
}

func TestPathTabSource_WithCustomMatcher(t *testing.T) {
	called := false
	customMatcher := &stubMatcher{searchFn: func(query string, searchItems []string) []fuzzy.Result {
		called = true
		return []fuzzy.Result{{Index: 0, Score: 1.0}}
	}}

	dir := t.TempDir()
	createExecutable(t, dir, "firefox")
	t.Setenv("PATH", dir)
	s := NewPathTabSourceWithMatcher(nil, customMatcher)

	results := s.Filter("anything")
	if !called {
		t.Fatal("expected custom matcher to be called")
	}
	if len(results) != 1 || results[0].Label != "firefox" {
		t.Fatalf("results = %+v, want [firefox]", results)
	}
}

func TestPathTabSource_PathWithWhitespaceDirs(t *testing.T) {
	dir := t.TempDir()
	createExecutable(t, dir, "app")
	t.Setenv("PATH", "  "+dir+"  ::  ")
	paths := runSearchPaths()
	if len(paths) != 1 || paths[0] != dir {
		t.Fatalf("paths = %v, want [%s]", paths, dir)
	}
}

func TestPathTabSource_SortsCaseInsensitive(t *testing.T) {
	dir := t.TempDir()
	createExecutable(t, dir, "Zebra")
	createExecutable(t, dir, "apple")
	createExecutable(t, dir, "Monkey")
	t.Setenv("PATH", dir)
	s := NewPathTabSource(nil)

	items := s.GetItems()
	if len(items) != 3 {
		t.Fatalf("items len = %d, want 3", len(items))
	}
	if items[0].Label != "apple" {
		t.Fatalf("items[0] = %q, want apple", items[0].Label)
	}
	if items[1].Label != "Monkey" {
		t.Fatalf("items[1] = %q, want Monkey", items[1].Label)
	}
	if items[2].Label != "Zebra" {
		t.Fatalf("items[2] = %q, want Zebra", items[2].Label)
	}
}

// helpers

func createExecutable(t *testing.T, dir, name string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("#!/bin/sh\necho ok\n"), 0o600); err != nil {
		t.Fatalf("write executable %s: %v", name, err)
	}
	file, err := os.Open(filepath.Clean(path))
	if err != nil {
		t.Fatalf("open executable %s: %v", name, err)
	}
	defer file.Close()
	if err := file.Chmod(0o700); err != nil {
		t.Fatalf("make executable %s: %v", name, err)
	}
}

func createNonExecutable(t *testing.T, dir, name string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("content"), 0o600); err != nil {
		t.Fatalf("write non-executable %s: %v", name, err)
	}
}
