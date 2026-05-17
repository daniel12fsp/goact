package parsers

import (
	"testing"
)

func TestCoverageGateName(t *testing.T) {
	if (CoverageGate{}).Name() != "coverage" {
		t.Error("expected coverage name")
	}
}

func TestCoverageGateParseEmpty(t *testing.T) {
	_, err := (CoverageGate{Threshold: 90}).Parse(TaskInfo{Step: "cov", Dir: "/tmp"}, nil, nil)
	if err == nil {
		t.Fatal("expected error for empty input")
	}
}

func TestCoverageGateParsePassing(t *testing.T) {
	input := "total:\t(statements)\t95.5%\n"
	res, err := (CoverageGate{Threshold: 90, Profile: "cover.out"}).Parse(TaskInfo{Step: "cov", Dir: "/tmp"}, []byte(input), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 0 {
		t.Errorf("expected 0 findings for passing, got %d", len(res.Findings))
	}
	if res.Meta["total"] != 95.5 {
		t.Errorf("expected 95.5 in meta, got %v", res.Meta["total"])
	}
}

func TestCoverageGateParseFailing(t *testing.T) {
	input := "total:\t(statements)\t45.2%\n"
	res, err := (CoverageGate{Threshold: 90, Profile: "cover.out"}).Parse(TaskInfo{Step: "cov", Dir: "/tmp"}, []byte(input), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 1 {
		t.Fatalf("expected 1 finding for failing, got %d", len(res.Findings))
	}
	if res.Findings[0].Kind != "coverage" {
		t.Errorf("expected coverage kind, got %q", res.Findings[0].Kind)
	}
	if res.Findings[0].Rerun == "" {
		t.Error("expected rerun hint")
	}
	if res.Meta["total"] != 45.2 {
		t.Errorf("expected 45.2 in meta, got %v", res.Meta["total"])
	}
}

func TestCoverageGateParseExactThreshold(t *testing.T) {
	input := "total:\t(statements)\t90.0%\n"
	res, err := (CoverageGate{Threshold: 90}).Parse(TaskInfo{Step: "cov", Dir: "/tmp"}, []byte(input), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 0 {
		t.Error("expected 0 findings at exact threshold")
	}
}

func TestCoverageGateParseFromStderr(t *testing.T) {
	input := "total:\t(statements)\t100.0%\n"
	res, err := (CoverageGate{Threshold: 90}).Parse(TaskInfo{Step: "cov", Dir: "/tmp"}, nil, []byte(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 0 {
		t.Error("expected 0 findings from stderr")
	}
}

func TestCoverageGateParseNoMatch(t *testing.T) {
	_, err := (CoverageGate{Threshold: 90}).Parse(TaskInfo{Step: "cov", Dir: "/tmp"}, []byte("some output\nno total line\n"), nil)
	if err == nil {
		t.Fatal("expected error when no total line found")
	}
}

func TestCoverageGateParseInvalidNumber(t *testing.T) {
	_, err := (CoverageGate{Threshold: 90}).Parse(TaskInfo{Step: "cov", Dir: "/tmp"}, []byte("total:\t(statements)\tnotanumber%\n"), nil)
	if err != nil {
		t.Logf("error (expected): %v", err)
	} else {
		t.Fatal("expected error for invalid number")
	}
}

// Ensure CoverageGate implements Parser.
var _ Parser = CoverageGate{}

func TestCoverageGateParse_InvalidPercent(t *testing.T) {
	// A line that matches the regex but ParseFloat fails.
	// Use a value that exceeds float64 precision in a way that ParseFloat may choke on.
	// Actually, ParseFloat is lenient. Use something truly unparseable: "--"
	input := "total:\t(statements)\t--%\n"
	_, err := (CoverageGate{Threshold: 90}).Parse(TaskInfo{Step: "cov", Dir: "/tmp"}, []byte(input), nil)
	if err == nil {
		t.Fatal("expected error for unparseable percentage")
	}
}
