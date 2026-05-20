package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ui_toolkit_root/verify/report"
)

type verifier struct {
	cfg       config
	logRoot   string
	runner    *runner
	onlySteps []string
}

func newVerifier(cfg config, logRoot string) *verifier {
	return &verifier{
		cfg:     cfg,
		logRoot: logRoot,
		runner:  newRunner(cfg, logRoot),
	}
}

func (v *verifier) run(ctx context.Context) int {
	phases, err := buildPhases(v.cfg, v.onlySteps)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[verify] error: %v\n", err)
		return 1
	}
	findings, failed := v.runner.runPhases(ctx, phases)

	if failed == nil {
		fmt.Printf("[verify] PASS\n")
		if v.cfg.verbose {
			fmt.Printf("[verify] logs: %s\n", absPath(v.logRoot))
		}
		return 0
	}

	if !v.cfg.verbose {
		v.printCompactFailure(*failed, findings)
	}

	fmt.Printf("[verify] FAIL\n")
	fmt.Printf("rerun to verify if the failing step is fixed with ./scripts/verify.sh %s\n", failed.Task.Step)
	if v.cfg.verbose {
		fmt.Printf("[verify] logs: %s\n", absPath(v.logRoot))
	}
	return 1
}

func (v *verifier) printCompactFailure(f taskResult, findings []report.Finding) {
	stepFindings := findingsForStep(findings, f.Task.Step)
	if len(stepFindings) == 0 {
		fmt.Printf("%s error %s\n", f.Task.Step, strings.TrimSpace(f.FatalErr.Error()))
		return
	}

	sortFindings(stepFindings)
	if len(stepFindings) > 20 {
		truncated := len(stepFindings) - 20
		stepFindings = stepFindings[:20]
		for _, fd := range stepFindings {
			fmt.Printf("%s\n", formatFinding(v.normalizeFindingPath(fd)))
		}
		fmt.Printf("... and %d more issues\n", truncated)
		return
	}
	for _, fd := range stepFindings {
		fmt.Printf("%s\n", formatFinding(v.normalizeFindingPath(fd)))
	}
}

func findingsForStep(findings []report.Finding, step string) []report.Finding {
	out := make([]report.Finding, 0)
	for _, f := range findings {
		if f.Step == step {
			out = append(out, f)
		}
	}
	return out
}

func sortFindings(findings []report.Finding) {
	sort.SliceStable(findings, func(i, j int) bool {
		a, b := findings[i], findings[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return cmpIntMissingLast(a.Line, b.Line)
		}
		if a.Column != b.Column {
			return cmpIntMissingLast(a.Column, b.Column)
		}
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		return a.Message < b.Message
	})
}

func cmpIntMissingLast(a, b int) bool {
	if a == 0 && b != 0 {
		return false
	}
	if a != 0 && b == 0 {
		return true
	}
	return a < b
}

func (v *verifier) normalizeFindingPath(f report.Finding) report.Finding {
	rootPrefix := v.cfg.rootDir + string(filepath.Separator)
	trimmed := strings.TrimPrefix(f.File, rootPrefix)
	if trimmed != f.File {
		f.File = trimmed
		return f
	}
	if f.File == "" {
		return f
	}
	if rel, err := filepath.Rel(v.cfg.rootDir, f.File); err == nil && !filepath.IsAbs(rel) {
		f.File = rel
	}
	return f
}

// formatFinding renders a single finding as file:line:col kind message.
func formatFinding(f report.Finding) string {
	loc := f.File
	if loc == "" || loc == "__unmapped__" {
		loc = "?"
	}
	if f.Line > 0 && f.Column > 0 {
		return fmt.Sprintf("%s:%d:%d %s %s", loc, f.Line, f.Column, f.Kind, f.Message)
	}
	if f.Line > 0 {
		return fmt.Sprintf("%s:%d %s %s", loc, f.Line, f.Kind, f.Message)
	}
	return fmt.Sprintf("%s %s %s", loc, f.Kind, f.Message)
}

func tailLines(s string, n int) string {
	if n <= 0 {
		return ""
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	lines := strings.Split(s, "\n")
	if len(lines) <= n {
		return strings.TrimSpace(s)
	}
	start := len(lines) - n
	if start < 0 {
		start = 0
	}
	return strings.TrimSpace(strings.Join(lines[start:], "\n"))
}
