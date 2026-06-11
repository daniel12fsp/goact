package app_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	searchtower "toolkit/apps/searchtower/app"
	"toolkit/flex"
	"toolkit/ui"
)

// ── Filter tests ──

func TestFilter_Empty(t *testing.T) {
	t.Parallel()
	entries := []searchtower.Entry{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
	}
	result := searchtower.Filter("", entries)
	if len(result) != 2 {
		t.Fatalf("got %d results, want 2", len(result))
	}
	if result[0].Label != "Alpha" || result[0].Score != 0 {
		t.Errorf("first entry: %q score=%d, want Alpha/0", result[0].Label, result[0].Score)
	}
}

func TestFilter_ExactMatch(t *testing.T) {
	t.Parallel()
	entries := []searchtower.Entry{
		{ID: "1", Label: "Firefox"},
		{ID: "2", Label: "Terminal"},
		{ID: "3", Label: "Files"},
	}
	result := searchtower.Filter("fire", entries)
	if len(result) != 1 {
		t.Fatalf("got %d results, want 1", len(result))
	}
	if result[0].Label != "Firefox" {
		t.Errorf("got %q, want Firefox", result[0].Label)
	}
}

func TestFilter_Tokenized(t *testing.T) {
	t.Parallel()
	entries := []searchtower.Entry{
		{ID: "1", Label: "Firefox"},
		{ID: "2", Label: "File Manager"},
	}
	// "file man" — each token matches a different entry's label parts.
	// Only "File Manager" matches both tokens.
	result := searchtower.Filter("file man", entries)
	if len(result) != 1 {
		t.Fatalf("got %d results, want 1", len(result))
	}
	if result[0].Label != "File Manager" {
		t.Errorf("got %q, want File Manager", result[0].Label)
	}
}

func TestFilter_NoMatch(t *testing.T) {
	t.Parallel()
	entries := []searchtower.Entry{
		{ID: "1", Label: "Firefox"},
		{ID: "2", Label: "Terminal"},
	}
	result := searchtower.Filter("xyzzy", entries)
	if len(result) != 0 {
		t.Fatalf("got %d results, want 0", len(result))
	}
}

func TestFilter_Ranking(t *testing.T) {
	t.Parallel()
	entries := []searchtower.Entry{
		{ID: "c", Label: "Chrome Remote Desktop"},
		{ID: "a", Label: "Chrome"},
		{ID: "b", Label: "Google Chrome"},
	}
	result := searchtower.Filter("chrome", entries)
	if len(result) != 3 {
		t.Fatalf("got %d results, want 3", len(result))
	}
	// "Chrome" should rank highest (exact match at position 0).
	if result[0].Label != "Chrome" {
		t.Errorf("first = %q, want Chrome", result[0].Label)
	}
}

func TestFilter_MetaSearch(t *testing.T) {
	t.Parallel()
	entries := []searchtower.Entry{
		{ID: "1", Label: "Text Editor", Meta: "gedit"},
		{ID: "2", Label: "Terminal", Meta: "alacritty"},
	}
	result := searchtower.Filter("gedit", entries)
	if len(result) != 1 {
		t.Fatalf("got %d results, want 1", len(result))
	}
	if result[0].Label != "Text Editor" {
		t.Errorf("got %q, want Text Editor", result[0].Label)
	}
}

// ── SearchInput tests ──

func TestSearchInput_New(t *testing.T) {
	t.Parallel()
	si := searchtower.NewSearchInput("search...")
	if si == nil {
		t.Fatal("NewSearchInput returned nil")
	}
}

func TestSearchInput_NodeIdentity(t *testing.T) {
	t.Parallel()
	si := searchtower.NewSearchInput("search...")
	const want = "search-tower:input"
	if id := si.NodeIdentity(); id != want {
		t.Errorf("NodeIdentity = %q, want %q", id, want)
	}
}

func TestSearchInput_Binding(t *testing.T) {
	t.Parallel()
	si := searchtower.NewSearchInput("search...")

	b := si.Binding()
	if b == nil {
		t.Fatal("Binding returned nil")
	}
	if b.Text() != "" {
		t.Errorf("initial text = %q, want empty", b.Text())
	}
}

// ── ResultList tests ──

func TestResultList_New(t *testing.T) {
	t.Parallel()
	rl := searchtower.NewResultList(400)
	if rl == nil {
		t.Fatal("NewResultList returned nil")
	}
}

func TestResultList_SetEntries(t *testing.T) {
	t.Parallel()
	rl := searchtower.NewResultList(400)
	entries := []searchtower.RankedEntry{
		{Entry: searchtower.Entry{ID: "1", Label: "Alpha"}, Score: 10},
		{Entry: searchtower.Entry{ID: "2", Label: "Beta"}, Score: 5},
	}
	rl.SetEntries(entries)

	e, ok := rl.Selected()
	if !ok {
		t.Fatal("no selection after SetEntries")
	}
	if e.Label != "Alpha" {
		t.Errorf("selected = %q, want Alpha", e.Label)
	}
}

func TestResultList_MoveSelection(t *testing.T) {
	t.Parallel()
	rl := searchtower.NewResultList(400)
	entries := []searchtower.RankedEntry{
		{Entry: searchtower.Entry{ID: "1", Label: "Alpha"}, Score: 10},
		{Entry: searchtower.Entry{ID: "2", Label: "Beta"}, Score: 5},
		{Entry: searchtower.Entry{ID: "3", Label: "Gamma"}, Score: 5},
	}
	rl.SetEntries(entries)

	rl.MoveSelection(1)
	e, _ := rl.Selected()
	if e.Label != "Beta" {
		t.Errorf("after move +1, selected = %q, want Beta", e.Label)
	}

	rl.MoveSelection(-1)
	e, _ = rl.Selected()
	if e.Label != "Alpha" {
		t.Errorf("after move -1, selected = %q, want Alpha", e.Label)
	}
}

func TestResultList_MoveSelection_WrapAround(t *testing.T) {
	t.Parallel()
	rl := searchtower.NewResultList(400)
	entries := []searchtower.RankedEntry{
		{Entry: searchtower.Entry{ID: "1", Label: "Alpha"}, Score: 10},
		{Entry: searchtower.Entry{ID: "2", Label: "Beta"}, Score: 5},
		{Entry: searchtower.Entry{ID: "3", Label: "Gamma"}, Score: 3},
	}
	rl.SetEntries(entries)

	// Wrap from top to last.
	rl.MoveSelection(-1)
	e, _ := rl.Selected()
	if e.Label != "Gamma" {
		t.Errorf("after move -1 at top, selected = %q, want Gamma", e.Label)
	}

	// Wrap from last to first.
	rl.MoveSelection(1)
	e, _ = rl.Selected()
	if e.Label != "Alpha" {
		t.Errorf("after move +1 at bottom, selected = %q, want Alpha", e.Label)
	}
}

func TestResultList_Empty(t *testing.T) {
	t.Parallel()
	rl := searchtower.NewResultList(400)
	_, ok := rl.Selected()
	if ok {
		t.Fatal("expected no selection on empty list")
	}
}

// ── SearchTower tests ──

func TestSearchTower_New(t *testing.T) {
	t.Parallel()
	st := searchtower.NewSearchTower(
		searchtower.NewRunMode(),
	)
	if st == nil {
		t.Fatal("NewSearchTower returned nil")
	}
}

func TestSearchTower_DefaultSize(t *testing.T) {
	t.Parallel()
	st := searchtower.NewSearchTower(
		searchtower.NewRunMode(),
	)
	w, h := st.DefaultSize()
	if w != "600px" || h != "600px" {
		t.Errorf("DefaultSize = (%q, %q), want (600px, 600px)", w, h)
	}
}

func TestSearchTower_NodeIdentity(t *testing.T) {
	t.Parallel()
	st := searchtower.NewSearchTower(
		searchtower.NewRunMode(),
	)
	if id := st.NodeIdentity(); id != "search-tower" {
		t.Errorf("NodeIdentity = %q, want search-tower", id)
	}
}

func TestSearchTower_Close(t *testing.T) {
	t.Parallel()
	st := searchtower.NewSearchTower(
		searchtower.NewRunMode(),
	)
	if err := st.Close(); err != nil {
		t.Errorf("Close: %v", err)
	}
}

func TestSearchTower_Render(t *testing.T) {
	t.Parallel()
	st := searchtower.NewSearchTower(
		searchtower.NewRunMode(),
	)
	vp := flex.Rect{Width: 640, Height: 480}
	node := st.Render(vp)
	if node == nil {
		t.Fatal("Render returned nil")
	}
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children (input bar + list), got %d", len(node.Children))
	}
	// First child: input bar row
	first := node.Children[0].(*ui.Node)
	if first.Kind != ui.KindRow {
		t.Errorf("first child kind = %v, want KindRow", first.Kind)
	}
	// Second child: list view
	second := node.Children[1].(*ui.Node)
	if second.Kind != ui.KindView {
		t.Errorf("second child kind = %v, want KindView", second.Kind)
	}
}

func TestSearchTower_Input(t *testing.T) {
	t.Parallel()
	st := searchtower.NewSearchTower(
		searchtower.NewRunMode(),
	)
	if si := st.Input(); si == nil {
		t.Fatal("Input returned nil")
	}
}

func TestSearchTower_List(t *testing.T) {
	t.Parallel()
	st := searchtower.NewSearchTower(
		searchtower.NewRunMode(),
	)
	if rl := st.List(); rl == nil {
		t.Fatal("List returned nil")
	}
}

// ── drun mode tests ──

func TestDrunMode_Name(t *testing.T) {
	t.Parallel()
	m := searchtower.NewDrunMode()
	if m.Name() != "drun" {
		t.Errorf("Name = %q, want drun", m.Name())
	}
}

// ── run mode tests ──

func TestRunMode_Name(t *testing.T) {
	t.Parallel()
	m := searchtower.NewRunMode()
	if m.Name() != "run" {
		t.Errorf("Name = %q, want run", m.Name())
	}
}

func TestRunMode_Entries(t *testing.T) {
	// Not parallel — modifies PATH.
	m := searchtower.NewRunMode()
	entries, err := m.Entries()
	if err != nil {
		t.Fatalf("Entries: %v", err)
	}
	_ = entries
	// At minimum, entries is non-nil (may be empty on restricted systems).
	if entries == nil {
		t.Error("Entries returned nil slice")
	}
}

// ── Fake mode for testing ──

type fakeMode struct {
	name    string
	entries []searchtower.Entry
	err     error
}

func (m *fakeMode) Name() string                          { return m.name }
func (m *fakeMode) Entries() ([]searchtower.Entry, error) { return m.entries, m.err }
func (m *fakeMode) Execute(entry searchtower.Entry) error { return nil }

func TestSearchTower_WithFakeMode(t *testing.T) {
	t.Parallel()
	fm := &fakeMode{
		name: "fake",
		entries: []searchtower.Entry{
			{ID: "1", Label: "Test App"},
		},
	}
	st := searchtower.NewSearchTower(fm)
	rl := st.List()
	e, ok := rl.Selected()
	if !ok {
		t.Fatal("no selection after init")
	}
	if e.Label != "Test App" {
		t.Errorf("selected = %q, want Test App", e.Label)
	}
}

// ── Desktop file parsing test ──

func TestDesktopFileParsing(t *testing.T) {
	// Not parallel — creates temp file.
	td := t.TempDir()

	// Create a resolvable icon file so resolveIconPath finds it.
	iconPath := filepath.Join(td, "test-icon.png")
	if err := os.WriteFile(iconPath, []byte("fake-png"), 0644); err != nil {
		t.Fatal(err)
	}

	desktopPath := filepath.Join(td, "test-app.desktop")
	content := fmt.Sprintf("[Desktop Entry]\nName=TestApp\nExec=testapp %%F\nIcon=%s\n", iconPath)
	if err := os.WriteFile(desktopPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	entries, err := searchtower.ParseDesktopFileForTest(desktopPath)
	if err != nil {
		t.Fatalf("ParseDesktopFileForTest: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	e := entries[0]
	if e.Label != "TestApp" {
		t.Errorf("Label = %q, want TestApp", e.Label)
	}
	if e.Meta != "testapp" {
		t.Errorf("Meta (exec) = %q, want testapp", e.Meta)
	}
	if e.Icon != iconPath {
		t.Errorf("Icon = %q, want %q", e.Icon, iconPath)
	}
}

func TestDesktopFileParsing_MissingIcon(t *testing.T) {
	t.Parallel()
	td := t.TempDir()
	desktopPath := filepath.Join(td, "no-icon.desktop")
	content := "[Desktop Entry]\nName=NoIconApp\nExec=noiconapp\nIcon=nonexistent\n"
	if err := os.WriteFile(desktopPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	entries, err := searchtower.ParseDesktopFileForTest(desktopPath)
	if err != nil {
		t.Fatalf("ParseDesktopFileForTest: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if entries[0].Icon != "" {
		t.Errorf("Icon = %q, want empty (unresolvable)", entries[0].Icon)
	}
}

func TestDrunModeResolvesIconsFromXDGDataDirs(t *testing.T) {
	td := t.TempDir()
	home := t.TempDir()
	t.Setenv("XDG_DATA_DIRS", td)
	t.Setenv("HOME", home)

	appDir := filepath.Join(td, "applications")
	iconDir := filepath.Join(td, "icons", "hicolor", "256x256", "apps")
	if err := os.MkdirAll(appDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(iconDir, 0755); err != nil {
		t.Fatal(err)
	}

	iconPath := filepath.Join(iconDir, "com.example.App.png")
	if err := os.WriteFile(iconPath, []byte("fake-png"), 0644); err != nil {
		t.Fatal(err)
	}
	desktopPath := filepath.Join(appDir, "com.example.App.desktop")
	content := "[Desktop Entry]\nName=Example App\nExec=example\nIcon=com.example.App\n"
	if err := os.WriteFile(desktopPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	entries, err := searchtower.NewDrunMode().Entries()
	if err != nil {
		t.Fatalf("Entries: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("entries len = %d, want 1", len(entries))
	}
	if entries[0].Icon != iconPath {
		t.Fatalf("Icon = %q, want %q", entries[0].Icon, iconPath)
	}
}

func TestDesktopFileParsing_Invalid(t *testing.T) {
	t.Parallel()
	td := t.TempDir()
	desktopPath := filepath.Join(td, "no-name.desktop")
	content := "[Desktop Entry]\nExec=something\n"
	if err := os.WriteFile(desktopPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	entries, err := searchtower.ParseDesktopFileForTest(desktopPath)
	if err != nil {
		t.Fatalf("ParseDesktopFileForTest: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected 0 entries (no Name), got %d", len(entries))
	}
}

// ── Filter match range tests ──

func TestFilter_MatchRanges(t *testing.T) {
	t.Parallel()
	entries := []searchtower.Entry{
		{ID: "1", Label: "Firefox"},
		{ID: "2", Label: "Terminal"},
	}
	result := searchtower.Filter("fire", entries)
	if len(result) != 1 {
		t.Fatalf("got %d results, want 1", len(result))
	}
	r := result[0]
	if len(r.Ranges) != 1 {
		t.Fatalf("got %d ranges, want 1", len(r.Ranges))
	}
	// "fire" matches "Fire" in "Firefox" (case-insensitive).
	if r.Label[r.Ranges[0].Start:r.Ranges[0].End] != "Fire" {
		t.Errorf("matched segment = %q, want Fire", r.Label[r.Ranges[0].Start:r.Ranges[0].End])
	}
}

func TestFilter_MatchRanges_MultipleTokens(t *testing.T) {
	t.Parallel()
	entries := []searchtower.Entry{
		{ID: "1", Label: "File Manager"},
	}
	result := searchtower.Filter("file man", entries)
	if len(result) != 1 {
		t.Fatalf("got %d results, want 1", len(result))
	}
	r := result[0]
	if len(r.Ranges) != 2 {
		t.Fatalf("got %d ranges, want 2", len(r.Ranges))
	}
}

func TestFilter_MatchRanges_EmptyQuery(t *testing.T) {
	t.Parallel()
	entries := []searchtower.Entry{
		{ID: "1", Label: "Firefox"},
	}
	result := searchtower.Filter("", entries)
	if len(result) != 1 {
		t.Fatalf("got %d results, want 1", len(result))
	}
	if len(result[0].Ranges) != 0 {
		t.Errorf("got %d ranges, want 0 for empty query", len(result[0].Ranges))
	}
}

// ── mergeRanges tests (via exported test helpers not available; tested via highlightLabel) ──

// ── Benchmark ──
func BenchmarkFilter(b *testing.B) {
	entries := make([]searchtower.Entry, 200)
	for i := 0; i < 200; i++ {
		entries[i] = searchtower.Entry{
			ID:    fmt.Sprintf("%d", i),
			Label: fmt.Sprintf("Application %d", i),
		}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		searchtower.Filter("app 10", entries)
	}
}
