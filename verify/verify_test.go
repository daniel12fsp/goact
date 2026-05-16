package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// --- config.go tests ---

func TestLoadConfigDefaults(t *testing.T) {
	restore := saveEnv("COVERAGE_THRESHOLD", "UNIT_TIMEOUT", "INTEGRATION_TIMEOUT",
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
		"COVERAGE_THRESHOLD", "UNIT_TIMEOUT", "INTEGRATION_TIMEOUT",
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
	restore := saveEnv("COVERAGE_THRESHOLD", "UNIT_TIMEOUT", "INTEGRATION_TIMEOUT",
		"ENFORCE_GOFMT", "RUN_INTEGRATION", "VERIFY_STRICT_PARSER",
		"VERIFY_FAIL_ON_UNREGISTERED_STEP", "VERIFY_TAIL_LINES",
		"VERIFY_LOG_DIR", "VERIFY_JOBS")
	defer restore()

	os.Setenv("COVERAGE_THRESHOLD", "80")
	os.Setenv("UNIT_TIMEOUT", "5m")
	os.Setenv("INTEGRATION_TIMEOUT", "10m")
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
		{"unitTimeout", cfg.unitTimeout, 5 * time.Minute},
		{"integrationTimeout", cfg.integrationTimeout, 10 * time.Minute},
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
	restore := saveEnv("UNIT_TIMEOUT")
	defer restore()
	os.Setenv("UNIT_TIMEOUT", "not-a-duration")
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

// --- helpers ---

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
