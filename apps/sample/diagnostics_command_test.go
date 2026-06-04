package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	sampleapp "toolkit/apps/sample/app"
	"toolkit/core"
	"toolkit/testkit"
)

// ---------------------------------------------------------------------------
// Sample diagnostics command tests
// ---------------------------------------------------------------------------

// TestSampleDiagnosticsOutput verifies that the sample run loop emits valid
// JSON Lines diagnostics when diagnostics are enabled.
func TestSampleDiagnosticsOutput(t *testing.T) {
	clk := testkit.NewClockAt(time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC))
	rt := core.NewRuntime(clk, 0) // uncapped
	screen := sampleapp.NewSampleScreen()

	var buf bytes.Buffer
	diagWriter := core.NewDiagnosticsWriter(&buf)
	rt.MarkDirty()

	// Simulate one rendered frame (the sample's run-loop pattern).
	if rt.BeginFrame() {
		_ = renderScreen(screen)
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

// TestSampleDiagnosticsSkippedFrame verifies that idle frames produce
// diagnostics with rendered=false and a skipped_reason.
func TestSampleDiagnosticsSkippedFrame(t *testing.T) {
	clk := testkit.NewClockAt(time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC))
	rt := core.NewRuntime(clk, 0)
	_ = sampleapp.NewSampleScreen()

	var buf bytes.Buffer
	diagWriter := core.NewDiagnosticsWriter(&buf)

	// Simulate an idle frame.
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

// TestSampleDiagnosticsMultipleFrames verifies multiple JSON Lines.
func TestSampleDiagnosticsMultipleFrames(t *testing.T) {
	clk := testkit.NewClockAt(time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC))
	rt := core.NewRuntime(clk, 0)
	screen := sampleapp.NewSampleScreen()

	var buf bytes.Buffer
	diagWriter := core.NewDiagnosticsWriter(&buf)

	// Frame 1: rendered.
	rt.MarkDirty()
	if rt.BeginFrame() {
		_ = renderScreen(screen)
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
	rt.MarkDirty()
	if rt.BeginFrame() {
		_ = renderScreen(screen)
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

// TestSampleDiagnosticsConfigEnabled verifies that cfg.DiagnosticsEnabled is set
// when the --diagnostics CLI flag is parsed.
func TestSampleDiagnosticsConfigEnabled(t *testing.T) {
	t.Parallel()

	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr("640px", core.AxisWidth),
		Height: core.ParseSizeExpr("480px", core.AxisHeight),
	}

	overrides := core.CLIOverrides{Diagnostics: true}
	cfg = cfg.ApplyCLIOverrides(overrides)

	if !cfg.DiagnosticsEnabled {
		t.Error("expected DiagnosticsEnabled=true after --diagnostics override")
	}
}
