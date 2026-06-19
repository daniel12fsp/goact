package app_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	searchtower "toolkit/apps/searchtower/app"
)

type pathModeTestEnv struct {
	home     string
	cacheDir string
}

func newPathModeTestEnv(t *testing.T) *pathModeTestEnv {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	cacheDir := filepath.Join(home, ".cache", "searchtower")
	if err := os.MkdirAll(cacheDir, 0700); err != nil {
		t.Fatal(err)
	}
	return &pathModeTestEnv{home: home, cacheDir: cacheDir}
}

func (env *pathModeTestEnv) writeCache(entries []pathCacheEntryJSON) {
	data, err := json.Marshal(entries)
	if err != nil {
		panic(err)
	}
	path := filepath.Join(env.cacheDir, "fs-cache.json")
	if err := os.WriteFile(path, data, 0644); err != nil {
		panic(err)
	}
}

// pathCacheEntryJSON mirrors the cache format for writing test data.
type pathCacheEntryJSON struct {
	Path    string `json:"path"`
	ModTime int64  `json:"modtime"`
	IsDir   bool   `json:"isdir"`
}

func TestPathMode_LoadEntries_EmptyCache(t *testing.T) {
	env := newPathModeTestEnv(t)
	history, _ := searchtower.NewPathHistory()
	pm, err := searchtower.NewPathMode(history)
	if err != nil {
		t.Fatalf("NewPathMode: %v", err)
	}

	entries, err := pm.LoadEntries("cmd1")
	if err != nil {
		t.Fatalf("LoadEntries: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("expected 0 entries with empty cache and no history, got %d", len(entries))
	}
	_ = env
}

func TestPathMode_LoadEntries_HistoryFirst(t *testing.T) {
	env := newPathModeTestEnv(t)
	history, _ := searchtower.NewPathHistory()
	// Use paths under the actual test HOME so ~ prefix applies.
	history.Add("cmd1", filepath.Join(env.home, "docs"))
	history.Add("cmd1", filepath.Join(env.home, "projects"))

	pm, err := searchtower.NewPathMode(history)
	if err != nil {
		t.Fatalf("NewPathMode: %v", err)
	}

	entries, err := pm.LoadEntries("cmd1")
	if err != nil {
		t.Fatalf("LoadEntries: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 history entries, got %d", len(entries))
	}
	// History entries come first, most recent first.
	if entries[0].Label != "~/projects" {
		t.Errorf("entries[0].Label = %q, want ~/projects", entries[0].Label)
	}
	if entries[1].Label != "~/docs" {
		t.Errorf("entries[1].Label = %q, want ~/docs", entries[1].Label)
	}
	_ = env
}

func TestPathMode_LoadEntries_CacheAndHistory(t *testing.T) {
	env := newPathModeTestEnv(t)
	history, _ := searchtower.NewPathHistory()
	history.Add("cmd1", filepath.Join(env.home, "projects"))

	// Write a cache with entries including one that's also in history.
	env.writeCache([]pathCacheEntryJSON{
		{Path: filepath.Join(env.home, "projects"), ModTime: 100, IsDir: true},
		{Path: filepath.Join(env.home, "src", "main.go"), ModTime: 200, IsDir: false},
		{Path: filepath.Join(env.home, "readme.md"), ModTime: 300, IsDir: false},
	})

	pm, err := searchtower.NewPathMode(history)
	if err != nil {
		t.Fatalf("NewPathMode: %v", err)
	}

	entries, err := pm.LoadEntries("cmd1")
	if err != nil {
		t.Fatalf("LoadEntries: %v", err)
	}
	// History "projects" first, then cache entries (deduped: projects from
	// cache is skipped because it's in history).
	if len(entries) < 3 {
		t.Fatalf("expected at least 3 entries, got %d", len(entries))
	}
	if entries[0].Label != "~/projects" {
		t.Errorf("entries[0] = %q, want ~/projects (history first)", entries[0].Label)
	}
	// Cache entries follow.
	hasReadme := false
	hasSrcMain := false
	for _, e := range entries {
		if e.Label == "~/readme.md" {
			hasReadme = true
		}
		if e.Label == "~/src/main.go" {
			hasSrcMain = true
		}
	}
	if !hasReadme {
		t.Error("missing readme.md from cache entries")
	}
	if !hasSrcMain {
		t.Error("missing main.go from cache entries")
	}
	_ = env
}

func TestPathMode_SaveHistory(t *testing.T) {
	env := newPathModeTestEnv(t)
	history, _ := searchtower.NewPathHistory()
	pm, _ := searchtower.NewPathMode(history)

	pm.SaveHistory("cmd1", filepath.Join(env.home, "projects"))
	pm.SaveHistory("cmd1", filepath.Join(env.home, "docs"))

	// Reload history to verify persistence.
	h2, _ := searchtower.NewPathHistory()
	paths := h2.Get("cmd1")
	if len(paths) != 2 {
		t.Fatalf("expected 2 paths after reload, got %d: %v", len(paths), paths)
	}
	expected := filepath.Join(env.home, "docs")
	if paths[0] != expected {
		t.Errorf("paths[0] = %q, want %q (most recent)", paths[0], expected)
	}
	_ = env
}

func TestFindCacheUpdater_NotFound(t *testing.T) {
	// In test context, cache-updater binary won't be alongside test binary.
	path := searchtower.FindCacheUpdater()
	if path != "" {
		t.Logf("unexpected cache-updater found at %q (may be installed)", path)
	}
}
