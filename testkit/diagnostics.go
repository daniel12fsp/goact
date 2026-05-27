package testkit

import (
	"fmt"
	"strings"
	"toolkit/core"
)

// Diagnostics captures runtime diagnostics for test assertions.
type Diagnostics struct {
	rt *core.Runtime
}

// NewDiagnostics wraps a Runtime for diagnostics inspection.
func NewDiagnostics(rt *core.Runtime) *Diagnostics {
	return &Diagnostics{rt: rt}
}

// Snapshot returns a DiagnosticsSnapshot from the wrapped runtime.
func (d *Diagnostics) Snapshot() core.DiagnosticsSnapshot {
	return BuildDiagnosticsSnapshot(d.rt)
}

// Format returns a human-readable string of diagnostics.
func (d *Diagnostics) Format() string {
	snap := d.Snapshot()
	var b strings.Builder
	b.WriteString(fmt.Sprintf("Frames: %d total, %d idle, %d dropped\n",
		snap.TotalFrames, snap.IdleFrames, snap.DroppedFrames))
	b.WriteString(fmt.Sprintf("Budget: %s\n", snap.FrameBudget))
	return b.String()
}

// FormatMetrics returns a human-readable metrics string.
func FormatMetrics(m core.Metrics) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("Frames: %d\n", len(m.Frames)))
	b.WriteString(fmt.Sprintf("Min: %s, Max: %s, Avg: %s\n",
		m.MinFrameTime, m.MaxFrameTime, m.AvgFrameTime))
	b.WriteString(fmt.Sprintf("Dropped: %d\n", m.DroppedFrames))
	return b.String()
}

// AssertFrameCount asserts the total frame count.
func AssertFrameCount(rt *core.Runtime, want int64) error {
	got := rt.Counters().TotalFrames
	if got != want {
		return fmt.Errorf("frame count: want %d, got %d", want, got)
	}
	return nil
}

// AssertIdleCount asserts the idle frame count.
func AssertIdleCount(rt *core.Runtime, want int64) error {
	got := rt.Counters().IdleFrames
	if got != want {
		return fmt.Errorf("idle frame count: want %d, got %d", want, got)
	}
	return nil
}
