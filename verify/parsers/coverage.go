package parsers

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"ui_toolkit_root/verify/report"
)

// CoverageGate parses `go tool cover -func` output and enforces a minimum total.
type CoverageGate struct {
	Profile   string
	Threshold float64
}

// Name returns the parser name.
func (CoverageGate) Name() string { return "coverage" }

var reTotal = regexp.MustCompile(`^total:\s+\(statements\)\s+([0-9]+\.[0-9]+)%$`)

// Parse parses the total coverage line and returns a finding on failure.
func (p CoverageGate) Parse(t TaskInfo, stdout []byte, stderr []byte) (report.ParsedResult, error) {
	text := strings.TrimSpace(string(stdout))
	if text == "" {
		text = strings.TrimSpace(string(stderr))
	}
	lines := splitNonEmptyLines(text)
	for _, line := range lines {
		m := reTotal.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil {
			continue
		}
		val, err := strconv.ParseFloat(m[1], 64)
		if err != nil {
			return report.ParsedResult{}, fmt.Errorf("verify/parsers/coverage: parse total percent: %w", err)
		}
		if val >= p.Threshold {
			return report.ParsedResult{Meta: map[string]any{"total": val}}, nil
		}
		return report.ParsedResult{
			Findings: []report.Finding{{
				Step:    t.Step,
				Kind:    "coverage",
				File:    "__unmapped__",
				Message: fmt.Sprintf("total coverage %.1f%% < %.1f%% (profile %s)", val, p.Threshold, p.Profile),
				Rerun:   fmt.Sprintf("go test -race -cover -coverprofile %s -count=1 -timeout 1m ./...", p.Profile),
			}},
			Meta: map[string]any{"total": val},
		}, nil
	}
	return report.ParsedResult{}, fmt.Errorf("verify/parsers/coverage: failed to extract total coverage")
}
