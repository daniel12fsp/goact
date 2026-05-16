package parsers

import (
	"path/filepath"
	"strings"

	"ui_toolkit_root/verify/report"
)

// Gofmt parses gofmt -l output.
type Gofmt struct{}

// Name returns the parser name.
func (Gofmt) Name() string { return "gofmt" }

// Parse converts gofmt -l output into findings.
func (Gofmt) Parse(t TaskInfo, stdout []byte, _ []byte) (report.ParsedResult, error) {
	lines := splitNonEmptyLines(string(stdout))
	findings := make([]report.Finding, 0, len(lines))
	for _, line := range lines {
		p := strings.TrimSpace(line)
		if p == "" {
			continue
		}
		file := p
		if !filepath.IsAbs(file) {
			file = filepath.Clean(filepath.Join(t.Dir, file))
		}
		findings = append(findings, report.Finding{
			Step:    t.Step,
			Kind:    "gofmt",
			File:    file,
			Message: "file is not gofmt'd",
		})
	}
	return report.ParsedResult{Findings: findings}, nil
}

func splitNonEmptyLines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	parts := strings.Split(s, "\n")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		out = append(out, p)
	}
	return out
}
