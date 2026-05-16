package parsers

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestGolangCILintName(t *testing.T) {
	if (GolangCILint{}).Name() != "golangci-lint" {
		t.Error("expected golangci-lint name")
	}
}

func TestGolangCILintParseEmpty(t *testing.T) {
	res, err := (GolangCILint{}).Parse(TaskInfo{Step: "lint", Dir: "/tmp"}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 0 {
		t.Errorf("expected 0 findings, got %d", len(res.Findings))
	}
}

func TestGolangCILintParseIssues(t *testing.T) {
	payload := golangciJSON{
		Issues: []struct {
			FromLinter string `json:"FromLinter"`
			Text       string `json:"Text"`
			Pos        struct {
				Filename string `json:"Filename"`
				Line     int    `json:"Line"`
				Column   int    `json:"Column"`
			} `json:"Pos"`
		}{
			{
				FromLinter: "gosec",
				Text:       "G204: Subprocess launched with variable",
				Pos: struct {
					Filename string `json:"Filename"`
					Line     int    `json:"Line"`
					Column   int    `json:"Column"`
				}{Filename: "main.go", Line: 42, Column: 10},
			},
			{
				FromLinter: "revive",
				Text:       "if-return: redundant if",
				Pos: struct {
					Filename string `json:"Filename"`
					Line     int    `json:"Line"`
					Column   int    `json:"Column"`
				}{Filename: "pkg/file.go", Line: 17, Column: 1},
			},
		},
	}
	b, _ := json.Marshal(payload)
	res, err := (GolangCILint{}).Parse(TaskInfo{Step: "lint", Dir: "/project"}, b, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 2 {
		t.Fatalf("expected 2 findings, got %d", len(res.Findings))
	}
	if res.Findings[0].Line != 42 {
		t.Errorf("line 0: got %d", res.Findings[0].Line)
	}
	if res.Findings[0].Column != 10 {
		t.Errorf("column 0: got %d", res.Findings[0].Column)
	}
	if !strings.Contains(res.Findings[0].Message, "gosec") {
		t.Errorf("msg should contain linter: got %q", res.Findings[0].Message)
	}
}

func TestGolangCILintParseFromStderr(t *testing.T) {
	payload := golangciJSON{
		Issues: []struct {
			FromLinter string `json:"FromLinter"`
			Text       string `json:"Text"`
			Pos        struct {
				Filename string `json:"Filename"`
				Line     int    `json:"Line"`
				Column   int    `json:"Column"`
			} `json:"Pos"`
		}{
			{
				FromLinter: "errcheck",
				Text:       "error not checked",
				Pos: struct {
					Filename string `json:"Filename"`
					Line     int    `json:"Line"`
					Column   int    `json:"Column"`
				}{Filename: "x.go", Line: 1, Column: 1},
			},
		},
	}
	b, _ := json.Marshal(payload)
	res, err := (GolangCILint{}).Parse(TaskInfo{Step: "lint", Dir: "/tmp"}, nil, b)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 1 {
		t.Error("expected finding from stderr")
	}
}

func TestGolangCILintParseNotJSON(t *testing.T) {
	_, err := (GolangCILint{}).Parse(TaskInfo{Step: "lint", Dir: "/tmp"}, []byte("not json"), nil)
	if err == nil {
		t.Fatal("expected parse error for non-JSON")
	}
}

func TestGolangCILintParseEmptyFilename(t *testing.T) {
	payload := golangciJSON{
		Issues: []struct {
			FromLinter string `json:"FromLinter"`
			Text       string `json:"Text"`
			Pos        struct {
				Filename string `json:"Filename"`
				Line     int    `json:"Line"`
				Column   int    `json:"Column"`
			} `json:"Pos"`
		}{
			{
				FromLinter: "linter",
				Text:       "issue",
				Pos: struct {
					Filename string `json:"Filename"`
					Line     int    `json:"Line"`
					Column   int    `json:"Column"`
				}{Filename: "", Line: 0, Column: 0},
			},
		},
	}
	b, _ := json.Marshal(payload)
	res, err := (GolangCILint{}).Parse(TaskInfo{Step: "lint", Dir: "/tmp"}, b, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 1 {
		t.Fatal("expected 1 finding")
	}
	if res.Findings[0].File != "__unmapped__" {
		t.Errorf("expected __unmapped__, got %q", res.Findings[0].File)
	}
}

func TestBytesTrimSpace(t *testing.T) {
	if len(bytesTrimSpace([]byte("  \n\t  "))) != 0 {
		t.Error("expected empty")
	}
	if string(bytesTrimSpace([]byte("hello"))) != "hello" {
		t.Error("expected hello")
	}
}

// Ensure GolangCILint implements Parser.
var _ Parser = GolangCILint{}

func TestLintStdoutJSONLFilter(t *testing.T) {
	// Filter with issues → produces JSONL.
	payload := golangciJSON{
		Issues: []struct {
			FromLinter string `json:"FromLinter"`
			Text       string `json:"Text"`
			Pos        struct {
				Filename string `json:"Filename"`
				Line     int    `json:"Line"`
				Column   int    `json:"Column"`
			} `json:"Pos"`
		}{
			{FromLinter: "gosec", Text: "issue", Pos: struct {
				Filename string `json:"Filename"`
				Line     int    `json:"Line"`
				Column   int    `json:"Column"`
			}{Filename: "f.go", Line: 1, Column: 1}},
		},
	}
	b, _ := json.Marshal(payload)
	filter := LintStdoutJSONLFilter()
	result := filter(b)
	if len(result) == 0 {
		t.Error("expected non-empty JSONL output")
	}
	// Each line should be valid JSON.
	for _, line := range strings.Split(strings.TrimSpace(string(result)), "\n") {
		if !json.Valid([]byte(line)) {
			t.Errorf("invalid JSON line: %q", line)
		}
	}
}

func TestLintStdoutJSONLFilter_Empty(t *testing.T) {
	filter := LintStdoutJSONLFilter()
	// Filter returns original raw when trimmed-to-empty, not empty bytes.
	raw := []byte("   ")
	result := filter(raw)
	if string(result) != string(raw) {
		t.Errorf("expected original raw for whitespace-only, got %q", result)
	}
}

func TestLintStdoutJSONLFilter_NotJSON(t *testing.T) {
	filter := LintStdoutJSONLFilter()
	raw := []byte("not json")
	result := filter(raw)
	if string(result) != string(raw) {
		t.Errorf("expected raw fallback for non-JSON, got %q", result)
	}
}

func TestLintStdoutJSONLFilter_NoIssues(t *testing.T) {
	payload := golangciJSON{} // no issues
	b, _ := json.Marshal(payload)
	filter := LintStdoutJSONLFilter()
	result := filter(b)
	if len(result) != 0 {
		t.Errorf("expected empty for no issues, got %q", result)
	}
}
