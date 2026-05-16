package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// GroupedByFile is a summary bucket of findings for a single file.
type GroupedByFile struct {
	File     string    `json:"file"`
	Count    int       `json:"count"`
	Findings []Finding `json:"findings"`
}

// GroupFindingsByFile groups findings by file path, sorting buckets by count desc.
func GroupFindingsByFile(findings []Finding) []GroupedByFile {
	m := map[string][]Finding{}
	for _, f := range findings {
		if f.Kind == "rerun" {
			continue
		}
		file := strings.TrimSpace(f.File)
		if file == "" {
			file = "__unmapped__"
		}
		m[file] = append(m[file], f)
	}

	files := make([]string, 0, len(m))
	for file := range m {
		files = append(files, file)
	}
	sort.Strings(files)

	out := make([]GroupedByFile, 0, len(files))
	for _, file := range files {
		fs := m[file]
		sort.SliceStable(fs, func(i, j int) bool {
			if fs[i].Line != fs[j].Line {
				return fs[i].Line < fs[j].Line
			}
			if fs[i].Column != fs[j].Column {
				return fs[i].Column < fs[j].Column
			}
			if fs[i].Step != fs[j].Step {
				return fs[i].Step < fs[j].Step
			}
			return fs[i].Message < fs[j].Message
		})
		out = append(out, GroupedByFile{File: file, Count: len(fs), Findings: fs})
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].File < out[j].File
	})
	return out
}

// GroupedByFileJSON renders grouped output as pretty JSON.
func GroupedByFileJSON(groups []GroupedByFile) ([]byte, error) {
	b, err := json.MarshalIndent(groups, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("verify/report: marshal: %w", err)
	}
	b = append(b, '\n')
	return b, nil
}

// GroupedByFileText renders grouped output as a human-friendly text report.
func GroupedByFileText(groups []GroupedByFile) []byte {
	var buf bytes.Buffer
	for _, g := range groups {
		fmt.Fprintf(&buf, "%s (%d)\n", g.File, g.Count)
		for _, f := range g.Findings {
			fmt.Fprintf(&buf, "  - (%s/%s)%s%s %s\n", f.Step, f.Kind, formatLocation(f), formatTestTag(f), strings.TrimSpace(f.Message))
		}
		buf.WriteByte('\n')
	}
	return buf.Bytes()
}

func formatLocation(f Finding) string {
	if f.Line <= 0 {
		return ""
	}
	if f.Column > 0 {
		return fmt.Sprintf(":%d:%d", f.Line, f.Column)
	}
	return fmt.Sprintf(":%d", f.Line)
}

func formatTestTag(f Finding) string {
	var parts []string
	if f.Package != "" {
		parts = append(parts, f.Package)
	}
	if f.Test != "" {
		parts = append(parts, f.Test)
	}
	if f.Subtest != "" {
		parts = append(parts, f.Subtest)
	}
	if len(parts) == 0 {
		return ""
	}
	return " [" + strings.Join(parts, " ") + "]"
}

// UniqueRerunCommands returns unique rerun commands from all findings.
func UniqueRerunCommands(findings []Finding) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(findings))
	for _, f := range findings {
		cmd := strings.TrimSpace(f.Rerun)
		if cmd == "" {
			continue
		}
		if _, ok := seen[cmd]; ok {
			continue
		}
		seen[cmd] = struct{}{}
		out = append(out, cmd)
	}
	sort.Strings(out)
	return out
}
