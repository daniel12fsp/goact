package tabs

import (
	"os"
	"path/filepath"
	"testing"
)

const (
	firefoxLabel = "Firefox"
	firefoxExec  = "firefox"
)

func TestDrun_ParseDesktopFile_NameExecIcon(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "firefox.desktop")
	content := "[Desktop Entry]\nName=Firefox\nGenericName=Web Browser\nExec=firefox %u\nIcon=firefox\nKeywords=browser;web;\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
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

func TestDrun_FilterAcrossNameGenericKeywordsCategories(t *testing.T) {
	s := NewDrunTabSource([]DesktopEntry{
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

func TestDrun_OnSelectInvokesLauncher(t *testing.T) {
	launched := ""
	s := NewDrunTabSource([]DesktopEntry{{Name: firefoxLabel, Exec: firefoxExec}}, func(exec string) error {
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

func TestDrun_DefaultDesktopPathsHonorsXDGEnv(t *testing.T) {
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

func TestDrun_LoadDesktopEntries_UsesXDGResolvedPaths(t *testing.T) {
	home := t.TempDir()
	dir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", home)
	t.Setenv("XDG_DATA_DIRS", dir)

	homeApps := filepath.Join(home, "applications")
	dirApps := filepath.Join(dir, "applications")
	if err := os.MkdirAll(homeApps, 0o755); err != nil {
		t.Fatalf("mkdir home apps: %v", err)
	}
	if err := os.MkdirAll(dirApps, 0o755); err != nil {
		t.Fatalf("mkdir dir apps: %v", err)
	}
	if err := os.WriteFile(filepath.Join(homeApps, "one.desktop"), []byte("[Desktop Entry]\nName=One\nExec=one\n"), 0o644); err != nil {
		t.Fatalf("write one.desktop: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dirApps, "two.desktop"), []byte("[Desktop Entry]\nName=Two\nExec=two\n"), 0o644); err != nil {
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
