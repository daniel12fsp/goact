package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"ui_toolkit_root/verify/parsers"
	"ui_toolkit_root/verify/report"
)

type phase struct {
	Name     string
	Tasks    []task
	Parallel bool
}

type taskResult struct {
	Task task

	Stdout []byte
	Stderr []byte

	ExitCode int
	ExecErr  error

	Parsed   report.ParsedResult
	ParseErr error
	FatalErr error // already wrapped; authoritative failure reason

	CmdPath    string
	RawLogPath string
	ParsedPath string
}

type runner struct {
	cfg     config
	logRoot string
}

func newRunner(cfg config, logRoot string) *runner {
	return &runner{cfg: cfg, logRoot: logRoot}
}

func (r *runner) runPhases(ctx context.Context, phases []phase) (allFindings []report.Finding, failed *taskResult) {
	for _, ph := range phases {
		phaseFindings, phaseFailed := r.runPhase(ctx, ph)
		allFindings = append(allFindings, phaseFindings...)
		if phaseFailed != nil {
			return allFindings, phaseFailed
		}
	}
	return allFindings, nil
}

func (r *runner) runPhase(ctx context.Context, ph phase) ([]report.Finding, *taskResult) {
	phaseCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	jobs := r.cfg.jobs
	if !ph.Parallel {
		jobs = 1
	}

	sem := make(chan struct{}, jobs)
	results := make(chan taskResult, len(ph.Tasks))
	var wg sync.WaitGroup

	for _, t := range ph.Tasks {
		if !t.Enabled {
			continue
		}
		wg.Add(1)
		sem <- struct{}{}
		go func(t task) {
			defer wg.Done()
			defer func() { <-sem }()
			results <- r.runTask(phaseCtx, t)
		}(t)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	var findings []report.Finding
	var failed *taskResult
	for res := range results {
		findings = append(findings, res.Parsed.Findings...)
		if res.FatalErr != nil && failed == nil {
			failed = &res
			cancel()
			continue
		}
		if res.FatalErr == nil {
			fmt.Printf("[verify] %s: OK\n", res.Task.Name)
		}
	}

	if failed != nil {
		return findings, failed
	}
	return findings, nil
}

func (r *runner) runTask(ctx context.Context, t task) taskResult {
	res := taskResult{Task: t}

	cmdPath, rawPath, parsedPath, err := r.taskPaths(t.Step)
	if err != nil {
		res.FatalErr = err
		return res
	}
	res.CmdPath, res.RawLogPath, res.ParsedPath = cmdPath, rawPath, parsedPath

	if res.FatalErr = writeTaskArtifactsPre(res, t); res.FatalErr != nil {
		return res
	}

	execErr := executeTaskCmd(ctx, &res, t)
	if res.FatalErr != nil {
		return res
	}

	if execErr != nil {
		res.FatalErr = fmt.Errorf("verify/%s: command failed (exit %d): %w", t.Step, res.ExitCode, execErr)
		if werr := writeParsedJSON(res.ParsedPath, res.Parsed); werr != nil {
			fmt.Fprintf(os.Stderr, "[verify] warn: write parsed json: %v\n", werr)
		}
		return res
	}

	if res.FatalErr = parseAndPersist(&res, r.cfg, t); res.FatalErr != nil {
		return res
	}

	if t.FailOnFindings && len(res.Parsed.Findings) > 0 {
		res.FatalErr = fmt.Errorf("verify/%s: findings present", t.Step)
		return res
	}

	return res
}

func writeTaskArtifactsPre(res taskResult, t task) error {
	if err := os.WriteFile(res.CmdPath, []byte(renderCmdFile(t)+"\n"), 0o600); err != nil {
		return fmt.Errorf("verify/%s: write cmd file: %w", t.Step, err)
	}
	return nil
}

func executeTaskCmd(ctx context.Context, res *taskResult, t task) error {
	stdout, stderr, exitCode, execErr := runCommand(ctx, t.Dir, t.Env, t.Command)
	res.Stdout, res.Stderr, res.ExitCode, res.ExecErr = stdout, stderr, exitCode, execErr

	if err := os.WriteFile(res.RawLogPath, []byte(renderRawLog(stdout, stderr)), 0o600); err != nil {
		res.FatalErr = fmt.Errorf("verify/%s: write raw log: %w", t.Step, err)
		return execErr
	}
	return execErr
}

func parseAndPersist(res *taskResult, cfg config, t task) error {
	parsed, parseErr := parseTask(t, res.Stdout, res.Stderr)
	res.Parsed, res.ParseErr = parsed, parseErr

	if parseErr != nil {
		res.Parsed.Findings = append(res.Parsed.Findings, report.Finding{Step: t.Step, Kind: "parser", File: "__unmapped__", Message: parseErr.Error()})
		if cfg.strictParser {
			err := fmt.Errorf("verify/%s: parser %s: %w", t.Step, t.Parser.Name(), parseErr)
			if werr := writeParsedJSON(res.ParsedPath, res.Parsed); werr != nil {
				fmt.Fprintf(os.Stderr, "[verify] warn: write parsed json: %v\n", werr)
			}
			return err
		}
	}

	if err := writeParsedJSON(res.ParsedPath, res.Parsed); err != nil {
		return fmt.Errorf("verify/%s: write parsed json: %w", t.Step, err)
	}
	return nil
}

func (r *runner) taskPaths(step string) (cmdPath, rawPath, parsedPath string, err error) {
	cmdDir := filepath.Join(r.logRoot, "commands")
	rawDir := filepath.Join(r.logRoot, "raw")
	parsedDir := filepath.Join(r.logRoot, "parsed")

	if err := os.MkdirAll(cmdDir, 0o750); err != nil {
		return "", "", "", fmt.Errorf("verify/runner: mkdir commands: %w", err)
	}
	if err := os.MkdirAll(rawDir, 0o750); err != nil {
		return "", "", "", fmt.Errorf("verify/runner: mkdir raw: %w", err)
	}
	if err := os.MkdirAll(parsedDir, 0o750); err != nil {
		return "", "", "", fmt.Errorf("verify/runner: mkdir parsed: %w", err)
	}

	return filepath.Join(cmdDir, step+".cmd"), filepath.Join(rawDir, step+".log"), filepath.Join(parsedDir, step+".json"), nil
}

func parseTask(t task, stdout, stderr []byte) (report.ParsedResult, error) {
	if t.Parser == nil {
		return report.ParsedResult{}, nil
	}
	parsed, err := t.Parser.Parse(parsers.TaskInfo{Step: t.Step, Dir: t.Dir}, stdout, stderr)
	for _, rc := range parsed.RerunCommands {
		rc = strings.TrimSpace(rc)
		if rc == "" {
			continue
		}
		parsed.Findings = append(parsed.Findings, report.Finding{Step: t.Step, Kind: "rerun", File: "__unmapped__", Message: "rerun", Rerun: rc})
	}
	return parsed, err
}

func renderCmdFile(t task) string {
	var b strings.Builder
	fmt.Fprintf(&b, "cd %s\n", t.Dir)
	fmt.Fprintf(&b, "%s\n", shellJoin(t.Command))
	return b.String()
}

func renderRawLog(stdout, stderr []byte) string {
	var b strings.Builder
	if len(stdout) > 0 {
		b.WriteString("[stdout]\n")
		b.Write(stdout)
		if stdout[len(stdout)-1] != '\n' {
			b.WriteString("\n")
		}
	}
	if len(stderr) > 0 {
		b.WriteString("[stderr]\n")
		b.Write(stderr)
		if stderr[len(stderr)-1] != '\n' {
			b.WriteString("\n")
		}
	}
	return b.String()
}

func writeParsedJSON(path string, parsed report.ParsedResult) error {
	b, err := json.MarshalIndent(parsed, "", "  ")
	if err != nil {
		return fmt.Errorf("verify/runner: marshal parsed json: %w", err)
	}
	b = append(b, '\n')
	return os.WriteFile(path, b, 0o600)
}

func shellJoin(argv []string) string {
	out := make([]string, 0, len(argv))
	for _, a := range argv {
		if a == "" {
			out = append(out, "''")
			continue
		}
		if strings.IndexFunc(a, func(r rune) bool {
			switch r {
			case ' ', '\t', '\n', '\r', '\v', '\f', '\\', '\'', '"', '$', '`':
				return true
			default:
				return false
			}
		}) >= 0 {
			out = append(out, "'"+strings.ReplaceAll(a, "'", "'\\''")+"'")
			continue
		}
		out = append(out, a)
	}
	return strings.Join(out, " ")
}

func terminateProcessGroup(pid int, grace time.Duration) error {
	pgid, err := syscall.Getpgid(pid)
	if err != nil {
		return err
	}

	if err := syscall.Kill(-pgid, syscall.SIGTERM); err != nil {
		return err
	}

	deadline := time.Now().Add(grace)
	for time.Now().Before(deadline) {
		if err := syscall.Kill(-pgid, 0); err != nil {
			return nil
		}
		time.Sleep(25 * time.Millisecond)
	}
	return syscall.Kill(-pgid, syscall.SIGKILL)
}

func exitCodeFromErr(err error) int {
	if err == nil {
		return 0
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode()
	}
	return 1
}
