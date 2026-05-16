package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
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
	// Print discovered modules at start.
	mods := discoverModules(v.cfg.rootDir)
	modNames := make([]string, 0, len(mods))
	for _, m := range mods {
		modNames = append(modNames, m.Rel)
	}
	fmt.Printf("[verify] modules: %s\n", strings.Join(modNames, ", "))

	phases, err := buildPhases(v.cfg, v.onlySteps)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[verify] error: %v\n", err)
		return 1
	}

	findings, failed := v.runner.runPhases(ctx, phases)

	v.printCoverageTotal()

	if failed == nil {
		fmt.Printf("[verify] all checks passed\n")
		return 0
	}

	v.printFailure(*failed, findings)
	return 1
}

// printCoverageTotal reads the coverage gate task output and prints the total line.
// Falls back to running go tool cover -func on the profile if the raw log doesn't exist.
func (v *verifier) printCoverageTotal() {
	rawPath := filepath.Join(v.logRoot, "raw", "coverage_root.log")
	// #nosec G304 -- rawPath is constructed from v.logRoot (config-controlled), not user input
	data, err := os.ReadFile(rawPath)
	if err != nil {
		// Coverage gate may have been skipped; extract total from profile directly.
		v.printCoverageTotalFromProfile()
		return
	}
	text := string(data)
	lines := strings.Split(text, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "total:") {
			// Extract percentage from "total:\t(statements)\tXX.X%"
			fields := strings.Fields(trimmed)
			if len(fields) >= 3 {
				pct := fields[len(fields)-1]
				fmt.Printf("[verify] coverage: %s\n", pct)
			} else {
				fmt.Printf("[verify] coverage: %s\n", trimmed)
			}
			return
		}
	}
}

func (v *verifier) printCoverageTotalFromProfile() {
	if v.cfg.coverageProfile == "" {
		return
	}
	// #nosec G204 -- binary and args are from config, not user input
	cmd := exec.Command("go", "tool", "cover", "-func="+v.cfg.coverageProfile)
	out, err := cmd.Output()
	if err != nil {
		return
	}
	lines := strings.Split(string(out), "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "total:") {
			fields := strings.Fields(trimmed)
			if len(fields) >= 3 {
				pct := fields[len(fields)-1]
				fmt.Printf("[verify] coverage: %s\n", pct)
			} else {
				fmt.Printf("[verify] coverage: %s\n", trimmed)
			}
			return
		}
	}
}

func (v *verifier) printFailure(f taskResult, findings []report.Finding) {
	fmt.Fprintf(os.Stderr, "[verify] FAILED: %s (%s)\n", f.Task.Name, formatDuration(f.Duration))
	if f.TimedOut {
		fmt.Fprintf(os.Stderr, "[verify] reason: timeout\n")
	}
	// Inline command — no file path.
	fmt.Fprintf(os.Stderr, "[verify] command:\n%s\n", renderCmdFile(f.Task))
	v.printFindings(findings)
	v.printLogTail(f)
	v.printReruns(findings, f.Task.Step)
}

func (v *verifier) printFindings(findings []report.Finding) {
	if len(findings) == 0 {
		return
	}
	rootPrefix := v.cfg.rootDir + string(filepath.Separator)
	sort.SliceStable(findings, func(i, j int) bool {
		if findings[i].File != findings[j].File {
			return findings[i].File < findings[j].File
		}
		if findings[i].Line != findings[j].Line {
			return findings[i].Line < findings[j].Line
		}
		return findings[i].Column < findings[j].Column
	})
	fmt.Fprintf(os.Stderr, "[verify] issues (%d):\n", len(findings))
	for _, fd := range findings {
		f := fd
		f.File = strings.TrimPrefix(f.File, rootPrefix)
		if f.File == fd.File {
			if rel, err := filepath.Rel(v.cfg.rootDir, f.File); err == nil && !filepath.IsAbs(rel) {
				f.File = rel
			}
		}
		fmt.Fprintf(os.Stderr, "  %s\n", formatFinding(f))
	}
}

func (v *verifier) printLogTail(f taskResult) {
	tail := tailLines(renderRawLog(f.Stdout, f.Stderr), v.cfg.tailLines)
	if tail != "" {
		fmt.Fprintf(os.Stderr, "\n[verify] log tail:\n%s\n", tail)
	}
}

func (v *verifier) printReruns(findings []report.Finding, step string) {
	reruns := report.UniqueRerunCommands(findings)
	if len(reruns) > 0 {
		fmt.Fprintf(os.Stderr, "\n[verify] rerun:\n")
		for _, r := range reruns {
			fmt.Fprintf(os.Stderr, "  %s\n", r)
		}
	}
	// Step name for targeted rerun.
	fmt.Fprintf(os.Stderr, "\n[verify] rerun step: %s\n", step)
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
