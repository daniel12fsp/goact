package parsers

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"ui_toolkit_root/verify/report"
)

const (
	kindTest        = "test"
	kindIntegration = "integration"
)

// GoTestJSON parses `go test -json` output.
type GoTestJSON struct {
	Kind string // test|integration
}

// Name returns the parser name.
func (p GoTestJSON) Name() string {
	if p.Kind == kindIntegration {
		return "go-test-integration"
	}
	return "go-test"
}

type goTestEvent struct {
	Time    string  `json:"Time"`
	Action  string  `json:"Action"`
	Package string  `json:"Package"`
	Test    string  `json:"Test"`
	Output  string  `json:"Output"`
	Elapsed float64 `json:"Elapsed"`
}

var reGoLoc = regexp.MustCompile(`\b([^\s:]+\.go):(\d+):`) // best-effort

// Parse converts go test JSON events into findings and rerun hints.
func (p GoTestJSON) Parse(t TaskInfo, stdout []byte, stderr []byte) (report.ParsedResult, error) {
	b := stdout
	if len(bytes.TrimSpace(b)) == 0 {
		b = stderr
	}

	failedPkgs, testFails, findings, err := scanGoTestEvents(b, t, p.Kind)
	if err != nil {
		return report.ParsedResult{}, err
	}

	appendSyntheticFailures(&findings, t, p.Kind, failedPkgs, testFails)

	reruns := buildReruns(p.Kind, failedPkgs, testFails)
	return report.ParsedResult{Findings: findings, RerunCommands: reruns}, nil
}

func scanGoTestEvents(raw []byte, t TaskInfo, kind string) (map[string]struct{}, map[string]map[string]struct{}, []report.Finding, error) {
	scanner := bufio.NewScanner(bytes.NewReader(raw))
	buf := make([]byte, 0, 1024*1024)
	scanner.Buffer(buf, 10*1024*1024)

	failedPkgs := map[string]struct{}{}
	testFails := map[string]map[string]struct{}{}
	var findings []report.Finding

	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		var ev goTestEvent
		if err := json.Unmarshal(line, &ev); err != nil {
			return nil, nil, nil, fmt.Errorf("verify/parsers/test: parse json line: %w", err)
		}
		processGoTestEvent(&ev, failedPkgs, testFails, &findings, t, kind)
	}
	if err := scanner.Err(); err != nil {
		return nil, nil, nil, fmt.Errorf("verify/parsers/test: scan: %w", err)
	}
	return failedPkgs, testFails, findings, nil
}

func processGoTestEvent(ev *goTestEvent, failedPkgs map[string]struct{}, testFails map[string]map[string]struct{}, findings *[]report.Finding, t TaskInfo, kind string) {
	recordFailEvent(ev, failedPkgs, testFails)
	recordOutputFinding(ev, findings, t, kind)
}

func recordFailEvent(ev *goTestEvent, failedPkgs map[string]struct{}, testFails map[string]map[string]struct{}) {
	if ev.Action != "fail" || ev.Package == "" {
		return
	}
	failedPkgs[ev.Package] = struct{}{}
	if ev.Test == "" {
		return
	}
	m := testFails[ev.Package]
	if m == nil {
		m = map[string]struct{}{}
		testFails[ev.Package] = m
	}
	m[ev.Test] = struct{}{}
}

func recordOutputFinding(ev *goTestEvent, findings *[]report.Finding, t TaskInfo, kind string) {
	if ev.Action != "output" || strings.TrimSpace(ev.Output) == "" {
		return
	}
	locFile, locLine := extractGoFileLoc(ev.Output)
	if locFile == "" {
		return
	}
	file := locFile
	if !filepath.IsAbs(file) {
		file = filepath.Clean(filepath.Join(t.Dir, file))
	}
	k := kind
	if k == "" {
		k = kindTest
	}
	*findings = append(*findings, report.Finding{
		Step:    t.Step,
		Kind:    k,
		File:    file,
		Line:    locLine,
		Message: strings.TrimSpace(ev.Output),
		Package: ev.Package,
		Test:    baseTest(ev.Test),
		Subtest: subTest(ev.Test),
	})
}

func appendSyntheticFailures(findings *[]report.Finding, t TaskInfo, kind string, failedPkgs map[string]struct{}, testFails map[string]map[string]struct{}) {
	k := kind
	if k == "" {
		k = kindTest
	}
	for pkg := range failedPkgs {
		if tests := testFails[pkg]; len(tests) > 0 {
			for full := range tests {
				*findings = append(*findings, report.Finding{
					Step:    t.Step,
					Kind:    k,
					File:    "__unmapped__",
					Message: "test failed",
					Package: pkg,
					Test:    baseTest(full),
					Subtest: subTest(full),
				})
			}
		} else {
			*findings = append(*findings, report.Finding{Step: t.Step, Kind: k, File: "__unmapped__", Message: "package failed", Package: pkg})
		}
	}
}

func buildReruns(kind string, failedPkgs map[string]struct{}, testFails map[string]map[string]struct{}) []string {
	return rerunCommands(kind, failedPkgs, testFails)
}

func extractGoFileLoc(output string) (string, int) {
	m := reGoLoc.FindStringSubmatch(output)
	if m == nil {
		return "", 0
	}
	ln, err := strconv.Atoi(m[2])
	if err != nil {
		return "", 0
	}
	return m[1], ln
}

func baseTest(full string) string {
	if full == "" {
		return ""
	}
	if idx := strings.Index(full, "/"); idx >= 0 {
		return full[:idx]
	}
	return full
}

func subTest(full string) string {
	idx := strings.Index(full, "/")
	if idx < 0 {
		return ""
	}
	return full[idx+1:]
}

func rerunCommands(kind string, failedPkgs map[string]struct{}, testFails map[string]map[string]struct{}) []string {
	count := len(failedPkgs)
	for pkg := range failedPkgs {
		count += len(testFails[pkg])
	}
	if kind == kindIntegration {
		count++
	}

	out := make([]string, 0, count)
	for pkg := range failedPkgs {
		out = append(out, fmt.Sprintf("go test -race -count=1 -timeout 1m %s", pkg))
		for test := range testFails[pkg] {
			out = append(out, fmt.Sprintf("go test -race -count=1 -timeout 1m %s -run %s", pkg, quoteExactTest(test)))
		}
	}
	sort.Strings(out)
	out = unique(out)

	if kind == kindIntegration {
		// Prefer rerun as integration suite.
		// verify.sh starts Xvfb (:99) for integration; rerun uses that default.
		out = append(out, "DISPLAY=:99 go test -race -count=1 -tags integration -timeout 1m ./test/integration/...")
		out = unique(out)
	}
	return out
}

func quoteExactTest(test string) string {
	// Exact match: '^TestName(/Subtest)?$'
	escaped := regexp.QuoteMeta(test)
	return fmt.Sprintf("'^%s$'", escaped)
}

func unique(in []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(in))
	for _, s := range in {
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}
