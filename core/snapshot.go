package core

import (
	"fmt"
	"strings"
	"time"
)

// FocusSnapshot captures the current focus state.
type FocusSnapshot struct {
	Focused string // identifier or empty string
}

// SignalSnapshot captures a signal's name and current value.
type SignalSnapshot struct {
	Name  string
	Value string
}

// InputSnapshot captures an input's text and cursor position.
type InputSnapshot struct {
	Text   string
	Cursor int
}

// TextSnapshot captures all visible text in a frame.
type TextSnapshot struct {
	Lines []string
}

// String returns the concatenated text lines.
func (t TextSnapshot) String() string { return strings.Join(t.Lines, "\n") }

// DrawOpSnapshot captures draw operations for a frame.
type DrawOpSnapshot struct {
	Ops []string // human-readable draw op descriptions
}

// DiagnosticsSnapshot captures frame timing and count data.
type DiagnosticsSnapshot struct {
	TotalFrames   int64
	IdleFrames    int64
	DroppedFrames int64
	FrameBudget   time.Duration
	Metrics       Metrics
}

// RuntimeSnapshot is a complete snapshot of runtime state for test assertions.
type RuntimeSnapshot struct {
	Time        time.Time
	Focus       FocusSnapshot
	Signals     []SignalSnapshot
	Inputs      []InputSnapshot
	Texts       TextSnapshot
	DrawOps     DrawOpSnapshot
	Diagnostics DiagnosticsSnapshot
}

// SnapshotBuilder incrementally populates a RuntimeSnapshot.
type SnapshotBuilder struct {
	snap RuntimeSnapshot
}

// NewSnapshotBuilder creates a new builder with the given time.
func NewSnapshotBuilder(now time.Time) *SnapshotBuilder {
	return &SnapshotBuilder{
		snap: RuntimeSnapshot{Time: now},
	}
}

// WithFocus sets the focus snapshot.
func (b *SnapshotBuilder) WithFocus(focused Target) *SnapshotBuilder {
	id := "<nil>"
	if focused != nil {
		id = fmt.Sprintf("%T", focused)
	}
	b.snap.Focus = FocusSnapshot{Focused: id}
	return b
}

// WithSignals adds signal snapshots.
func (b *SnapshotBuilder) WithSignals(signals ...SignalSnapshot) *SnapshotBuilder {
	b.snap.Signals = append(b.snap.Signals, signals...)
	return b
}

// WithInputs adds input snapshots.
func (b *SnapshotBuilder) WithInputs(inputs ...InputSnapshot) *SnapshotBuilder {
	b.snap.Inputs = append(b.snap.Inputs, inputs...)
	return b
}

// WithTexts sets the text snapshot.
func (b *SnapshotBuilder) WithTexts(lines []string) *SnapshotBuilder {
	b.snap.Texts = TextSnapshot{Lines: lines}
	return b
}

// WithDrawOps sets the draw ops snapshot.
func (b *SnapshotBuilder) WithDrawOps(ops []string) *SnapshotBuilder {
	b.snap.DrawOps = DrawOpSnapshot{Ops: ops}
	return b
}

// WithDiagnostics sets the diagnostics snapshot from a Runtime.
func (b *SnapshotBuilder) WithDiagnostics(rt *Runtime) *SnapshotBuilder {
	cs := rt.Counters()
	b.snap.Diagnostics = DiagnosticsSnapshot{
		TotalFrames:   cs.TotalFrames,
		IdleFrames:    cs.IdleFrames,
		DroppedFrames: cs.DroppedFrames,
		FrameBudget:   FrameBudget,
	}
	return b
}

// WithMetrics sets the metrics in diagnostics.
func (b *SnapshotBuilder) WithMetrics(m Metrics) *SnapshotBuilder {
	b.snap.Diagnostics.Metrics = m
	return b
}

// Build finalises and returns the snapshot.
func (b *SnapshotBuilder) Build() RuntimeSnapshot { return b.snap }

// SnapshotEqual compares two RuntimeSnapshots field by field.
// Useful for deterministic test assertions.
func SnapshotEqual(a, b RuntimeSnapshot) bool {
	if a.Time != b.Time {
		return false
	}
	if a.Focus != b.Focus {
		return false
	}
	if a.Texts.String() != b.Texts.String() {
		return false
	}
	if len(a.Signals) != len(b.Signals) {
		return false
	}
	for i := range a.Signals {
		if a.Signals[i] != b.Signals[i] {
			return false
		}
	}
	if len(a.Inputs) != len(b.Inputs) {
		return false
	}
	for i := range a.Inputs {
		if a.Inputs[i] != b.Inputs[i] {
			return false
		}
	}
	if len(a.DrawOps.Ops) != len(b.DrawOps.Ops) {
		return false
	}
	for i := range a.DrawOps.Ops {
		if a.DrawOps.Ops[i] != b.DrawOps.Ops[i] {
			return false
		}
	}
	if a.Diagnostics.TotalFrames != b.Diagnostics.TotalFrames ||
		a.Diagnostics.IdleFrames != b.Diagnostics.IdleFrames ||
		a.Diagnostics.DroppedFrames != b.Diagnostics.DroppedFrames ||
		a.Diagnostics.FrameBudget != b.Diagnostics.FrameBudget {
		return false
	}
	// Deep compare Metrics (contains a slice, cannot use ==).
	am := a.Diagnostics.Metrics
	bm := b.Diagnostics.Metrics
	if len(am.Frames) != len(bm.Frames) {
		return false
	}
	for i := range am.Frames {
		if am.Frames[i] != bm.Frames[i] {
			return false
		}
	}
	return am.MinFrameTime == bm.MinFrameTime &&
		am.MaxFrameTime == bm.MaxFrameTime &&
		am.AvgFrameTime == bm.AvgFrameTime &&
		am.DroppedFrames == bm.DroppedFrames
}
