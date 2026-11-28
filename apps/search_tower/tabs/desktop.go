// Package tabs provides tab sources for the search tower (desktop, path).
package tabs

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"search_tower/fuzzy"
	"toolkit/log"
)

// DesktopEntry represents a parsed .desktop file entry.
type DesktopEntry struct {
	Name        string
	GenericName string
	Exec        string
	Icon        string
	Comment     string
	Categories  []string
	Keywords    []string
}

// DesktopTabSource is a tab source for launching desktop applications.
type DesktopTabSource struct {
	entries      []DesktopEntry
	items        []TabItem
	searchFields []desktopSearchField
	matcher      matcher
	launcher     func(string) error
}

// NewDesktopTabSource creates a new desktop tab source with the default matcher.
func NewDesktopTabSource(entries []DesktopEntry, launcher func(string) error) *DesktopTabSource {
	return NewDesktopTabSourceWithMatcher(entries, launcher, nil)
}

// NewDesktopTabSourceWithMatcher creates a new desktop tab source with a custom matcher.
func NewDesktopTabSourceWithMatcher(entries []DesktopEntry, launcher func(string) error, m matcher) *DesktopTabSource {
	items := make([]TabItem, 0, len(entries))
	var fields []desktopSearchField
	for _, entry := range entries {
		label := strings.TrimSpace(entry.Name)
		if label == "" {
			label = strings.TrimSpace(entry.GenericName)
		}
		if label == "" {
			continue
		}
		match := buildMatchStr(entry)
		id := label
		if entry.Exec != "" {
			id = entry.Exec
		}
		items = append(items, TabItem{
			ID:          id,
			Label:       label,
			Description: strings.TrimSpace(entry.GenericName),
			Icon:        entry.Icon,
			MatchStr:    match,
			Exec:        entry.Exec,
		})
		fields = appendDesktopFields(fields, entry, label, len(items)-1)
	}

	if m == nil {
		m = fuzzy.NewWithLiteralSymbols(0)
	}

	return &DesktopTabSource{
		entries:      append([]DesktopEntry(nil), entries...),
		items:        items,
		searchFields: fields,
		matcher:      m,
		launcher:     launcher,
	}
}

// GetItems returns all desktop tab items.
func (s *DesktopTabSource) GetItems() []TabItem {
	return append([]TabItem(nil), s.items...)
}

// Filter filters desktop tab items by query.
func (s *DesktopTabSource) Filter(query string) []TabItem {
	if strings.TrimSpace(query) == "" {
		return s.GetItems()
	}

	searchSpace := make([]string, len(s.searchFields))
	for i, field := range s.searchFields {
		searchSpace[i] = field.text
	}

	results := s.matcher.Search(query, searchSpace)
	return desktopSearchResults(s.items, s.searchFields, results)
}

// OnSelect handles selection of a desktop tab item.
func (s *DesktopTabSource) OnSelect(item TabItem) {
	if s.launcher == nil {
		return
	}
	var launchErr error
	if item.Exec == "" {
		launchErr = s.launcher(item.ID)
	} else {
		launchErr = s.launcher(item.Exec)
	}
	if launchErr != nil {
		log.Error("search_tower/tabs: launch desktop entry", "command", item.Exec, "error", launchErr)
	}
}

// LoadDesktopEntries loads .desktop entries from the given paths.
func LoadDesktopEntries(paths []string) ([]DesktopEntry, error) {
	if len(paths) == 0 {
		paths = defaultDesktopPaths()
	}

	var entries []DesktopEntry
	for _, base := range paths {
		if err := filepath.WalkDir(base, func(path string, d os.DirEntry, walkErr error) error {
			return desktopWalkFn(&entries, path, d, walkErr)
		}); err != nil {
			return nil, fmt.Errorf("tabs/desktop: walk %s: %w", base, err)
		}
	}

	sort.SliceStable(entries, func(i, j int) bool {
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})

	return entries, nil
}

// desktopWalkFn is the walk callback for LoadDesktopEntries, extracted for testability.
func desktopWalkFn(entries *[]DesktopEntry, path string, d os.DirEntry, walkErr error) error {
	if walkErr != nil {
		return nil
	}
	if d.IsDir() || !strings.HasSuffix(d.Name(), ".desktop") {
		return nil
	}
	entry, ok := ParseDesktopFile(path)
	if ok {
		*entries = append(*entries, entry)
	}
	return nil
}

func scanDesktopEntry(file *os.File) DesktopEntry {
	entry, err := scanDesktopEntryWithError(file)
	if err != nil {
		log.Warn("search_tower/tabs: parse desktop entry", "path", file.Name(), "error", err)
	}
	return entry
}

func scanDesktopEntryWithError(file *os.File) (DesktopEntry, error) {
	var entry DesktopEntry
	inDesktop := false
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if isIgnoredLine(line) {
			continue
		}
		if strings.HasPrefix(line, "[") {
			inDesktop = line == "[Desktop Entry]"
			continue
		}
		if !inDesktop {
			continue
		}
		if key, value, ok := parseDesktopKV(line); ok {
			applyDesktopField(&entry, key, value)
		}
	}
	if err := scanner.Err(); err != nil {
		return DesktopEntry{}, fmt.Errorf("search_tower/tabs: scan desktop file: %w", err)
	}
	return entry, nil
}

func isIgnoredLine(line string) bool {
	return line == "" || strings.HasPrefix(line, "#")
}

// ParseDesktopFile parses a .desktop file at the given path.
func ParseDesktopFile(path string) (DesktopEntry, bool) {
	cleaned := filepath.Clean(path)
	file, err := os.Open(cleaned)
	if err != nil {
		return DesktopEntry{}, false
	}
	defer func() {
		if cerr := file.Close(); cerr != nil {
			// safe to ignore: read-only file close error is harmless
			_ = cerr
		}
	}()

	entry := scanDesktopEntry(file)
	if entry.Name == "" && entry.GenericName == "" {
		return DesktopEntry{}, false
	}
	return entry, true
}

func buildMatchStr(entry DesktopEntry) string {
	parts := []string{entry.Name, entry.GenericName, entry.Comment, strings.Join(entry.Categories, " "), strings.Join(entry.Keywords, " ")}
	return strings.ToLower(strings.TrimSpace(strings.Join(parts, " ")))
}

func splitDesktopList(v string) []string {
	raw := strings.Split(v, ";")
	out := make([]string, 0, len(raw))
	for _, part := range raw {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func sanitizeExec(exec string) string {
	exec = strings.TrimSpace(exec)
	if exec == "" {
		return ""
	}
	fields := strings.Fields(exec)
	clean := make([]string, 0, len(fields))
	for _, f := range fields {
		if strings.HasPrefix(f, "%") {
			continue
		}
		clean = append(clean, f)
	}
	return strings.Join(clean, " ")
}

func defaultDesktopPaths() []string {
	bases := make([]string, 0, 4)

	dataHome := strings.TrimSpace(os.Getenv("XDG_DATA_HOME"))
	if dataHome == "" {
		home, err := os.UserHomeDir()
		if err == nil && home != "" {
			dataHome = filepath.Join(home, ".local", "share")
		}
	}
	if dataHome != "" {
		bases = append(bases, dataHome)
	}

	dataDirs := strings.TrimSpace(os.Getenv("XDG_DATA_DIRS"))
	if dataDirs == "" {
		dataDirs = "/usr/local/share:/usr/share"
	}
	for _, dir := range strings.Split(dataDirs, ":") {
		dir = strings.TrimSpace(dir)
		if dir != "" {
			bases = append(bases, dir)
		}
	}

	seen := make(map[string]struct{}, len(bases))
	out := make([]string, 0, len(bases))
	for _, base := range bases {
		path := filepath.Join(base, "applications")
		if _, ok := seen[path]; ok {
			continue
		}
		seen[path] = struct{}{}
		out = append(out, path)
	}
	return out
}

func parseDesktopKV(line string) (string, string, bool) {
	parts := strings.SplitN(line, "=", 2)
	if len(parts) != 2 {
		return "", "", false
	}
	return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]), true
}

func applyDesktopField(entry *DesktopEntry, key, value string) {
	switch key {
	case "Name":
		entry.Name = value
	case "GenericName":
		entry.GenericName = value
	case "Exec":
		entry.Exec = sanitizeExec(value)
	case "Icon":
		entry.Icon = value
	case "Comment":
		entry.Comment = value
	case "Categories":
		entry.Categories = splitDesktopList(value)
	case "Keywords":
		entry.Keywords = splitDesktopList(value)
	}
}
