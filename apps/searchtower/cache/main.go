// cache-updater manages the filesystem cache for searchtower's path mode.
//
// Usage:
//
//	cache-updater update   — walk $HOME, write ~/.cache/searchtower/fs-cache.json
//	cache-updater query <filter> — read cache, fuzzy match, output JSON to stdout
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	cacheDir      = ".cache/searchtower"
	cacheFileName = "fs-cache.json"
	maxEntries    = 500
)

// cacheEntry represents a filesystem path in the cache.
type cacheEntry struct {
	Path    string `json:"path"`
	ModTime int64  `json:"modtime"`
	IsDir   bool   `json:"isdir"`
}

// ignorePatterns are directory/file names to skip during scanning.
var ignorePatterns = map[string]bool{
	"node_modules": true,
	".git":         true,
	"lost+found":   true,
	".cache":       true,
	".Trash":       true,
	".local":       true,
	".mozilla":     true,
	".npm":         true,
	".cargo":       true,
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: cache-updater <update|query> [filter]")
		os.Exit(2)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "cache-updater: cannot determine HOME: %v\n", err)
		os.Exit(1)
	}

	switch os.Args[1] {
	case "update":
		if err := update(home); err != nil {
			fmt.Fprintf(os.Stderr, "cache-updater update: %v\n", err)
			os.Exit(1)
		}
	case "query":
		filter := ""
		if len(os.Args) > 2 {
			filter = os.Args[2]
		}
		if err := query(home, filter); err != nil {
			fmt.Fprintf(os.Stderr, "cache-updater query: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "cache-updater: unknown command %q\n", os.Args[1])
		os.Exit(2)
	}
}

func cacheDirPath(home string) string {
	return filepath.Join(home, cacheDir)
}

func cacheFilePath(home string) string {
	return filepath.Join(cacheDirPath(home), cacheFileName)
}

// ── update ──

// scanCtx holds the mutable state during a cache scan.
type scanCtx struct {
	prevByPath map[string]int64
	entries    []cacheEntry
	capped     bool
}

func (s *scanCtx) addEntry(path string, d os.DirEntry) error {
	if shouldIgnoreName(d.Name()) {
		if d.IsDir() {
			return filepath.SkipDir
		}
		return nil
	}
	if strings.HasPrefix(d.Name(), ".") {
		if d.IsDir() {
			return filepath.SkipDir
		}
		return nil
	}

	info, err := d.Info()
	if err != nil {
		return nil
	}

	if prevMtime, ok := s.prevByPath[path]; ok && prevMtime == info.ModTime().Unix() {
		return nil
	}

	s.entries = append(s.entries, cacheEntry{
		Path:    path,
		ModTime: info.ModTime().Unix(),
		IsDir:   d.IsDir(),
	})

	if len(s.entries) >= maxEntries {
		s.capped = true
		return filepath.SkipAll
	}
	return nil
}

func update(home string) error {
	if err := os.MkdirAll(cacheDirPath(home), 0o700); err != nil {
		return fmt.Errorf("create cache dir: %w", err)
	}

	prev := loadCache(cacheFilePath(home))
	ctx := &scanCtx{
		prevByPath: make(map[string]int64, len(prev)),
	}
	for _, e := range prev {
		ctx.prevByPath[e.Path] = e.ModTime
	}

	if err := scanHome(home, ctx); err != nil {
		return fmt.Errorf("scan home: %w", err)
	}

	mergePreviousEntries(prev, ctx)

	sort.Slice(ctx.entries, func(i, j int) bool {
		return ctx.entries[i].Path < ctx.entries[j].Path
	})

	return writeAtomic(cacheFilePath(home), ctx.entries)
}

// scanHome walks the home directory and collects entries into ctx.
func scanHome(home string, ctx *scanCtx) error {
	topEntries, err := os.ReadDir(home)
	if err != nil {
		return fmt.Errorf("read home dir: %w", err)
	}

	for _, top := range topEntries {
		if ctx.capped {
			break
		}
		name := top.Name()
		if shouldIgnoreName(name) || strings.HasPrefix(name, ".") {
			continue
		}

		topPath := filepath.Join(home, name)

		if err := ctx.addEntry(topPath, top); err != nil {
			continue
		}
		if ctx.capped {
			break
		}

		if top.IsDir() {
			//nolint:errcheck,gosec // WalkDir errors are non-fatal (permissions, etc.)
			filepath.WalkDir(topPath, func(path string, d os.DirEntry, err error) error {
				if err != nil || ctx.capped {
					return nil
				}
				if path == topPath {
					return nil
				}
				return ctx.addEntry(path, d)
			})
		}
	}
	return nil
}

// mergePreviousEntries adds cached entries that still exist but weren't re-scanned.
func mergePreviousEntries(prev []cacheEntry, ctx *scanCtx) {
	seen := make(map[string]bool, len(ctx.entries))
	for _, e := range ctx.entries {
		seen[e.Path] = true
	}
	for _, e := range prev {
		if seen[e.Path] || ctx.capped {
			continue
		}
		if _, err := os.Stat(e.Path); err == nil {
			ctx.entries = append(ctx.entries, e)
			if len(ctx.entries) >= maxEntries {
				ctx.capped = true
				break
			}
		}
	}
}

// ── query ──

func query(home, filter string) error {
	entries := loadCache(cacheFilePath(home))
	if filter == "" {
		return writeJSON(entries)
	}

	tokens := tokenize(filter)
	scored := make([]scoredEntry, 0, len(entries))
	for _, e := range entries {
		score := matchPath(tokens, e.Path)
		if score >= 0 {
			scored = append(scored, scoredEntry{entry: e, score: score})
		}
	}

	sort.Slice(scored, func(i, j int) bool {
		if scored[i].score != scored[j].score {
			return scored[i].score > scored[j].score
		}
		return scored[i].entry.Path < scored[j].entry.Path
	})

	result := make([]cacheEntry, len(scored))
	for i, s := range scored {
		result[i] = s.entry
	}
	return writeJSON(result)
}

type scoredEntry struct {
	entry cacheEntry
	score int
}

func tokenize(q string) []string {
	raw := strings.Fields(strings.ToLower(q))
	tokens := make([]string, 0, len(raw))
	for _, t := range raw {
		if t != "" {
			tokens = append(tokens, t)
		}
	}
	return tokens
}

// matchPath scores how well tokens match a path.
// Returns -1 if any token fails to match.
func matchPath(tokens []string, path string) int {
	lower := strings.ToLower(path)
	basename := strings.ToLower(filepath.Base(path))
	totalScore := 0

	for _, tok := range tokens {
		if idx := strings.Index(lower, tok); idx >= 0 {
			posScore := maxInt(0, 1000-idx)
			baseIdx := strings.Index(basename, tok)
			if baseIdx >= 0 {
				posScore += 500 - baseIdx
			}
			if idx == 0 || (idx > 0 && lower[idx-1] == '/') {
				posScore += 200
			}
			totalScore += posScore + len(tok)*5
			continue
		}

		fuzzyScore := fuzzyMatchPath(tok, lower)
		if fuzzyScore < 0 {
			return -1
		}
		totalScore += fuzzyScore
	}

	depth := strings.Count(path, string(filepath.Separator))
	if depth < 10 {
		totalScore += (10 - depth) * 3
	}

	return totalScore
}

// fuzzyMatchPath checks if each rune of tok appears in s in order.
// Returns score or -1 if no match.
func fuzzyMatchPath(tok, s string) int {
	runes := []rune(s)
	si := 0
	gaps := 0
	for _, r := range tok {
		found := false
		for si < len(runes) {
			if runes[si] == r {
				found = true
				si++
				break
			}
			gaps++
			si++
		}
		if !found {
			return -1
		}
	}
	return 300 - gaps*2 + len(tok)*3
}

// ── helpers ──

func shouldIgnoreName(name string) bool {
	return ignorePatterns[name]
}

func loadCache(path string) []cacheEntry {
	//nolint:gosec // path comes from our own logic (cacheFilePath)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var entries []cacheEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil
	}
	return entries
}

func writeJSON(entries []cacheEntry) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(entries); err != nil {
		return fmt.Errorf("encode json: %w", err)
	}
	return nil
}

func writeAtomic(path string, entries []cacheEntry) error {
	tmpPath := path + ".tmp"
	//nolint:gosec // path comes from our own logic (cacheFilePath)
	f, err := os.Create(tmpPath)
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(entries); err != nil {
		f.Close()          //nolint:gosec // best-effort cleanup
		os.Remove(tmpPath) //nolint:errcheck,gosec // best-effort cleanup
		return fmt.Errorf("encode json: %w", err)
	}
	if err := f.Close(); err != nil {
		os.Remove(tmpPath) //nolint:errcheck,gosec // best-effort cleanup
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		os.Remove(tmpPath) //nolint:errcheck,gosec // best-effort cleanup
		return fmt.Errorf("rename to cache file: %w", err)
	}
	return nil
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
