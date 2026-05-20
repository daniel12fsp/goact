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

	Duration time.Duration
	TimedOut bool
}

type runner struct {
	cfg     config
	logRoot string
}

func newRunner(cfg config, logRoot string) *runner {
	return &runner{cfg: cfg, logRoot: logRoot}
}

type phaseState struct {
	phase  phase
	done   chan struct{} // closed when phase completes
	failed *taskResult   // set before done is closed
}

type phaseOutcome struct {
	name     string
	findings []report.Finding
	failed   *taskResult
}

func (r *runner) runPhases(ctx context.Context, phases []phase) (allFindings []report.Finding, failed *taskResult) {
	phaseCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	states := buildPhaseStates(phases)
	if f := validateDependencies(states); f != nil {
		return nil, f
	}

	var wg sync.WaitGroup
	resultsCh := make(chan phaseOutcome, len(phases))

	for _, st := range states {
		wg.Add(1)
		go r.launchPhase(&wg, phaseCtx, st, states, resultsCh)
	}

	go func() {
		wg.Wait()
		close(resultsCh)
	}()

	for outcome := range resultsCh {
		allFindings = append(allFindings, outcome.findings...)
		if outcome.failed != nil && failed == nil {
			failed = outcome.failed
			cancel()
		}
	}

	return allFindings, failed
}

func buildPhaseStates(phases []phase) map[string]*phaseState {
	states := make(map[string]*phaseState, len(phases))
	for i := range phases {
		states[phases[i].Name] = &phaseState{
			phase: phases[i],
			done:  make(chan struct{}),
		}
	}
	return states
}

func validateDependencies(states map[string]*phaseState) *taskResult {
	for name, st := range states {
		for _, dep := range st.phase.DependsOn {
			if _, ok := states[dep]; !ok {
				return &taskResult{
					FatalErr: fmt.Errorf("verify/runner: phase %s depends on unknown phase %s", name, dep),
				}
			}
		}
	}
	return nil
}

func (r *runner) launchPhase(wg *sync.WaitGroup, phaseCtx context.Context, st *phaseState, states map[string]*phaseState, resultsCh chan<- phaseOutcome) {
	defer wg.Done()

	for _, depName := range st.phase.DependsOn {
		dep := states[depName]
		select {
		case <-phaseCtx.Done():
			return
		case <-dep.done:
		}
		if dep.failed != nil {
			return
		}
	}

	findings, f := r.runPhase(phaseCtx, st.phase)

	st.failed = f
	close(st.done)

	select {
	case resultsCh <- phaseOutcome{name: st.phase.Name, findings: findings, failed: f}:
	case <-phaseCtx.Done():
	}
}

func phaseJobs(configJobs int, parallel bool) int {
	if !parallel {
		return 1
	}
	return configJobs
}

func (r *runner) debugPrintPhase(ph phase) {
}

func (r *runner) runPhase(ctx context.Context, ph phase) ([]report.Finding, *taskResult) {
	r.debugPrintPhase(ph)
	phaseCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	jobs := phaseJobs(r.cfg.jobs, ph.Parallel)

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
		}
	}

	if failed != nil {
		return findings, failed
	}
	return findings, nil
}

func (r *runner) runTask(ctx context.Context, t task) (res taskResult) {
	res = taskResult{Task: t}
	start := time.Now()
	defer func() {
		res.Duration = time.Since(start)
	}()

	if err := r.prepareTask(&res, t); err != nil {
		res.FatalErr = err
		return res
	}

	r.printStepRun(t, res.RawLogPath)

	// Reset per-task timeout right before the command runs so earlier prep work
	// doesn't eat into the timeout budget.
	taskCtx, cancel := r.taskContext(ctx, t)
	defer cancel()

	execErr := executeTaskCmd(taskCtx, &res, t)

	res.TimedOut = res.TimedOut || isTimeout(taskCtx, execErr, res.Stdout, res.Stderr)
	if res.FatalErr != nil {
		r.printStepFail(t, res.RawLogPath)
		return res
	}

	if err := r.finalizeTask(&res, t, execErr); err != nil {
		res.FatalErr = err
		r.printStepFail(t, res.RawLogPath)
		return res
	}

	r.printStepPass(t, res)
	return res
}

func (r *runner) taskContext(ctx context.Context, t task) (context.Context, context.CancelFunc) {
	if t.SkipTaskTimeout {
		return ctx, func() {}
	}
	if r.cfg.taskTimeout <= 0 {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, r.cfg.taskTimeout)
}

func (r *runner) prepareTask(res *taskResult, t task) error {
	cmdPath, rawPath, parsedPath, err := r.taskPaths(t.Step)
	if err != nil {
		return err
	}
	res.CmdPath, res.RawLogPath, res.ParsedPath = cmdPath, rawPath, parsedPath
	return writeTaskArtifactsPre(*res, t)
}

func (r *runner) finalizeTask(res *taskResult, t task, execErr error) error {
	if execErr != nil {
		reason := "command failed"
		if res.TimedOut {
			reason = "timeout"
		}
		err := fmt.Errorf("verify/%s: %s (exit %d): %w", t.Step, reason, res.ExitCode, execErr)
		if werr := writeParsedJSON(res.ParsedPath, res.Parsed); werr != nil {
			fmt.Fprintf(os.Stderr, "[verify] warn: write parsed json: %v\n", werr)
		}
		return err
	}

	if err := parseAndPersist(res, r.cfg, t); err != nil {
		return err
	}

	if t.FailOnFindings && len(res.Parsed.Findings) > 0 {
		return fmt.Errorf("verify/%s: findings present", t.Step)
	}
	return nil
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

	// Apply stdout filter (e.g., lint: strip Report key, emit JSONL) before writing raw log.
	logStdout := stdout
	if t.StdoutFilter != nil {
		logStdout = t.StdoutFilter(stdout)
	}

	if err := os.WriteFile(res.RawLogPath, []byte(renderRawLog(logStdout, stderr)), 0o600); err != nil {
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

func isTimeout(ctx context.Context, execErr error, stdout, stderr []byte) bool {
	if execErr == nil {
		return false
	}
	if errors.Is(execErr, context.DeadlineExceeded) {
		return true
	}
	// go test -timeout uses its own timer; detect common output.
	out := strings.ToLower(string(stdout)) + "\n" + strings.ToLower(string(stderr))
	if strings.Contains(out, "panic: test timed out after") {
		return true
	}
	// golangci-lint emits "timeout exceeded".
	if strings.Contains(out, "timeout exceeded") {
		return true
	}
	// Prefer context error when available.
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return true
	}
	return false
}

// fmtDuration formats a duration cleanly, stripping Go's trailing zero units.
// "1m0s" → "1m", "1h0m0s" → "1h", "1h30m0s" → "1h30m".
func fmtDuration(d time.Duration) string {
	if d <= 0 {
		return "0s"
	}
	d = d.Round(time.Second)

	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60

	var b strings.Builder
	if hours > 0 {
		fmt.Fprintf(&b, "%dh", hours)
	}
	if minutes > 0 {
		fmt.Fprintf(&b, "%dm", minutes)
	}
	if seconds > 0 || b.Len() == 0 {
		fmt.Fprintf(&b, "%ds", seconds)
	}
	return b.String()
}

func (r *runner) printStepRun(t task, rawLogPath string) {
	if r.cfg.verbose {
		fmt.Printf("[verify] RUN %s\n", absPath(rawLogPath))
		return
	}
	fmt.Printf("[verify] RUN %s\n", t.Step)
}

func (r *runner) printStepPass(t task, res taskResult) {
	if r.cfg.verbose {
		fmt.Printf("[verify] PASS %s\n", absPath(res.RawLogPath))
		return
	}
	if t.Step == "coverage_root" {
		if pct, ok := res.Parsed.Meta["total"].(float64); ok {
			fmt.Printf("[verify] PASS %s %.1f%%\n", t.Step, pct)
			return
		}
	}
	fmt.Printf("[verify] PASS %s\n", t.Step)
}

func (r *runner) printStepFail(t task, rawLogPath string) {
	if r.cfg.verbose {
		fmt.Printf("[verify] FAIL %s\n", absPath(rawLogPath))
		return
	}
	fmt.Printf("[verify] FAIL %s\n", t.Step)
}

func absPath(path string) string {
	if path == "" {
		return ""
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	return abs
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
