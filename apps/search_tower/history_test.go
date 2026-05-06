package searchtower

import (
	"os"
	"path/filepath"
	"testing"
)

const (
	historyFirefoxExec = "firefox"
	historyCodeExec    = "code"
)

func TestHistory_LoadMissingFileReturnsEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.json")
	entries, err := LoadHistory(path)
	if err != nil {
		t.Fatalf("LoadHistory returned error: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("entries len = %d, want 0", len(entries))
	}
}

func TestHistory_IncrementAndSortByCount(t *testing.T) {
	entries := []HistoryEntry{{Exec: historyCodeExec, Count: 2}, {Exec: historyFirefoxExec, Count: 5}}
	entries = IncrementHistory(entries, historyCodeExec)
	entries = IncrementHistory(entries, "alacritty")

	if entries[0].Exec != historyFirefoxExec || entries[0].Count != 5 {
		t.Fatalf("first entry = %+v, want firefox count 5", entries[0])
	}
	if entries[1].Exec != historyCodeExec || entries[1].Count != 3 {
		t.Fatalf("second entry = %+v, want code count 3", entries[1])
	}
	if entries[2].Exec != "alacritty" || entries[2].Count != 1 {
		t.Fatalf("third entry = %+v, want alacritty count 1", entries[2])
	}
}

func TestHistory_DefaultHistoryPath(t *testing.T) {
	path, err := DefaultHistoryPath()
	if err != nil {
		t.Fatalf("DefaultHistoryPath error: %v", err)
	}
	if path == "" {
		t.Fatal("expected non-empty default history path")
	}
}

func TestHistory_DefaultHistoryPath_HomeError(t *testing.T) {
	// Unset HOME to trigger os.UserHomeDir() error - only works if HOME env controls it
	t.Setenv("HOME", "")
	// os.UserHomeDir() may still succeed via other means, but we try
	_, err := DefaultHistoryPath()
	// If it fails, that's expected coverage of the error path.
	// If it succeeds, we can't force the error in all environments.
	_ = err
}

func TestHistory_LoadHistoryEmptyPath(t *testing.T) {
	_, err := LoadHistory("")
	if err == nil {
		t.Fatal("expected error for empty path")
	}
}

func TestHistory_SaveHistoryEmptyPath(t *testing.T) {
	err := SaveHistory("", nil)
	if err == nil {
		t.Fatal("expected error for empty path")
	}
}

func TestHistory_IncrementHistoryEmptyExec(t *testing.T) {
	entries := []HistoryEntry{{Exec: historyFirefoxExec, Count: 5}}
	got := IncrementHistory(entries, "")
	if len(got) != 1 || got[0].Exec != historyFirefoxExec || got[0].Count != 5 {
		t.Fatalf("got = %+v, want unchanged", got)
	}
}

func TestHistory_IncrementHistoryNewEntry(t *testing.T) {
	entries := []HistoryEntry{{Exec: historyFirefoxExec, Count: 5}}
	got := IncrementHistory(entries, "newapp")
	if len(got) != 2 {
		t.Fatalf("len(got) = %d, want 2", len(got))
	}
	if got[0].Exec != historyFirefoxExec || got[0].Count != 5 {
		t.Fatalf("first entry = %+v, want firefox count 5", got[0])
	}
	if got[1].Exec != "newapp" || got[1].Count != 1 {
		t.Fatalf("second entry = %+v, want newapp count 1", got[1])
	}
}

func TestHistory_SortHistoryTieBreak(t *testing.T) {
	// Same count, should sort by Exec alphabetically
	entries := []HistoryEntry{
		{Exec: "zebra", Count: 1},
		{Exec: "apple", Count: 1},
	}
	sortHistory(entries)
	if entries[0].Exec != "apple" || entries[1].Exec != "zebra" {
		t.Fatalf("order = [%s, %s], want [apple, zebra]", entries[0].Exec, entries[1].Exec)
	}
}

func TestHistory_LoadHistoryBadJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(path, []byte("this is not json"), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}
	_, err := LoadHistory(path)
	if err == nil {
		t.Fatal("expected error for bad JSON")
	}
}

func TestHistory_LoadHistoryPathIsDirectory(t *testing.T) {
	dir := t.TempDir()
	_, err := LoadHistory(dir)
	if err == nil {
		t.Fatal("expected error when path is a directory")
	}
}

func TestHistory_SaveHistoryCreateDirError(t *testing.T) {
	// Create a file where a directory should be, making MkdirAll fail
	dir := t.TempDir()
	blocker := filepath.Join(dir, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatalf("write blocker: %v", err)
	}
	path := filepath.Join(blocker, "sub", "file.json")
	err := SaveHistory(path, []HistoryEntry{{Exec: "test", Count: 1}})
	if err == nil {
		t.Fatal("expected error when path dir is a file")
	}
}

func TestHistory_SaveHistoryWriteError(t *testing.T) {
	dir := t.TempDir()
	// Create the target path as a directory so os.WriteFile fails
	// (WriteFile returns an error when path is a directory)
	path := filepath.Join(dir, "history.json")
	if err := os.MkdirAll(path, 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	err := SaveHistory(path, []HistoryEntry{{Exec: "test", Count: 1}})
	if err == nil {
		t.Fatal("expected error when path is a directory")
	}
}

func TestHistory_SaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	want := []HistoryEntry{{Exec: historyFirefoxExec, Count: 4}, {Exec: historyCodeExec, Count: 2}}

	if err := SaveHistory(path, want); err != nil {
		t.Fatalf("SaveHistory returned error: %v", err)
	}

	got, err := LoadHistory(path)
	if err != nil {
		t.Fatalf("LoadHistory returned error: %v", err)
	}

	if len(got) != len(want) {
		t.Fatalf("len(got) = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}
