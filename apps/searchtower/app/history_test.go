package app_test

import (
	"os"
	"path/filepath"
	"testing"

	searchtower "toolkit/apps/searchtower/app"
)

func newHistoryTestEnv(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	// Create the cache dir structure that NewPathHistory expects.
	cacheDir := filepath.Join(home, ".cache", "searchtower")
	if err := os.MkdirAll(cacheDir, 0o700); err != nil {
		t.Fatal(err)
	}
}

func TestPathHistory_New(t *testing.T) {
	newHistoryTestEnv(t)
	h, err := searchtower.NewPathHistory()
	if err != nil {
		t.Fatalf("NewPathHistory: %v", err)
	}
	paths := h.Get("cmd1")
	if len(paths) != 0 {
		t.Errorf("expected empty history, got %v", paths)
	}
}

func TestPathHistory_AddAndGet(t *testing.T) {
	newHistoryTestEnv(t)
	h, _ := searchtower.NewPathHistory()

	h.Add("cmd1", "/home/user/projects")
	h.Add("cmd1", "/home/user/docs")
	h.Add("cmd1", "/home/user/src")

	paths := h.Get("cmd1")
	if len(paths) != 3 {
		t.Fatalf("expected 3 paths, got %d: %v", len(paths), paths)
	}
	// Most recent first.
	if paths[0] != "/home/user/src" {
		t.Errorf("paths[0] = %q, want /home/user/src", paths[0])
	}
	if paths[1] != "/home/user/docs" {
		t.Errorf("paths[1] = %q, want /home/user/docs", paths[1])
	}
	if paths[2] != "/home/user/projects" {
		t.Errorf("paths[2] = %q, want /home/user/projects", paths[2])
	}
}

func TestPathHistory_Deduplicate(t *testing.T) {
	newHistoryTestEnv(t)
	h, _ := searchtower.NewPathHistory()

	h.Add("cmd1", "/a")
	h.Add("cmd1", "/b")
	h.Add("cmd1", "/a") // duplicate → moves to front.

	paths := h.Get("cmd1")
	if len(paths) != 2 {
		t.Fatalf("expected 2 paths after dedup, got %d: %v", len(paths), paths)
	}
	if paths[0] != "/a" {
		t.Errorf("paths[0] = %q, want /a (most recent)", paths[0])
	}
	if paths[1] != "/b" {
		t.Errorf("paths[1] = %q, want /b", paths[1])
	}
}

func TestPathHistory_Cap(t *testing.T) {
	newHistoryTestEnv(t)
	h, _ := searchtower.NewPathHistory()

	// Add 55 unique paths.
	for i := 0; i < 55; i++ {
		h.Add("cmd1", "/path/"+string(rune('a'+i%26))+string(rune('0'+i/26)))
	}
	paths := h.Get("cmd1")
	if len(paths) != 50 {
		t.Errorf("expected cap of 50, got %d", len(paths))
	}
}

func TestPathHistory_SaveAndLoad(t *testing.T) {
	newHistoryTestEnv(t)
	h, _ := searchtower.NewPathHistory()

	h.Add("cmd1", "/a")
	h.Add("cmd2", "/b")
	if err := h.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}

	// Create a new instance that loads from disk.
	h2, err := searchtower.NewPathHistory()
	if err != nil {
		t.Fatalf("NewPathHistory (reload): %v", err)
	}
	if paths := h2.Get("cmd1"); len(paths) != 1 || paths[0] != "/a" {
		t.Errorf("cmd1 after reload: %v, want [/a]", paths)
	}
	if paths := h2.Get("cmd2"); len(paths) != 1 || paths[0] != "/b" {
		t.Errorf("cmd2 after reload: %v, want [/b]", paths)
	}
}

func TestPathHistory_PerCommandIsolation(t *testing.T) {
	newHistoryTestEnv(t)
	h, _ := searchtower.NewPathHistory()

	h.Add("cmdA", "/pathA")
	h.Add("cmdB", "/pathB")

	if paths := h.Get("cmdA"); len(paths) != 1 || paths[0] != "/pathA" {
		t.Errorf("cmdA: %v", paths)
	}
	if paths := h.Get("cmdB"); len(paths) != 1 || paths[0] != "/pathB" {
		t.Errorf("cmdB: %v", paths)
	}
}
