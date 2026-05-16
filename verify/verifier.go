package main

import (
	"context"
	"fmt"
	"os"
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
		return 2
	}

	findings, failed := v.runner.runPhases(ctx, phases)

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

func (v *verifier) printFailure(f taskResult, findings []report.Finding, summaryJSON string, summaryText string) {
	fmt.Fprintf(os.Stderr, "[verify] FAILED: %s\n", f.Task.Name)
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
