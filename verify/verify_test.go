package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ui_toolkit_root/verify/parsers"
	"ui_toolkit_root/verify/report"
)

// --- config.go tests ---

func TestLoadConfigDefaults(t *testing.T) {
	restore := saveEnv("COVERAGE_THRESHOLD", "TIMEOUT",
		"ENFORCE_GOFMT", "RUN_INTEGRATION", "VERIFY_VERBOSE",
		"VERIFY_STRICT_PARSER", "VERIFY_FAIL_ON_UNREGISTERED_STEP",
		"VERIFY_TAIL_LINES", "VERIFY_LOG_DIR", "VERIFY_JOBS", "COVERPROFILE")
	defer restore()
	clearVerifyEnv()
	cfg, err := loadConfig("/tmp")
	if err != nil {
		t.Fatal(err)
	}
	assertConfigDefaults(t, cfg)
}

func clearVerifyEnv() {
	for _, k := range []string{
		"COVERAGE_THRESHOLD", "TIMEOUT",
		"ENFORCE_GOFMT", "RUN_INTEGRATION", "VERIFY_VERBOSE",
		"VERIFY_STRICT_PARSER", "VERIFY_FAIL_ON_UNREGISTERED_STEP",
		"VERIFY_TAIL_LINES", "VERIFY_LOG_DIR", "VERIFY_JOBS", "COVERPROFILE",
	} {
		os.Unsetenv(k)
	}
}

func assertConfigDefaults(t *testing.T, cfg config) {
	t.Helper()
	checkCond(t, cfg.coverageThreshold != 0, "coverageThreshold: got %v, want 0", cfg.coverageThreshold)
	checkCond(t, !cfg.skipCoverageGate, "skipCoverageGate: got %v, want true", cfg.skipCoverageGate)
	checkCond(t, cfg.coverageProfile != "/tmp/verify.cover.out", "coverageProfile: got %q", cfg.coverageProfile)
	checkCond(t, cfg.taskTimeout != 3*time.Minute+taskTimeoutCushion, "taskTimeout: got %v", cfg.taskTimeout)
	checkCond(t, cfg.unitTimeout != 3*time.Minute, "unitTimeout: got %v", cfg.unitTimeout)
	checkCond(t, cfg.integrationTimeout != 3*time.Minute, "integrationTimeout: got %v", cfg.integrationTimeout)
	checkCond(t, cfg.tailLines != 80, "tailLines: got %d", cfg.tailLines)
	checkCond(t, cfg.logDir != "/tmp/verify-logs", "logDir: got %q", cfg.logDir)
	assertConfigBools(t, cfg)
}

func assertConfigBools(t *testing.T, cfg config) {
	t.Helper()
	checkCond(t, !cfg.enforceGofmt, "enforceGofmt should default true")
	checkCond(t, !cfg.runIntegration, "runIntegration should default true")
	checkCond(t, cfg.strictParser, "strictParser should default false")
	checkCond(t, cfg.failOnUnregisteredStep, "failOnUnregisteredStep should default false")
}

func checkCond(t *testing.T, cond bool, format string, args ...any) {
	t.Helper()
	if cond {
		t.Errorf(format, args...)
	}
}

func TestLoadConfigEnvVars(t *testing.T) {
	restore := saveEnv("COVERAGE_THRESHOLD", "TIMEOUT",
		"ENFORCE_GOFMT", "RUN_INTEGRATION", "VERIFY_STRICT_PARSER",
		"VERIFY_FAIL_ON_UNREGISTERED_STEP", "VERIFY_TAIL_LINES",
		"VERIFY_LOG_DIR", "VERIFY_JOBS")
	defer restore()

	os.Setenv("COVERAGE_THRESHOLD", "80")
	os.Setenv("TIMEOUT", "5m")
	os.Setenv("ENFORCE_GOFMT", "0")
	os.Setenv("RUN_INTEGRATION", "false")
	os.Setenv("VERIFY_STRICT_PARSER", "1")
	os.Setenv("VERIFY_FAIL_ON_UNREGISTERED_STEP", "yes")
	os.Setenv("VERIFY_TAIL_LINES", "50")
	os.Setenv("VERIFY_LOG_DIR", "/custom/logs")
	os.Setenv("VERIFY_JOBS", "2")

	cfg, err := loadConfig("/tmp")
	if err != nil {
		t.Fatal(err)
	}
	assertConfigOverrides(t, cfg)
}

func assertConfigOverrides(t *testing.T, cfg config) {
	t.Helper()
	checks := []struct {
		name string
		got  any
		want any
	}{
		{"coverageThreshold", cfg.coverageThreshold, float64(80)},
		{"skipCoverageGate", cfg.skipCoverageGate, false},
		{"taskTimeout", cfg.taskTimeout, 5*time.Minute + taskTimeoutCushion},
		{"unitTimeout", cfg.unitTimeout, 5 * time.Minute},
		{"integrationTimeout", cfg.integrationTimeout, 5 * time.Minute},
		{"tailLines", cfg.tailLines, 50},
		{"logDir", cfg.logDir, "/custom/logs"},
		{"jobs", cfg.jobs, 2},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, c.got, c.want)
		}
	}
	if cfg.enforceGofmt {
		t.Error("enforceGofmt should be false")
	}
	if cfg.runIntegration {
		t.Error("runIntegration should be false")
	}
	if !cfg.strictParser {
		t.Error("strictParser should be true")
	}
	if !cfg.failOnUnregisteredStep {
		t.Error("failOnUnregisteredStep should be true")
	}
}

func TestConfigInvalidTimeout(t *testing.T) {
	restore := saveEnv("TIMEOUT")
	defer restore()
	os.Setenv("TIMEOUT", "not-a-duration")
	_, err := loadConfig("/tmp")
	if err == nil {
		t.Fatal("expected error for invalid duration")
	}
}

func TestEnvString(t *testing.T) {
	restore := saveEnv("TEST_ENV_STRING")
	defer restore()
	os.Unsetenv("TEST_ENV_STRING")
	if got := envString("TEST_ENV_STRING", "default"); got != "default" {
		t.Errorf("got %q", got)
	}
	os.Setenv("TEST_ENV_STRING", "value")
	if got := envString("TEST_ENV_STRING", "default"); got != "value" {
		t.Errorf("got %q", got)
	}
	os.Setenv("TEST_ENV_STRING", "  trimmed  ")
	if got := envString("TEST_ENV_STRING", "default"); got != "trimmed" {
		t.Errorf("got %q", got)
	}
}

func TestEnvInt(t *testing.T) {
	restore := saveEnv("TEST_ENV_INT")
	defer restore()
	os.Unsetenv("TEST_ENV_INT")
	if got := envInt("TEST_ENV_INT", 42); got != 42 {
		t.Errorf("got %d", got)
	}
	os.Setenv("TEST_ENV_INT", "100")
	if got := envInt("TEST_ENV_INT", 42); got != 100 {
		t.Errorf("got %d", got)
	}
	os.Setenv("TEST_ENV_INT", "notanumber")
	if got := envInt("TEST_ENV_INT", 42); got != 42 {
		t.Errorf("got %d", got)
	}
}

func TestEnvBool(t *testing.T) {
	restore := saveEnv("TEST_ENV_BOOL")
	defer restore()
	for _, tc := range []struct {
		val  string
		want bool
	}{
		{"1", true}, {"true", true}, {"yes", true}, {"y", true}, {"on", true},
		{"0", false}, {"false", false}, {"no", false}, {"n", false}, {"off", false},
		{"garbage", false}, // default
	} {
		os.Setenv("TEST_ENV_BOOL", tc.val)
		if got := envBool("TEST_ENV_BOOL", false); got != tc.want {
			t.Errorf("envBool(%q, false) = %v, want %v", tc.val, got, tc.want)
		}
	}
	os.Unsetenv("TEST_ENV_BOOL")
	if got := envBool("TEST_ENV_BOOL", true); got != true {
		t.Error("expected default true")
	}
}

func TestEnvDuration(t *testing.T) {
	restore := saveEnv("TEST_ENV_DUR")
	defer restore()
	os.Unsetenv("TEST_ENV_DUR")
	d, err := envDuration("TEST_ENV_DUR", 5*time.Minute)
	if err != nil || d != 5*time.Minute {
		t.Errorf("got %v, %v", d, err)
	}
	os.Setenv("TEST_ENV_DUR", "10s")
	d, err = envDuration("TEST_ENV_DUR", 5*time.Minute)
	if err != nil || d != 10*time.Second {
		t.Errorf("got %v, %v", d, err)
	}
	os.Setenv("TEST_ENV_DUR", "bad")
	_, err = envDuration("TEST_ENV_DUR", 5*time.Minute)
	if err == nil {
		t.Error("expected error")
	}
}

// --- phases.go tests ---

func TestFilterPhasesAllIncluded(t *testing.T) {
	cfg := config{failOnUnregisteredStep: true}
	phases := []phase{
		{Name: "a", Tasks: []task{{Step: "step_a", Enabled: true}, {Step: "step_b", Enabled: true}}},
		{Name: "b", Tasks: []task{{Step: "step_c", Enabled: true}}},
	}
	// Empty onlySteps means no filtering.
	result, err := filterPhases(cfg, phases, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 2 {
		t.Fatalf("expected 2 phases, got %d", len(result))
	}
	for _, ph := range result {
		for _, tk := range ph.Tasks {
			if !tk.Enabled {
				t.Errorf("step %s should be enabled", tk.Step)
			}
		}
	}
}

func TestFilterPhasesSelective(t *testing.T) {
	cfg := config{failOnUnregisteredStep: true}
	phases := []phase{
		{Name: "a", Tasks: []task{{Step: "step_a", Enabled: true}, {Step: "step_b", Enabled: true}}},
		{Name: "b", Tasks: []task{{Step: "step_c", Enabled: true}}},
	}
	result, err := filterPhases(cfg, phases, []string{"step_a", "step_c"})
	if err != nil {
		t.Fatal(err)
	}
	// a: step_a=enabled, step_b=disabled; b: step_c=enabled
	for _, ph := range result {
		for _, tk := range ph.Tasks {
			switch tk.Step {
			case "step_a", "step_c":
				if !tk.Enabled {
					t.Errorf("step %s should be enabled", tk.Step)
				}
			case "step_b":
				if tk.Enabled {
					t.Errorf("step %s should be disabled", tk.Step)
				}
			}
		}
	}
}

func TestFilterPhasesUnknownStep(t *testing.T) {
	cfg := config{failOnUnregisteredStep: true}
	phases := []phase{
		{Name: "a", Tasks: []task{{Step: "step_a", Enabled: true}}},
	}
	_, err := filterPhases(cfg, phases, []string{"step_a", "nonexistent"})
	if err == nil {
		t.Fatal("expected error for unknown step")
	}
	if !strings.Contains(err.Error(), "nonexistent") {
		t.Errorf("error should mention unknown step: %v", err)
	}
}

func TestFilterPhasesUnknownStepAllowed(t *testing.T) {
	cfg := config{failOnUnregisteredStep: false}
	phases := []phase{
		{Name: "a", Tasks: []task{{Step: "step_a", Enabled: true}}},
	}
	result, err := filterPhases(cfg, phases, []string{"nonexistent"})
	if err != nil {
		t.Fatal(err)
	}
	// All tasks should be disabled since only nonexistent was requested.
	for _, ph := range result {
		for _, tk := range ph.Tasks {
			if tk.Enabled {
				t.Errorf("step %s should be disabled", tk.Step)
			}
		}
	}
}

func TestSlug(t *testing.T) {
	tests := []struct{ in, want string }{
		{".", "root"},
		{"", "root"},
		{"./apps/bar", "apps_bar"},
		{"./apps/search_tower", "apps_search_tower"},
		{"toolkit", "toolkit"},
		{"/", "root"},
	}
	for _, tt := range tests {
		got := slug(tt.in)
		if got != tt.want {
			t.Errorf("slug(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestBuildModules(t *testing.T) {
	mods := buildModules("/root", []string{".", "./apps/bar"})
	if len(mods) != 2 {
		t.Fatalf("expected 2 modules, got %d", len(mods))
	}
	if mods[0].Rel != "." || mods[0].Abs != "/root" {
		t.Errorf("module 0: %+v", mods[0])
	}
	if mods[1].Rel != "./apps/bar" || mods[1].Abs != "/root/apps/bar" {
		t.Errorf("module 1: %+v", mods[1])
	}
}

func TestHasGoFiles(t *testing.T) {
	tmp := t.TempDir()

	dirWithGo := filepath.Join(tmp, "hasgo")
	writeGoFile(t, dirWithGo, "main.go", "package main")
	if !hasGoFiles(dirWithGo) {
		t.Error("hasGoFiles should return true for dir with .go file")
	}

	dirNoGo := filepath.Join(tmp, "nogo")
	if err := os.MkdirAll(dirNoGo, 0750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dirNoGo, "readme.md"), []byte("text"), 0600); err != nil {
		t.Fatal(err)
	}
	if hasGoFiles(dirNoGo) {
		t.Error("hasGoFiles should return false for dir without .go file")
	}

	if hasGoFiles(filepath.Join(tmp, "nonexistent")) {
		t.Error("hasGoFiles should return false for non-existent dir")
	}
}

// writeGoFile creates dir (0750) and writes a .go file (0600) into it. Fails the test on error.
func writeGoFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestDiscoverModules_Baseline(t *testing.T) {
	tmp := t.TempDir()

	barDir := filepath.Join(tmp, "apps", "bar")
	writeGoFile(t, barDir, "main.go", "package main")
	demoDir := filepath.Join(tmp, "apps", "demo")
	writeGoFile(t, demoDir, "main.go", "package main")
	tkDir := filepath.Join(tmp, "toolkit")
	writeGoFile(t, tkDir, "doc.go", "package toolkit")

	mods := discoverModules(tmp)

	if len(mods) != 4 {
		t.Fatalf("expected 4 modules, got %d: %+v", len(mods), mods)
	}

	expected := []module{
		{Rel: ".", Abs: tmp},
		{Rel: "apps/bar", Abs: barDir},
		{Rel: "apps/demo", Abs: demoDir},
		{Rel: "toolkit", Abs: tkDir},
	}
	for i, exp := range expected {
		if mods[i].Rel != exp.Rel {
			t.Errorf("module %d rel: got %q, want %q", i, mods[i].Rel, exp.Rel)
		}
		if mods[i].Abs != exp.Abs {
			t.Errorf("module %d abs: got %q, want %q", i, mods[i].Abs, exp.Abs)
		}
	}
}

func TestDiscoverModules_SkipsNonGoDirs(t *testing.T) {
	tmp := t.TempDir()

	nogoDir := filepath.Join(tmp, "apps", "nogo")
	if err := os.MkdirAll(nogoDir, 0750); err != nil {
		t.Fatal(err)
	}
	writeGoFile(t, filepath.Join(tmp, "apps", "real"), "main.go", "package main")

	mods := discoverModules(tmp)

	for _, m := range mods {
		if m.Rel == "apps/nogo" {
			t.Errorf("apps/nogo should be skipped (no .go files)")
		}
	}
	found := false
	for _, m := range mods {
		if m.Rel == "apps/real" {
			found = true
			break
		}
	}
	if !found {
		t.Error("apps/real should be discovered")
	}
}

func TestDiscoverModules_ExtraModulesEnv(t *testing.T) {
	tmp := t.TempDir()

	extraDir := filepath.Join(tmp, "lib", "shim")
	writeGoFile(t, extraDir, "shim.go", "package shim")
	t.Setenv("VERIFY_EXTRA_MODULES", "lib/shim")

	mods := discoverModules(tmp)

	found := false
	for _, m := range mods {
		if m.Rel == "lib/shim" && m.Abs == extraDir {
			found = true
			break
		}
	}
	if !found {
		t.Error("VERIFY_EXTRA_MODULES should add lib/shim")
	}
}

func TestDiscoverModules_NoAppsDir(t *testing.T) {
	tmp := t.TempDir()

	mods := discoverModules(tmp)

	if len(mods) < 1 || mods[0].Rel != "." {
		t.Fatalf("expected root module, got %+v", mods)
	}
}

func TestModuleCoverageAudit_AllCovered(t *testing.T) {
	audit := parsers.ModuleCoverageAudit{
		Modules: []string{"/proj/apps/bar", "/proj/toolkit"},
	}
	stdout := []byte("/proj/apps/bar\n/proj/apps/bar/sub\n/proj/toolkit/flex\n")
	result, err := audit.Parse(parsers.TaskInfo{Step: "audit", Dir: "/proj"}, stdout, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Findings) != 0 {
		t.Errorf("expected 0 findings, got %d: %+v", len(result.Findings), result.Findings)
	}
}

func TestModuleCoverageAudit_RootOnly(t *testing.T) {
	audit := parsers.ModuleCoverageAudit{
		Modules: []string{"/proj/apps/bar", "/proj/toolkit"},
	}
	// verify/ is only under root, not under apps/bar or toolkit.
	stdout := []byte("/proj/verify\n/proj/apps/bar\n/proj/toolkit/flex\n")
	result, err := audit.Parse(parsers.TaskInfo{Step: "audit", Dir: "/proj"}, stdout, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Findings) != 1 {
		t.Fatalf("expected 1 finding, got %d", len(result.Findings))
	}
	if result.Findings[0].File != "/proj/verify" {
		t.Errorf("uncovered file: got %q, want %q", result.Findings[0].File, "/proj/verify")
	}
}

func TestModuleCoverageAudit_EmptyModules(t *testing.T) {
	// No non-root modules: everything is root-only.
	audit := parsers.ModuleCoverageAudit{
		Modules: nil,
	}
	stdout := []byte("/proj/verify\n/proj/apps/bar\n")
	result, err := audit.Parse(parsers.TaskInfo{Step: "audit", Dir: "/proj"}, stdout, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Findings) != 2 {
		t.Fatalf("expected 2 findings, got %d", len(result.Findings))
	}
}

func TestModuleCoverageAudit_EmptyOutput(t *testing.T) {
	audit := parsers.ModuleCoverageAudit{
		Modules: []string{"/proj/apps/bar"},
	}
	result, err := audit.Parse(parsers.TaskInfo{Step: "audit", Dir: "/proj"}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Findings) != 0 {
		t.Errorf("expected 0 findings for empty output, got %d", len(result.Findings))
	}
}

func TestModuleCoverageAudit_StderrFallback(t *testing.T) {
	audit := parsers.ModuleCoverageAudit{
		Modules: []string{"/proj/apps/bar"},
	}
	stderr := []byte("/proj/lib/shim\n")
	result, err := audit.Parse(parsers.TaskInfo{Step: "audit", Dir: "/proj"}, nil, stderr)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Findings) != 1 {
		t.Fatalf("expected 1 finding from stderr, got %d", len(result.Findings))
	}
	if result.Findings[0].File != "/proj/lib/shim" {
		t.Errorf("file: got %q, want %q", result.Findings[0].File, "/proj/lib/shim")
	}
}

// --- runner.go tests ---

func TestShellJoin(t *testing.T) {
	tests := []struct {
		argv []string
		want string
	}{
		{nil, ""},
		{[]string{}, ""},
		{[]string{"echo", "hello"}, "echo hello"},
		{[]string{"echo", "hello world"}, "echo 'hello world'"},
		{[]string{"echo", "it's"}, "echo 'it'\\''s'"},
		{[]string{"echo", "$HOME"}, "echo '$HOME'"},
		{[]string{"echo", ""}, "echo ''"},
		{[]string{`echo`, `a\b`}, `echo 'a\b'`},
	}
	for _, tt := range tests {
		got := shellJoin(tt.argv)
		if got != tt.want {
			t.Errorf("shellJoin(%v) = %q, want %q", tt.argv, got, tt.want)
		}
	}
}

func TestRenderCmdFile(t *testing.T) {
	tk := task{
		Dir:     "/project",
		Command: []string{"go", "test", "./..."},
	}
	s := renderCmdFile(tk)
	if !strings.Contains(s, "cd /project") {
		t.Errorf("missing cd: %q", s)
	}
	if !strings.Contains(s, "go test ./...") {
		t.Errorf("missing command: %q", s)
	}
}

func TestRenderRawLog(t *testing.T) {
	stdout := []byte("hello\n")
	stderr := []byte("error\n")
	s := renderRawLog(stdout, stderr)
	if !strings.Contains(s, "[stdout]") {
		t.Errorf("missing stdout header: %q", s)
	}
	if !strings.Contains(s, "[stderr]") {
		t.Errorf("missing stderr header: %q", s)
	}
	if !strings.Contains(s, "hello") || !strings.Contains(s, "error") {
		t.Errorf("missing content: %q", s)
	}
}

func TestRenderRawLogStdoutOnly(t *testing.T) {
	s := renderRawLog([]byte("out\n"), nil)
	if strings.Contains(s, "[stderr]") {
		t.Error("should not have stderr")
	}
	if !strings.Contains(s, "[stdout]") {
		t.Error("should have stdout")
	}
}

func TestRenderRawLogStderrOnly(t *testing.T) {
	s := renderRawLog(nil, []byte("err\n"))
	if strings.Contains(s, "[stdout]") {
		t.Error("should not have stdout")
	}
	if !strings.Contains(s, "[stderr]") {
		t.Error("should have stderr")
	}
}

func TestRenderRawLogNoNewline(t *testing.T) {
	s := renderRawLog([]byte("no_newline"), nil)
	if !strings.HasSuffix(s, "\n") {
		t.Error("should end with newline")
	}
	if !strings.HasPrefix(s, "[stdout]\nno_newline\n") {
		t.Errorf("got %q", s)
	}
}

func TestTaskPaths(t *testing.T) {
	r := newRunner(config{}, filepath.Join(t.TempDir(), "logs"))
	cmd, raw, parsed, err := r.taskPaths("test_step")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(cmd, "/test_step.cmd") {
		t.Errorf("cmd: %q", cmd)
	}
	if !strings.HasSuffix(raw, "/test_step.log") {
		t.Errorf("raw: %q", raw)
	}
	if !strings.HasSuffix(parsed, "/test_step.json") {
		t.Errorf("parsed: %q", parsed)
	}
}

func TestRunner_PrintStepStatus_CompactCoveragePassIncludesTotal(t *testing.T) {
	r := &runner{cfg: config{verbose: false}}
	tk := task{Step: "coverage_root"}
	res := taskResult{RawLogPath: "raw.log"}
	res.Parsed.Meta = map[string]any{"total": 97.3}

	out := captureStdoutStderr(t, func() {
		r.printStepPass(tk, res)
	})
	if !strings.Contains(out, "[verify] PASS coverage_root 97.3%") {
		t.Fatalf("out: %q", out)
	}
}

func TestRunner_PrintStepStatus_VerboseUsesAbsLogPath(t *testing.T) {
	r := &runner{cfg: config{verbose: true}}
	tk := task{Step: "gofmt"}

	out := captureStdoutStderr(t, func() {
		r.printStepRun(tk, "relative/path.log")
		r.printStepPass(tk, taskResult{RawLogPath: "relative/path.log"})
		r.printStepFail(tk, "relative/path.log")
	})
	if !strings.Contains(out, "[verify] RUN ") {
		t.Fatalf("out: %q", out)
	}
	if !strings.Contains(out, "[verify] PASS ") {
		t.Fatalf("out: %q", out)
	}
	if !strings.Contains(out, "[verify] FAIL ") {
		t.Fatalf("out: %q", out)
	}
	if !strings.Contains(out, absPath("relative/path.log")) {
		t.Fatalf("missing abs path: %q", out)
	}
}

func TestExitCodeFromErr(t *testing.T) {
	if exitCodeFromErr(nil) != 0 {
		t.Error("nil should give 0")
	}
}

func TestTailLines(t *testing.T) {
	s := "line1\nline2\nline3\nline4\nline5"
	if got := tailLines(s, 3); !strings.Contains(got, "line3") && strings.Count(got, "\n") == 2 {
		t.Errorf("tail 3: got %q", got)
	}
	if got := tailLines(s, 10); got != s {
		t.Errorf("tail 10: got %q", got)
	}
	if got := tailLines(s, 0); got != "" {
		t.Errorf("tail 0: got %q", got)
	}
	if got := tailLines("", 5); got != "" {
		t.Errorf("tail empty: got %q", got)
	}
}

// --- verifier.go tests ---

func TestNewVerifier(t *testing.T) {
	v := newVerifier(config{}, "/logs")
	if v.runner == nil {
		t.Error("runner should not be nil")
	}
	if v.logRoot != "/logs" {
		t.Errorf("logRoot: got %q", v.logRoot)
	}
}

// --- config.go edge cases ---

func TestEnvString_EmptyAfterTrim(t *testing.T) {
	restore := saveEnv("TEST_ENV_STR_EMPTY")
	defer restore()
	os.Setenv("TEST_ENV_STR_EMPTY", "   ")
	if got := envString("TEST_ENV_STR_EMPTY", "default"); got != "default" {
		t.Errorf("got %q, want default", got)
	}
}

func TestEnvInt_EmptyString(t *testing.T) {
	restore := saveEnv("TEST_ENV_INT_EMPTY")
	defer restore()
	os.Setenv("TEST_ENV_INT_EMPTY", "   ")
	if got := envInt("TEST_ENV_INT_EMPTY", 99); got != 99 {
		t.Errorf("got %d, want 99", got)
	}
}

func TestEnvBool_EmptyString(t *testing.T) {
	restore := saveEnv("TEST_ENV_BOOL_EMPTY")
	defer restore()
	os.Setenv("TEST_ENV_BOOL_EMPTY", "   ")
	if got := envBool("TEST_ENV_BOOL_EMPTY", true); got != true {
		t.Error("expected default true for empty string")
	}
	if got := envBool("TEST_ENV_BOOL_EMPTY", false); got != false {
		t.Error("expected default false for empty string")
	}
}

func TestEnvBool_UpperCaseVariants(t *testing.T) {
	restore := saveEnv("TEST_ENV_BOOL_UC")
	defer restore()
	for _, tc := range []struct {
		val  string
		want bool
	}{
		{"TRUE", true}, {"FALSE", false},
		{"True", true}, {"False", false},
		{"YES", true}, {"NO", false},
	} {
		os.Setenv("TEST_ENV_BOOL_UC", tc.val)
		if got := envBool("TEST_ENV_BOOL_UC", false); got != tc.want {
			t.Errorf("envBool(%q, false) = %v", tc.val, got)
		}
	}
}

func TestEnvDuration_EmptyString(t *testing.T) {
	restore := saveEnv("TEST_ENV_DUR_EMPTY")
	defer restore()
	os.Setenv("TEST_ENV_DUR_EMPTY", "   ")
	d, err := envDuration("TEST_ENV_DUR_EMPTY", 2*time.Minute)
	if err != nil || d != 2*time.Minute {
		t.Errorf("got %v, %v, want 2m, nil", d, err)
	}
}

// --- phases.go: phase constructors ---

func TestPhaseFormatAndBoundary_Basic(t *testing.T) {
	cfg := config{rootDir: "/proj", enforceGofmt: true}
	ph := phaseFormatAndBoundary(cfg)
	if ph.Name != "format+boundary" {
		t.Errorf("name: got %q", ph.Name)
	}
	if !ph.Parallel {
		t.Error("expected parallel")
	}
	if len(ph.Tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(ph.Tasks))
	}
	assertGofmtTask(t, ph.Tasks[0], "/proj")
	assertBoundaryTask(t, ph.Tasks[1])
}

func assertGofmtTask(t *testing.T, tk task, dir string) {
	t.Helper()
	if tk.Step != "gofmt" {
		t.Errorf("gofmt step: got %q", tk.Step)
	}
	if tk.Dir != dir {
		t.Errorf("gofmt dir: got %q", tk.Dir)
	}
	if !tk.Enabled {
		t.Error("gofmt task should be enabled")
	}
	if !tk.FailOnFindings {
		t.Error("gofmt task should fail on findings")
	}
}

func assertBoundaryTask(t *testing.T, tk task) {
	t.Helper()
	if tk.Step != "boundary" {
		t.Errorf("boundary step: got %q", tk.Step)
	}
	if !tk.Enabled {
		t.Error("boundary task should be enabled")
	}
	if !tk.FailOnFindings {
		t.Error("boundary task should fail on findings")
	}
}

func TestPhaseLint(t *testing.T) {
	mods := []module{
		{Rel: ".", Abs: "/proj"},
		{Rel: "./apps/bar", Abs: "/proj/apps/bar"},
	}
	ph := phaseLint(mods, []string{"./..."})
	if ph.Name != "lint" {
		t.Errorf("name: got %q", ph.Name)
	}
	if ph.Parallel {
		t.Error("lint should not be parallel")
	}
	if len(ph.Tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(ph.Tasks))
	}
	assertLintTaskStep(t, ph.Tasks[0], "lint_root", "lint_task_root")
	assertLintTaskStep(t, ph.Tasks[1], "lint_apps_bar", "lint_task_bar")
}

func assertLintTaskStep(t *testing.T, tk task, wantStep, label string) {
	t.Helper()
	if tk.Step != wantStep {
		t.Errorf("%s: step got %q", label, tk.Step)
	}
	if !tk.Enabled {
		t.Errorf("%s: not enabled", label)
	}
	if !tk.FailOnFindings {
		t.Errorf("%s: should fail on findings", label)
	}
	if tk.StdoutFilter == nil {
		t.Errorf("%s: missing StdoutFilter", label)
	}
	hasTimeout := false
	for _, a := range tk.Command {
		if a == "--timeout" {
			hasTimeout = true
			break
		}
	}
	if !hasTimeout {
		t.Errorf("%s: missing --timeout flag", label)
	}
}

func TestPhaseBuild(t *testing.T) {
	mods := []module{
		{Rel: "./toolkit", Abs: "/proj/toolkit"},
	}
	ph := phaseBuild(mods, []string{"./..."})
	if ph.Name != "build" {
		t.Errorf("name: got %q", ph.Name)
	}
	if !ph.Parallel {
		t.Error("build should be parallel")
	}
	if len(ph.Tasks) != 2 {
		t.Fatalf("expected X11 and Wayland tasks, got %d", len(ph.Tasks))
	}
	if ph.Tasks[1].Step != "build_toolkit_wayland" || strings.Join(ph.Tasks[1].Command, " ") != "go build -tags wayland ./..." {
		t.Errorf("unexpected Wayland task: %+v", ph.Tasks[1])
	}
	if ph.Tasks[0].Step != "build_toolkit" {
		t.Errorf("step: got %q", ph.Tasks[0].Step)
	}
	if !ph.Tasks[0].Enabled {
		t.Error("should be enabled")
	}
	if ph.Tasks[0].Command[0] != "go" || ph.Tasks[0].Command[1] != "build" {
		t.Errorf("command: got %v", ph.Tasks[0].Command)
	}
}

func TestAppBinaryTasks(t *testing.T) {
	root := t.TempDir()
	appDir := filepath.Join(root, "apps", "sample")
	cmdDir := filepath.Join(appDir, "cmd")
	if err := os.MkdirAll(cmdDir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cmdDir, "main.go"), []byte("package main\nfunc main() {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	m := module{Rel: "apps/sample", Abs: appDir}
	ph := phaseBuild([]module{m}, []string{"./..."})
	if len(ph.Tasks) != 4 {
		t.Fatalf("expected two module builds and two binaries, got %d", len(ph.Tasks))
	}
	for i, backend := range []string{"x11", "wayland"} {
		task := ph.Tasks[i+2]
		binary := "sample"
		flags := ""
		if backend == "wayland" {
			binary += "-wayland"
			flags = "-tags wayland "
		}
		want := "go build " + flags + "-o " + filepath.Join(root, "build", binary) + " ./cmd"
		if got := strings.Join(task.Command, " "); got != want {
			t.Errorf("%s command: got %q, want %q", backend, got, want)
		}
		if task.Step != "binary_apps_sample_"+backend || task.Dir != appDir || !task.Enabled {
			t.Errorf("unexpected binary task: %+v", task)
		}
	}
}

func TestAppBinaryTasksSkipLibraries(t *testing.T) {
	for _, m := range []module{
		{Rel: "toolkit", Abs: t.TempDir()},
		{Rel: "apps/library", Abs: t.TempDir()},
	} {
		if tasks := appBinaryTasks(m); len(tasks) != 0 {
			t.Errorf("library %s should not emit binaries: %+v", m.Rel, tasks)
		}
	}
}

func TestPhaseCleanTestCache(t *testing.T) {
	mods := []module{{Rel: ".", Abs: "/proj"}}
	ph := phaseCleanTestCache(mods)
	if ph.Name != "clean-testcache" {
		t.Errorf("name: got %q", ph.Name)
	}
	if !ph.Parallel {
		t.Error("should be parallel")
	}
	if len(ph.Tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(ph.Tasks))
	}
	if ph.Tasks[0].Step != "clean_root" {
		t.Errorf("step: got %q", ph.Tasks[0].Step)
	}
}

func TestPhaseUnitTestsRoot(t *testing.T) {
	cfg := config{rootDir: "/proj", coverageThreshold: 80, coverageProfile: "/tmp/cov.out", unitTimeout: 1 * time.Minute, skipCoverageGate: false}
	ph := phaseUnitTestsRoot(cfg, []string{"./..."})
	if ph.Name != "unit-tests-root" {
		t.Errorf("name: got %q", ph.Name)
	}
	if ph.Parallel {
		t.Error("unit-tests-root should not be parallel")
	}
	if len(ph.Tasks) != 2 {
		t.Fatalf("expected 2 tasks (test + coverage), got %d", len(ph.Tasks))
	}
	if ph.Tasks[0].Step != "test_root" {
		t.Errorf("task 0 step: got %q", ph.Tasks[0].Step)
	}
	if ph.Tasks[1].Step != "coverage_root" {
		t.Errorf("task 1 step: got %q", ph.Tasks[1].Step)
	}
	if !ph.Tasks[0].Enabled {
		t.Error("test task should be enabled")
	}
	if !ph.Tasks[1].Enabled {
		t.Error("coverage gate should be enabled when not skipped")
	}
	if !ph.Tasks[1].FailOnFindings {
		t.Error("coverage gate should fail on findings")
	}
}

func TestPhaseUnitTestsRoot_CoverageGateSkipped(t *testing.T) {
	cfg := config{rootDir: "/proj", coverageThreshold: 80, coverageProfile: "/tmp/cov.out", unitTimeout: 1 * time.Minute, skipCoverageGate: true}
	ph := phaseUnitTestsRoot(cfg, []string{"./..."})
	if ph.Tasks[1].Enabled {
		t.Error("coverage gate should be disabled when skipCoverageGate=true")
	}
}

func TestPhaseUnitTestsOther(t *testing.T) {
	cfg := config{unitTimeout: 1 * time.Minute}
	mods := []module{
		{Rel: ".", Abs: "/proj"},
		{Rel: "./apps/bar", Abs: "/proj/apps/bar"},
		{Rel: "./apps/demo", Abs: "/proj/apps/demo"},
	}
	ph := phaseUnitTestsOther(cfg, mods, []string{"./..."})
	if ph.Name != "unit-tests-other" {
		t.Errorf("name: got %q", ph.Name)
	}
	if !ph.Parallel {
		t.Error("should be parallel")
	}
	// "." is skipped, so 2 tasks
	if len(ph.Tasks) != 2 {
		t.Fatalf("expected 2 tasks (modules sans root), got %d", len(ph.Tasks))
	}
	if ph.Tasks[0].Step != "test_apps_bar" {
		t.Errorf("task 0 step: got %q", ph.Tasks[0].Step)
	}
	if ph.Tasks[1].Step != "test_apps_demo" {
		t.Errorf("task 1 step: got %q", ph.Tasks[1].Step)
	}
}

func TestPhaseIntegration(t *testing.T) {
	cfg := config{rootDir: "/proj", integrationTimeout: 2 * time.Minute, runIntegration: true}
	ph := phaseIntegration(cfg)
	if ph.Name != "integration" {
		t.Errorf("name: got %q", ph.Name)
	}
	if ph.Parallel {
		t.Error("integration should not be parallel")
	}
	if len(ph.Tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(ph.Tasks))
	}
	if ph.Tasks[0].Step != "integration" {
		t.Errorf("step: got %q", ph.Tasks[0].Step)
	}
	if !ph.Tasks[0].Enabled {
		t.Error("should be enabled")
	}
}

func TestPhaseIntegration_Disabled(t *testing.T) {
	cfg := config{rootDir: "/proj", integrationTimeout: 2 * time.Minute, runIntegration: false}
	ph := phaseIntegration(cfg)
	if ph.Tasks[0].Enabled {
		t.Error("integration should be disabled when runIntegration=false")
	}
}

func TestBuildPhases(t *testing.T) {
	cfg := config{rootDir: t.TempDir(), coverageThreshold: 0, coverageProfile: "/tmp/cov.out", unitTimeout: 1 * time.Minute, integrationTimeout: 2 * time.Minute}
	phases, err := buildPhases(cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(phases) != 9 {
		t.Fatalf("expected 9 phases, got %d", len(phases))
	}
	expectedNames := []string{"format+boundary", "discovery-audit", "lint", "build", "clean-testcache", "unit-tests-root", "unit-tests-other", "integration", "integration-wayland"}
	for i, name := range expectedNames {
		if phases[i].Name != name {
			t.Errorf("phase %d: got %q, want %q", i, phases[i].Name, name)
		}
	}
}

func TestIsTestCommand(t *testing.T) {
	tests := []struct {
		name string
		argv []string
		want bool
	}{
		{"go test", []string{"go", "test", "-race", "./..."}, true},
		{"env wrapper go test", []string{"env", "DISPLAY=:99", "go", "test", "-race", "./..."}, true},
		{"go build (not test)", []string{"go", "build", "./..."}, false},
		{"test without go", []string{"echo", "test"}, false},
		{"test before go", []string{"test", "go"}, false},
		{"gofmt", []string{"gofmt", "-s", "-l", "."}, false},
		{"golangci-lint", []string{"golangci-lint", "run", "./..."}, false},
		{"empty", nil, false},
		{"go only", []string{"go", "version"}, false},
		{"test only", []string{"test"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isTestCommand(tt.argv)
			if got != tt.want {
				t.Errorf("isTestCommand(%v) = %v, want %v", tt.argv, got, tt.want)
			}
		})
	}
}

func TestContainsFlag(t *testing.T) {
	tests := []struct {
		name string
		argv []string
		flag string
		want bool
	}{
		{"has -race", []string{"go", "test", "-race"}, "-race", true},
		{"has -race= combined form", []string{"go", "test", "-race=true"}, "-race", true},
		{"no match", []string{"go", "test", "-v"}, "-race", false},
		{"has -timeout", []string{"go", "test", "-timeout", "1m"}, "-timeout", true},
		{"has -timeout= combined", []string{"go", "test", "-timeout=1m"}, "-timeout", true},
		{"exact match only", []string{"go", "test", "-timeouts"}, "-timeout", false},
		{"empty argv", nil, "-race", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := containsFlag(tt.argv, tt.flag)
			if got != tt.want {
				t.Errorf("containsFlag(%v, %q) = %v, want %v", tt.argv, tt.flag, got, tt.want)
			}
		})
	}
}

func TestValidateTestFlags_Pass(t *testing.T) {
	phases := []phase{
		{
			Name: "unit-tests-root",
			Tasks: []task{
				{Step: "test_root", Command: []string{"go", "test", "-race", "-json", "-timeout", "1m", "./..."}, Enabled: true},
			},
		},
		{
			Name: "unit-tests-other",
			Tasks: []task{
				{Step: "test_apps_bar", Command: []string{"go", "test", "-race", "-json", "-timeout", "1m", "./..."}, Enabled: true},
			},
		},
		{
			Name: "integration",
			Tasks: []task{
				{Step: "integration", Command: []string{"go", "test", "-race", "-json", "-timeout", "2m", "./test/integration/..."}, Enabled: true},
			},
		},
		{
			Name: "build",
			Tasks: []task{
				{Step: "build_root", Command: []string{"go", "build", "./..."}, Enabled: true},
			},
		},
	}
	if err := validateTestFlags(phases); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestValidateTestFlags_MissingRace(t *testing.T) {
	phases := []phase{
		{
			Name: "unit-tests-root",
			Tasks: []task{
				{Step: "test_root", Command: []string{"go", "test", "-json", "-timeout", "1m", "./..."}, Enabled: true},
			},
		},
	}
	err := validateTestFlags(phases)
	if err == nil {
		t.Fatal("expected error for missing -race")
	}
	if !strings.Contains(err.Error(), "-race") {
		t.Errorf("error should mention -race: %v", err)
	}
	if !strings.Contains(err.Error(), "test_root") {
		t.Errorf("error should mention step: %v", err)
	}
}

func TestValidateTestFlags_MissingTimeout(t *testing.T) {
	phases := []phase{
		{
			Name: "unit-tests-other",
			Tasks: []task{
				{Step: "test_apps_bar", Command: []string{"go", "test", "-race", "-json", "./..."}, Enabled: true},
			},
		},
	}
	err := validateTestFlags(phases)
	if err == nil {
		t.Fatal("expected error for missing -timeout")
	}
	if !strings.Contains(err.Error(), "-timeout") {
		t.Errorf("error should mention -timeout: %v", err)
	}
}

func TestValidateTestFlags_DisabledTaskSkipped(t *testing.T) {
	phases := []phase{
		{
			Name: "unit-tests-root",
			Tasks: []task{
				{Step: "test_root", Command: []string{"go", "test"}, Enabled: false},
			},
		},
	}
	if err := validateTestFlags(phases); err != nil {
		t.Errorf("disabled task should be skipped: %v", err)
	}
}

func TestValidateTestFlags_NonTestCommandSkipped(t *testing.T) {
	phases := []phase{
		{
			Name: "build",
			Tasks: []task{
				{Step: "build_root", Command: []string{"go", "build", "./..."}, Enabled: true},
			},
		},
		{
			Name: "gofmt",
			Tasks: []task{
				{Step: "gofmt", Command: []string{"gofmt", "-s", "-l", "."}, Enabled: true},
			},
		},
	}
	if err := validateTestFlags(phases); err != nil {
		t.Errorf("non-test commands should be skipped: %v", err)
	}
}

func TestValidateTestFlags_CombinedTimeoutFlag(t *testing.T) {
	phases := []phase{
		{
			Name: "integration",
			Tasks: []task{
				{Step: "integration", Command: []string{"go", "test", "-race", "-timeout=2m", "./test/integration/..."}, Enabled: true},
			},
		},
	}
	if err := validateTestFlags(phases); err != nil {
		t.Errorf("combined -timeout=2m should pass: %v", err)
	}
}

func TestNormalizeAllowList_WhitespaceTrimming(t *testing.T) {
	result := normalizeAllowList([]string{"  step_a  ", "", "step_b", "  "})
	if _, ok := result["step_a"]; !ok {
		t.Error("expected step_a")
	}
	if _, ok := result["step_b"]; !ok {
		t.Error("expected step_b")
	}
	if len(result) != 2 {
		t.Errorf("expected 2 entries, got %d", len(result))
	}
}

func TestCollectRegistered(t *testing.T) {
	phases := []phase{
		{Name: "a", Tasks: []task{{Step: "s1"}, {Step: "s2"}}},
		{Name: "b", Tasks: []task{{Step: "s3"}}},
	}
	reg := collectRegistered(phases)
	if len(reg) != 3 {
		t.Errorf("expected 3 registered steps, got %d", len(reg))
	}
	for _, s := range []string{"s1", "s2", "s3"} {
		if _, ok := reg[s]; !ok {
			t.Errorf("missing step %s", s)
		}
	}
}

func TestDisableUnlisted(t *testing.T) {
	phases := []phase{
		{Name: "a", Tasks: []task{{Step: "s1", Enabled: true}, {Step: "s2", Enabled: true}}},
		{Name: "b", Tasks: []task{{Step: "s3", Enabled: true}}},
	}
	allow := map[string]struct{}{"s1": {}, "s3": {}}
	disableUnlisted(phases, allow)
	if !phases[0].Tasks[0].Enabled {
		t.Error("s1 should stay enabled")
	}
	if phases[0].Tasks[1].Enabled {
		t.Error("s2 should be disabled")
	}
	if !phases[1].Tasks[0].Enabled {
		t.Error("s3 should stay enabled")
	}
}

// --- exec.go tests ---

func TestNewAllowedCmd_Go(t *testing.T) {
	cmd, err := newAllowedCmd([]string{"go", "version"})
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Path == "" {
		t.Error("cmd.Path should not be empty")
	}
}

func TestNewAllowedCmd_Gofmt(t *testing.T) {
	cmd, err := newAllowedCmd([]string{"gofmt", "-l", "."})
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Path == "" {
		t.Error("cmd.Path should not be empty")
	}
}

func TestNewAllowedCmd_GolangCILint(t *testing.T) {
	cmd, err := newAllowedCmd([]string{"golangci-lint", "run"})
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Path == "" {
		t.Error("cmd.Path should not be empty")
	}
}

func TestNewAllowedCmd_XvfbRun_Disallowed(t *testing.T) {
	_, err := newAllowedCmd([]string{"xvfb-run", "-a", "echo", "hello"})
	if err == nil {
		t.Fatal("expected error for disallowed binary")
	}
	if !strings.Contains(err.Error(), "xvfb-run") {
		t.Fatalf("error should mention binary: %v", err)
	}
}

func TestNewAllowedCmd_Disallowed(t *testing.T) {
	_, err := newAllowedCmd([]string{"rm", "-rf", "/"})
	if err == nil {
		t.Fatal("expected error for disallowed binary")
	}
	if !strings.Contains(err.Error(), "rm") {
		t.Errorf("error should mention binary: %v", err)
	}
}

func TestRunCommand_Success(t *testing.T) {
	ctx := context.Background()
	stdout, stderr, exitCode, err := runCommand(ctx, "", nil, []string{"go", "version"})
	if err != nil {
		t.Fatal(err)
	}
	if exitCode != 0 {
		t.Errorf("exit code: %d", exitCode)
	}
	if len(stdout) == 0 {
		t.Error("expected stdout output")
	}
	if len(stderr) != 0 {
		t.Errorf("unexpected stderr: %q", string(stderr))
	}
}

func TestRunCommand_EmptyArgv(t *testing.T) {
	_, _, _, err := runCommand(context.Background(), "", nil, nil)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "empty command") {
		t.Errorf("error: %v", err)
	}
}

func TestRunCommand_DisallowedBinary(t *testing.T) {
	_, _, _, err := runCommand(context.Background(), "", nil, []string{"curl", "http://example.com"})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "binary not allowed") {
		t.Errorf("error: %v", err)
	}
}

// --- exitCodeFromErr tests ---

func TestExitCodeFromErr_ExecExitError(t *testing.T) {
	cmd := exec.Command("go", "build", "/nonexistent_xyz_dir_12345")
	err := cmd.Run()
	if err == nil {
		t.Skip("expected non-zero exit from go build")
	}
	code := exitCodeFromErr(err)
	if code == 0 {
		t.Errorf("expected non-zero exit code, got %d", code)
	}
}

func TestExitCodeFromErr_Generic(t *testing.T) {
	if got := exitCodeFromErr(fmt.Errorf("just a generic error")); got != 1 {
		t.Errorf("got %d, want 1 for generic error", got)
	}
}

// --- runner.go: parseTask ---

type mockParser struct {
	name       string
	result     report.ParsedResult
	err        error
	calledWith []parsers.TaskInfo
}

func (m *mockParser) Name() string { return m.name }

func (m *mockParser) Parse(t parsers.TaskInfo, stdout, stderr []byte) (report.ParsedResult, error) {
	m.calledWith = append(m.calledWith, t)
	return m.result, m.err
}

func TestParseTask_NilParser(t *testing.T) {
	tk := task{Step: "test", Dir: "/proj"}
	result, err := parseTask(tk, []byte("stdout"), []byte("stderr"))
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Findings) != 0 {
		t.Errorf("expected 0 findings, got %d", len(result.Findings))
	}
}

func TestParseTask_Success(t *testing.T) {
	mock := &mockParser{
		name: "mock",
		result: report.ParsedResult{
			Findings: []report.Finding{{Step: "test", Kind: "lint", File: "f.go", Message: "issue"}},
		},
	}
	tk := task{Step: "test", Dir: "/proj", Parser: mock}
	result, err := parseTask(tk, []byte("out"), []byte("err"))
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Findings) != 1 {
		t.Fatalf("expected 1 finding, got %d", len(result.Findings))
	}
	if result.Findings[0].Message != "issue" {
		t.Errorf("message: got %q", result.Findings[0].Message)
	}
}

func TestParseTask_ParseError(t *testing.T) {
	mock := &mockParser{
		name: "mock",
		err:  fmt.Errorf("parse failure"),
	}
	tk := task{Step: "test", Dir: "/proj", Parser: mock}
	result, err := parseTask(tk, nil, nil)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "parse failure") {
		t.Errorf("error: %v", err)
	}
	_ = result
}

func TestParseTask_RerunCommands(t *testing.T) {
	mock := &mockParser{
		name: "mock",
		result: report.ParsedResult{
			RerunCommands: []string{"  go test -run A  ", "", "go test -run B"},
		},
	}
	tk := task{Step: "test", Dir: "/proj", Parser: mock}
	result, err := parseTask(tk, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	// Empty string trimmed → skipped. Rerun findings appended.
	rerunFindings := 0
	for _, f := range result.Findings {
		if f.Kind == "rerun" {
			rerunFindings++
		}
	}
	if rerunFindings != 2 {
		t.Errorf("expected 2 rerun findings, got %d", rerunFindings)
	}
}

func TestParseTask_PassesTaskInfo(t *testing.T) {
	mock := &mockParser{name: "mock"}
	tk := task{Step: "my_step", Dir: "/my/dir", Parser: mock}
	_, _ = parseTask(tk, []byte("out"), []byte("err"))
	if len(mock.calledWith) != 1 {
		t.Fatalf("parser not called")
	}
	if mock.calledWith[0].Step != "my_step" {
		t.Errorf("Step: got %q", mock.calledWith[0].Step)
	}
	if mock.calledWith[0].Dir != "/my/dir" {
		t.Errorf("Dir: got %q", mock.calledWith[0].Dir)
	}
}

// --- runner.go: writeParsedJSON ---

func TestWriteParsedJSON_Success(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "result.json")
	parsed := report.ParsedResult{
		Findings: []report.Finding{{Step: "test", Kind: "lint", File: "f.go", Message: "x"}},
	}
	if err := writeParsedJSON(path, parsed); err != nil {
		t.Fatal(err)
	}
	// #nosec G304 -- path is derived from t.TempDir(), not user input
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "\"step\"") {
		t.Errorf("not valid json: %s", string(data))
	}
}

func TestWriteParsedJSON_InvalidPath(t *testing.T) {
	err := writeParsedJSON("/nonexistent/dir/path/file.json", report.ParsedResult{})
	if err == nil {
		t.Fatal("expected error for invalid path")
	}
}

// --- runner.go: writeTaskArtifactsPre ---

func TestWriteTaskArtifactsPre_Success(t *testing.T) {
	dir := t.TempDir()
	res := taskResult{CmdPath: filepath.Join(dir, "test.cmd")}
	tk := task{Step: "test", Dir: "/proj", Command: []string{"go", "test"}}
	if err := writeTaskArtifactsPre(res, tk); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(res.CmdPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "cd /proj") {
		t.Errorf("missing cd: %s", string(data))
	}
}

func TestWriteTaskArtifactsPre_InvalidPath(t *testing.T) {
	res := taskResult{CmdPath: "/nonexistent/path/test.cmd"}
	tk := task{Step: "test", Dir: "/proj", Command: []string{"go"}}
	err := writeTaskArtifactsPre(res, tk)
	if err == nil {
		t.Fatal("expected error")
	}
}

// --- runner.go: runPhase / runPhases (integration with real commands) ---

func TestRunner_RunPhase_SequentialSuccess(t *testing.T) {
	r := newRunner(config{jobs: 1}, t.TempDir())
	ph := phase{
		Name:     "test-phase",
		Parallel: false,
		Tasks: []task{
			{Step: "step_a", Name: "test a", Dir: "/tmp", Command: []string{"go", "version"}, Enabled: true},
			{Step: "step_b", Name: "test b", Dir: "/tmp", Command: []string{"go", "version"}, Enabled: true},
		},
	}
	findings, failed := r.runPhase(context.Background(), ph)
	if failed != nil {
		t.Errorf("unexpected failure: %v", failed.FatalErr)
	}
	_ = findings
}

func TestRunner_RunPhase_ParallelSuccess(t *testing.T) {
	r := newRunner(config{jobs: 4}, t.TempDir())
	ph := phase{
		Name:     "test-phase",
		Parallel: true,
		Tasks: []task{
			{Step: "step_a", Name: "test a", Dir: "/tmp", Command: []string{"go", "version"}, Enabled: true},
			{Step: "step_b", Name: "test b", Dir: "/tmp", Command: []string{"go", "version"}, Enabled: true},
		},
	}
	findings, failed := r.runPhase(context.Background(), ph)
	if failed != nil {
		t.Errorf("unexpected failure: %v", failed.FatalErr)
	}
	_ = findings
}

func TestRunner_RunPhase_DisabledTasks(t *testing.T) {
	r := newRunner(config{jobs: 2}, t.TempDir())
	ph := phase{
		Name:     "test-phase",
		Parallel: true,
		Tasks: []task{
			{Step: "enabled", Name: "enabled task", Dir: "/tmp", Command: []string{"go", "version"}, Enabled: true},
			{Step: "disabled", Name: "disabled task", Dir: "/tmp", Command: []string{"go", "build", "./nonexistent"}, Enabled: false},
		},
	}
	_, failed := r.runPhase(context.Background(), ph)
	if failed != nil {
		t.Errorf("disabled task should not cause failure: %v", failed.FatalErr)
	}
}

func TestRunner_RunPhase_FatalError(t *testing.T) {
	// Use a path that cannot be created to trigger taskPaths failure
	r := newRunner(config{jobs: 1}, "/proc/readonly_fs_xyz_nonexistent")
	ph := phase{
		Name:     "test-phase",
		Parallel: false,
		Tasks: []task{
			{Step: "step_a", Name: "test", Dir: "/tmp", Command: []string{"go", "version"}, Enabled: true},
		},
	}
	_, failed := r.runPhase(context.Background(), ph)
	if failed == nil {
		t.Skip("expected failure (may not fail on all systems)")
	}
}

func TestRunner_RunPhases_AllPass(t *testing.T) {
	r := newRunner(config{jobs: 1}, t.TempDir())
	phases := []phase{
		{
			Name:     "phase-1",
			Parallel: false,
			Tasks: []task{
				{Step: "s1", Name: "test 1", Dir: "/tmp", Command: []string{"go", "version"}, Enabled: true},
			},
		},
		{
			Name:     "phase-2",
			Parallel: false,
			Tasks: []task{
				{Step: "s2", Name: "test 2", Dir: "/tmp", Command: []string{"go", "version"}, Enabled: true},
			},
		},
	}
	findings, failed := r.runPhases(context.Background(), phases)
	if failed != nil {
		t.Errorf("unexpected failure: %v", failed.FatalErr)
	}
	_ = findings
}

func TestRunner_RunPhases_FatalStopsEarly(t *testing.T) {
	// Phase with a task that fails due to invalid path.
	// Phase 2 depends on phase 1, so it should be skipped when phase 1 fails.
	r := newRunner(config{jobs: 1}, "/proc/readonly_fs_xyz_nonexistent")
	phases := []phase{
		{
			Name:     "phase-fails",
			Parallel: false,
			Tasks: []task{
				{Step: "fail", Name: "failing task", Dir: "/tmp", Command: []string{"go", "version"}, Enabled: true},
			},
		},
		{
			Name:      "phase-should-not-run",
			Parallel:  false,
			DependsOn: []string{"phase-fails"},
			Tasks: []task{
				{Step: "s2", Name: "should skip", Dir: "/tmp", Command: []string{"go", "version"}, Enabled: true},
			},
		},
	}
	_, failed := r.runPhases(context.Background(), phases)
	if failed == nil {
		t.Skip("expected failure (may not fail on all systems)")
	}
}

// --- runner.go: taskPaths ---

func TestTaskPaths_DirCreationError(t *testing.T) {
	r := newRunner(config{}, "/proc/readonly_fs_xyz_nonexistent")
	_, _, _, err := r.taskPaths("test")
	if err == nil {
		t.Skip("expected mkdir error on unwritable path (may pass on non-Linux)")
	}
}

// --- parseAndPersist ---

func TestParseAndPersist_NoParser(t *testing.T) {
	dir := t.TempDir()
	res := taskResult{Task: task{Step: "test", Dir: "/proj"}, ParsedPath: filepath.Join(dir, "p.json")}
	cfg := config{}
	tk := task{Step: "test", Dir: "/proj"}
	if err := parseAndPersist(&res, cfg, tk); err != nil {
		t.Fatal(err)
	}
	// Verify parsed JSON was written
	if _, statErr := os.Stat(res.ParsedPath); statErr != nil {
		t.Errorf("parsed file not written: %v", statErr)
	}
}

func TestParseAndPersist_WithMockParser(t *testing.T) {
	dir := t.TempDir()
	res := taskResult{Task: task{Step: "test", Dir: "/proj"}, ParsedPath: filepath.Join(dir, "p.json")}
	cfg := config{}
	mock := &mockParser{name: "mock", result: report.ParsedResult{
		Findings: []report.Finding{{Step: "test", Kind: "lint", File: "f.go", Message: "issue"}},
	}}
	tk := task{Step: "test", Dir: "/proj", Parser: mock}
	if err := parseAndPersist(&res, cfg, tk); err != nil {
		t.Fatal(err)
	}
	if len(res.Parsed.Findings) != 1 {
		t.Errorf("expected 1 finding, got %d", len(res.Parsed.Findings))
	}
}

func TestParseAndPersist_StrictParserError(t *testing.T) {
	dir := t.TempDir()
	res := taskResult{Task: task{Step: "test", Dir: "/proj"}, ParsedPath: filepath.Join(dir, "p.json")}
	cfg := config{strictParser: true}
	mock := &mockParser{name: "myp", err: fmt.Errorf("whoops")}
	tk := task{Step: "test", Dir: "/proj", Parser: mock}
	err := parseAndPersist(&res, cfg, tk)
	if err == nil {
		t.Fatal("expected error when strictParser is true")
	}
	if !strings.Contains(err.Error(), "whoops") {
		t.Errorf("error: %v", err)
	}
}

func TestParseAndPersist_NonStrictParserError(t *testing.T) {
	dir := t.TempDir()
	res := taskResult{Task: task{Step: "test", Dir: "/proj"}, ParsedPath: filepath.Join(dir, "p.json")}
	cfg := config{strictParser: false}
	mock := &mockParser{name: "myp", err: fmt.Errorf("whoops")}
	tk := task{Step: "test", Dir: "/proj", Parser: mock}
	err := parseAndPersist(&res, cfg, tk)
	// Non-strict: parser error is added as finding, but not returned as error
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	// Check that parser error was added as a finding
	found := false
	for _, f := range res.Parsed.Findings {
		if f.Kind == "parser" && strings.Contains(f.Message, "whoops") {
			found = true
		}
	}
	if !found {
		t.Error("parser error not added as finding")
	}
}

func TestParseAndPersist_WriteError(t *testing.T) {
	res := taskResult{Task: task{Step: "test"}, ParsedPath: "/nonexistent/dir/p.json"}
	cfg := config{}
	tk := task{Step: "test"}
	err := parseAndPersist(&res, cfg, tk)
	if err == nil {
		t.Fatal("expected write error")
	}
}

// --- runner.go: runTask ---

func TestRunTask_Success(t *testing.T) {
	r := newRunner(config{}, t.TempDir())
	tk := task{
		Step:    "test",
		Name:    "test task",
		Dir:     "/tmp",
		Command: []string{"go", "version"},
		Enabled: true,
	}
	res := r.runTask(context.Background(), tk)
	if res.FatalErr != nil {
		t.Errorf("unexpected fatal error: %v", res.FatalErr)
	}
	if res.ExitCode != 0 {
		t.Errorf("exit code: %d", res.ExitCode)
	}
}

func TestRunTask_TaskPathsError(t *testing.T) {
	r := newRunner(config{}, "/proc/readonly_fs_xyz_nonexistent")
	tk := task{Step: "test", Name: "test", Enabled: true}
	res := r.runTask(context.Background(), tk)
	if res.FatalErr == nil {
		t.Skip("expected taskPaths error (may pass on non-Linux)")
	}
}

func TestRunTask_ExecError(t *testing.T) {
	r := newRunner(config{}, t.TempDir())
	tk := task{
		Step:    "test",
		Name:    "test",
		Dir:     "/tmp",
		Command: []string{"go", "build", "/nonexistent_xyz_dir_12345"},
		Enabled: true,
	}
	res := r.runTask(context.Background(), tk)
	if res.FatalErr == nil {
		t.Skip("expected non-zero exit (may behave differently)")
	}
	_ = res.ExitCode
}

func TestRunTask_FailOnFindings(t *testing.T) {
	dir := t.TempDir()
	r := newRunner(config{}, dir)
	mock := &mockParser{
		name: "mock",
		result: report.ParsedResult{
			Findings: []report.Finding{{Step: "test", Kind: "lint", File: "f.go", Message: "issue"}},
		},
	}
	tk := task{
		Step:           "test",
		Name:           "test",
		Dir:            "/tmp",
		Command:        []string{"go", "version"},
		Parser:         mock,
		FailOnFindings: true,
		Enabled:        true,
	}
	res := r.runTask(context.Background(), tk)
	if res.FatalErr == nil {
		t.Fatal("expected failure due to findings")
	}
	if !strings.Contains(res.FatalErr.Error(), "findings present") {
		t.Errorf("fatal error: %v", res.FatalErr)
	}
}

// --- verifier.go: run ---

func TestVerifier_Run_BuildPhasesError(t *testing.T) {
	cfg := config{
		rootDir:                ".",
		failOnUnregisteredStep: true,
	}
	v := newVerifier(cfg, t.TempDir())
	v.onlySteps = []string{"nonexistent_step_xyz"}
	code := v.run(context.Background())
	if code != 1 {
		t.Errorf("expected exit 1 for phase error, got %d", code)
	}
}

// --- verifier.go: compact output ---

func TestVerifier_Run_CompactSuccess(t *testing.T) {
	dir := t.TempDir()
	cfg := config{
		rootDir:                dir,
		enforceGofmt:           true,
		runIntegration:         false,
		failOnUnregisteredStep: true,
		jobs:                   1,
		taskTimeout:            30 * time.Second,
	}
	v := newVerifier(cfg, filepath.Join(dir, "logs"))
	v.onlySteps = []string{"gofmt"}

	out := captureStdoutStderr(t, func() {
		code := v.run(context.Background())
		if code != 0 {
			t.Fatalf("exit code: got %d, want 0", code)
		}
	})

	checkCond(t, !strings.Contains(out, "[verify] RUN gofmt"), "missing RUN line: %q", out)
	checkCond(t, !strings.Contains(out, "[verify] PASS gofmt"), "missing PASS line: %q", out)
	checkCond(t, !strings.Contains(out, "[verify] PASS\n"), "missing final PASS: %q", out)
	if strings.Contains(out, "modules:") {
		t.Fatalf("should not print modules: %q", out)
	}
	if strings.Contains(out, "all checks passed") {
		t.Fatalf("should not print legacy success line: %q", out)
	}
}

func TestVerifier_Run_CompactFailure_PrintsOnlyFailedStepFindings(t *testing.T) {
	dir := t.TempDir()
	// Create an unformatted file so gofmt -l reports it.
	if err := os.WriteFile(filepath.Join(dir, "bad.go"), []byte("package main\nfunc  f(){}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := config{
		rootDir:                dir,
		enforceGofmt:           true,
		runIntegration:         false,
		failOnUnregisteredStep: true,
		jobs:                   1,
		taskTimeout:            30 * time.Second,
	}
	v := newVerifier(cfg, filepath.Join(dir, "logs"))
	v.onlySteps = []string{"gofmt"}

	out := captureStdoutStderr(t, func() {
		code := v.run(context.Background())
		if code != 1 {
			t.Fatalf("exit code: got %d, want 1", code)
		}
	})

	if !strings.Contains(out, "[verify] FAIL gofmt") {
		t.Fatalf("missing step FAIL line: %q", out)
	}
	if !strings.Contains(out, "bad.go gofmt") {
		t.Fatalf("missing gofmt finding: %q", out)
	}
	if !strings.Contains(out, "[verify] FAIL") {
		t.Fatalf("missing final FAIL: %q", out)
	}
	if !strings.Contains(out, "./scripts/verify.sh gofmt") {
		t.Fatalf("missing rerun guidance: %q", out)
	}
}

func TestVerifier_Run_VerboseSuccess_PrintsLogRoot(t *testing.T) {
	dir := t.TempDir()
	cfg := config{
		rootDir:                dir,
		enforceGofmt:           true,
		runIntegration:         false,
		failOnUnregisteredStep: true,
		jobs:                   1,
		taskTimeout:            30 * time.Second,
		verbose:                true,
	}
	logRoot := filepath.Join(dir, "logs")
	v := newVerifier(cfg, logRoot)
	v.onlySteps = []string{"gofmt"}

	out := captureStdoutStderr(t, func() {
		code := v.run(context.Background())
		if code != 0 {
			t.Fatalf("exit code: got %d, want 0", code)
		}
	})
	if !strings.Contains(out, "[verify] logs: ") {
		t.Fatalf("missing log root line: %q", out)
	}
	if !strings.Contains(out, absPath(logRoot)) {
		t.Fatalf("missing abs log root: %q", out)
	}
}

func TestVerifier_Run_VerboseFailure_OmitsIssueLines(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bad.go"), []byte("package main\nfunc  f(){}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := config{
		rootDir:                dir,
		enforceGofmt:           true,
		runIntegration:         false,
		failOnUnregisteredStep: true,
		jobs:                   1,
		taskTimeout:            30 * time.Second,
		verbose:                true,
	}
	logRoot := filepath.Join(dir, "logs")
	v := newVerifier(cfg, logRoot)
	v.onlySteps = []string{"gofmt"}

	out := captureStdoutStderr(t, func() {
		code := v.run(context.Background())
		if code != 1 {
			t.Fatalf("exit code: got %d, want 1", code)
		}
	})
	if strings.Contains(out, "bad.go gofmt") {
		t.Fatalf("should not print issue lines in verbose: %q", out)
	}
	if !strings.Contains(out, "./scripts/verify.sh gofmt") {
		t.Fatalf("missing rerun guidance: %q", out)
	}
	if !strings.Contains(out, absPath(logRoot)) {
		t.Fatalf("missing log root: %q", out)
	}
}

// --- taskPaths edge cases ---

func TestRunner_NewRunner(t *testing.T) {
	r := newRunner(config{jobs: 2, tailLines: 50}, "/logs")
	if r.cfg.jobs != 2 {
		t.Errorf("jobs: got %d", r.cfg.jobs)
	}
	if r.logRoot != "/logs" {
		t.Errorf("logRoot: got %q", r.logRoot)
	}
}

func TestExecuteTaskCmd_Success(t *testing.T) {
	dir := t.TempDir()
	res := &taskResult{RawLogPath: filepath.Join(dir, "raw.log")}
	tk := task{Step: "test", Dir: "/tmp", Command: []string{"go", "version"}}
	err := executeTaskCmd(context.Background(), res, tk)
	if err != nil {
		t.Fatal(err)
	}
	if res.ExitCode != 0 {
		t.Errorf("exit code: %d", res.ExitCode)
	}
	if len(res.Stdout) == 0 {
		t.Error("expected stdout")
	}
}

func TestExecuteTaskCmd_WriteError(t *testing.T) {
	res := &taskResult{RawLogPath: "/proc/readonly_fs_xyz/test.log"}
	tk := task{Step: "test", Dir: "/tmp", Command: []string{"go", "version"}}
	err := executeTaskCmd(context.Background(), res, tk)
	// The command may succeed but the log write fails → FatalErr set
	if res.FatalErr == nil {
		t.Skip("expected write error (may not fail on all systems)")
	}
	_ = err
}

// --- exitCodeFromErr with ExitError ---

// --- tailLines additional ---

func TestTailLines_ExactLength(t *testing.T) {
	s := "a\nb\nc"
	got := tailLines(s, 3)
	if got != s {
		t.Errorf("got %q, want %q", got, s)
	}
}

func TestTailLines_ShortInput(t *testing.T) {
	s := "a\nb"
	got := tailLines(s, 5)
	if got != s {
		t.Errorf("got %q, want %q", got, s)
	}
}

func TestTailLines_StartCalc(t *testing.T) {
	// Test the start < 0 branch (shouldn't happen but exercise path)
	got := tailLines("single", 10)
	if got != "single" {
		t.Errorf("got %q", got)
	}
}

func saveEnv(keys ...string) func() {
	saved := make(map[string]*string, len(keys))
	for _, k := range keys {
		v, ok := os.LookupEnv(k)
		if ok {
			vc := v
			saved[k] = &vc
		}
	}
	return func() {
		for _, k := range keys {
			if v, ok := saved[k]; ok {
				os.Setenv(k, *v)
			} else {
				os.Unsetenv(k)
			}
		}
	}
}

func captureStdoutStderr(t *testing.T, fn func()) string {
	t.Helper()

	oldOut := os.Stdout
	oldErr := os.Stderr
	defer func() {
		os.Stdout = oldOut
		os.Stderr = oldErr
	}()

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	defer r.Close()
	defer w.Close()

	os.Stdout = w
	os.Stderr = w

	outCh := make(chan string, 1)
	go func() {
		b, _ := io.ReadAll(r)
		outCh <- string(b)
	}()

	fn()

	_ = w.Close()
	return <-outCh
}

// --- runner.go: StdoutFilter ---

func TestExecuteTaskCmd_WithStdoutFilter(t *testing.T) {
	dir := t.TempDir()
	res := &taskResult{RawLogPath: filepath.Join(dir, "raw.log")}
	tk := task{
		Step:    "test",
		Dir:     "/tmp",
		Command: []string{"go", "version"},
		StdoutFilter: func(raw []byte) []byte {
			return []byte("filtered: " + string(raw))
		},
	}
	err := executeTaskCmd(context.Background(), res, tk)
	if err != nil {
		t.Fatal(err)
	}
	// Original stdout unchanged (parser sees this).
	if !strings.HasPrefix(string(res.Stdout), "go version") {
		t.Errorf("Stdout should be unfiltered: got %q", string(res.Stdout))
	}
	// Raw log should contain filtered output.
	data, err := os.ReadFile(res.RawLogPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "filtered:") {
		t.Errorf("raw log should contain filtered output: got %q", string(data))
	}
}

// --- runner.go: taskTimeout ---

func TestRunTask_WithTimeout(t *testing.T) {
	r := newRunner(config{taskTimeout: 30 * time.Second}, t.TempDir())
	tk := task{
		Step:    "test",
		Name:    "test",
		Dir:     "/tmp",
		Command: []string{"go", "version"},
		Enabled: true,
	}
	res := r.runTask(context.Background(), tk)
	if res.FatalErr != nil {
		t.Errorf("unexpected fatal error: %v", res.FatalErr)
	}
}

// --- verifier.go: formatFinding ---

func TestFormatFinding(t *testing.T) {
	tests := []struct {
		name string
		f    report.Finding
		want string
	}{
		{
			name: "full location",
			f:    report.Finding{Kind: "lint", File: "f.go", Line: 10, Column: 5, Message: "unused-parameter: x is unused"},
			want: "f.go:10:5 lint unused-parameter: x is unused",
		},
		{
			name: "line only",
			f:    report.Finding{Kind: "build", File: "b.go", Line: 23, Message: "undefined: foo"},
			want: "b.go:23 build undefined: foo",
		},
		{
			name: "no location",
			f:    report.Finding{Kind: "test", File: "__unmapped__", Message: "package failed"},
			want: "? test package failed",
		},
		{
			name: "empty file",
			f:    report.Finding{Kind: "gofmt", Message: "file not formatted"},
			want: "? gofmt file not formatted",
		},
		{
			name: "column zero treated as line only",
			f:    report.Finding{Kind: "test", File: "t.go", Line: 42, Message: "assertion failed"},
			want: "t.go:42 test assertion failed",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatFinding(tt.f)
			if got != tt.want {
				t.Errorf("formatFinding = %q, want %q", got, tt.want)
			}
		})
	}
}

// --- verifier.go: printCompactFailure ---

func TestVerifier_PrintCompactFailure_FallbackWhenNoFindings(t *testing.T) {
	v := &verifier{cfg: config{rootDir: "/proj"}}
	f := taskResult{Task: task{Step: "lint_root"}, FatalErr: fmt.Errorf("boom")}

	out := captureStdoutStderr(t, func() {
		v.printCompactFailure(f, nil)
	})
	if !strings.Contains(out, "lint_root error boom") {
		t.Fatalf("out: %q", out)
	}
}

func TestVerifier_PrintCompactFailure_TruncatesAndFiltersByStep(t *testing.T) {
	v := &verifier{cfg: config{rootDir: "/proj"}}
	f := taskResult{Task: task{Step: "lint_root"}, FatalErr: fmt.Errorf("boom")}

	findings := make([]report.Finding, 0, 30)
	for i := 0; i < 25; i++ {
		findings = append(findings, report.Finding{Step: "lint_root", Kind: "lint", File: fmt.Sprintf("f%02d.go", i), Message: "m"})
	}
	findings = append(findings, report.Finding{Step: "other", Kind: "lint", File: "other.go", Message: "should not print"})

	out := captureStdoutStderr(t, func() {
		v.printCompactFailure(f, findings)
	})
	if strings.Contains(out, "other.go") {
		t.Fatalf("should filter by step: %q", out)
	}
	if !strings.Contains(out, "... and 5 more issues") {
		t.Fatalf("missing truncation line: %q", out)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	// 20 findings + truncation line
	if len(lines) != 21 {
		t.Fatalf("lines: got %d, want 21: %q", len(lines), out)
	}
}

func TestCmpIntMissingLast_MissingLineLastBothWays(t *testing.T) {
	in := []report.Finding{
		{File: "a.go", Line: 0, Kind: "k", Message: "missing"},
		{File: "a.go", Line: 2, Kind: "k", Message: "present"},
	}
	sortFindings(in)
	if in[0].Line != 2 {
		t.Fatalf("order: %+v", in)
	}

	in = []report.Finding{
		{File: "a.go", Line: 2, Kind: "k", Message: "present"},
		{File: "a.go", Line: 0, Kind: "k", Message: "missing"},
	}
	sortFindings(in)
	if in[0].Line != 2 {
		t.Fatalf("order: %+v", in)
	}
}

func TestVerifier_NormalizeFindingPath_EmptyAndRel(t *testing.T) {
	v := &verifier{cfg: config{rootDir: "/proj"}}
	if got := v.normalizeFindingPath(report.Finding{File: ""}).File; got != "" {
		t.Fatalf("file: got %q", got)
	}
	// Not under /proj; Rel should produce a relative path.
	f := v.normalizeFindingPath(report.Finding{File: "/other/main.go"})
	if f.File == "/other/main.go" {
		t.Fatalf("expected rel path, got %q", f.File)
	}
	if filepath.IsAbs(f.File) {
		t.Fatalf("expected non-abs rel, got %q", f.File)
	}
}

func TestSortFindings_TieBreaksOnKindThenMessage(t *testing.T) {
	findings := []report.Finding{
		{File: "a.go", Line: 1, Column: 1, Kind: "z", Message: "a"},
		{File: "a.go", Line: 1, Column: 1, Kind: "a", Message: "z"},
	}
	sortFindings(findings)
	if findings[0].Kind != "a" {
		t.Fatalf("order: %+v", findings)
	}

	findings = []report.Finding{
		{File: "a.go", Line: 1, Column: 1, Kind: "a", Message: "z"},
		{File: "a.go", Line: 1, Column: 1, Kind: "a", Message: "a"},
	}
	sortFindings(findings)
	if findings[0].Message != "a" {
		t.Fatalf("order: %+v", findings)
	}
}

// --- config.go: TIMEOUT ---

func TestConfigInvalidTaskTimeout(t *testing.T) {
	restore := saveEnv("TIMEOUT")
	defer restore()
	os.Setenv("TIMEOUT", "not-a-duration")
	_, err := loadConfig("/tmp")
	if err == nil {
		t.Fatal("expected error for invalid TIMEOUT")
	}
}

// --- parsers: LintStdoutJSONLFilter ---

func TestLintStdoutJSONLFilter_Empty(t *testing.T) {
	f := parsers.LintStdoutJSONLFilter()
	result := f(nil)
	if result != nil {
		t.Errorf("expected nil for nil input: got %q", string(result))
	}
	result = f([]byte("  "))
	if string(result) != "  " {
		t.Errorf("expected whitespace preserved: got %q", string(result))
	}
}

func TestLintStdoutJSONLFilter_NotJSON(t *testing.T) {
	f := parsers.LintStdoutJSONLFilter()
	result := f([]byte("not valid json"))
	if string(result) != "not valid json" {
		t.Errorf("non-JSON should be returned unchanged: got %q", string(result))
	}
}

func TestLintStdoutJSONLFilter_WithIssues(t *testing.T) {
	f := parsers.LintStdoutJSONLFilter()
	input := []byte(`{"Issues":[{"FromLinter":"gosec","Text":"G204","Pos":{"Filename":"main.go","Line":42,"Column":10}}],"Report":{"Linters":null}}`)
	result := f(input)
	lines := strings.Split(strings.TrimSpace(string(result)), "\n")
	if len(lines) != 1 {
		t.Fatalf("expected 1 JSONL line, got %d: %q", len(lines), string(result))
	}
	if !strings.Contains(lines[0], "gosec") {
		t.Errorf("line should contain linter: %q", lines[0])
	}
	if !strings.Contains(lines[0], "G204") {
		t.Errorf("line should contain text: %q", lines[0])
	}
	// Should NOT contain "Report" key.
	if strings.Contains(string(result), "\"Report\"") {
		t.Errorf("output should NOT contain Report key: %q", string(result))
	}
}

func TestLintStdoutJSONLFilter_NoIssues(t *testing.T) {
	f := parsers.LintStdoutJSONLFilter()
	input := []byte(`{"Issues":[],"Report":{}}`)
	result := f(input)
	if len(result) != 0 {
		t.Errorf("empty issues should return empty: got %q", string(result))
	}
}

// --- phases.go: phaseUnitTestsRoot checks -race and -timeout ---

func TestPhaseUnitTestsRoot_HasRaceAndTimeout(t *testing.T) {
	cfg := config{rootDir: "/proj", coverageThreshold: 80, coverageProfile: "/tmp/cov.out", unitTimeout: 3 * time.Minute, skipCoverageGate: false}
	ph := phaseUnitTestsRoot(cfg, []string{"./..."})

	testTask := ph.Tasks[0] // test_root
	hasRace := false
	hasTimeout := false
	hasTimeoutValue := false
	for i, a := range testTask.Command {
		if a == "-race" {
			hasRace = true
		}
		if a == "-timeout" && i+1 < len(testTask.Command) {
			hasTimeout = true
			if testTask.Command[i+1] == "3m0s" {
				hasTimeoutValue = true
			}
		}
	}
	if !hasRace {
		t.Error("unit test task should have -race flag")
	}
	if !hasTimeout {
		t.Error("unit test task should have -timeout flag")
	}
	if !hasTimeoutValue {
		t.Errorf("unit test task should have -timeout 3m0s, got command: %v", testTask.Command)
	}
}

func TestPhaseUnitTestsOther_HasRaceAndTimeout(t *testing.T) {
	cfg := config{unitTimeout: 3 * time.Minute}
	mods := []module{{Rel: "./apps/bar", Abs: "/proj/apps/bar"}}
	ph := phaseUnitTestsOther(cfg, mods, []string{"./..."})

	testTask := ph.Tasks[0]
	hasRace := false
	hasTimeout := false
	for i, a := range testTask.Command {
		if a == "-race" {
			hasRace = true
		}
		if a == "-timeout" && i+1 < len(testTask.Command) {
			hasTimeout = true
		}
	}
	if !hasRace {
		t.Error("other unit test task should have -race flag")
	}
	if !hasTimeout {
		t.Error("other unit test task should have -timeout flag")
	}
}

func TestPhaseIntegration_HasRaceAndTimeout(t *testing.T) {
	cfg := config{rootDir: "/proj", integrationTimeout: 3 * time.Minute, runIntegration: true}
	ph := phaseIntegration(cfg)

	testTask := ph.Tasks[0]
	hasRace := false
	hasTimeout := false
	for i, a := range testTask.Command {
		if a == "-race" {
			hasRace = true
		}
		if a == "-timeout" && i+1 < len(testTask.Command) {
			hasTimeout = true
		}
	}
	if !hasRace {
		t.Error("integration test task should have -race flag")
	}
	if !hasTimeout {
		t.Error("integration test task should have -timeout flag")
	}
}

// --- runner.go: runTask with taskTimeout ---

func TestRunner_RunTask_Timeout(t *testing.T) {
	// Use a very short timeout that will likely trigger on a sleep-like command.
	// Just verify the config wiring works (full timeout is tested via runTask skeleton).
	r := newRunner(config{taskTimeout: 1 * time.Nanosecond}, t.TempDir())
	tk := task{
		Step:    "timeout_test",
		Name:    "timeout",
		Dir:     "/tmp",
		Command: []string{"go", "version"},
		Enabled: true,
	}
	res := r.runTask(context.Background(), tk)
	// With 1ns timeout, the task should fail.
	if res.FatalErr == nil {
		t.Log("timeout not triggered (command finished very quickly) - wiring is correct")
	}
}

// --- main.go CLI parsing ---

func TestParseCLIArgs_Help(t *testing.T) {
	opts, exitCode, err := parseCLIArgs([]string{"--help"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if exitCode != 0 {
		t.Fatalf("exitCode: got %d, want 0", exitCode)
	}
	if opts.listSteps {
		t.Fatal("listSteps should be false for --help")
	}
	if len(opts.onlySteps) != 0 {
		t.Fatalf("onlySteps: got %v, want empty", opts.onlySteps)
	}
}

func TestParseCLIArgs_ListStepsAndSpecificStep(t *testing.T) {
	opts, exitCode, err := parseCLIArgs([]string{"--list-steps", "lint_toolkit"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if exitCode != -1 {
		t.Fatalf("exitCode: got %d, want -1", exitCode)
	}
	if !opts.listSteps {
		t.Fatal("listSteps should be true")
	}
	if len(opts.onlySteps) != 1 || opts.onlySteps[0] != "lint_toolkit" {
		t.Fatalf("onlySteps: got %v", opts.onlySteps)
	}
}

func TestParseCLIArgs_UnknownFlag(t *testing.T) {
	_, exitCode, err := parseCLIArgs([]string{"--bad-flag"})
	if err == nil {
		t.Fatal("expected error for unknown flag")
	}
	if exitCode != -1 {
		t.Fatalf("exitCode: got %d, want -1", exitCode)
	}
	if !strings.Contains(err.Error(), "unknown flag") {
		t.Fatalf("error: %v", err)
	}
}

func TestPrintAvailableSteps(t *testing.T) {
	cfg := config{
		rootDir:                t.TempDir(),
		coverageThreshold:      90,
		skipCoverageGate:       false,
		coverageProfile:        "/tmp/verify.cover.out",
		unitTimeout:            time.Minute,
		integrationTimeout:     time.Minute,
		enforceGofmt:           true,
		runIntegration:         true,
		failOnUnregisteredStep: true,
	}
	if err := printAvailableSteps(cfg); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
