package tabs

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"search_tower/fuzzy"
	"toolkit/log"
)

// PathTabSource is a tab source for executing commands from PATH.
type PathTabSource struct {
	items    []TabItem
	matcher  matcher
	launcher func(string) error
}

// NewPathTabSource creates a new path tab source that scans PATH for executables.
func NewPathTabSource(launcher func(string) error) *PathTabSource {
	return NewPathTabSourceWithMatcher(launcher, nil)
}

// NewPathTabSourceWithMatcher creates a new path tab source with a custom matcher.
func NewPathTabSourceWithMatcher(launcher func(string) error, m matcher) *PathTabSource {
	paths := runSearchPaths()
	items := scanPathExecutables(paths)

	if m == nil {
		m = fuzzy.NewWithLiteralSymbols(0)
	}

	return &PathTabSource{
		items:    items,
		matcher:  m,
		launcher: launcher,
	}
}

// NewPathTabSourceFromItems constructs a source without touching the filesystem.
func NewPathTabSourceFromItems(items []TabItem, launcher func(string) error) *PathTabSource {
	return &PathTabSource{items: append([]TabItem(nil), items...), launcher: launcher, matcher: fuzzy.NewWithLiteralSymbols(0)}
}

// GetItems returns all path tab items.
func (s *PathTabSource) GetItems() []TabItem {
	return append([]TabItem(nil), s.items...)
}

// Filter filters path tab items by query using fuzzy matching.
func (s *PathTabSource) Filter(query string) []TabItem {
	if strings.TrimSpace(query) == "" {
		return s.GetItems()
	}

	searchSpace := make([]string, len(s.items))
	for i := range s.items {
		searchSpace[i] = s.items[i].MatchStr
	}

	results := s.matcher.Search(query, searchSpace)
	filtered := make([]TabItem, 0, len(results))
	for _, result := range results {
		item := s.items[result.Index]
		item.Matches = result.Matches
		filtered = append(filtered, item)
	}
	return filtered
}

// OnSelect handles selection of a path tab item by launching the command.
func (s *PathTabSource) OnSelect(item TabItem) {
	if s.launcher == nil {
		return
	}
	exec := item.Exec
	if exec == "" {
		exec = item.ID
	}
	if err := s.launcher(exec); err != nil {
		log.Error("search_tower/tabs: launch PATH command", "command", exec, "error", err)
	}
}

// runSearchPaths returns the list of directories in PATH.
func runSearchPaths() []string {
	pathEnv := strings.TrimSpace(os.Getenv("PATH"))
	if pathEnv == "" {
		return nil
	}
	dirs := strings.Split(pathEnv, ":")
	out := make([]string, 0, len(dirs))
	for _, d := range dirs {
		d = strings.TrimSpace(d)
		if d != "" {
			out = append(out, d)
		}
	}
	return out
}

// scanPathExecutables scans PATH directories for executable files.
func scanPathExecutables(paths []string) []TabItem {
	seen := make(map[string]struct{})
	var items []TabItem

	for _, dir := range paths {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			name := entry.Name()
			if _, ok := seen[name]; ok {
				continue
			}
			info, err := entry.Info()
			if err != nil {
				continue
			}
			if !isExecutable(info) {
				continue
			}
			seen[name] = struct{}{}
			fullPath := filepath.Join(dir, name)
			items = append(items, TabItem{
				ID:       name,
				Label:    name,
				Icon:     "",
				MatchStr: strings.ToLower(name),
				Exec:     fullPath,
			})
		}
	}

	sort.SliceStable(items, func(i, j int) bool {
		return strings.ToLower(items[i].Label) < strings.ToLower(items[j].Label)
	})

	return items
}

// isExecutable returns true if the file mode includes any executable bit.
func isExecutable(info fs.FileInfo) bool {
	return info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0
}
