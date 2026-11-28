package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	searchtower "search_tower"
)

func TestDesktopIconRoots(t *testing.T) {
	t.Setenv("HOME", "/home/fixture")
	t.Setenv("XDG_DATA_HOME", "/data")
	t.Setenv("XDG_DATA_DIRS", "/one:/two")
	want := []string{"/data/icons", "/home/fixture/.icons", "/one/icons", "/one/pixmaps", "/two/icons", "/two/pixmaps"}
	if got := desktopIconRoots(); !reflect.DeepEqual(got, want) {
		t.Fatalf("roots=%v", got)
	}
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("XDG_DATA_DIRS", "")
	want = []string{"/home/fixture/.local/share/icons", "/home/fixture/.icons", "/usr/local/share/icons", "/usr/local/share/pixmaps", "/usr/share/icons", "/usr/share/pixmaps"}
	if got := desktopIconRoots(); !reflect.DeepEqual(got, want) {
		t.Fatalf("fallback roots=%v", got)
	}
}

func TestHistoryStartupAndShutdownHelpers(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	path, history := loadHistory()
	if path == "" || len(history) != 0 {
		t.Fatal("missing history should start empty")
	}
	rt := searchtower.NewRuntime(searchtower.DefaultConfig(), []searchtower.HistoryEntry{{Exec: "editor", Count: 2}}, nil)
	saveHistory("", rt)
	saveHistory(path, nil)
	saveHistory(path, rt)
	_, history = loadHistory()
	if len(history) != 1 || history[0].Count != 2 {
		t.Fatalf("history=%+v", history)
	}
	if err := os.WriteFile(path, []byte("invalid"), 0o600); err != nil {
		t.Fatal(err)
	}
	gotPath, history := loadHistory()
	if gotPath != path || len(history) != 0 {
		t.Fatal("bad history should not prevent startup")
	}
	saveHistory(filepath.Join(path, "impossible"), rt)
	t.Setenv("HOME", "")
	gotPath, history = loadHistory()
	if gotPath != "" || len(history) != 0 {
		t.Fatal("missing home should not prevent startup")
	}
}
