package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"toolkit/flex"
	"toolkit/layout"
	"toolkit/ui"
)

func TestIsUnderDir(t *testing.T) {
	tests := []struct {
		path, dir string
		want      bool
	}{
		{"/home/user/docs", "/home/user/docs", true},        // exact match
		{"/home/user/docs", "/home/user", true},             // direct child
		{"/home/user/docs/a", "/home/user/docs", true},      // subpath
		{"/home/user/documents", "/home/user/doc", false},   // sibling: "doc" prefix of "documents"
		{"/home/user/doc", "/home/user/documents", false},   // reversed
		{"/home/user/do", "/home/user/do", true},            // exact
		{"/home/user/documents/x", "/home/user/doc", false}, // boundary: nested under sibling
		{"/home/user/docs", "/home/user/do", false},         // "do" prefix of "docs" but not inside do/
		{"/home/user", "/home/user", true},                  // home equals itself
		{"/home/user/projects", "/home/user", true},         // under home
		{"/home/user2/stuff", "/home/user", false},          // completely different
		{"/home/user", "/home/user2", false},                // reversed
		{"", "/home/user", false},                           // empty path
		{"/home/user", "", false},                           // empty dir
		{"/home/user/", "/home/user", true},                 // trailing slash (id after TrimSuffix)
	}
	for _, tt := range tests {
		got := isUnderDir(tt.path, tt.dir)
		if got != tt.want {
			t.Errorf("isUnderDir(%q, %q) = %v, want %v", tt.path, tt.dir, got, tt.want)
		}
	}
}

func TestIsUnderDir_SeparatorBoundary(t *testing.T) {
	// Use OS separator to ensure cross-platform correctness.
	sep := string(filepath.Separator)
	path := "/home/user" + sep + "documents"
	dir := "/home/user" + sep + "doc"
	if isUnderDir(path, dir) {
		t.Errorf("isUnderDir(%q, %q) = true, want false (sibling dir mismatch)", path, dir)
	}
}

// fakeInternalMode is a minimal Mode for internal tests.
type fakeInternalMode struct{}

func (m *fakeInternalMode) Name() string { return "fake" }
func (m *fakeInternalMode) Entries() ([]Entry, error) {
	return []Entry{{ID: "cmd1", Label: "fake"}}, nil
}
func (m *fakeInternalMode) Execute(entry Entry) error { return nil }

func TestNavigateInto_HistoryDirEntry(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	projectsDir := filepath.Join(home, "projects")
	os.Mkdir(projectsDir, 0755)

	app, err := New(Config{Modes: []Mode{&fakeInternalMode{}}})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { app.Input.SetText("") }()

	// Add a history entry for a directory.
	app.pathMode.history.Add("cmd1", projectsDir)

	// Manually set path mode state (simulating switchToPathMode).
	app.lockedCommand = Entry{ID: "cmd1", Label: "fake", Meta: "fake"}
	app.mode.Set(modePath)
	app.Input.SetText("~/")
	app.rebuildFiltered()

	// Select the history entry — label is "~/projects".
	app.List.SelectByLabel("~/projects")

	// Navigate into it.
	app.navigateInto()

	text := app.Input.Text()
	expected := "~/projects/"
	if text != expected {
		t.Errorf("Input text = %q, want %q", text, expected)
	}
}

func TestRebuildFiltered_HistoryEntryGetsBadge(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	projectsDir := filepath.Join(home, "projects")
	if err := os.Mkdir(projectsDir, 0755); err != nil {
		t.Fatal(err)
	}

	app, err := New(Config{Modes: []Mode{&fakeInternalMode{}}})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { app.Input.SetText("") }()

	app.pathMode.history.Add("cmd1", projectsDir)
	app.lockedCommand = Entry{ID: "cmd1", Label: "fake", Meta: "fake"}
	app.mode.Set(modePath)
	app.Input.SetText("~/")
	app.rebuildFiltered()

	e, ok := app.List.EntryAtForTest(0)
	if !ok {
		t.Fatal("missing first entry")
	}
	if e.Badge != "history" {
		t.Fatalf("history entry badge = %q, want history (entry=%+v)", e.Badge, e)
	}
}

func TestSwitchToPathModeHistoryBadgeOnInitialList(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	projectsDir := filepath.Join(home, "projects")
	if err := os.Mkdir(projectsDir, 0755); err != nil {
		t.Fatal(err)
	}

	app, err := New(Config{Modes: []Mode{&fakeInternalMode{}}})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { app.Input.SetText("") }()

	app.pathMode.history.Add("cmd1", projectsDir)
	app.switchToPathMode()
	e, ok := app.List.EntryAtForTest(0)
	if !ok {
		t.Fatal("missing first path entry")
	}
	if e.Badge != "history" {
		t.Fatalf("initial path history badge = %q, want history (entry=%+v)", e.Badge, e)
	}
}

func TestRender_PathModeHistoryBadgeDrawn(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	projectsDir := filepath.Join(home, "projects")
	if err := os.Mkdir(projectsDir, 0755); err != nil {
		t.Fatal(err)
	}

	app, err := New(Config{Modes: []Mode{&fakeInternalMode{}}})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { app.Input.SetText("") }()

	app.pathMode.history.Add("cmd1", projectsDir)
	app.lockedCommand = Entry{ID: "cmd1", Label: "fake", Meta: "fake"}
	app.mode.Set(modePath)
	app.Input.SetText("~/")
	app.rebuildFiltered()

	vp := flex.Rect{Width: 640, Height: 480}
	tree, _ := ui.Convert(app.Render(vp), context.Background(), nil, nil)
	positioned, _ := layout.LayoutNode(&tree.Root, vp)
	ops := layout.BuildDrawOps(positioned)
	for _, op := range ops {
		if op.Kind == layout.DrawOpText && op.Data == "history" {
			return
		}
	}
	t.Fatal("path mode history badge text op not drawn")
}

func TestNavigateInto_DirEntryFromReadDir(t *testing.T) {
	// Regression: ensure standard directory entries still work.
	home := t.TempDir()
	t.Setenv("HOME", home)

	docsDir := filepath.Join(home, "docs")
	os.Mkdir(docsDir, 0755)

	app, err := New(Config{Modes: []Mode{&fakeInternalMode{}}})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { app.Input.SetText("") }()

	app.lockedCommand = Entry{ID: "cmd1", Label: "fake", Meta: "fake"}
	app.mode.Set(modePath)
	app.Input.SetText("~/")
	app.rebuildFiltered()

	// Select directory entry from os.ReadDir — label is "docs/".
	app.List.SelectByLabel("docs/")

	app.navigateInto()

	text := app.Input.Text()
	expected := "~/docs/"
	if text != expected {
		t.Errorf("Input text = %q, want %q", text, expected)
	}
}

func TestNavigateInto_FileEntrySkipped(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	filePath := filepath.Join(home, "readme.txt")
	os.WriteFile(filePath, []byte("hello"), 0644)

	app, err := New(Config{Modes: []Mode{&fakeInternalMode{}}})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { app.Input.SetText("") }()

	app.lockedCommand = Entry{ID: "cmd1", Label: "fake", Meta: "fake"}
	app.mode.Set(modePath)
	app.Input.SetText("~/")
	app.rebuildFiltered()

	// Select a file entry — label is "readme.txt", no trailing "/",
	// and ID has no trailing "/" (not a dir).
	app.List.SelectByLabel("readme.txt")

	before := app.Input.Text()
	app.navigateInto()
	after := app.Input.Text()

	if before != after {
		t.Errorf("Input text changed from %q to %q, want unchanged (file)", before, after)
	}
}

func TestNavigateInto_HistoryFileEntrySkipped(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	filePath := filepath.Join(home, "notes.txt")
	os.WriteFile(filePath, []byte("x"), 0644)

	app, err := New(Config{Modes: []Mode{&fakeInternalMode{}}})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { app.Input.SetText("") }()

	// History entry for a file (not a dir). stat succeeds, info.IsDir() = false.
	app.pathMode.history.Add("cmd1", filePath)

	app.lockedCommand = Entry{ID: "cmd1", Label: "fake", Meta: "fake"}
	app.mode.Set(modePath)
	app.Input.SetText("~/")
	app.rebuildFiltered()

	app.List.SelectByLabel("~/notes.txt")

	before := app.Input.Text()
	app.navigateInto()
	after := app.Input.Text()

	if before != after {
		t.Errorf("Input text changed from %q to %q, want unchanged (history file)", before, after)
	}
}

func TestRebuildFiltered_HistoryNotUnderCurrentDirExcluded(t *testing.T) {
	// History entry in /home/user/projects must NOT appear when
	// browsing /home/user/code (sibling directory).
	home := t.TempDir()
	t.Setenv("HOME", home)

	projectsDir := filepath.Join(home, "projects")
	codeDir := filepath.Join(home, "code")
	os.Mkdir(projectsDir, 0755)
	os.Mkdir(codeDir, 0755)

	app, err := New(Config{Modes: []Mode{&fakeInternalMode{}}})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { app.Input.SetText("") }()

	// History entry for projects dir.
	app.pathMode.history.Add("cmd1", projectsDir)

	// Browse code/ dir.
	app.lockedCommand = Entry{ID: "cmd1", Label: "fake", Meta: "fake"}
	app.mode.Set(modePath)
	app.Input.SetText("~/code/")
	app.rebuildFiltered()

	// The list must NOT contain the projects history entry.
	for i := 0; ; i++ {
		e, ok := app.List.EntryAtForTest(i)
		if !ok {
			break
		}
		if strings.Contains(e.Label, "projects") || strings.Contains(e.ID, "projects") {
			t.Errorf("history entry for projects/ leaked into code/ browsing: %v", e)
		}
	}
}

func TestRebuildFiltered_NoDuplicateEntries(t *testing.T) {
	// Verify that rebuildFiltered produces no duplicate entries (by label or ID).
	home := t.TempDir()
	t.Setenv("HOME", home)

	// Create a realistic directory structure.
	projectsDir := filepath.Join(home, "projects")
	docsDir := filepath.Join(home, "documents")
	os.Mkdir(projectsDir, 0755)
	os.Mkdir(docsDir, 0755)
	os.Mkdir(filepath.Join(projectsDir, "api"), 0755)
	os.Mkdir(filepath.Join(projectsDir, "cli"), 0755)
	os.WriteFile(filepath.Join(home, "notes.txt"), []byte("x"), 0644)

	app, err := New(Config{Modes: []Mode{&fakeInternalMode{}}})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { app.Input.SetText("") }()

	// Add multiple history entries for the same command.
	app.pathMode.history.Add("cmd1", projectsDir)                       // dir at home level
	app.pathMode.history.Add("cmd1", filepath.Join(projectsDir, "api")) // subdir
	app.pathMode.history.Add("cmd1", docsDir)                           // sibling dir
	app.pathMode.history.Add("cmd1", filepath.Join(home, "notes.txt"))  // file
	app.pathMode.history.Add("cmd1", projectsDir)                       // re-add (dup in history) — Add dedup handles this

	// Browse home.
	app.lockedCommand = Entry{ID: "cmd1", Label: "fake", Meta: "fake"}
	app.mode.Set(modePath)
	app.Input.SetText("~/")
	app.rebuildFiltered()

	// Collect all labels and IDs, check for duplicates.
	seenLabel := make(map[string]bool)
	seenID := make(map[string]bool)
	var entries []Entry
	for i := 0; ; i++ {
		e, ok := app.List.EntryAtForTest(i)
		if !ok {
			break
		}
		entries = append(entries, e)
		if seenLabel[e.Label] {
			t.Errorf("duplicate label: %q (ID=%q)", e.Label, e.ID)
		}
		if seenID[e.ID] {
			t.Errorf("duplicate ID: %q (Label=%q)", e.ID, e.Label)
		}
		seenLabel[e.Label] = true
		seenID[e.ID] = true
	}

	t.Logf("entries at ~/ :")
	for _, e := range entries {
		t.Logf("  label=%q id=%q", e.Label, e.ID)
	}

	// Verify projects/ history entry appears (it's under home).
	// The history entry for projects (Label="~/projects") has the same ID
	// as the dir entry (Label="projects/") after dedup — only one should appear.
	foundProjects := false
	for _, e := range entries {
		if e.Label == "projects/" {
			foundProjects = true
		}
	}
	if !foundProjects {
		t.Error("expected projects/ entry at ~/")
	}

	// api/ should appear as a history entry (under projects/).
	// But isUnderDir("/home/user/projects/api", "/home/user") = true, so it should appear.
	foundAPI := false
	for _, e := range entries {
		if strings.Contains(e.Label, "api") {
			foundAPI = true
		}
	}
	if !foundAPI {
		t.Error("expected api/ history entry at ~/ (it's under home)")
	}

	// ─── Now browse ~/projects/ — deeper level ───
	app.Input.SetText("~/projects/")
	app.rebuildFiltered()

	seenLabel2 := make(map[string]bool)
	seenID2 := make(map[string]bool)
	var entries2 []Entry
	for i := 0; ; i++ {
		e, ok := app.List.EntryAtForTest(i)
		if !ok {
			break
		}
		entries2 = append(entries2, e)
		if seenLabel2[e.Label] {
			t.Errorf("duplicate label at ~/projects/: %q (ID=%q)", e.Label, e.ID)
		}
		if seenID2[e.ID] {
			t.Errorf("duplicate ID at ~/projects/: %q (Label=%q)", e.ID, e.Label)
		}
		seenLabel2[e.Label] = true
		seenID2[e.ID] = true
	}
	t.Logf("entries at ~/projects/ :")
	for _, e := range entries2 {
		t.Logf("  label=%q id=%q", e.Label, e.ID)
	}
}

func TestRebuildFiltered_HistoryExcludesSiblingMatchedByTypedLeaf(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	baseDir := filepath.Join(home, "path")
	oldDir := filepath.Join(baseDir, "old")
	if err := os.MkdirAll(oldDir, 0o755); err != nil {
		t.Fatal(err)
	}
	wrongPath := filepath.Join(oldDir, "new-note.txt")
	if err := os.WriteFile(wrongPath, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	app, err := New(Config{Modes: []Mode{&fakeInternalMode{}}})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { app.Input.SetText("") }()

	app.pathMode.history.Add("cmd1", wrongPath)
	app.lockedCommand = Entry{ID: "cmd1", Label: "fake", Meta: "fake"}
	app.mode.Set(modePath)
	app.Input.SetText("~/path/new")
	app.rebuildFiltered()

	for i := 0; ; i++ {
		e, ok := app.List.EntryAtForTest(i)
		if !ok {
			break
		}
		if normalizePathID(e.ID) == wrongPath || strings.Contains(e.Label, "old/new-note") {
			t.Fatalf("history outside typed path leaked into results: %#v", e)
		}
	}
}

func TestRebuildFiltered_HistoryIncludesDescendantInsideTypedPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	nestedDir := filepath.Join(home, "path", "new", "nested")
	if err := os.MkdirAll(nestedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	insidePath := filepath.Join(nestedDir, "note.txt")
	if err := os.WriteFile(insidePath, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	app, err := New(Config{Modes: []Mode{&fakeInternalMode{}}})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { app.Input.SetText("") }()

	app.pathMode.history.Add("cmd1", insidePath)
	app.lockedCommand = Entry{ID: "cmd1", Label: "fake", Meta: "fake"}
	app.mode.Set(modePath)
	app.Input.SetText("~/path/new/")
	app.rebuildFiltered()

	for i := 0; ; i++ {
		e, ok := app.List.EntryAtForTest(i)
		if !ok {
			break
		}
		if normalizePathID(e.ID) == insidePath {
			return
		}
	}
	t.Fatalf("missing history descendant inside typed path %q", insidePath)
}

func TestRebuildFiltered_DeduplicatesHistoryAndDirectoryByNormalizedPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	projectsDir := filepath.Join(home, "projects")
	if err := os.Mkdir(projectsDir, 0o755); err != nil {
		t.Fatal(err)
	}

	app, err := New(Config{Modes: []Mode{&fakeInternalMode{}}})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { app.Input.SetText("") }()

	app.pathMode.history.Add("cmd1", projectsDir+string(filepath.Separator))
	app.lockedCommand = Entry{ID: "cmd1", Label: "fake", Meta: "fake"}
	app.mode.Set(modePath)
	app.Input.SetText("~/")
	app.rebuildFiltered()

	count := 0
	for i := 0; ; i++ {
		e, ok := app.List.EntryAtForTest(i)
		if !ok {
			break
		}
		if normalizePathID(e.ID) == projectsDir {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("projects entry count = %d, want 1", count)
	}
}

// fakeClipboard records the last value written so tests can assert calc copy.
type fakeClipboard struct {
	written string
	called  bool
	err     error
}

func (f *fakeClipboard) WriteText(s string) error {
	f.called = true
	f.written = s
	return f.err
}

func TestRebuildFiltered_CalcResultIsFirstItem(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	app := newInternalTestApp(t, &fakeInternalMode{})

	app.query.Set("1+1")
	app.rebuildFiltered()

	e, ok := app.List.EntryAtForTest(0)
	if !ok {
		t.Fatal("missing first entry")
	}
	if e.Kind != kindCalc {
		t.Fatalf("first entry kind = %q, want %q", e.Kind, kindCalc)
	}
	if e.Label != "1+1" {
		t.Fatalf("first entry label (expression) = %q, want %q", e.Label, "1+1")
	}
	if e.Meta != "2" {
		t.Fatalf("first entry meta (result) = %q, want %q", e.Meta, "2")
	}
	if e.Badge != "result" {
		t.Errorf("calc badge = %q, want result", e.Badge)
	}
}

func TestRebuildFiltered_CalcAcceptsLocaleFormats(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	app := newInternalTestApp(t, &fakeInternalMode{})

	cases := map[string]string{
		"1+1":          "2",
		"1.001+1.002":  "2.003",
		"1,00 + 1.00":  "2.00",
		"1.234,56":     "1234.56",
		"1,000":        "1000",       // comma thousands disambiguation
		"1.000.000,23": "1000000.23", // dot thousands + comma decimal
	}
	for query, want := range cases {
		app.query.Set(query)
		app.rebuildFiltered()
		e, ok := app.List.EntryAtForTest(0)
		if !ok || e.Kind != kindCalc {
			t.Fatalf("query %q: missing calc first item", query)
		}
		if e.Label != query {
			t.Errorf("query %q: calc label (expression) = %q, want %q", query, e.Label, query)
		}
		if e.Meta != want {
			t.Errorf("query %q: calc meta (result) = %q, want %q", query, e.Meta, want)
		}
	}
}

func TestRebuildFiltered_NonExpressionHasNoCalcEntry(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	app := newInternalTestApp(t, &fakeInternalMode{})

	app.query.Set("1/0")
	app.rebuildFiltered()
	for i := 0; ; i++ {
		e, ok := app.List.EntryAtForTest(i)
		if !ok {
			break
		}
		if e.Kind == kindCalc {
			t.Fatalf("calc entry leaked for invalid expression: %+v", e)
		}
	}
}

func TestExecuteSelection_CalcCopiesResultToClipboard(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	app := newInternalTestApp(t, &fakeInternalMode{})
	cb := &fakeClipboard{}
	app.clipboard = cb

	app.query.Set("1+1")
	app.rebuildFiltered()

	app.executeSelection()

	if !cb.called {
		t.Fatal("clipboard not written")
	}
	if cb.written != "2" {
		t.Fatalf("clipboard written = %q, want %q", cb.written, "2")
	}
}

func TestCopyCalcResult_WriteErrorDoesNotPanic(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	app := newInternalTestApp(t, &fakeInternalMode{})
	app.clipboard = &fakeClipboard{err: errors.New("boom")}

	// Should not panic on a write failure.
	app.copyCalcResult("2")
}

func TestCopyCalcResult_NilClipboardIsNoOp(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	app := newInternalTestApp(t, &fakeInternalMode{})
	app.clipboard = nil

	app.copyCalcResult("2") // must not panic
}
