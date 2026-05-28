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

// ComponentSnapshot captures the state of a single component for automation.
type ComponentSnapshot struct {
	Name    string
	Kind    string
	Focused bool
	Input   *InputSnapshot // nil if not an input component
	Signals []SignalSnapshot
	Text    string
}

// Snapshot returns a deep copy of the ComponentSnapshot.
func (s ComponentSnapshot) Snapshot() ComponentSnapshot {
	cp := s
	if s.Input != nil {
		in := *s.Input
		cp.Input = &in
	}
	cp.Signals = append([]SignalSnapshot(nil), s.Signals...)
	return cp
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

// Snapshot returns a deep copy of the RuntimeSnapshot for safe access.
func (s RuntimeSnapshot) Snapshot() RuntimeSnapshot {
	cp := s
	cp.Signals = append([]SignalSnapshot(nil), s.Signals...)
	cp.Inputs = append([]InputSnapshot(nil), s.Inputs...)
	cp.DrawOps.Ops = append([]string(nil), s.DrawOps.Ops...)
	cp.Texts.Lines = append([]string(nil), s.Texts.Lines...)
	cp.Diagnostics.Metrics.Frames = append([]FrameInfo(nil), s.Diagnostics.Metrics.Frames...)
	return cp
}

// Components returns component-level snapshots derived from this runtime snapshot.
// Each signal is wrapped as a component snapshot; each input is wrapped as a
// component snapshot of kind "Input".
func (s RuntimeSnapshot) Components() []ComponentSnapshot {
	var comps []ComponentSnapshot
	for _, sig := range s.Signals {
		comps = append(comps, ComponentSnapshot{
			Name:    sig.Name,
			Kind:    "Signal",
			Signals: []SignalSnapshot{sig},
		})
	}
	for _, inp := range s.Inputs {
		in := inp
		comps = append(comps, ComponentSnapshot{
			Name:  in.Text,
			Kind:  "Input",
			Input: &in,
		})
	}
	if s.Focus.Focused != "" && s.Focus.Focused != "<nil>" {
		comps = append(comps, ComponentSnapshot{
			Name:    "focus",
			Kind:    "Focus",
			Focused: true,
		})
	}
	return comps
}

// ComponentByName returns the first component snapshot matching the given name.
func (s RuntimeSnapshot) ComponentByName(name string) (ComponentSnapshot, bool) {
	for _, c := range s.Components() {
		if c.Name == name {
			return c, true
		}
	}
	return ComponentSnapshot{}, false
}

// ComponentSnapshotEqual compares two ComponentSnapshots field by field.
// Useful for deterministic test assertions on component-level state.
func ComponentSnapshotEqual(a, b ComponentSnapshot) bool {
	if a.Name != b.Name {
		return false
	}
	if a.Kind != b.Kind {
		return false
	}
	if a.Focused != b.Focused {
		return false
	}
	if a.Text != b.Text {
		return false
	}
	// Compare Input pointer.
	switch {
	case a.Input == nil && b.Input == nil:
		// ok
	case a.Input == nil || b.Input == nil:
		return false
	default:
		if a.Input.Text != b.Input.Text || a.Input.Cursor != b.Input.Cursor {
			return false
		}
	}
	// Compare signals.
	if len(a.Signals) != len(b.Signals) {
		return false
	}
	for i := range a.Signals {
		if a.Signals[i] != b.Signals[i] {
			return false
		}
	}
	return true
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
