package parsers

import (
	"testing"
)

func TestBoundaryName(t *testing.T) {
	if (Boundary{}).Name() != "boundary" {
		t.Error("expected boundary name")
	}
}

func TestBoundaryParseEmpty(t *testing.T) {
	res, err := (Boundary{}).Parse(TaskInfo{Step: "b", Dir: "/tmp"}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 0 {
		t.Errorf("expected 0 findings, got %d", len(res.Findings))
	}
}

func TestBoundaryParseClean(t *testing.T) {
	input := "ui_toolkit_root/toolkit/flux: [ui_toolkit_root/toolkit/log]\n"
	res, err := (Boundary{}).Parse(TaskInfo{Step: "boundary", Dir: "/tmp"}, []byte(input), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 0 {
		t.Errorf("expected 0 findings for clean import, got %d", len(res.Findings))
	}
}

func TestBoundaryParseViolationBar(t *testing.T) {
	input := "ui_toolkit_root/toolkit/flux: [bar something]\n"
	res, err := (Boundary{}).Parse(TaskInfo{Step: "boundary", Dir: "/tmp"}, []byte(input), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 1 {
		t.Fatalf("expected 1 violation, got %d", len(res.Findings))
	}
	if res.Findings[0].Kind != "boundary" {
		t.Errorf("expected kind=boundary, got %q", res.Findings[0].Kind)
	}
}

func TestBoundaryParseViolationDemo(t *testing.T) {
	input := "pkg: [demo]\n"
	res, err := (Boundary{}).Parse(TaskInfo{Step: "b", Dir: "/tmp"}, []byte(input), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 1 {
		t.Fatalf("expected 1 violation, got %d", len(res.Findings))
	}
}

func TestBoundaryParseViolationSearchTower(t *testing.T) {
	input := "pkg: [search_tower/something]\n"
	res, err := (Boundary{}).Parse(TaskInfo{Step: "b", Dir: "/tmp"}, []byte(input), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 1 {
		t.Fatalf("expected 1 violation, got %d", len(res.Findings))
	}
}

func TestBoundaryParseFromStderr(t *testing.T) {
	input := "pkg: [bar]\n"
	res, err := (Boundary{}).Parse(TaskInfo{Step: "b", Dir: "/tmp"}, nil, []byte(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 1 {
		t.Error("expected finding from stderr")
	}
}

func TestBoundaryParseMultipleLines(t *testing.T) {
	input := "pkg/a: [bar]\npkg/b: [demo]\npkg/c: [clean]\n"
	res, err := (Boundary{}).Parse(TaskInfo{Step: "b", Dir: "/tmp"}, []byte(input), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 2 {
		t.Fatalf("expected 2 violations, got %d", len(res.Findings))
	}
}

func TestBoundaryParseMalformedLine(t *testing.T) {
	res, err := (Boundary{}).Parse(TaskInfo{Step: "b", Dir: "/tmp"}, []byte("no colon here\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 0 {
		t.Errorf("expected 0 findings for malformed, got %d", len(res.Findings))
	}
}

func TestContainsForbiddenImport(t *testing.T) {
	if containsForbiddenImport("[fmt bar os]", "bar") != true {
		t.Error("expected true for exact match")
	}
	if containsForbiddenImport("[fmt]", "bar") != false {
		t.Error("expected false when absent")
	}
	if containsForbiddenImport("[fmt search_tower/blah]", "search_tower") != true {
		t.Error("expected true for prefix match")
	}
	if containsForbiddenImport("[bar]", "bar") != true {
		t.Error("expected true for single element")
	}
}

func TestBoundaryViolationsEdge(t *testing.T) {
	v := boundaryViolations(": [bar]")
	if len(v) != 0 {
		t.Error("expected 0 for empty import path")
	}
}

// Ensure Boundary implements Parser interface.
var _ Parser = Boundary{}

func TestBoundaryParse_ColonAtStart(t *testing.T) {
	res, err := (Boundary{}).Parse(TaskInfo{Step: "b", Dir: "/tmp"}, []byte(": [bar]\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 0 {
		t.Errorf("expected 0 findings for colon at start (empty path), got %d", len(res.Findings))
	}
}

func TestBoundaryParse_BarPrefixInList(t *testing.T) {
	input := "pkg/x: [bar/inner/path]\n"
	res, err := (Boundary{}).Parse(TaskInfo{Step: "b", Dir: "/tmp"}, []byte(input), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 1 {
		t.Errorf("expected 1 finding for bar/ prefix, got %d", len(res.Findings))
	}
}

func TestBoundaryParse_CleanWithOnlyToolkit(t *testing.T) {
	input := "pkg/x: [fmt os toolkit/flux]\n"
	res, err := (Boundary{}).Parse(TaskInfo{Step: "b", Dir: "/tmp"}, []byte(input), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 0 {
		t.Errorf("expected 0 findings for toolkit imports, got %d", len(res.Findings))
	}
}

func TestBoundaryParse_SearchTowerPrefix(t *testing.T) {
	input := "pkg/x: [fmt search_tower/something]\n"
	res, err := (Boundary{}).Parse(TaskInfo{Step: "b", Dir: "/tmp"}, []byte(input), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 1 {
		t.Errorf("expected 1 finding for search_tower/ prefix, got %d", len(res.Findings))
	}
}

func TestContainsForbiddenImport_DemoPrefix(t *testing.T) {
	if !containsForbiddenImport("[demo/blah]", "demo") {
		t.Error("expected true for demo/ prefix")
	}
	if !containsForbiddenImport("[demo]", "demo") {
		t.Error("expected true for exact demo match")
	}
	if containsForbiddenImport("[fmt]", "demo") {
		t.Error("expected false when not present")
	}
}
