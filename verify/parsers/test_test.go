package parsers

import (
	"encoding/json"
	"testing"

	"ui_toolkit_root/verify/report"
)

func TestGoTestJSONName(t *testing.T) {
	if got := (GoTestJSON{Kind: "test"}).Name(); got != "go-test" {
		t.Errorf("Name() = %q, want %q", got, "go-test")
	}
	if got := (GoTestJSON{Kind: "integration"}).Name(); got != "go-test-integration" {
		t.Errorf("Name() = %q, want %q", got, "go-test-integration")
	}
	if got := (GoTestJSON{}).Name(); got != "go-test" {
		t.Errorf("Name() empty kind = %q, want %q", got, "go-test")
	}
}

func TestGoTestJSONParseEmpty(t *testing.T) {
	p := GoTestJSON{Kind: "test"}
	res, err := p.Parse(TaskInfo{Step: "s", Dir: "/tmp"}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 0 {
		t.Errorf("expected 0 findings, got %d", len(res.Findings))
	}
	if len(res.RerunCommands) != 0 {
		t.Errorf("expected 0 reruns, got %d", len(res.RerunCommands))
	}
}

func TestGoTestJSONParseNotJSON(t *testing.T) {
	p := GoTestJSON{Kind: "test"}
	_, err := p.Parse(TaskInfo{Step: "s", Dir: "/tmp"}, []byte("not json\n"), nil)
	if err == nil {
		t.Fatal("expected parser error for non-JSON input")
	}
}

func TestGoTestJSONParsePassing(t *testing.T) {
	events := []goTestEvent{
		{Action: "run", Package: "example.com/pkg", Test: "TestFoo"},
		{Action: "output", Package: "example.com/pkg", Test: "TestFoo", Output: "PASS\n"},
		{Action: "pass", Package: "example.com/pkg", Test: "TestFoo", Elapsed: 0.001},
		{Action: "pass", Package: "example.com/pkg", Elapsed: 0.002},
	}
	stdout := makeJSONLines(events)
	p := GoTestJSON{Kind: "test"}
	res, err := p.Parse(TaskInfo{Step: "test_root", Dir: "/tmp"}, stdout, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 0 {
		t.Errorf("expected 0 findings for passing test, got %d", len(res.Findings))
	}
}

func TestGoTestJSONParseFailing(t *testing.T) {
	events := []goTestEvent{
		{Action: "output", Package: "example.com/pkg", Test: "TestFail", Output: "pkg/file_test.go:10: assertion failed\n"},
		{Action: "fail", Package: "example.com/pkg", Test: "TestFail", Elapsed: 0.001},
	}
	stdout := makeJSONLines(events)
	p := GoTestJSON{Kind: "test"}
	res, err := p.Parse(TaskInfo{Step: "test_root", Dir: "/project"}, stdout, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) < 2 {
		t.Fatalf("expected >=2 findings (loc + synthetic), got %d", len(res.Findings))
	}
	loc := res.Findings[0]
	if loc.File != "/project/pkg/file_test.go" {
		t.Errorf("expected file /project/pkg/file_test.go, got %s", loc.File)
	}
	if loc.Line != 10 {
		t.Errorf("expected line 10, got %d", loc.Line)
	}
	synth := res.Findings[1]
	if synth.Message != "test failed" {
		t.Errorf("expected 'test failed', got %q", synth.Message)
	}
	if synth.Test != "TestFail" {
		t.Errorf("expected Test=TestFail, got %q", synth.Test)
	}
	if len(res.RerunCommands) > 0 {
		t.Logf("reruns: %v", res.RerunCommands)
	}
}

func TestGoTestJSONParsePackageFail(t *testing.T) {
	events := []goTestEvent{
		{Action: "fail", Package: "example.com/pkg"},
	}
	stdout := makeJSONLines(events)
	p := GoTestJSON{Kind: "test"}
	res, err := p.Parse(TaskInfo{Step: "test_root", Dir: "/tmp"}, stdout, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 1 {
		t.Fatalf("expected 1 finding, got %d", len(res.Findings))
	}
	if res.Findings[0].Message != "package failed" {
		t.Errorf("expected 'package failed', got %q", res.Findings[0].Message)
	}
	if res.Findings[0].Package != "example.com/pkg" {
		t.Errorf("expected package example.com/pkg, got %q", res.Findings[0].Package)
	}
}

func TestGoTestJSONParseFromStderr(t *testing.T) {
	events := []goTestEvent{
		{Action: "fail", Package: "example.com/pkg"},
	}
	stderr := makeJSONLines(events)
	p := GoTestJSON{Kind: "test"}
	res, err := p.Parse(TaskInfo{Step: "test_root", Dir: "/tmp"}, nil, stderr)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 1 {
		t.Errorf("expected 1 finding from stderr, got %d", len(res.Findings))
	}
}

func TestGoTestJSONIntegrationKind(t *testing.T) {
	events := []goTestEvent{
		{Action: "output", Package: "example.com/pkg", Test: "TestInt", Output: "pkg/file_test.go:5: fail\n"},
		{Action: "fail", Package: "example.com/pkg", Test: "TestInt"},
	}
	stdout := makeJSONLines(events)
	p := GoTestJSON{Kind: "integration"}
	res, err := p.Parse(TaskInfo{Step: "integration", Dir: "/tmp"}, stdout, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) < 1 {
		t.Fatal("expected findings")
	}
	for _, f := range res.Findings {
		if f.Kind != "integration" {
			t.Errorf("expected kind=integration, got %q", f.Kind)
		}
	}
	hasRerun := false
	for _, r := range res.RerunCommands {
		if contains(r, "integration") {
			hasRerun = true
			break
		}
	}
	if !hasRerun {
		t.Error("expected rerun hint with integration tags")
	}
}

func TestGoTestJSONSubtestParsing(t *testing.T) {
	events := []goTestEvent{
		{Action: "output", Package: "pkg", Test: "TestFoo/Sub1", Output: "pkg/file_test.go:3: boom\n"},
		{Action: "fail", Package: "pkg", Test: "TestFoo/Sub1"},
	}
	stdout := makeJSONLines(events)
	p := GoTestJSON{Kind: "test"}
	res, err := p.Parse(TaskInfo{Step: "test_root", Dir: "/tmp"}, stdout, nil)
	if err != nil {
		t.Fatal(err)
	}
	var synth report.Finding
	for _, f := range res.Findings {
		if f.File == "__unmapped__" {
			synth = f
			break
		}
	}
	if synth.Test != "TestFoo" {
		t.Errorf("expected Test=TestFoo, got %q", synth.Test)
	}
	if synth.Subtest != "Sub1" {
		t.Errorf("expected Subtest=Sub1, got %q", synth.Subtest)
	}
}

func TestRecordFailEvent(t *testing.T) {
	tests := []struct {
		name      string
		ev        goTestEvent
		wantPkgs  int
		wantTests int
	}{
		{"not fail action", goTestEvent{Action: "pass", Package: "pkg", Test: "T"}, 0, 0},
		{"no package", goTestEvent{Action: "fail", Package: "", Test: "T"}, 0, 0},
		{"package only", goTestEvent{Action: "fail", Package: "pkg", Test: ""}, 1, 0},
		{"package and test", goTestEvent{Action: "fail", Package: "pkg", Test: "T"}, 1, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pkgs := map[string]struct{}{}
			tf := map[string]map[string]struct{}{}
			recordFailEvent(&tt.ev, pkgs, tf)
			if len(pkgs) != tt.wantPkgs {
				t.Errorf("packages: got %d, want %d", len(pkgs), tt.wantPkgs)
			}
			for _, tests := range tf {
				if len(tests) != tt.wantTests {
					t.Errorf("tests: got %d, want %d", len(tests), tt.wantTests)
				}
			}
		})
	}
}

func TestRecordOutputFinding(t *testing.T) {
	t.Run("non-output action", func(t *testing.T) {
		ev := goTestEvent{Action: "pass", Output: "pkg/file.go:1: test"}
		var findings []report.Finding
		recordOutputFinding(&ev, &findings, TaskInfo{Step: "s", Dir: "/tmp"}, "test")
		if len(findings) != 0 {
			t.Errorf("expected 0 findings for non-output, got %d", len(findings))
		}
	})
	t.Run("output without loc", func(t *testing.T) {
		ev := goTestEvent{Action: "output", Output: "just some text"}
		var findings []report.Finding
		recordOutputFinding(&ev, &findings, TaskInfo{Step: "s", Dir: "/tmp"}, "test")
		if len(findings) != 0 {
			t.Errorf("expected 0 findings for output without loc, got %d", len(findings))
		}
	})
	t.Run("output with relative path", func(t *testing.T) {
		ev := goTestEvent{Action: "output", Output: "sub/file_test.go:42: failed\n"}
		var findings []report.Finding
		recordOutputFinding(&ev, &findings, TaskInfo{Step: "s", Dir: "/project/pkg"}, "test")
		if len(findings) != 1 {
			t.Fatal("expected 1 finding")
		}
		if findings[0].File != "/project/pkg/sub/file_test.go" {
			t.Errorf("got %q", findings[0].File)
		}
	})
	t.Run("output with empty kind falls back to test", func(t *testing.T) {
		ev := goTestEvent{Action: "output", Output: "file.go:1: msg\n"}
		var findings []report.Finding
		recordOutputFinding(&ev, &findings, TaskInfo{Step: "s", Dir: "/tmp"}, "")
		if len(findings) != 1 {
			t.Fatal("expected 1 finding")
		}
		if findings[0].Kind != kindTest {
			t.Errorf("expected kind=%q, got %q", kindTest, findings[0].Kind)
		}
	})
}

func TestAppendSyntheticFailures(t *testing.T) {
	t.Run("test with failures", func(t *testing.T) {
		tf := map[string]map[string]struct{}{"pkg": {"TestA": {}, "TestB/Sub": {}}}
		pkgs := map[string]struct{}{"pkg": {}}
		var findings []report.Finding
		appendSyntheticFailures(&findings, TaskInfo{Step: "s", Dir: "/tmp"}, "test", pkgs, tf)
		if len(findings) != 2 {
			t.Fatalf("expected 2 synthetic findings, got %d", len(findings))
		}
		for _, f := range findings {
			if f.Kind != "test" {
				t.Errorf("expected kind=test, got %q", f.Kind)
			}
			if f.File != "__unmapped__" {
				t.Errorf("expected __unmapped__, got %q", f.File)
			}
		}
	})
	t.Run("package only failure", func(t *testing.T) {
		pkgs := map[string]struct{}{"pkg": {}}
		tf := map[string]map[string]struct{}{"pkg": {}}
		var findings []report.Finding
		appendSyntheticFailures(&findings, TaskInfo{Step: "s", Dir: "/tmp"}, "", pkgs, tf)
		if len(findings) != 1 {
			t.Fatalf("expected 1 finding, got %d", len(findings))
		}
		if findings[0].Message != "package failed" {
			t.Errorf("got %q", findings[0].Message)
		}
	})
}

func TestExtractGoFileLoc(t *testing.T) {
	tests := []struct {
		input    string
		wantFile string
		wantLine int
	}{
		{"main.go:42: error message", "main.go", 42},
		{"  pkg/file_test.go:10: assertion\n", "pkg/file_test.go", 10},
		{"no match here", "", 0},
		{"file.go:abc:", "", 0},
		{"f.go:99999999999999999999: msg", "", 0}, // int overflow in Atoi
	}
	for _, tt := range tests {
		f, ln := extractGoFileLoc(tt.input)
		if f != tt.wantFile || ln != tt.wantLine {
			t.Errorf("extractGoFileLoc(%q) = (%q, %d), want (%q, %d)", tt.input, f, ln, tt.wantFile, tt.wantLine)
		}
	}
}

func TestBaseSubTest(t *testing.T) {
	if got := baseTest(""); got != "" {
		t.Errorf("baseTest empty: got %q", got)
	}
	if got := baseTest("TestFoo"); got != "TestFoo" {
		t.Errorf("baseTest no slash: got %q", got)
	}
	if got := baseTest("TestFoo/Sub"); got != "TestFoo" {
		t.Errorf("baseTest with slash: got %q", got)
	}
	if got := subTest("TestFoo"); got != "" {
		t.Errorf("subTest no slash: got %q", got)
	}
	if got := subTest("TestFoo/Sub"); got != "Sub" {
		t.Errorf("subTest with slash: got %q", got)
	}
	if got := subTest("TestFoo/Sub/Deep"); got != "Sub/Deep" {
		t.Errorf("subTest deep: got %q", got)
	}
}

func TestRerunCommands(t *testing.T) {
	pkgs := map[string]struct{}{"pkg/a": {}, "pkg/b": {}}
	tf := map[string]map[string]struct{}{"pkg/a": {"TestA": {}}, "pkg/b": {"TestB": {}}}
	reruns := rerunCommands("test", pkgs, tf)
	if len(reruns) != 4 { // 2 pkg-level + 2 test-level
		t.Fatalf("expected 4 reruns, got %d: %v", len(reruns), reruns)
	}
}

func TestRerunCommandsIntegration(t *testing.T) {
	pkgs := map[string]struct{}{"pkg/a": {}}
	tf := map[string]map[string]struct{}{}
	reruns := rerunCommands("integration", pkgs, tf)
	if len(reruns) != 2 {
		t.Fatalf("expected 2 (pkg + integration suite), got %d: %v", len(reruns), reruns)
	}
	found := false
	for _, r := range reruns {
		if contains(r, "DISPLAY=:99") {
			found = true
		}
	}
	if !found {
		t.Error("expected DISPLAY=:99 rerun hint")
	}
}

func TestUnique(t *testing.T) {
	in := []string{"a", "b", "a", "c", "b"}
	out := unique(in)
	if len(out) != 3 {
		t.Errorf("expected 3 unique, got %d", len(out))
	}
}

func TestGoTestJSONParse_EmptyStdoutStderrFallback(t *testing.T) {
	events := []goTestEvent{
		{Action: "fail", Package: "example.com/pkg"},
	}
	stderr := makeJSONLines(events)
	p := GoTestJSON{Kind: "test"}
	res, err := p.Parse(TaskInfo{Step: "s", Dir: "/tmp"}, nil, stderr)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 1 {
		t.Errorf("expected 1 finding from stderr, got %d", len(res.Findings))
	}
}

func TestGoTestJSONParse_EmptyLinesSkipped(t *testing.T) {
	// Test that empty lines in JSON are skipped
	events := []goTestEvent{
		{Action: "pass", Package: "example.com/pkg"},
	}
	raw := makeJSONLines(events)
	// Add empty lines
	raw = append(raw, '\n')
	p := GoTestJSON{Kind: "test"}
	res, err := p.Parse(TaskInfo{Step: "s", Dir: "/tmp"}, raw, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 0 {
		t.Errorf("expected 0 findings, got %d", len(res.Findings))
	}
}

func TestGoTestJSONParse_FailEventNoTestName(t *testing.T) {
	events := []goTestEvent{
		{Action: "fail", Package: "example.com/pkg"},
	}
	raw := makeJSONLines(events)
	p := GoTestJSON{Kind: "test"}
	res, err := p.Parse(TaskInfo{Step: "s", Dir: "/tmp"}, raw, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 1 {
		t.Fatalf("expected 1 finding for package fail, got %d", len(res.Findings))
	}
	if res.Findings[0].Message != "package failed" {
		t.Errorf("expected 'package failed', got %q", res.Findings[0].Message)
	}
}

func makeJSONLines(events []goTestEvent) []byte {
	out := make([]byte, 0, len(events)*128)
	for _, e := range events {
		b, _ := json.Marshal(e)
		out = append(out, b...)
		out = append(out, '\n')
	}
	return out
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && searchString(s, sub)
}

func searchString(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
