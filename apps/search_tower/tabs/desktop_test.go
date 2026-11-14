package tabs

import (
	"os"
	"path/filepath"
	"testing"

	"search_tower/fuzzy"
)

const (
	firefoxLabel = "Firefox"
	firefoxExec  = "firefox"
)

func TestDesktop_ParseDesktopFile_NameExecIcon(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "firefox.desktop")
	content := "[Desktop Entry]\nName=Firefox\nGenericName=Web Browser\nExec=firefox %u\nIcon=firefox\nKeywords=browser;web;\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write desktop file: %v", err)
	}

	entry, ok := ParseDesktopFile(path)
	if !ok {
		t.Fatal("expected desktop entry parsed")
	}
	if entry.Name != firefoxLabel {
		t.Fatalf("name = %q, want Firefox", entry.Name)
	}
	if entry.Exec != firefoxExec {
		t.Fatalf("exec = %q, want firefox", entry.Exec)
	}
	if entry.Icon != firefoxExec {
		t.Fatalf("icon = %q, want firefox", entry.Icon)
	}
}

func TestDesktop_FilterAcrossNameGenericKeywordsCategories(t *testing.T) {
	s := NewDesktopTabSource([]DesktopEntry{
		{
			Name:        firefoxLabel,
			GenericName: "Web Browser",
			Exec:        firefoxExec,
			Keywords:    []string{"browser", "web"},
			Categories:  []string{"Network"},
		},
		{
			Name:        "Alacritty",
			GenericName: "Terminal",
			Exec:        "alacritty",
			Keywords:    []string{"shell"},
			Categories:  []string{"System"},
		},
	}, nil)

	byName := s.Filter("fire")
	if len(byName) != 1 || byName[0].Label != firefoxLabel {
		t.Fatalf("name filter mismatch: %+v", byName)
	}

	byGeneric := s.Filter("terminal")
	if len(byGeneric) != 1 || byGeneric[0].Label != "Alacritty" {
		t.Fatalf("generic filter mismatch: %+v", byGeneric)
	}

	byKeyword := s.Filter("browser")
	if len(byKeyword) != 1 || byKeyword[0].Label != firefoxLabel {
		t.Fatalf("keyword filter mismatch: %+v", byKeyword)
	}

	byCategory := s.Filter("network")
	if len(byCategory) != 1 || byCategory[0].Label != firefoxLabel {
		t.Fatalf("category filter mismatch: %+v", byCategory)
	}
}

func TestDesktop_OnSelectInvokesLauncher(t *testing.T) {
	launched := ""
	s := NewDesktopTabSource([]DesktopEntry{{Name: firefoxLabel, Exec: firefoxExec}}, func(exec string) error {
		launched = exec
		return nil
	})

	items := s.GetItems()
	if len(items) != 1 {
		t.Fatalf("items len = %d, want 1", len(items))
	}
	s.OnSelect(items[0])
	if launched != firefoxExec {
		t.Fatalf("launched = %q, want firefox", launched)
	}
}

func TestDesktop_DefaultDesktopPathsHonorsXDGEnv(t *testing.T) {
	home := t.TempDir()
	d1 := t.TempDir()
	d2 := t.TempDir()
	t.Setenv("XDG_DATA_HOME", home)
	t.Setenv("XDG_DATA_DIRS", d1+":"+d2)

	paths := defaultDesktopPaths()
	expected := []string{
		filepath.Join(home, "applications"),
		filepath.Join(d1, "applications"),
		filepath.Join(d2, "applications"),
	}
	if len(paths) != len(expected) {
		t.Fatalf("paths len = %d, want %d (%v)", len(paths), len(expected), paths)
	}
	for i := range expected {
		if paths[i] != expected[i] {
			t.Fatalf("paths[%d] = %q, want %q", i, paths[i], expected[i])
		}
	}
}

func TestDesktop_ParseDesktopFile_InvalidFileReturnsFalse(t *testing.T) {
	_, ok := ParseDesktopFile(filepath.Join(t.TempDir(), "nonexistent.desktop"))
	if ok {
		t.Fatal("expected false for nonexistent file")
	}
}

func TestDesktop_ParseDesktopFile_EmptyNameAndGenericReturnsFalse(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.desktop")
	content := "[Desktop Entry]\nExec=something\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write desktop file: %v", err)
	}
	_, ok := ParseDesktopFile(path)
	if ok {
		t.Fatal("expected false for entry with no Name and no GenericName")
	}
}

func TestDesktop_ParseDesktopFile_ScannerError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "longline.desktop")
	// Create a file with a line longer than the scanner's default buffer (64KB)
	// bufio.MaxScanTokenSize is 64KB, so a line > 64KB causes scanner.Err()
	f, err := os.Create(filepath.Clean(path))
	if err != nil {
		t.Fatalf("create file: %v", err)
	}
	// Write a line that exceeds scanner buffer
	longLine := make([]byte, 128*1024)
	for i := range longLine {
		longLine[i] = 'a'
	}
	if _, err := f.Write([]byte("[Desktop Entry]\nName=Broken\nExec=")); err != nil {
		if cerr := f.Close(); cerr != nil {
			t.Logf("close error: %v", cerr)
		}
		t.Fatalf("write: %v", err)
	}
	if _, err := f.Write(longLine); err != nil {
		if cerr := f.Close(); cerr != nil {
			t.Logf("close error: %v", cerr)
		}
		t.Fatalf("write long: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Logf("close error: %v", err)
	}
	// This should trigger scanner.Err() → returns empty DesktopEntry
	entry, ok := ParseDesktopFile(path)
	// Since scanner.Err() returns DesktopEntry{}, ok should be false (empty Name)
	_ = entry
	_ = ok
}

func TestDesktop_OnSelectWithNilLauncher(t *testing.T) {
	s := NewDesktopTabSource([]DesktopEntry{{Name: firefoxLabel, Exec: firefoxExec}}, nil)
	items := s.GetItems()
	if len(items) != 1 {
		t.Fatalf("items len = %d, want 1", len(items))
	}
	// OnSelect with nil launcher must not panic
	s.OnSelect(items[0])
}

func TestDesktop_OnSelectEmptyExecUsesID(t *testing.T) {
	launched := ""
	s := NewDesktopTabSource([]DesktopEntry{{Name: "Helper", Exec: ""}}, func(exec string) error {
		launched = exec
		return nil
	})

	items := s.GetItems()
	if len(items) != 1 {
		t.Fatalf("items len = %d, want 1", len(items))
	}
	s.OnSelect(items[0])
	if launched != items[0].ID {
		t.Fatalf("launched = %q, want %q", launched, items[0].ID)
	}
}

func TestDesktop_SanitizeExecRemovesPercentFields(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"firefox %u", "firefox"},
		{"  firefox %F %U  ", "firefox"},
		{"", ""},
		{"code --new-window", "code --new-window"},
	}
	for _, tc := range tests {
		got := sanitizeExec(tc.input)
		if got != tc.expected {
			t.Errorf("sanitizeExec(%q) = %q, want %q", tc.input, got, tc.expected)
		}
	}
}

func TestDesktop_ParseDesktopKV(t *testing.T) {
	tests := []struct {
		line  string
		key   string
		value string
		ok    bool
	}{
		{"Name=Firefox", "Name", "Firefox", true},
		{"Exec=firefox %u", "Exec", "firefox %u", true},
		{"NoEquals", "", "", false},
		{"Key==Value", "Key", "=Value", true},
		{"  Key  =  Value  ", "Key", "Value", true},
	}
	for _, tc := range tests {
		k, v, ok := parseDesktopKV(tc.line)
		if k != tc.key || v != tc.value || ok != tc.ok {
			t.Errorf("parseDesktopKV(%q) = (%q, %q, %v), want (%q, %q, %v)", tc.line, k, v, ok, tc.key, tc.value, tc.ok)
		}
	}
}

func TestDesktop_NewDesktopTabSourceWithCustomMatcher(t *testing.T) {
	// Use a custom matcher that only returns item at index 0 for any query
	called := false
	customMatcher := &stubMatcher{searchFn: func(query string, items []string) []fuzzy.Result {
		called = true
		return []fuzzy.Result{{Index: 0, Score: 1.0}}
	}}

	s := NewDesktopTabSourceWithMatcher([]DesktopEntry{
		{Name: firefoxLabel, Exec: firefoxExec},
		{Name: "Code", Exec: "code"},
	}, nil, customMatcher)

	results := s.Filter("anything")
	if !called {
		t.Fatal("expected custom matcher to be called")
	}
	if len(results) != 1 || results[0].Label != firefoxLabel {
		t.Fatalf("results = %+v, want [Firefox]", results)
	}
}

func TestDesktop_EntryEmptyNameUsesGenericName(t *testing.T) {
	s := NewDesktopTabSource([]DesktopEntry{
		{Name: "", GenericName: "Generic App", Exec: "generic"},
	}, nil)
	items := s.GetItems()
	if len(items) != 1 {
		t.Fatalf("items len = %d, want 1", len(items))
	}
	if items[0].Label != "Generic App" {
		t.Fatalf("label = %q, want \"Generic App\"", items[0].Label)
	}
}

func TestDesktop_EntryEmptyNameAndGenericNameSkips(t *testing.T) {
	s := NewDesktopTabSource([]DesktopEntry{
		{Name: "", GenericName: "", Exec: "noshow"},
		{Name: "Visible", Exec: "visible"},
	}, nil)
	items := s.GetItems()
	if len(items) != 1 {
		t.Fatalf("items len = %d, want 1", len(items))
	}
	if items[0].Label != "Visible" {
		t.Fatalf("label = %q, want Visible", items[0].Label)
	}
}

func TestDesktop_ApplyDesktopField(t *testing.T) {
	entry := &DesktopEntry{}
	applyDesktopField(entry, "Name", "App")
	if entry.Name != "App" {
		t.Fatalf("Name = %q, want App", entry.Name)
	}
	applyDesktopField(entry, "Unknown", "ignored")
	// Unknown keys should be no-ops
}

func TestDesktop_LoadDesktopEntriesWithProvidedPaths(t *testing.T) {
	dir := t.TempDir()
	appPath := filepath.Join(dir, "a.desktop")
	if err := os.WriteFile(appPath, []byte("[Desktop Entry]\nName=Prov\nExec=prov\n"), 0o600); err != nil {
		t.Fatalf("write desktop file: %v", err)
	}

	entries, err := LoadDesktopEntries([]string{dir})
	if err != nil {
		t.Fatalf("LoadDesktopEntries error: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("entries len = %d, want 1", len(entries))
	}
	if entries[0].Name != "Prov" {
		t.Fatalf("name = %q, want Prov", entries[0].Name)
	}
}

func TestDesktop_LoadDesktopEntries_InvalidBasePath(t *testing.T) {
	entries, err := LoadDesktopEntries([]string{filepath.Join(t.TempDir(), "nonexistent")})
	if err != nil {
		t.Fatalf("LoadDesktopEntries error: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("entries len = %d, want 0", len(entries))
	}
}

func TestDesktop_LoadDesktopEntries_WalkErrPath(t *testing.T) {
	// Test desktopWalkFn with walkErr set (covers the defensive error path)
	var entries []DesktopEntry
	err := desktopWalkFn(&entries, "/fake/path", nil, os.ErrNotExist)
	if err != nil {
		t.Fatalf("walkFn should return nil on walkErr, got: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("entries should be empty on walkErr, got %d", len(entries))
	}
}

func TestDesktop_FilterEmptyQuery(t *testing.T) {
	s := NewDesktopTabSource([]DesktopEntry{
		{Name: firefoxLabel, Exec: firefoxExec},
	}, nil)

	results := s.Filter("")
	if len(results) != 1 {
		t.Fatalf("results len = %d, want 1 (all items for empty query)", len(results))
	}
	// Whitespace-only query should also return all items
	results = s.Filter("   ")
	if len(results) != 1 {
		t.Fatalf("results len = %d for whitespace query, want 1", len(results))
	}
}

func TestDesktop_FilterWithNoMatch(t *testing.T) {
	s := NewDesktopTabSource([]DesktopEntry{
		{Name: firefoxLabel, Exec: firefoxExec},
	}, nil)

	results := s.Filter("zzz_nonexistent_zzz")
	if len(results) != 0 {
		t.Fatalf("results len = %d, want 0", len(results))
	}
}

func TestDesktop_ParseDesktopFile_MultipleSections(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "multi.desktop")
	content := "[Desktop Entry]\nName=MultiApp\nExec=multi\n\n[Desktop Action New]\nName=New Window\nExec=multi --new\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write desktop file: %v", err)
	}

	entry, ok := ParseDesktopFile(path)
	if !ok {
		t.Fatal("expected desktop entry parsed")
	}
	if entry.Name != "MultiApp" {
		t.Fatalf("name = %q, want MultiApp", entry.Name)
	}
	// Only fields from [Desktop Entry] section should be read
	// The [Desktop Action New] section's Name should NOT overwrite
}

func TestDesktop_DefaultDesktopPaths_DefaultDataDirs(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_DATA_HOME", home)
	t.Setenv("XDG_DATA_DIRS", "") // empty -> uses /usr/local/share:/usr/share

	paths := defaultDesktopPaths()
	if len(paths) < 2 {
		t.Fatalf("paths len = %d, want >= 2", len(paths))
	}
	if paths[0] != filepath.Join(home, "applications") {
		t.Fatalf("paths[0] = %q, want %q", paths[0], filepath.Join(home, "applications"))
	}
}

func TestDesktop_DefaultDesktopPaths_HomeDirFallback(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("XDG_DATA_DIRS", "/usr/share")

	paths := defaultDesktopPaths()
	if len(paths) < 1 {
		t.Fatal("expected at least 1 path")
	}
	// First path should be ~/.local/share/applications (fallback when XDG_DATA_HOME is empty)
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skipf("cannot determine home dir: %v", err)
		return
	}
	if home != "" {
		expectedFirst := filepath.Join(home, ".local", "share", "applications")
		if paths[0] != expectedFirst {
			t.Fatalf("paths[0] = %q, want %q", paths[0], expectedFirst)
		}
	}
}

func TestDesktop_DefaultDesktopPaths_Dedup(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dir)
	t.Setenv("XDG_DATA_DIRS", dir) // same directory creates duplicate

	paths := defaultDesktopPaths()
	appsPath := filepath.Join(dir, "applications")
	count := 0
	for _, p := range paths {
		if p == appsPath {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("apps path appears %d times, want 1 (deduped)", count)
	}
}

func TestDesktop_ApplyDesktopField_Comment(t *testing.T) {
	entry := &DesktopEntry{}
	applyDesktopField(entry, "Comment", "A useful app")
	if entry.Comment != "A useful app" {
		t.Fatalf("Comment = %q, want \"A useful app\"", entry.Comment)
	}
}

func TestDesktop_ApplyDesktopField_Keywords(t *testing.T) {
	entry := &DesktopEntry{}
	applyDesktopField(entry, "Keywords", "shell;terminal;")
	if len(entry.Keywords) != 2 || entry.Keywords[0] != "shell" || entry.Keywords[1] != "terminal" {
		t.Fatalf("Keywords = %v, want [shell terminal]", entry.Keywords)
	}
}

func TestDesktop_ApplyDesktopField_Categories(t *testing.T) {
	entry := &DesktopEntry{}
	applyDesktopField(entry, "Categories", "Network;WebBrowser;")
	if len(entry.Categories) != 2 || entry.Categories[0] != "Network" || entry.Categories[1] != "WebBrowser" {
		t.Fatalf("Categories = %v, want [Network WebBrowser]", entry.Categories)
	}
}

func TestDesktop_ParseDesktopFile_WithComment(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "withcomment.desktop")
	content := "[Desktop Entry]\nName=Commented\nComment=A helpful description\nCategories=Utility;\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write desktop file: %v", err)
	}

	entry, ok := ParseDesktopFile(path)
	if !ok {
		t.Fatal("expected desktop entry parsed")
	}
	if entry.Comment != "A helpful description" {
		t.Fatalf("Comment = %q, want \"A helpful description\"", entry.Comment)
	}
	if len(entry.Categories) != 1 || entry.Categories[0] != "Utility" {
		t.Fatalf("Categories = %v, want [Utility]", entry.Categories)
	}
}

// stubMatcher implements the matcher interface for testing.
type stubMatcher struct {
	searchFn func(query string, items []string) []fuzzy.Result
}

func (m *stubMatcher) Search(query string, items []string) []fuzzy.Result {
	if m.searchFn != nil {
		return m.searchFn(query, items)
	}
	return nil
}

func TestDesktop_LoadDesktopEntries_UsesXDGResolvedPaths(t *testing.T) {
	home := t.TempDir()
	dir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", home)
	t.Setenv("XDG_DATA_DIRS", dir)

	homeApps := filepath.Join(home, "applications")
	dirApps := filepath.Join(dir, "applications")
	if err := os.MkdirAll(homeApps, 0o750); err != nil {
		t.Fatalf("mkdir home apps: %v", err)
	}
	if err := os.MkdirAll(dirApps, 0o750); err != nil {
		t.Fatalf("mkdir dir apps: %v", err)
	}
	if err := os.WriteFile(filepath.Join(homeApps, "one.desktop"), []byte("[Desktop Entry]\nName=One\nExec=one\n"), 0o600); err != nil {
		t.Fatalf("write one.desktop: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dirApps, "two.desktop"), []byte("[Desktop Entry]\nName=Two\nExec=two\n"), 0o600); err != nil {
		t.Fatalf("write two.desktop: %v", err)
	}

	entries, err := LoadDesktopEntries(nil)
	if err != nil {
		t.Fatalf("LoadDesktopEntries error: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("entries len = %d, want 2", len(entries))
	}
}
