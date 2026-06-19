package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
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

// Save persists the history to disk.
func (h *PathHistory) Save() error {
	if err := os.MkdirAll(h.dir, 0o700); err != nil {
		return fmt.Errorf("create cache dir: %w", err)
	}
	path := filepath.Join(h.dir, historyFileName)
	tmp := path + ".tmp"

	//nolint:gosec // path comes from our own logic
	f, err := os.Create(tmp)
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	enc := json.NewEncoder(f)
	if err := enc.Encode(h.data); err != nil {
		f.Close()      //nolint:gosec // best-effort cleanup
		os.Remove(tmp) //nolint:errcheck,gosec // best-effort cleanup
		return fmt.Errorf("encode history: %w", err)
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp) //nolint:errcheck,gosec // best-effort cleanup
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp) //nolint:errcheck,gosec // best-effort cleanup
		return fmt.Errorf("rename history: %w", err)
	}
	return nil
}

func (h *PathHistory) load() error {
	path := filepath.Join(h.dir, historyFileName)
	//nolint:gosec // path comes from our own logic
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, &h.data); err != nil {
		return fmt.Errorf("unmarshal history: %w", err)
	}
	return nil
}
