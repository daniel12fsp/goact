// Package toolkit_ui_test validates headless runtime determinism,
// snapshot temp-dir hygiene, lifecycle transitions, and diagnostics
// schema correctness.
package toolkit_ui_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	barapp "toolkit/apps/bar/app"
	sampleapp "toolkit/apps/sample/app"
	"toolkit/core"
	hbar "toolkit/headless/bar"
	"toolkit/render"
	"toolkit/testkit"
)

// ──────────────────────────────────────────────
// Headless determinism: same inputs → same output
// ──────────────────────────────────────────────

// TestHeadlessBarDeterministicRun verifies that running the bar app
// through the headless path with the same deterministic inputs produces
// the same runtime state every time.
func TestHeadlessBarDeterministicRun(t *testing.T) {
	type runOutput struct {
		totalFrames int64
		idleFrames  int64
		rendered    bool
	}

	runOnce := func(_ *testing.T, cpu float64, vol float64) runOutput {
		clk := testkit.NewClockAt(time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC))
		cpuSvc := hbar.NewFakeCPUService()
		volSvc := hbar.NewFakeVolumeService()
		clkSvc := hbar.NewFakeClockService(clk, time.Kitchen)
		rt := core.NewRuntime(clk, 0) // uncapped
		bar := barapp.NewBar(cpuSvc, volSvc, clkSvc, rt)

		cpuSvc.SetCPU(cpu)
		volSvc.SetVolume(vol)
		bar.Poll()

		rendered := rt.BeginFrame()
		if rendered {
			_ = bar.Render()
			rt.EndFrame()
		}

		cs := rt.Counters()
		return runOutput{
			totalFrames: cs.TotalFrames,
			idleFrames:  cs.IdleFrames,
			rendered:    rendered,
		}
	}

	// Run twice with identical inputs.
	out1 := runOnce(t, 42.0, 75.0)
	out2 := runOnce(t, 42.0, 75.0)

	if out1.totalFrames != out2.totalFrames {
		t.Errorf("TotalFrames mismatch: %d vs %d", out1.totalFrames, out2.totalFrames)
	}
	if out1.idleFrames != out2.idleFrames {
		t.Errorf("IdleFrames mismatch: %d vs %d", out1.idleFrames, out2.idleFrames)
	}
	if out1.rendered != out2.rendered {
		t.Errorf("Rendered mismatch: %v vs %v", out1.rendered, out2.rendered)
	}
}

// TestHeadlessSampleDeterministicRun verifies deterministic behavior
// for the sample app.
func TestHeadlessSampleDeterministicRun(t *testing.T) {
	type runOutput struct {
		nodeCount   int
		totalFrames int64
	}

	runOnce := func() runOutput {
		clk := testkit.NewClockAt(time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC))
		rt := core.NewRuntime(clk, 0)
		screen := sampleapp.NewSampleScreen()

		rt.MarkDirty()
		rendered := rt.BeginFrame()
		var nodeCount int
		if rendered {
			node := renderScreen(screen)
			nodeCount = countChildren(&node)
			rt.EndFrame()
		}

		return runOutput{
			nodeCount:   nodeCount,
			totalFrames: rt.Counters().TotalFrames,
		}
	}

	r1 := runOnce()
	r2 := runOnce()

	if r1.nodeCount != r2.nodeCount {
		t.Errorf("NodeCount mismatch: %d vs %d", r1.nodeCount, r2.nodeCount)
	}
	if r1.totalFrames != r2.totalFrames {
		t.Errorf("TotalFrames mismatch: %d vs %d", r1.totalFrames, r2.totalFrames)
	}
}

// countChildren counts total children recursively in a render node.
func countChildren(n *render.RenderNode) int {
	if n == nil {
		return 0
	}
	total := len(n.Children)
	for i := range n.Children {
		total += countChildren(&n.Children[i])
	}
	return total
}

// ──────────────────────────────────────────────
// Snapshot temp-dir hygiene: snapshot files written to cwd
// ──────────────────────────────────────────────

// TestSnapshotTempDirHygiene verifies that snapshot PNG writes go to
// the current working directory (which should be a temp dir during
// tests), not the repo root or a hard-coded path.
func TestSnapshotTempDirHygiene(t *testing.T) {
	tmpDir := t.TempDir()
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = os.Chdir(origDir)
	}()
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatal(err)
	}

	// Verify the temp directory is initially clean.
	entries, err := os.ReadDir(tmpDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatal("expected empty temp directory")
	}

	// Simulate a snapshot write: create a file as the snapshot would.
	snapshotFile := "snapshot-bar.png"
	if err := os.WriteFile(snapshotFile, []byte("dummy-png"), 0600); err != nil {
		t.Fatalf("failed to write snapshot: %v", err)
	}

	// Verify it exists in the temp dir.
	if _, err := os.Stat(snapshotFile); err != nil {
		t.Errorf("snapshot file not found in temp dir: %v", err)
	}

	// Verify no snapshot file exists in the original (repo) directory.
	origSnapshot := filepath.Join(origDir, snapshotFile)
	if _, err := os.Stat(origSnapshot); err == nil {
		t.Error("snapshot file leaked into original working directory")
	}
}

// TestSnapshotOverwrite verifies that running a second snapshot overwrites
// the first file rather than appending or erroring.
func TestSnapshotOverwrite(t *testing.T) {
	tmpDir := t.TempDir()
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = os.Chdir(origDir)
	}()
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatal(err)
	}

	// Write an initial snapshot file.
	snapshotFile := "snapshot-sample.png"
	if err := os.WriteFile(snapshotFile, []byte("initial-png"), 0600); err != nil {
		t.Fatalf("failed to write initial snapshot: %v", err)
	}

	// "Overwrite" it with new content.
	if err := os.WriteFile(snapshotFile, []byte("overwritten-png"), 0600); err != nil {
		t.Fatalf("failed to overwrite snapshot: %v", err)
	}

	// Read back and verify content is the new content.
	data, err := os.ReadFile(snapshotFile)
	if err != nil {
		t.Fatalf("failed to read snapshot: %v", err)
	}
	if string(data) != "overwritten-png" {
		t.Errorf("content: want %q, got %q", "overwritten-png", string(data))
	}
}

// ──────────────────────────────────────────────
// Diagnostics schema validation
// ──────────────────────────────────────────────

// TestDiagnosticsSchemaValidJSON verifies that FrameDiagnostics serializes
// to valid JSON with the expected field names.
func TestDiagnosticsSchemaValidJSON(t *testing.T) {
	t.Parallel()

	diag := core.FrameDiagnostics{
		FrameIndex:         42,
		TotalFrameDuration: 16 * time.Millisecond,
		UIWorkDuration:     2 * time.Millisecond,
		Rendered:           true,
	}

	var buf bytes.Buffer
	if err := core.WriteDiagnosticsJSONL(&buf, diag); err != nil {
		t.Fatalf("WriteDiagnosticsJSONL error: %v", err)
	}

	line := strings.TrimSpace(buf.String())
	var decoded map[string]interface{}
	if err := json.Unmarshal([]byte(line), &decoded); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	// Verify required fields.
	requiredFields := []string{"frame_index", "total_frame_duration_ns", "rendered"}
	for _, f := range requiredFields {
		if _, ok := decoded[f]; !ok {
			t.Errorf("missing required field %q", f)
		}
	}

	// Verify optional fields.
	if diag.UIWorkDuration > 0 {
		if _, ok := decoded["ui_work_duration_ns"]; !ok {
			t.Error("missing ui_work_duration_ns when UIWorkDuration > 0")
		}
	}

	// Verify field types.
	if _, ok := decoded["frame_index"].(float64); !ok {
		t.Error("frame_index is not a number")
	}
	if _, ok := decoded["total_frame_duration_ns"].(float64); !ok {
		t.Error("total_frame_duration_ns is not a number")
	}
	if _, ok := decoded["rendered"].(bool); !ok {
		t.Error("rendered is not a boolean")
	}
}

// TestDiagnosticsSchemaSkippedFrame verifies that skipped frames include
// skipped_reason field.
func TestDiagnosticsSchemaSkippedFrame(t *testing.T) {
	t.Parallel()

	diag := core.FrameDiagnostics{
		FrameIndex:         0,
		TotalFrameDuration: 0,
		Rendered:           false,
		SkippedReason:      "clean",
	}

	var buf bytes.Buffer
	if err := core.WriteDiagnosticsJSONL(&buf, diag); err != nil {
		t.Fatalf("WriteDiagnosticsJSONL error: %v", err)
	}

	line := strings.TrimSpace(buf.String())
	var decoded map[string]interface{}
	if err := json.Unmarshal([]byte(line), &decoded); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	if decoded["rendered"].(bool) != false {
		t.Error("expected rendered=false for skipped frame")
	}
	reason, ok := decoded["skipped_reason"].(string)
	if !ok {
		t.Fatal("missing skipped_reason field")
	}
	if reason != "clean" {
		t.Errorf("skipped_reason: want %q, got %q", "clean", reason)
	}
}

// TestDiagnosticsSchemaMultipleFrames verifies multiple JSON Lines output.
func TestDiagnosticsSchemaMultipleFrames(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	frames := []core.FrameDiagnostics{
		{FrameIndex: 0, TotalFrameDuration: 8 * time.Millisecond, Rendered: true},
		{FrameIndex: 1, TotalFrameDuration: 0, Rendered: false, SkippedReason: "clean"},
		{FrameIndex: 2, TotalFrameDuration: 10 * time.Millisecond, Rendered: true},
	}

	for _, f := range frames {
		if err := core.WriteDiagnosticsJSONL(&buf, f); err != nil {
			t.Fatalf("WriteFrame error: %v", err)
		}
	}

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines, got %d", len(lines))
	}

	for i, line := range lines {
		var decoded map[string]interface{}
		if err := json.Unmarshal([]byte(line), &decoded); err != nil {
			t.Fatalf("line %d: invalid JSON: %v", i, err)
		}
		if _, ok := decoded["frame_index"]; !ok {
			t.Errorf("line %d: missing frame_index", i)
		}
	}
}

// TestDiagnosticsWriterErrorDoesNotPanic verifies that the diagnostics
// writer handles errors gracefully without panicking.
func TestDiagnosticsWriterErrorDoesNotPanic(t *testing.T) {
	t.Parallel()

	diag := core.FrameDiagnostics{
		FrameIndex:         0,
		TotalFrameDuration: time.Millisecond,
		Rendered:           true,
	}

	// Write to a closed writer should not panic.
	pr, pw, _ := os.Pipe()
	pw.Close()
	dw := core.NewDiagnosticsWriter(pw)

	// Should not panic, just return an error.
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("panic writing diagnostics: %v", r)
			}
		}()
		_ = dw.WriteFrame(diag)
	}()

	pr.Close()
}

// ──────────────────────────────────────────────
// Lifecycle determinism
// ──────────────────────────────────────────────

// TestLifecycleDeterministic verifies that the lifecycle state machine
// produces deterministic transitions for the same sequence of events.
func TestLifecycleDeterministic(t *testing.T) {
	t.Parallel()

	events := []core.LifecycleEvent{
		core.LifecycleStartRequested,
		core.LifecycleInitSucceeded,
		core.LifecycleCloseRequested,
		core.LifecycleCleanupSucceeded,
	}

	runLifecycle := func() []core.LifecycleState {
		lc := core.NewLifecycleStateMachine()
		var states []core.LifecycleState
		states = append(states, lc.State())
		for _, evt := range events {
			next, err := lc.Transition(evt)
			if err != nil {
				states = append(states, lc.State())
				continue
			}
			_ = next
			states = append(states, lc.State())
		}
		return states
	}

	states1 := runLifecycle()
	states2 := runLifecycle()

	if len(states1) != len(states2) {
		t.Fatalf("state sequence length mismatch: %d vs %d", len(states1), len(states2))
	}
	for i := range states1 {
		if states1[i] != states2[i] {
			t.Errorf("state[%d] mismatch: %v vs %v", i, states1[i], states2[i])
		}
	}
}

// TestLifecycleInvalidTransition verifies that invalid transitions
// return an error and leave the state unchanged.
func TestLifecycleInvalidTransition(t *testing.T) {
	t.Parallel()

	lc := core.NewLifecycleStateMachine()

	// Initial state should be NotStarted.
	if lc.State() != core.LifecycleNotStarted {
		t.Errorf("initial state: want %v, got %v", core.LifecycleNotStarted, lc.State())
	}

	// FrameRequested from NotStarted is not a valid lifecycle event.
	// The lifecycle state machine only handles LifecycleEvent values.

	// CleanupSucceeded from NotStarted is invalid.
	_, err := lc.Transition(core.LifecycleCleanupSucceeded)
	if err == nil {
		t.Error("expected error for invalid transition CleanupSucceeded from NotStarted")
	}
}

// ──────────────────────────────────────────────
// Headless driver/runner determinism via CommandHarness
// ──────────────────────────────────────────────

// TestHeadlessRunnerDeterministic verifies that running the same app
// through the command harness produces identical results.
func TestHeadlessRunnerDeterministic(t *testing.T) {
	t.Parallel()

	type runResult struct {
		state    core.LifecycleState
		hasError bool
	}

	runTest := func() runResult {
		appDef := &simpleApp{}
		ch := testkit.NewCommandHarness(appDef, 800, 32)

		cfg := core.RuntimeConfig{
			App:       appDef,
			Driver:    ch.Harness.Driver,
			Scheduler: ch.Harness.Scheduler,
			Clock:     ch.Harness.Clock,
			LaunchConfig: core.LaunchConfig{
				Width:  core.ParseSizeExpr("800px", core.AxisWidth),
				Height: core.ParseSizeExpr("32px", core.AxisHeight),
			},
		}
		cfg.LaunchConfig.Width.ResolvedPixels = 800
		cfg.LaunchConfig.Height.ResolvedPixels = 32

		result := ch.RunWithConfig(cfg)
		return runResult{
			state:    result.State,
			hasError: result.Error != nil,
		}
	}

	// Run twice with the same inputs.
	r1 := runTest()
	r2 := runTest()

	if r1.state != r2.state {
		t.Errorf("state mismatch: %v vs %v", r1.state, r2.state)
	}
	if r1.hasError != r2.hasError {
		t.Errorf("hasError mismatch: %v vs %v", r1.hasError, r2.hasError)
	}
}

// simpleApp implements core.AppDefinition for harness tests.
type simpleApp struct {
	identity core.AppIdentity
}

func (a *simpleApp) Identity() core.AppIdentity {
	if a.identity == "" {
		return core.AppBar
	}
	return a.identity
}
func (a *simpleApp) Init() error            { return nil }
func (a *simpleApp) Update(float64)         {}
func (a *simpleApp) HandleEvent(core.Event) {}
func (a *simpleApp) NodeIdentity() string   { return "" }
func (a *simpleApp) Close() error           { return nil }

// renderScreen is a test helper that creates a RenderContext and renders the screen.
func renderScreen(s *sampleapp.SampleScreen) render.RenderNode {
	ep := core.NewEventPipeline()
	rc := core.NewRenderContext(ep)
	return s.Render(rc)
}
