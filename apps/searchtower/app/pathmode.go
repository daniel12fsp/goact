package app

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// PathMode holds the path-browsing state for the tower's path mode.
type PathMode struct {
	history *PathHistory
}

// NewPathMode creates the path mode subsystem.
func NewPathMode(history *PathHistory) (*PathMode, error) {
	return &PathMode{history: history}, nil
}

// LoadEntries reads the directory and prepends history entries for the
// given command. Returns entries for the current directory.
// If input is empty, the user's home directory is used.
func (pm *PathMode) LoadEntries(commandID, input string) ([]Entry, error) {
	dir, prefix, err := parseInput(input)
	if err != nil {
		return nil, err
	}

	var entries []Entry

	// Read directory.
	dirents, err := os.ReadDir(dir)
	if err != nil {
		// Non-fatal: missing dir or permission error -> empty result.
	} else {
		for _, d := range dirents {
			name := d.Name()
			label := name
			if d.IsDir() {
				label = name + "/"
			}
			fullPath := filepath.Join(dir, name)
			entries = append(entries, Entry{
				ID:    fullPath,
				Label: label,
				Meta:  fullPath,
			})
		}
		sort.Slice(entries, func(i, j int) bool {
			return entries[i].Label < entries[j].Label
		})
	}

	// Apply prefix filter.
	if prefix != "" {
		entries = PrefixFilter(prefix, entries)
	}

	// Prepend history entries (most recent first).
	seen := make(map[string]bool)
	for _, e := range entries {
		seen[e.ID] = true
	}

	historyEntries := make([]Entry, 0, len(pm.history.Get(commandID)))
	for _, p := range pm.history.Get(commandID) {
		if seen[p] {
			continue
		}
		seen[p] = true
		historyEntries = append(historyEntries, pm.pathToEntry(p))
	}

	result := make([]Entry, 0, len(historyEntries)+len(entries))
	result = append(result, historyEntries...)
	result = append(result, entries...)

	return result, nil
}

// SaveHistory records the path selection and persists.
func (pm *PathMode) SaveHistory(commandID, path string) {
	pm.history.Add(commandID, path)
	//nolint:errcheck,gosec // best-effort persistence
	pm.history.Save()
}

// CurrentDir returns the directory being browsed for the given input.
func (pm *PathMode) CurrentDir(input string) string {
	dir, _, err := parseInput(input)
	if err != nil {
		return ""
	}
	return dir
}

// pathToEntry converts a filesystem path to an Entry for the result list.
func (pm *PathMode) pathToEntry(path string) Entry {
	label := filepath.Base(path)
	if home, err := os.UserHomeDir(); err == nil {
		if strings.HasPrefix(path, home+string(filepath.Separator)) {
			rel, err := filepath.Rel(home, path)
			if err == nil {
				label = "~/" + rel
			}
		}
	}
	meta := path
	id := path
	info, err := os.Stat(path)
	if err == nil && info.IsDir() {
		id = path + string(filepath.Separator)
		meta = path + string(filepath.Separator)
	}
	return Entry{
		ID:    id,
		Label: label,
		Meta:  meta,
	}
}

// parseInput extracts the directory and filename prefix from user input.
func parseInput(input string) (dir, prefix string, err error) {
	if input == "" {
		home, e := os.UserHomeDir()
		if e != nil {
			return "", "", fmt.Errorf("home dir: %w", e)
		}
		return home, "", nil
	}

	expanded := input
	if strings.HasPrefix(input, "~") {
		home, e := os.UserHomeDir()
		if e != nil {
			return "", "", fmt.Errorf("home dir: %w", e)
		}
		if input == "~" {
			return home, "", nil
		}
		if input[1] == '/' {
			expanded = home + input[1:]
		}
	}

	if strings.HasSuffix(expanded, "/") {
		abs, e := filepath.Abs(expanded)
		if e != nil {
			return "", "", e
		}
		return filepath.Clean(abs), "", nil
	}

	// Check if input is already an existing directory.
	info, statErr := os.Stat(expanded)
	if statErr == nil && info.IsDir() {
		return expanded, "", nil
	}

	parent := filepath.Dir(expanded)
	base := filepath.Base(expanded)
	return parent, base, nil
}
