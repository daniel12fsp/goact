package app

import (
	"os"
	"os/exec"
	"strings"
)

// runMode provides PATH executable entries.
type runMode struct {
	entries []Entry
	loaded  bool
}

// NewRunMode creates a run mode that scans $PATH for executables.
func NewRunMode() Mode {
	return &runMode{}
}

// Name returns "run".
func (m *runMode) Name() string { return "run" }

// Entries returns cached PATH executables, loading on first call.
func (m *runMode) Entries() ([]Entry, error) {
	if !m.loaded {
		m.entries = m.scanPath()
		m.loaded = true
	}
	return m.entries, nil
}

// Execute runs the selected executable.
func (m *runMode) Execute(entry Entry) error {
	cmd := exec.Command(entry.Meta)
	return cmd.Start()
}

func (m *runMode) scanPath() []Entry {
	pathEnv := os.Getenv("PATH")
	if pathEnv == "" {
		return nil
	}

	seen := make(map[string]bool)
	var entries []Entry

	for _, dir := range strings.Split(pathEnv, ":") {
		files, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, f := range files {
			if f.IsDir() {
				continue
			}
			name := f.Name()
			if seen[name] {
				continue
			}
			info, err := f.Info()
			if err != nil {
				continue
			}
			if info.Mode()&0o111 == 0 {
				continue // not executable
			}
			seen[name] = true
			entries = append(entries, Entry{
				ID:    name,
				Label: name,
				Meta:  name,
			})
		}
	}
	return entries
}
