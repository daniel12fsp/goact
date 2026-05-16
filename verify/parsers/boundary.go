package parsers

import (
	"strings"

	"ui_toolkit_root/verify/report"
)

// Boundary parses toolkit boundary violations from a go list output.
type Boundary struct{}

// Name returns the parser name.
func (Boundary) Name() string { return "boundary" }

// Parse converts boundary violations into findings.
func (Boundary) Parse(t TaskInfo, stdout []byte, stderr []byte) (report.ParsedResult, error) {
	text := strings.TrimSpace(string(stdout))
	if text == "" {
		text = strings.TrimSpace(string(stderr))
	}
	lines := splitNonEmptyLines(text)
	var findings []report.Finding
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		violations := boundaryViolations(line)
		for _, v := range violations {
			findings = append(findings, report.Finding{
				Step:    t.Step,
				Kind:    "boundary",
				File:    "__unmapped__",
				Message: v,
			})
		}
	}
	return report.ParsedResult{Findings: findings}, nil
}

func boundaryViolations(line string) []string {
	// line format: import/path: [a b c]
	idx := strings.Index(line, ":")
	if idx <= 0 {
		return nil
	}
	importPath := strings.TrimSpace(line[:idx])
	imports := line[idx+1:]

	// Quick filter: if no forbidden token, skip.
	if !strings.Contains(imports, "bar") && !strings.Contains(imports, "demo") && !strings.Contains(imports, "search_tower") {
		return nil
	}

	forbidden := []string{"bar", "demo", "search_tower"}
	var out []string
	for _, f := range forbidden {
		if containsForbiddenImport(imports, f) {
			out = append(out, importPath+": imports "+f)
		}
	}
	return out
}

func containsForbiddenImport(imports string, token string) bool {
	// imports string contains bracketed list like: [fmt bar toolkit/...]
	imports = strings.ReplaceAll(imports, "[", " ")
	imports = strings.ReplaceAll(imports, "]", " ")
	fields := strings.Fields(imports)
	for _, f := range fields {
		if f == token || strings.HasPrefix(f, token+"/") {
			return true
		}
	}
	return false
}
