package searchtower

import (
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
