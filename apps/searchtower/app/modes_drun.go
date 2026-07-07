package app

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// drunMode provides desktop application entries from XDG .desktop files.
type drunMode struct {
	dirs    []string
	entries []Entry
	loaded  bool
}

// NewDrunMode creates a drun mode that scans XDG data directories.
func NewDrunMode() Mode {
	dirs := xdgDataDirs()
	return &drunMode{dirs: dirs}
}

// Name returns "drun".
func (m *drunMode) Name() string { return "drun" }

// Entries returns cached desktop application entries, loading on first call.
func (m *drunMode) Entries() ([]Entry, error) {
	if !m.loaded {
		m.entries = m.scanApplications()
		m.loaded = true
	}
	return m.entries, nil
}

// Execute launches the .desktop application via its Exec key.
func (m *drunMode) Execute(entry Entry) error {
	execStr := entry.Meta // Meta holds the exec command.
	if execStr == "" {
		return nil
	}
	cmd := exec.Command("sh", "-c", execStr)
	return cmd.Start()
}

func (m *drunMode) scanApplications() []Entry {
	var entries []Entry
	seen := make(map[string]bool)
	for _, dir := range m.dirs {
		files, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, f := range files {
			if filepath.Ext(f.Name()) != ".desktop" {
				continue
			}
			path := filepath.Join(dir, f.Name())
			entry, ok := parseDesktopFile(path)
			if !ok || seen[entry.Label] {
				continue
			}
			seen[entry.Label] = true
			entries = append(entries, entry)
		}
	}
	return entries
}

func xdgDataDirs() []string {
	var dirs []string
	dataDirs := os.Getenv("XDG_DATA_DIRS")
	if dataDirs == "" {
		dataDirs = "/usr/local/share:/usr/share"
	}
	for _, d := range strings.Split(dataDirs, ":") {
		dirs = append(dirs, filepath.Join(d, "applications"))
	}
	if home := os.Getenv("HOME"); home != "" {
		dirs = append(dirs, filepath.Join(home, ".local", "share", "applications"))
	}
	return dirs
}

// parseDesktopFile reads a .desktop file and extracts Name and Exec.
func parseDesktopFile(path string) (Entry, bool) {
	//nolint:gosec // path comes from XDG data dirs, not user input
	f, err := os.Open(path)
	if err != nil {
		return Entry{}, false
	}
	defer f.Close()

	var name, execCmd, icon, description, genericName string
	inDesktop := false

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if line == "[Desktop Entry]" {
			inDesktop = true
			continue
		}
		if strings.HasPrefix(line, "[") {
			inDesktop = false
			continue
		}
		if !inDesktop {
			continue
		}
		switch {
		case strings.HasPrefix(line, "Name="):
			name = strings.TrimPrefix(line, "Name=")
		case strings.HasPrefix(line, "Exec="):
			execCmd = strings.TrimPrefix(line, "Exec=")
			execCmd = stripExecFlags(execCmd)
		case strings.HasPrefix(line, "Icon="):
			icon = strings.TrimPrefix(line, "Icon=")
		case strings.HasPrefix(line, "Comment="):
			description = strings.TrimPrefix(line, "Comment=")
		case strings.HasPrefix(line, "GenericName="):
			genericName = strings.TrimPrefix(line, "GenericName=")
		}
	}

	if name == "" {
		return Entry{}, false
	}

	resolved := resolveIconPath(icon)
	badge := ""
	if strings.EqualFold(name, "Short") {
		badge = "miniapp"
	}
	if genericName != "" {
		description = genericName
	}
	return Entry{
		ID:          path,
		Label:       name,
		Meta:        execCmd,
		Description: description,
		Icon:        resolved,
		Badge:       badge,
	}, true
}

// resolveIconPath resolves an icon name or path to an absolute filesystem path.
// Returns empty string if the icon cannot be found.
func resolveIconPath(icon string) string {
	if icon == "" {
		return ""
	}

	// Absolute path.
	if filepath.IsAbs(icon) {
		if isSupportedIconFile(icon) {
			return icon
		}
		// Try supported extensions for absolute paths without extension.
		for _, ext := range supportedIconExts() {
			candidate := icon + ext
			if isSupportedIconFile(candidate) {
				return candidate
			}
		}
		return ""
	}

	// Name-based lookup in XDG icon directories.
	for _, dir := range iconSearchDirs() {
		for _, ext := range supportedIconExts() {
			candidate := filepath.Join(dir, icon+ext)
			if isSupportedIconFile(candidate) {
				return candidate
			}
		}
		// Also try without extension (some PNG icons have no extension).
		candidate := filepath.Join(dir, icon)
		if isSupportedIconFile(candidate) {
			return candidate
		}
	}

	return ""
}

func supportedIconExts() []string {
	return []string{".png", ".svg", ".jpg", ".jpeg"}
}

func isSupportedIconFile(path string) bool {
	if path == "" {
		return false
	}
	ext := strings.ToLower(filepath.Ext(path))
	if ext != "" {
		supported := false
		for _, candidate := range supportedIconExts() {
			if ext == candidate {
				supported = true
				break
			}
		}
		if !supported {
			return false
		}
	}
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// iconSearchDirs returns ordered directories to search for icons.
func iconSearchDirs() []string {
	dataDirs := os.Getenv("XDG_DATA_DIRS")
	if dataDirs == "" {
		dataDirs = "/usr/local/share:/usr/share"
	}

	prefixes := make([]string, 0, 8)
	if home := os.Getenv("HOME"); home != "" {
		prefixes = append(prefixes, filepath.Join(home, ".local", "share"))
	}
	for _, dir := range strings.Split(dataDirs, ":") {
		if dir != "" {
			prefixes = append(prefixes, dir)
		}
	}

	sizes := []string{"512x512", "256x256", "128x128", "64x64", "48x48", "32x32", "24x24", "16x16", "scalable", "symbolic"}
	dirs := make([]string, 0, len(prefixes)*len(sizes)+len(prefixes))
	seen := make(map[string]bool)
	add := func(path string) {
		clean := filepath.Clean(path)
		if !seen[clean] {
			seen[clean] = true
			dirs = append(dirs, clean)
		}
	}
	for _, p := range prefixes {
		for _, sz := range sizes {
			add(filepath.Join(p, "icons", "hicolor", sz, "apps"))
		}
		add(filepath.Join(p, "pixmaps"))
	}

	return dirs
}

// ParseDesktopFileForTest parses a single .desktop file and returns entries.
// Exported for testing.
func ParseDesktopFileForTest(path string) ([]Entry, error) {
	entry, ok := parseDesktopFile(path)
	if !ok {
		return nil, nil
	}
	return []Entry{entry}, nil
}

// stripExecFlags removes field codes (%f, %F, %u, %U, %i, %c, %k) from exec strings.
func stripExecFlags(s string) string {
	for _, flag := range []string{"%f", "%F", "%u", "%U", "%i", "%c", "%k"} {
		s = strings.ReplaceAll(s, flag, "")
	}
	return strings.TrimSpace(s)
}
