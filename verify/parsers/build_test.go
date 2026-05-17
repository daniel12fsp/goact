package parsers

import (
	"strings"
	"testing"

	"ui_toolkit_root/verify/report"
)

func TestGoBuildName(t *testing.T) {
	if (GoBuild{}).Name() != "go-build" {
		t.Error("expected go-build name")
	}
}

func TestGoBuildParseEmpty(t *testing.T) {
	res, err := (GoBuild{}).Parse(TaskInfo{Step: "build", Dir: "/tmp"}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 0 {
		t.Errorf("expected 0 findings, got %d", len(res.Findings))
	}
}

func TestGoBuildParseLines(t *testing.T) {
	tests := []struct {
		name     string
		line     string
		wantFile string
		wantLine int
		wantCol  int
		wantMsg  string
	}{
		{"3-part loc", "main.go:10:5: syntax error", "main.go", 10, 5, "syntax error"},
		{"2-part loc", "pkg/file.go:42: undefined variable", "pkg/file.go", 42, 0, "undefined variable"},
		{"unmapped", "some random error", "__unmapped__", 0, 0, "some random error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := (GoBuild{}).Parse(TaskInfo{Step: "build", Dir: "/project"}, []byte(tt.line+"\n"), nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(res.Findings) != 1 {
				t.Fatalf("expected 1 finding, got %d", len(res.Findings))
			}
			assertBuildFinding(t, res.Findings[0], tt.wantFile, tt.wantLine, tt.wantCol, tt.wantMsg)
		})
	}
}

func assertBuildFinding(t *testing.T, f report.Finding, wantFile string, wantLine, wantCol int, wantMsg string) {
	t.Helper()
	if f.Kind != "build" {
		t.Errorf("kind: got %q", f.Kind)
	}
	if f.Line != wantLine {
		t.Errorf("line: got %d, want %d", f.Line, wantLine)
	}
	if f.Column != wantCol {
		t.Errorf("col: got %d, want %d", f.Column, wantCol)
	}
	checkBuildFile(t, f.File, wantFile)
	if wantMsg != "" && f.Message != wantMsg {
		t.Errorf("msg: got %q, want %q", f.Message, wantMsg)
	}
}

func checkBuildFile(t *testing.T, got, want string) {
	t.Helper()
	if want == "__unmapped__" {
		if got != "__unmapped__" {
			t.Errorf("file: got %q, want __unmapped__", got)
		}
	} else if !strings.HasSuffix(got, want) {
		t.Errorf("file: got %q, expected suffix %q", got, want)
	}
}

func TestGoBuildParseRelativePath(t *testing.T) {
	res, err := (GoBuild{}).Parse(TaskInfo{Step: "build", Dir: "/project/pkg"}, []byte("sub/file.go:5: error\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 1 {
		t.Fatal("expected 1 finding")
	}
	if res.Findings[0].File != "/project/pkg/sub/file.go" {
		t.Errorf("got %q", res.Findings[0].File)
	}
}

func TestGoBuildParseFromStdout(t *testing.T) {
	res, err := (GoBuild{}).Parse(TaskInfo{Step: "build", Dir: "/tmp"}, []byte("main.go:1:1: err"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 1 {
		t.Error("expected finding from stdout")
	}
}

func TestParseBuildLineInvalid(t *testing.T) {
	_, _, _, _, ok := parseBuildLine("")
	if ok {
		t.Error("expected false for empty")
	}
	_, _, _, _, ok = parseBuildLine("file.go:abc: msg")
	if ok {
		t.Error("expected false for non-numeric line")
	}
}

func TestParseBuildLine_3PartValid(t *testing.T) {
	file, ln, col, msg, ok := parseBuildLine("main.go:42:10: syntax error")
	if !ok {
		t.Fatal("expected ok for 3-part format")
	}
	if file != "main.go" || ln != 42 || col != 10 || msg != "syntax error" {
		t.Errorf("got file=%q ln=%d col=%d msg=%q", file, ln, col, msg)
	}
}

func TestParseBuildLine_2PartValid(t *testing.T) {
	file, ln, col, msg, ok := parseBuildLine("pkg/file.go:99: undefined variable")
	if !ok {
		t.Fatal("expected ok for 2-part format")
	}
	if file != "pkg/file.go" || ln != 99 || col != 0 || msg != "undefined variable" {
		t.Errorf("got file=%q ln=%d col=%d msg=%q", file, ln, col, msg)
	}
}

func TestParseBuildLine_3PartInvalidLine(t *testing.T) {
	_, _, _, _, ok := parseBuildLine("file.go:abc:10: error")
	if ok {
		t.Error("expected false for 3-part with invalid line")
	}
}

func TestParseBuildLine_3PartInvalidColumn(t *testing.T) {
	// Use an overflow value that strconv.Atoi will fail on.
	// 99999999999999999999 overflows int64.
	_, _, _, _, ok := parseBuildLine("file.go:1:99999999999999999999: error")
	if ok {
		t.Error("expected false for 3-part with overflow column")
	}
}

func TestParseBuildLine_2PartInvalidLine(t *testing.T) {
	_, _, _, _, ok := parseBuildLine("file.go:abc: error")
	if ok {
		t.Error("expected false for 2-part with invalid line")
	}
}

func TestParseBuildLine_2PartOverflowLine(t *testing.T) {
	// Overflow value that strconv.Atoi will fail on.
	_, _, _, _, ok := parseBuildLine("file.go:99999999999999999999: error")
	if ok {
		t.Error("expected false for 2-part with overflow line number")
	}
}

func TestParseBuildLine_3PartOverflowLine(t *testing.T) {
	_, _, _, _, ok := parseBuildLine("file.go:99999999999999999999:1: error")
	if ok {
		t.Error("expected false for 3-part with overflow line number")
	}
}

// Ensure GoBuild implements Parser.
var _ Parser = GoBuild{}
