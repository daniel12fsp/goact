package searchtower

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// HistoryEntry represents a single command history entry with execution count.
type HistoryEntry struct {
	Exec  string `json:"exec"`
	Count int    `json:"count"`
}

type historyFile struct {
	Entries []HistoryEntry `json:"entries"`
}

// DefaultHistoryPath returns the default path for the history file.
func DefaultHistoryPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "ui_toolkit", "searchtower_history.json"), nil
}

// LoadHistory loads history entries from the given path.
func LoadHistory(path string) ([]HistoryEntry, error) {
	if path == "" {
		return nil, errors.New("history path is empty")
	}

	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []HistoryEntry{}, nil
		}
		return nil, err
	}

	var file historyFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, err
	}
	sortHistory(file.Entries)
	return file.Entries, nil
}

// SaveHistory saves history entries to the given path.
func SaveHistory(path string, entries []HistoryEntry) error {
	if path == "" {
		return errors.New("history path is empty")
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}

	copyEntries := append([]HistoryEntry(nil), entries...)
	sortHistory(copyEntries)

	data, err := json.MarshalIndent(historyFile{Entries: copyEntries}, "", "  ")
	if err != nil {
		return fmt.Errorf("search_tower: marshal history: %w", err)
	}

	return os.WriteFile(filepath.Clean(path), data, 0o600)
}

// IncrementHistory increments the count of an entry or adds it if not present.
func IncrementHistory(entries []HistoryEntry, exec string) []HistoryEntry {
	if exec == "" {
		return append([]HistoryEntry(nil), entries...)
	}

	updated := append([]HistoryEntry(nil), entries...)
	for i := range updated {
		if updated[i].Exec == exec {
			updated[i].Count++
			sortHistory(updated)
			return updated
		}
	}

	updated = append(updated, HistoryEntry{Exec: exec, Count: 1})
	sortHistory(updated)
	return updated
}

func sortHistory(entries []HistoryEntry) {
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].Count == entries[j].Count {
			return entries[i].Exec < entries[j].Exec
		}
		return entries[i].Count > entries[j].Count
	})
}
