package tabs

import (
	"bufio"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"my_bar_root/fuzzy"
)

type matcher interface {
	Search(query string, items []string) []fuzzy.Result
}

type DesktopEntry struct {
	Name        string
	GenericName string
	Exec        string
	Icon        string
	Comment     string
	Categories  []string
	Keywords    []string
}

type DrunTabSource struct {
	entries  []DesktopEntry
	items    []TabItem
	matcher  matcher
	launcher func(string) error
}

func NewDrunTabSource(entries []DesktopEntry, launcher func(string) error) *DrunTabSource {
	return NewDrunTabSourceWithMatcher(entries, launcher, nil)
}

func NewDrunTabSourceWithMatcher(entries []DesktopEntry, launcher func(string) error, m matcher) *DrunTabSource {
	items := make([]TabItem, 0, len(entries))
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
			ID:       id,
			Label:    label,
			Icon:     entry.Icon,
			MatchStr: match,
			Exec:     entry.Exec,
		})
	}

	if m == nil {
		m = fuzzy.New(0)
	}

	return &DrunTabSource{
		entries:  append([]DesktopEntry(nil), entries...),
		items:    items,
		matcher:  m,
		launcher: launcher,
	}
}

func (s *DrunTabSource) GetItems() []TabItem {
	return append([]TabItem(nil), s.items...)
}

func (s *DrunTabSource) Filter(query string) []TabItem {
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
		filtered = append(filtered, s.items[result.Index])
	}
	return filtered
}

func (s *DrunTabSource) OnSelect(item TabItem) {
	if s.launcher == nil {
		return
	}
	if item.Exec == "" {
		_ = s.launcher(item.ID)
		return
	}
	_ = s.launcher(item.Exec)
}

func LoadDesktopEntries(paths []string) ([]DesktopEntry, error) {
	if len(paths) == 0 {
		paths = defaultDesktopPaths()
	}

	var entries []DesktopEntry
	for _, base := range paths {
		err := filepath.WalkDir(base, func(path string, d os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return nil
			}
			if d.IsDir() || !strings.HasSuffix(d.Name(), ".desktop") {
				return nil
			}
			entry, ok := ParseDesktopFile(path)
			if ok {
				entries = append(entries, entry)
			}
			return nil
		})
		if err != nil {
			continue
		}
	}

	sort.SliceStable(entries, func(i, j int) bool {
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})

	return entries, nil
}

func ParseDesktopFile(path string) (DesktopEntry, bool) {
	file, err := os.Open(path)
	if err != nil {
		return DesktopEntry{}, false
	}
	defer func() {
		_ = file.Close()
	}()

	var entry DesktopEntry
	inDesktop := false

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			inDesktop = line == "[Desktop Entry]"
			continue
		}
		if !inDesktop {
			continue
		}

		key, value, ok := parseDesktopKV(line)
		if !ok {
			continue
		}
		applyDesktopField(&entry, key, value)
	}

	if scanner.Err() != nil {
		return DesktopEntry{}, false
	}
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
