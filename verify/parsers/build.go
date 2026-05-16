package parsers

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"ui_toolkit_root/verify/report"
)

// GoBuild parses go build stderr into file/line findings.
type GoBuild struct{}

// Name returns the parser name.
func (GoBuild) Name() string { return "go-build" }

var (
	reBuildLoc3 = regexp.MustCompile(`^(.+\.go):(\d+):(\d+):\s*(.+)$`)
	reBuildLoc2 = regexp.MustCompile(`^(.+\.go):(\d+):\s*(.+)$`)
)

// Parse converts go build output into findings.
func (GoBuild) Parse(t TaskInfo, stdout []byte, stderr []byte) (report.ParsedResult, error) {
	text := strings.TrimSpace(string(stderr))
	if text == "" {
		text = strings.TrimSpace(string(stdout))
	}
	lines := splitNonEmptyLines(text)
	findings := make([]report.Finding, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		file, ln, col, msg, ok := parseBuildLine(line)
		if !ok {
			findings = append(findings, report.Finding{Step: t.Step, Kind: "build", File: "__unmapped__", Message: line})
			continue
		}
		if !filepath.IsAbs(file) {
			file = filepath.Clean(filepath.Join(t.Dir, file))
		}
		findings = append(findings, report.Finding{Step: t.Step, Kind: "build", File: file, Line: ln, Column: col, Message: msg})
	}
	return report.ParsedResult{Findings: findings}, nil
}

func parseBuildLine(line string) (file string, lineNo int, colNo int, msg string, ok bool) {
	if m := reBuildLoc3.FindStringSubmatch(line); m != nil {
		ln, err := strconv.Atoi(m[2])
		if err != nil {
			return "", 0, 0, "", false
		}
		col, err := strconv.Atoi(m[3])
		if err != nil {
			return "", 0, 0, "", false
		}
		return m[1], ln, col, strings.TrimSpace(m[4]), true
	}
	if m := reBuildLoc2.FindStringSubmatch(line); m != nil {
		ln, err := strconv.Atoi(m[2])
		if err != nil {
			return "", 0, 0, "", false
		}
		return m[1], ln, 0, strings.TrimSpace(m[3]), true
	}
	return "", 0, 0, "", false
}
