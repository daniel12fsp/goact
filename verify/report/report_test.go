package report

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestGroupFindingsByFileEmpty(t *testing.T) {
	groups := GroupFindingsByFile(nil)
	if len(groups) != 0 {
		t.Errorf("expected 0 groups, got %d", len(groups))
	}
}

func TestGroupFindingsByFile(t *testing.T) {
	findings := []Finding{
		{Step: "lint", Kind: "lint", File: "main.go", Line: 10, Message: "issue A"},
		{Step: "lint", Kind: "lint", File: "main.go", Line: 5, Message: "issue B"},
		{Step: "build", Kind: "build", File: "pkg/file.go", Line: 3, Message: "build err"},
	}
	groups := GroupFindingsByFile(findings)
	if len(groups) != 2 {
		t.Fatalf("expected 2 groups, got %d", len(groups))
	}
	// Most findings first (main.go with 2)
	if groups[0].File != "main.go" {
		t.Errorf("first group: got %q, want main.go", groups[0].File)
	}
	if groups[0].Count != 2 {
		t.Errorf("main.go count: got %d, want 2", groups[0].Count)
	}
	// Line-sorted within group
	if groups[0].Findings[0].Line != 5 || groups[0].Findings[1].Line != 10 {
		t.Errorf("lines not sorted: %d, %d", groups[0].Findings[0].Line, groups[0].Findings[1].Line)
	}
}

func TestGroupFindingsByFileRerunsExcluded(t *testing.T) {
	findings := []Finding{
		{Step: "test", Kind: "rerun", File: "file.go", Message: "rerun", Rerun: "go test"},
		{Step: "lint", Kind: "lint", File: "main.go", Message: "lint issue"},
	}
	groups := GroupFindingsByFile(findings)
	if len(groups) != 1 {
		t.Fatalf("expected 1 group (reruns excluded), got %d", len(groups))
	}
	if groups[0].File != "main.go" {
		t.Errorf("got %q", groups[0].File)
	}
}

func TestGroupFindingsByFileEmptyFileName(t *testing.T) {
	findings := []Finding{
		{Step: "test", Kind: "test", File: "", Message: "no file"},
		{Step: "test", Kind: "test", File: "  ", Message: "whitespace"},
	}
	groups := GroupFindingsByFile(findings)
	if len(groups) != 1 {
		t.Fatalf("expected 1 group for __unmapped__, got %d", len(groups))
	}
	if groups[0].File != "__unmapped__" {
		t.Errorf("got %q", groups[0].File)
	}
	if groups[0].Count != 2 {
		t.Errorf("count: got %d, want 2", groups[0].Count)
	}
}

func TestGroupedByFileJSON(t *testing.T) {
	groups := []GroupedByFile{
		{File: "main.go", Count: 1, Findings: []Finding{{Step: "lint", Kind: "lint", File: "main.go", Line: 10, Message: "test"}}},
	}
	b, err := GroupedByFileJSON(groups)
	if err != nil {
		t.Fatal(err)
	}
	var decoded []GroupedByFile
	if err := json.Unmarshal(b, &decoded); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(decoded) != 1 || decoded[0].File != "main.go" {
		t.Errorf("roundtrip failed: %v", decoded)
	}
}

func TestGroupedByFileText(t *testing.T) {
	groups := []GroupedByFile{
		{File: "main.go", Count: 2, Findings: []Finding{
			{Step: "lint", Kind: "lint", File: "main.go", Line: 10, Message: "lint issue"},
			{Step: "build", Kind: "build", File: "main.go", Line: 42, Message: "build failure"},
		}},
	}
	text := string(GroupedByFileText(groups))
	if !strings.Contains(text, "main.go (2)") {
		t.Errorf("missing header: %q", text)
	}
	if !strings.Contains(text, ":10") {
		t.Errorf("missing line number: %q", text)
	}
	if !strings.Contains(text, ":42") {
		t.Errorf("missing line number: %q", text)
	}
}

func TestGroupedByFileTextEmpty(t *testing.T) {
	text := string(GroupedByFileText(nil))
	if text != "" {
		t.Errorf("expected empty, got %q", text)
	}
}

func TestGroupedByFileTextWithColumn(t *testing.T) {
	groups := []GroupedByFile{
		{File: "f.go", Count: 1, Findings: []Finding{
			{Step: "lint", Kind: "lint", File: "f.go", Line: 10, Column: 5, Message: "msg"},
		}},
	}
	text := string(GroupedByFileText(groups))
	if !strings.Contains(text, ":10:5") {
		t.Errorf("missing column: %q", text)
	}
}

func TestGroupedByFileTextWithPackageTest(t *testing.T) {
	groups := []GroupedByFile{
		{File: "f.go", Count: 1, Findings: []Finding{
			{Step: "test", Kind: "test", File: "f.go", Line: 5, Message: "fail", Package: "pkg", Test: "TestFoo", Subtest: "Sub"},
		}},
	}
	text := string(GroupedByFileText(groups))
	if !strings.Contains(text, "[pkg TestFoo Sub]") {
		t.Errorf("missing test tag: %q", text)
	}
}

func TestFormatLocation(t *testing.T) {
	tests := []struct {
		f    Finding
		want string
	}{
		{Finding{}, ""},
		{Finding{Line: 5}, ":5"},
		{Finding{Line: 10, Column: 3}, ":10:3"},
	}
	for _, tt := range tests {
		got := formatLocation(tt.f)
		if got != tt.want {
			t.Errorf("formatLocation(%v) = %q, want %q", tt.f, got, tt.want)
		}
	}
}

func TestFormatTestTag(t *testing.T) {
	tests := []struct {
		f    Finding
		want string
	}{
		{Finding{}, ""},
		{Finding{Package: "pkg"}, " [pkg]"},
		{Finding{Package: "pkg", Test: "T"}, " [pkg T]"},
		{Finding{Package: "pkg", Test: "T", Subtest: "S"}, " [pkg T S]"},
		{Finding{Test: "T", Subtest: "S"}, " [T S]"},
	}
	for _, tt := range tests {
		got := formatTestTag(tt.f)
		if got != tt.want {
			t.Errorf("formatTestTag(%v) = %q, want %q", tt.f, got, tt.want)
		}
	}
}

func TestUniqueRerunCommands(t *testing.T) {
	findings := []Finding{
		{Step: "test", Kind: "test", Rerun: "go test -run A"},
		{Step: "test", Kind: "test", Rerun: "go test -run B"},
		{Step: "test", Kind: "test", Rerun: "go test -run A"}, // dup
		{Step: "test", Kind: "test", Rerun: "  "},             // whitespace
		{Step: "test", Kind: "test", Rerun: ""},               // empty
	}
	reruns := UniqueRerunCommands(findings)
	if len(reruns) != 2 {
		t.Fatalf("expected 2 unique reruns, got %d: %v", len(reruns), reruns)
	}
	if reruns[0] > reruns[1] {
		t.Error("expected sorted output")
	}
}

func TestFindingJSONFields(t *testing.T) {
	f := Finding{
		Step:    "lint",
		Kind:    "lint",
		File:    "main.go",
		Line:    10,
		Column:  5,
		Message: "test message",
		Package: "pkg",
		Test:    "TestFoo",
		Subtest: "Sub",
		Rerun:   "go test",
	}
	b, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println(string(b))
	var decoded Finding
	if err := json.Unmarshal(b, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Step != "lint" || decoded.Line != 10 {
		t.Errorf("roundtrip: %+v", decoded)
	}
}

// --- GroupFindingsByFile sort edge cases ---

func TestGroupFindingsByFile_SameLineDiffColumn(t *testing.T) {
	findings := []Finding{
		{Step: "lint", Kind: "lint", File: "f.go", Line: 10, Column: 5, Message: "b"},
		{Step: "lint", Kind: "lint", File: "f.go", Line: 10, Column: 2, Message: "a"},
	}
	groups := GroupFindingsByFile(findings)
	if groups[0].Findings[0].Column != 2 {
		t.Errorf("expected column 2 first, got %d", groups[0].Findings[0].Column)
	}
}

func TestGroupFindingsByFile_SameLineColDiffStep(t *testing.T) {
	// Insert in reverse alphabetical order; sort should order by Step ascending
	findings := []Finding{
		{Step: "z_step", Kind: "lint", File: "f.go", Line: 5, Message: "b"},
		{Step: "a_step", Kind: "lint", File: "f.go", Line: 5, Message: "a"},
	}
	groups := GroupFindingsByFile(findings)
	if groups[0].Findings[0].Step != "a_step" {
		t.Errorf("expected a_step first, got %s", groups[0].Findings[0].Step)
	}
}

func TestGroupFindingsByFile_SameLineColStepDiffMessage(t *testing.T) {
	findings := []Finding{
		{Step: "lint", Kind: "lint", File: "f.go", Line: 5, Message: "z-message"},
		{Step: "lint", Kind: "lint", File: "f.go", Line: 5, Message: "a-message"},
	}
	groups := GroupFindingsByFile(findings)
	if groups[0].Findings[0].Message != "a-message" {
		t.Errorf("expected a-message first, got %s", groups[0].Findings[0].Message)
	}
}

func TestGroupFindingsByFile_SameCountDiffFile(t *testing.T) {
	findings := []Finding{
		{Step: "lint", Kind: "lint", File: "b.go", Line: 1, Message: "x"},
		{Step: "lint", Kind: "lint", File: "a.go", Line: 1, Message: "x"},
	}
	groups := GroupFindingsByFile(findings)
	if groups[0].File != "a.go" {
		t.Errorf("expected a.go first (alphabetic tiebreaker), got %s", groups[0].File)
	}
}
