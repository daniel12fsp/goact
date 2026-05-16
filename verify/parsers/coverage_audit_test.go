package parsers

import (
	"testing"
)

func TestModuleCoverageAuditName(t *testing.T) {
	if got := (ModuleCoverageAudit{}).Name(); got != "module-coverage-audit" {
		t.Errorf("Name() = %q", got)
	}
}

func TestModuleCoverageAuditParseEmpty(t *testing.T) {
	m := ModuleCoverageAudit{Modules: []string{"/mod"}}
	res, err := m.Parse(TaskInfo{Step: "audit", Dir: "/tmp"}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 0 {
		t.Errorf("expected 0 findings for empty input, got %d", len(res.Findings))
	}
}

func TestModuleCoverageAuditParseFromStderr(t *testing.T) {
	// stdout empty, falls back to stderr
	m := ModuleCoverageAudit{Modules: []string{"/tmp/mod"}}
	stdout := []byte("")
	stderr := []byte("/pkg\n/pkg/sub\n/tmp/mod/pkg\n")
	res, err := m.Parse(TaskInfo{Step: "audit", Dir: "/tmp"}, stdout, stderr)
	if err != nil {
		t.Fatal(err)
	}
	// /pkg and /pkg/sub are not under /tmp/mod → 2 findings
	if len(res.Findings) != 2 {
		t.Errorf("expected 2 findings from stderr, got %d", len(res.Findings))
	}
}

func TestModuleCoverageAuditParse(t *testing.T) {
	mods := []string{"/tmp/mod"}
	// /pkg → not covered, /tmp/mod/pkg → covered (prefix), /tmp/mod → covered (exact)
	stdout := []byte("/pkg\n/tmp/mod/pkg\n/tmp/mod\n")
	m := ModuleCoverageAudit{Modules: mods}
	res, err := m.Parse(TaskInfo{Step: "audit", Dir: "/tmp"}, stdout, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 1 {
		t.Fatalf("expected 1 finding, got %d: %v", len(res.Findings), res.Findings)
	}
	if res.Findings[0].File != "/pkg" {
		t.Errorf("expected /pkg, got %q", res.Findings[0].File)
	}
	if res.Findings[0].Kind != "coverage-gap" {
		t.Errorf("expected coverage-gap kind, got %q", res.Findings[0].Kind)
	}
}

func TestFindRootOnlyPackages(t *testing.T) {
	mods := []string{"/mod"}
	pkgs := []string{"/pkg", "/mod/pkg", "/mod"}
	got := findRootOnlyPackages(pkgs, mods)
	if len(got) != 1 || got[0] != "/pkg" {
		t.Errorf("expected [/pkg], got %v", got)
	}
}

func TestFindRootOnlyPackagesEmpty(t *testing.T) {
	got := findRootOnlyPackages(nil, nil)
	if len(got) != 0 {
		t.Errorf("expected empty, got %v", got)
	}
}

func TestCoveredByAnyModule_Exact(t *testing.T) {
	if !coveredByAnyModule("/mod", []string{"/mod"}) {
		t.Error("exact match should be covered")
	}
}

func TestCoveredByAnyModule_Prefix(t *testing.T) {
	if !coveredByAnyModule("/mod/pkg/sub", []string{"/mod"}) {
		t.Error("prefix match should be covered")
	}
}

func TestCoveredByAnyModule_NotCovered(t *testing.T) {
	if coveredByAnyModule("/other", []string{"/mod"}) {
		t.Error("/other should not be covered by /mod")
	}
}

func TestCoveredByAnyModule_EmptyModules(t *testing.T) {
	if coveredByAnyModule("/pkg", nil) {
		t.Error("no modules → not covered")
	}
}
