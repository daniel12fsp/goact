package app

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	cacheSubDirPath   = ".cache/searchtower"
	cacheFileNamePath = "fs-cache.json"
)

// pathCacheEntry mirrors the cache-updater binary's JSON format.
type pathCacheEntry struct {
	Path    string `json:"path"`
	ModTime int64  `json:"modtime"`
	IsDir   bool   `json:"isdir"`
}

// PathMode holds the path-browsing state for the tower's path mode.
type PathMode struct {
	history  *PathHistory
	cacheDir string
	allPaths []pathCacheEntry
}

// NewPathMode creates the path mode subsystem.
func NewPathMode(history *PathHistory) (*PathMode, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("home dir: %w", err)
	}
	return &PathMode{
		history:  history,
		cacheDir: filepath.Join(home, cacheSubDirPath),
	}, nil
}

// RefreshCache spawns the cache-updater binary asynchronously.
// The binary writes the updated cache file; the next LoadEntries reads it.
func (pm *PathMode) RefreshCache(cacheUpdaterPath string) {
	go func() {
		cmd := exec.Command(cacheUpdaterPath, "update")
		//nolint:errcheck,gosec // fire-and-forget background refresh
		cmd.Run()
	}()
}

// LoadEntries reads the file cache and prepends history entries for the
// given command. Returns entries ready for filtering.
func (pm *PathMode) LoadEntries(commandID string) ([]Entry, error) {
	pm.allPaths = pm.loadCache()

	entries := make([]Entry, 0, len(pm.allPaths)+historyMaxPerCmd)

	// Prepend history entries (most recent first).
	seen := make(map[string]bool)
	for _, p := range pm.history.Get(commandID) {
		if seen[p] {
			continue
		}
		seen[p] = true
		entries = append(entries, pm.pathToEntry(p))
	}

	// Append cached file entries, deduplicating against history.
	for _, p := range pm.allPaths {
		if seen[p.Path] {
			continue
		}
		seen[p.Path] = true
		entries = append(entries, pm.pathToEntry(p.Path))
	}

	return entries, nil
}

// SaveHistory records the path selection and persists.
func (pm *PathMode) SaveHistory(commandID, path string) {
	pm.history.Add(commandID, path)
	//nolint:errcheck,gosec // best-effort persistence
	pm.history.Save()
}

// FindCacheUpdater resolves the cache-updater binary path relative to the
// searchtower executable. Returns empty string if not found.
func FindCacheUpdater() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	dir := filepath.Dir(exe)
	candidate := filepath.Join(dir, "cache-updater")
	if _, err := os.Stat(candidate); err == nil {
		return candidate
	}
	return ""
}

// pathToEntry converts a filesystem path to an Entry for the result list.
func (pm *PathMode) pathToEntry(path string) Entry {
	label := filepath.Base(path)
	// For paths under HOME, show ~/relative for readability.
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

// loadCache reads and parses the file cache JSON.
func (pm *PathMode) loadCache() []pathCacheEntry {
	path := filepath.Join(pm.cacheDir, cacheFileNamePath)
	//nolint:gosec // path comes from our own logic
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var entries []pathCacheEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil
	}
	return entries
}
