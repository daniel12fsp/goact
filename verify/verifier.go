package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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

	// Print lint findings as JSONL to stdout and coverage total.
	v.printLintJSONL(findings)
	v.printCoverageTotal()

	groups := report.GroupFindingsByFile(findings)
	summaryDir := filepath.Join(v.logRoot, "summary")
	if err := os.MkdirAll(summaryDir, 0o750); err != nil {
		fmt.Fprintf(os.Stderr, "[verify] warn: create summary dir: %v\n", err)
	}
	jsonPath := filepath.Join(summaryDir, "grouped-by-file.json")
	txtPath := filepath.Join(summaryDir, "grouped-by-file.txt")
	if b, err := report.GroupedByFileJSON(groups); err == nil {
		if err := os.WriteFile(jsonPath, b, 0o600); err != nil {
			fmt.Fprintf(os.Stderr, "[verify] warn: write summary json: %v\n", err)
		}
	} else {
		fmt.Fprintf(os.Stderr, "[verify] warn: build summary json: %v\n", err)
	}
	if err := os.WriteFile(txtPath, report.GroupedByFileText(groups), 0o600); err != nil {
		fmt.Fprintf(os.Stderr, "[verify] warn: write summary txt: %v\n", err)
	}

	if failed == nil {
		fmt.Printf("[verify] all checks passed\n")
		return 0
	}

	v.printFailure(*failed, findings, jsonPath, txtPath)
	return 1
}

// printLintJSONL writes each lint finding to stdout as a single JSON line.
func (v *verifier) printLintJSONL(findings []report.Finding) {
	for _, f := range findings {
		if f.Kind != "lint" {
			continue
		}
		line, err := json.Marshal(f)
		if err != nil {
			continue
		}
		fmt.Println(string(line))
	}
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

func (v *verifier) printFailure(f taskResult, findings []report.Finding, summaryJSON string, summaryText string) {
	fmt.Fprintf(os.Stderr, "[verify] FAILED: %s (%s)\n", f.Task.Name, formatDuration(f.Duration))
	if f.TimedOut {
		fmt.Fprintf(os.Stderr, "[verify] reason: timeout\n")
	}
	fmt.Fprintf(os.Stderr, "[verify] command file: %s\n", f.CmdPath)
	fmt.Fprintf(os.Stderr, "[verify] raw log: %s\n", f.RawLogPath)
	fmt.Fprintf(os.Stderr, "[verify] grouped summary: %s\n", summaryText)

	tail := tailLines(renderRawLog(f.Stdout, f.Stderr), v.cfg.tailLines)
	if tail != "" {
		fmt.Fprintf(os.Stderr, "\n[verify] log tail:\n%s\n", tail)
	}

	reruns := report.UniqueRerunCommands(findings)
	if len(reruns) > 0 {
		fmt.Fprintf(os.Stderr, "\n[verify] rerun targets:\n")
		for _, r := range reruns {
			fmt.Fprintf(os.Stderr, "  %s\n", r)
		}
	}

	if v.cfg.verbose {
		fmt.Fprintf(os.Stderr, "\n[verify] grouped summary (json): %s\n", summaryJSON)
	}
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
