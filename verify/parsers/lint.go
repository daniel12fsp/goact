package parsers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"ui_toolkit_root/verify/report"
)

// GolangCILint parses golangci-lint JSON output.
type GolangCILint struct{}

// Name returns the parser name.
func (GolangCILint) Name() string { return "golangci-lint" }

type golangciJSON struct {
	Issues []struct {
		FromLinter string `json:"FromLinter"`
		Text       string `json:"Text"`
		Pos        struct {
			Filename string `json:"Filename"`
			Line     int    `json:"Line"`
			Column   int    `json:"Column"`
		} `json:"Pos"`
	} `json:"Issues"`
}

// Parse converts golangci-lint JSON output into findings.
func (GolangCILint) Parse(t TaskInfo, stdout []byte, stderr []byte) (report.ParsedResult, error) {
	b := bytesTrimSpace(stdout)
	if len(b) == 0 {
		// Some versions may write JSON to stderr.
		b = bytesTrimSpace(stderr)
	}
	if len(b) == 0 {
		return report.ParsedResult{}, nil
	}

	var payload golangciJSON
	if err := json.Unmarshal(b, &payload); err != nil {
		return report.ParsedResult{}, fmt.Errorf("verify/parsers/lint: parse json: %w", err)
	}

	findings := make([]report.Finding, 0, len(payload.Issues))
	for _, is := range payload.Issues {
		file := strings.TrimSpace(is.Pos.Filename)
		if file == "" {
			file = "__unmapped__"
		} else if !filepath.IsAbs(file) {
			file = filepath.Clean(filepath.Join(t.Dir, file))
		}

		msg := strings.TrimSpace(is.Text)
		if is.FromLinter != "" {
			msg = strings.TrimSpace(is.FromLinter) + ": " + msg
		}

		findings = append(findings, report.Finding{
			Step:    t.Step,
			Kind:    "lint",
			File:    file,
			Line:    is.Pos.Line,
			Column:  is.Pos.Column,
			Message: msg,
		})
	}
	return report.ParsedResult{Findings: findings}, nil
}

func bytesTrimSpace(b []byte) []byte {
	s := strings.TrimSpace(string(b))
	return []byte(s)
}

// LintStdoutJSONLFilter returns a function that transforms golangci-lint JSON
// stdout (wrapped in {"Issues":[...], "Report":{...}}) into JSONL format:
// one issue per line, no Report wrapper.
func LintStdoutJSONLFilter() func([]byte) []byte {
	return func(raw []byte) []byte {
		b := bytesTrimSpace(raw)
		if len(b) == 0 {
			return raw
		}

		var payload golangciJSON
		if err := json.Unmarshal(b, &payload); err != nil {
			// If parsing fails, return original output unchanged.
			return raw
		}

		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		for _, is := range payload.Issues {
			if err := enc.Encode(is); err != nil {
				return raw // fallback on encode error
			}
		}
		if buf.Len() == 0 {
			// No issues. Write empty JSONL (no contents).
			return []byte{}
		}
		return buf.Bytes()
	}
}
