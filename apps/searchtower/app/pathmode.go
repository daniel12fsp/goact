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
// given command. Returns all entries for the current directory (no
// filtering — callers apply Filter for fuzzy matching).
// If input is empty, the user's home directory is used.
func (pm *PathMode) LoadEntries(commandID, input string) ([]Entry, error) {
	dir, _, err := parseInput(input)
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
			})
		}
		sort.Slice(entries, func(i, j int) bool {
			return entries[i].Label < entries[j].Label
		})
	}

	// Prepend history entries (most recent first), deduplicated by normalized path.
	seen := make(map[string]bool)
	for _, e := range entries {
		if id := normalizePathID(e.ID); id != "" {
			seen[id] = true
		}
	}

	historyEntries := make([]Entry, 0, len(pm.history.Get(commandID)))
	for _, p := range pm.history.Get(commandID) {
		id := normalizePathID(p)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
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
	id := path
	info, err := os.Stat(path)
	if err == nil && info.IsDir() {
		id = path + string(filepath.Separator)
	}
	return Entry{
		ID:    id,
		Label: label,
	}
}

func normalizePathID(path string) string {
	if path == "" {
		return ""
	}
	sep := string(filepath.Separator)
	for len(path) > len(sep) && strings.HasSuffix(path, sep) {
		path = strings.TrimSuffix(path, sep)
	}
	return filepath.Clean(path)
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

// CompleteResult holds the outcome of a Tab-completion request.
type CompleteResult struct {
	// Completed is the full path to set in the input field.
	Completed string
	// Changed is true when Completed differs from the original input.
	Changed bool
	// Matches are the directory entries that matched the prefix.
	Matches []Entry
}

// Complete computes a Tab-completion for the given path-mode input.
//
// It parses input into dir + prefix, reads dir, and filters entries
// by prefix. If there is exactly one match, the input is completed
// to that entry (directories get a trailing "/"). If there are
// multiple matches, the longest common prefix across all matches is
// used. Zero matches returns changed=false and an empty Matches slice.
// Completed paths are returned in shortened form (e.g. ~/dir).
func (pm *PathMode) Complete(input string) (CompleteResult, error) {
	dir, prefix, err := parseInput(input)
	if err != nil {
		return CompleteResult{}, err
	}

	// If the input is an existing directory without trailing "/",
	// complete by adding "/".
	if prefix == "" && !strings.HasSuffix(input, "/") {
		info, statErr := os.Stat(input)
		if statErr == nil && info.IsDir() {
			return CompleteResult{Completed: shorten(input + "/"), Changed: true}, nil
		}
	}

	dirents, dirErr := os.ReadDir(dir)

	// Multi-component path expansion: when dir doesn't exist, walk up to
	// an existing ancestor and complete the first missing component.
	if dirErr != nil {
		return pm.completeMissingComponent(input, dir)
	}

	// Collect entries matching prefix.
	var matches []Entry
	for _, d := range dirents {
		name := d.Name()
		if !strings.HasPrefix(name, prefix) {
			continue
		}
		label := name
		if d.IsDir() {
			label = name + "/"
		}
		matches = append(matches, Entry{
			ID:    filepath.Join(dir, name),
			Label: label,
		})
	}

	if len(matches) == 0 {
		return CompleteResult{}, nil
	}

	if len(matches) == 1 {
		// Single match: complete to the full entry path.
		completed := matches[0].ID
		if strings.HasSuffix(matches[0].Label, "/") {
			completed += "/"
		}
		changed := completed != input
		return CompleteResult{Completed: shorten(completed), Changed: changed, Matches: matches}, nil
	}

	// Multiple matches: find longest common prefix.
	common := longestCommonPrefix(matches)
	if len(common) <= len(prefix) {
		// No progress beyond what the user already typed.
		return CompleteResult{Completed: input, Changed: false, Matches: matches}, nil
	}

	completed := filepath.Join(dir, common)
	// Preserve trailing slash if input had one.
	if strings.HasSuffix(input, "/") {
		completed += "/"
	}
	return CompleteResult{Completed: shorten(completed), Changed: true, Matches: matches}, nil
}

// completeMissingComponent walks up from a non-existent dir to an existing
// ancestor, prefix-matches the first missing path component, and reconstructs
// the completed path with any remaining suffix.
func (pm *PathMode) completeMissingComponent(input, dir string) (CompleteResult, error) {
	expanded := expandTilde(input)
	if expanded == "" {
		return CompleteResult{}, nil
	}

	// Walk back from dir to find an existing ancestor.
	ancestor, err := findExistingAncestor(dir)
	if err != nil {
		return CompleteResult{}, nil
	}

	// Gap between ancestor and the full expanded path.
	rel := strings.TrimPrefix(expanded, ancestor)
	rel = strings.TrimPrefix(rel, "/")
	parts := strings.SplitN(rel, "/", 2)
	firstMissing := parts[0]
	rest := ""
	if len(parts) > 1 {
		rest = parts[1]
	}

	// Read ancestor and find entries matching firstMissing.
	matches, err := readDirPrefixMatch(ancestor, firstMissing)
	if err != nil || len(matches) == 0 {
		return CompleteResult{}, nil
	}

	if len(matches) == 1 {
		completed := matches[0].ID
		if strings.HasSuffix(matches[0].Label, "/") {
			completed += "/"
		}
		if rest != "" {
			completed = filepath.Join(completed, rest)
		}
		changed := completed != expanded
		return CompleteResult{Completed: shorten(completed), Changed: changed, Matches: matches}, nil
	}

	// Multiple matches: find longest common prefix for the missing component.
	common := longestCommonPrefix(matches)
	if len(common) <= len(firstMissing) {
		return CompleteResult{Completed: input, Changed: false, Matches: matches}, nil
	}
	completed := filepath.Join(ancestor, common)
	if rest != "" {
		completed = filepath.Join(completed, rest)
	}
	return CompleteResult{Completed: shorten(completed), Changed: true, Matches: matches}, nil
}

// expandTilde returns the absolute path for a ~-prefixed input, or empty on error.
func expandTilde(input string) string {
	if !strings.HasPrefix(input, "~") {
		return input
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	if input == "~" {
		return home
	}
	if len(input) > 1 && input[1] == '/' {
		return home + input[1:]
	}
	return input
}

// findExistingAncestor walks up from dir until an existing directory is found.
// Returns an error if none is found (including at root).
func findExistingAncestor(dir string) (string, error) {
	walk := dir
	for {
		if info, err := os.Stat(walk); err == nil && info.IsDir() {
			return walk, nil
		}
		parent := filepath.Dir(walk)
		if parent == walk {
			return "", fmt.Errorf("no existing ancestor")
		}
		walk = parent
	}
}

// readDirPrefixMatch reads dir and returns entries whose name starts with prefix.
func readDirPrefixMatch(dir, prefix string) ([]Entry, error) {
	dirents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var matches []Entry
	for _, d := range dirents {
		name := d.Name()
		if !strings.HasPrefix(name, prefix) {
			continue
		}
		label := name
		if d.IsDir() {
			label = name + "/"
		}
		matches = append(matches, Entry{
			ID:    filepath.Join(dir, name),
			Label: label,
		})
	}
	return matches, nil
}

// shorten returns the short form of an absolute path using ~ for $HOME.
// If the path is not under $HOME it is returned unchanged.
func shorten(path string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	if path == home {
		return "~"
	}
	if strings.HasPrefix(path, home+string(filepath.Separator)) {
		return "~" + path[len(home):]
	}
	return path
}

// longestCommonPrefix returns the longest byte-level prefix shared by all
// entry Labels (stripping any trailing "/" before comparison).
func longestCommonPrefix(entries []Entry) string {
	if len(entries) == 0 {
		return ""
	}
	first := strings.TrimSuffix(entries[0].Label, "/")
	for i := 1; i < len(entries); i++ {
		other := strings.TrimSuffix(entries[i].Label, "/")
		for first != "" && !strings.HasPrefix(other, first) {
			first = first[:len(first)-1]
		}
		if first == "" {
			return ""
		}
	}
	return first
}
