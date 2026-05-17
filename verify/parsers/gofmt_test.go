package parsers

import (
	"strings"
	"testing"
)

func TestGofmtName(t *testing.T) {
	if (Gofmt{}).Name() != "gofmt" {
		t.Error("expected gofmt name")
	}
}

func TestGofmtParseEmpty(t *testing.T) {
	res, err := (Gofmt{}).Parse(TaskInfo{Step: "fmt", Dir: "/tmp"}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 0 {
		t.Errorf("expected 0 findings, got %d", len(res.Findings))
	}
}

func TestGofmtParseFiles(t *testing.T) {
	input := "main.go\npkg/other.go\n"
	res, err := (Gofmt{}).Parse(TaskInfo{Step: "gofmt", Dir: "/project"}, []byte(input), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 2 {
		t.Fatalf("expected 2 findings, got %d", len(res.Findings))
	}
	for i, f := range res.Findings {
		if f.Kind != "gofmt" {
			t.Errorf("finding %d kind: got %q", i, f.Kind)
		}
		if !strings.HasPrefix(f.File, "/project/") {
			t.Errorf("finding %d file: got %q (expected /project/ prefix)", i, f.File)
		}
		if f.Message != "file is not gofmt'd" {
			t.Errorf("finding %d msg: got %q", i, f.Message)
		}
	}
	files := []string{res.Findings[0].File, res.Findings[1].File}
	if !strings.HasSuffix(files[0], "main.go") {
		t.Errorf("expected main.go, got %q", files[0])
	}
	if !strings.HasSuffix(files[1], "pkg/other.go") {
		t.Errorf("expected pkg/other.go, got %q", files[1])
	}
}

func TestGofmtParseWithWhitespace(t *testing.T) {
	input := "  main.go  \n\n  \n  other.go\n"
	res, err := (Gofmt{}).Parse(TaskInfo{Step: "fmt", Dir: "/tmp"}, []byte(input), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 2 {
		t.Errorf("expected 2 findings, got %d", len(res.Findings))
	}
}

func TestSplitNonEmptyLines(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want int
	}{
		{"empty", "", 0},
		{"whitespace only", "  \n  \n", 0},
		{"one line", "hello\n", 1},
		{"with blanks", "a\n\nb\n", 2},
		{"windows CRLF", "a\r\nb\r\n", 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := splitNonEmptyLines(tt.in)
			if len(got) != tt.want {
				t.Errorf("got %d, want %d", len(got), tt.want)
			}
		})
	}
}

// Ensure Gofmt implements Parser.
var _ Parser = Gofmt{}

func TestGofmtParse_AbsolutePath(t *testing.T) {
	res, err := (Gofmt{}).Parse(TaskInfo{Step: "fmt", Dir: "/tmp"}, []byte("/absolute/path/main.go\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 1 {
		t.Fatalf("expected 1 finding, got %d", len(res.Findings))
	}
	if res.Findings[0].File != "/absolute/path/main.go" {
		t.Errorf("file: got %q", res.Findings[0].File)
	}
}

func TestGofmtParse_WhitespaceOnlyLines(t *testing.T) {
	res, err := (Gofmt{}).Parse(TaskInfo{Step: "fmt", Dir: "/tmp"}, []byte("  \n  \n  \n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 0 {
		t.Errorf("expected 0 findings, got %d", len(res.Findings))
	}
}
