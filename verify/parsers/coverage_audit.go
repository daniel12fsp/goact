package parsers

import (
	"path/filepath"
	"strings"

	"ui_toolkit_root/verify/report"
)

// ModuleCoverageAudit checks that every Go package discovered by go list is
// covered by at least one non-root module directory. Packages only covered by
// the root module are reported so the user can decide whether they need a
// dedicated module (and add VERIFY_EXTRA_MODULES if so).
type ModuleCoverageAudit struct {
	// Modules holds the absolute paths of non-root module directories.
	Modules []string
}

// Name returns the parser name.
func (ModuleCoverageAudit) Name() string { return "module-coverage-audit" }

// Parse runs the coverage audit. stdout should contain go list -f '{{.Dir}}' output,
// one absolute path per line.
func (m ModuleCoverageAudit) Parse(t TaskInfo, stdout []byte, stderr []byte) (report.ParsedResult, error) {
	text := strings.TrimSpace(string(stdout))
	if text == "" {
		text = strings.TrimSpace(string(stderr))
	}
	if text == "" {
		return report.ParsedResult{}, nil
	}

	pkgDirs := splitNonEmptyLines(text)
	rootOnly := findRootOnlyPackages(pkgDirs, m.Modules)

	const msg = "package not covered by any non-root module; only root ./... tests it. Consider VERIFY_EXTRA_MODULES if it needs dedicated lint/test parallelism."

	findings := make([]report.Finding, 0, len(rootOnly))
	for _, pkg := range rootOnly {
		findings = append(findings, report.Finding{
			Step:    t.Step,
			Kind:    "coverage-gap",
			File:    pkg,
			Message: msg,
		})
	}

	return report.ParsedResult{Findings: findings}, nil
}

// findRootOnlyPackages returns package dirs that are not under any module dir.
func findRootOnlyPackages(pkgDirs []string, moduleDirs []string) []string {
	var rootOnly []string
	for _, pkg := range pkgDirs {
		if !coveredByAnyModule(pkg, moduleDirs) {
			rootOnly = append(rootOnly, pkg)
		}
	}
	return rootOnly
}

func coveredByAnyModule(pkgDir string, moduleDirs []string) bool {
	clean := filepath.Clean(pkgDir)
	for _, mod := range moduleDirs {
		cleanMod := filepath.Clean(mod)
		if clean == cleanMod || strings.HasPrefix(clean, cleanMod+string(filepath.Separator)) {
			return true
		}
	}
	return false
}
