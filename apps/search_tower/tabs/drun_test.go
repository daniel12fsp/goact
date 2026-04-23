package tabs

import (
	"os"
	"path/filepath"
	"testing"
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
	if entry.Name != "Firefox" {
		t.Fatalf("name = %q, want Firefox", entry.Name)
	}
	if entry.Exec != "firefox" {
		t.Fatalf("exec = %q, want firefox", entry.Exec)
	}
	if entry.Icon != "firefox" {
		t.Fatalf("icon = %q, want firefox", entry.Icon)
	}
}

func TestDrun_FilterAcrossNameGenericKeywordsCategories(t *testing.T) {
	s := NewDrunTabSource([]DesktopEntry{
		{
			Name:        "Firefox",
			GenericName: "Web Browser",
			Exec:        "firefox",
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
	if len(byName) != 1 || byName[0].Label != "Firefox" {
		t.Fatalf("name filter mismatch: %+v", byName)
	}

	byGeneric := s.Filter("terminal")
	if len(byGeneric) != 1 || byGeneric[0].Label != "Alacritty" {
		t.Fatalf("generic filter mismatch: %+v", byGeneric)
	}

	byKeyword := s.Filter("browser")
	if len(byKeyword) != 1 || byKeyword[0].Label != "Firefox" {
		t.Fatalf("keyword filter mismatch: %+v", byKeyword)
	}

	byCategory := s.Filter("network")
	if len(byCategory) != 1 || byCategory[0].Label != "Firefox" {
		t.Fatalf("category filter mismatch: %+v", byCategory)
	}
}

func TestDrun_OnSelectInvokesLauncher(t *testing.T) {
	launched := ""
	s := NewDrunTabSource([]DesktopEntry{{Name: "Firefox", Exec: "firefox"}}, func(exec string) error {
		launched = exec
		return nil
	})

	items := s.GetItems()
	if len(items) != 1 {
		t.Fatalf("items len = %d, want 1", len(items))
	}
	s.OnSelect(items[0])
	if launched != "firefox" {
		t.Fatalf("launched = %q, want firefox", launched)
	}
}
