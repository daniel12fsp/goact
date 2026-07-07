package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"toolkit/persist"
)

const (
	historyFileName    = "history.json"
	historyMaxPerCmd   = 50
	historyCacheSubDir = "searchtower"
)

// PathHistory records per-command MRU path selections.
// Data is persisted as JSON in ~/.cache/searchtower/history.json.
type PathHistory struct {
	dir  string
	data map[string][]string // commandID → paths (most recent first)
}

// NewPathHistory creates or loads history from the user cache directory.
func NewPathHistory() (*PathHistory, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("home dir: %w", err)
	}
	h := &PathHistory{
		dir:  filepath.Join(home, ".cache", historyCacheSubDir),
		data: make(map[string][]string),
	}
	if err := h.load(); err != nil {
		h.data = make(map[string][]string)
	}
	return h, nil
}

// Add records a path for a command. Deduplicates and caps at historyMaxPerCmd.
func (h *PathHistory) Add(commandID, path string) {
	paths := h.data[commandID]

	// Deduplicate: remove existing entry for this path.
	filtered := make([]string, 0, len(paths))
	for _, p := range paths {
		if p != path {
			filtered = append(filtered, p)
		}
	}

	// Prepend new path (most recent first).
	result := make([]string, 0, len(filtered)+1)
	result = append(result, path)
	result = append(result, filtered...)

	if len(result) > historyMaxPerCmd {
		result = result[:historyMaxPerCmd]
	}

	h.data[commandID] = result
}

// Get returns the path history for a command, most recent first.
func (h *PathHistory) Get(commandID string) []string {
	return h.data[commandID]
}

// Save persists the history to disk atomically.
func (h *PathHistory) Save() error {
	path := filepath.Join(h.dir, historyFileName)
	return persist.WriteJSON(path, h.data, 0o600)
}

func (h *PathHistory) load() error {
	path := filepath.Join(h.dir, historyFileName)
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, &h.data); err != nil {
		return fmt.Errorf("unmarshal history: %w", err)
	}
	return nil
}
