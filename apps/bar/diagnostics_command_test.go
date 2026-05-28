package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	barapp "toolkit/apps/bar/app"
	"toolkit/core"
	hbar "toolkit/headless/bar"
	"toolkit/testkit"
)

// ---------------------------------------------------------------------------
// Bar diagnostics command tests
// ---------------------------------------------------------------------------

// TestBarDiagnosticsOutput verifies that the bar run loop emits valid JSON Lines
// diagnostics when diagnostics are enabled.
func TestBarDiagnosticsOutput(t *testing.T) {
	clk := testkit.NewClockAt(time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC))
	cpuSvc := hbar.NewFakeCPUService()
	volSvc := hbar.NewFakeVolumeService()
	clkSvc := hbar.NewFakeClockService(clk, time.Kitchen)
	rt := core.NewRuntime(clk, 0) // uncapped
	bar := barapp.NewBar(cpuSvc, volSvc, clkSvc, rt)

	// Capture diagnostics to a buffer instead of stdout.
	var buf bytes.Buffer
	diagWriter := core.NewDiagnosticsWriter(&buf)
	rt.MarkDirty()

	// Simulate one rendered frame (the bar's run-loop pattern).
	cpuSvc.SetCPU(42.0)
	volSvc.SetVolume(75.0)
	bar.Poll()

	if rt.BeginFrame() {
		_ = bar.Render()
		rt.EndFrame()

		cs := rt.Counters()
		diag := core.FrameDiagnostics{
			FrameIndex:         cs.TotalFrames + cs.IdleFrames - 1,
			TotalFrameDuration: time.Millisecond,
			Rendered:           true,
		}
		if err := diagWriter.WriteFrame(diag); err != nil {
			t.Fatalf("WriteFrame error: %v", err)
		}
	}

	// Verify valid JSON Lines output.
	line := strings.TrimSpace(buf.String())
	if line == "" {
		t.Fatal("expected non-empty diagnostics output")
	}
	var decoded map[string]any
	if err := json.Unmarshal([]byte(line), &decoded); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if decoded["rendered"].(bool) != true {
		t.Errorf("rendered: want true, got %v", decoded["rendered"])
	}
	if _, ok := decoded["frame_index"]; !ok {
		t.Error("missing frame_index")
	}
	if _, ok := decoded["total_frame_duration_ns"]; !ok {
		t.Error("missing total_frame_duration_ns")
	}
}

// TestBarDiagnosticsSkippedFrame verifies that idle/skipped frames produce
// diagnostics with rendered=false and a skipped_reason.
func TestBarDiagnosticsSkippedFrame(t *testing.T) {
	clk := testkit.NewClockAt(time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC))
	cpuSvc := hbar.NewFakeCPUService()
	volSvc := hbar.NewFakeVolumeService()
	clkSvc := hbar.NewFakeClockService(clk, time.Kitchen)
	rt := core.NewRuntime(clk, 0)
	_ = barapp.NewBar(cpuSvc, volSvc, clkSvc, rt)

	var buf bytes.Buffer
	diagWriter := core.NewDiagnosticsWriter(&buf)

	// Simulate an idle frame (BeginFrame returns false, count idle).
	rt.BeginFrame()
	cs := rt.Counters()
	diag := core.FrameDiagnostics{
		FrameIndex:    cs.TotalFrames + cs.IdleFrames - 1,
		Rendered:      false,
		SkippedReason: "clean",
	}
	if err := diagWriter.WriteFrame(diag); err != nil {
		t.Fatalf("WriteFrame error: %v", err)
	}

	line := strings.TrimSpace(buf.String())
	var decoded map[string]any
	if err := json.Unmarshal([]byte(line), &decoded); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if decoded["rendered"].(bool) != false {
		t.Errorf("rendered: want false, got %v", decoded["rendered"])
	}
	if decoded["skipped_reason"].(string) != "clean" {
		t.Errorf("skipped_reason: want 'clean', got %v", decoded["skipped_reason"])
	}
}

// TestBarDiagnosticsMultipleFrames verifies that multiple frames produce
// multiple valid JSON Lines.
func TestBarDiagnosticsMultipleFrames(t *testing.T) {
	clk := testkit.NewClockAt(time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC))
	cpuSvc := hbar.NewFakeCPUService()
	volSvc := hbar.NewFakeVolumeService()
	clkSvc := hbar.NewFakeClockService(clk, time.Kitchen)
	rt := core.NewRuntime(clk, 0)
	bar := barapp.NewBar(cpuSvc, volSvc, clkSvc, rt)

	var buf bytes.Buffer
	diagWriter := core.NewDiagnosticsWriter(&buf)

	// Frame 1: rendered.
	bar.Poll()
	if rt.BeginFrame() {
		_ = bar.Render()
		rt.EndFrame()
	}
	cs := rt.Counters()
	_ = diagWriter.WriteFrame(core.FrameDiagnostics{
		FrameIndex: cs.TotalFrames + cs.IdleFrames - 1,
		Rendered:   true,
	})

	// Frame 2: idle.
	rt.BeginFrame()
	cs = rt.Counters()
	_ = diagWriter.WriteFrame(core.FrameDiagnostics{
		FrameIndex:    cs.TotalFrames + cs.IdleFrames - 1,
		Rendered:      false,
		SkippedReason: "clean",
	})

	// Frame 3: rendered.
	cpuSvc.SetCPU(80.0)
	bar.Poll()
	if rt.BeginFrame() {
		_ = bar.Render()
		rt.EndFrame()
	}
	cs = rt.Counters()
	_ = diagWriter.WriteFrame(core.FrameDiagnostics{
		FrameIndex: cs.TotalFrames + cs.IdleFrames - 1,
		Rendered:   true,
	})

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 JSON lines, got %d", len(lines))
	}

	for i, line := range lines {
		var decoded map[string]any
		if err := json.Unmarshal([]byte(line), &decoded); err != nil {
			t.Fatalf("line %d: invalid JSON: %v", i, err)
		}
		if _, ok := decoded["frame_index"]; !ok {
			t.Errorf("line %d: missing frame_index", i)
		}
	}
}

// TestBarDiagnosticsConfigEnabled verifies that cfg.DiagnosticsEnabled is set
// when the --diagnostics CLI flag is parsed.
func TestBarDiagnosticsConfigEnabled(t *testing.T) {
	t.Parallel()

	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr("100%", core.AxisWidth),
		Height: core.ParseSizeExpr("32px", core.AxisHeight),
	}

	overrides := core.CLIOverrides{Diagnostics: true}
	cfg = cfg.ApplyCLIOverrides(overrides)

	if !cfg.DiagnosticsEnabled {
		t.Error("expected DiagnosticsEnabled=true after --diagnostics override")
	}
}
