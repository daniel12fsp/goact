package core

import (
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
	Texts       TextSnapshot
	DrawOps     DrawOpSnapshot
	Diagnostics DiagnosticsSnapshot
	components  []ComponentSnapshot
	// ImageWidth, ImageHeight, ImagePixels carry the pixel data of the
	// most recently presented frame when a RasterTarget is wired in.
	ImageWidth  int
	ImageHeight int
	ImagePixels []byte
}

// HasImage returns true when the snapshot carries presented pixel data
// (i.e. a RasterTarget was wired into the frame loop and captured pixels
// after Present).
func (s RuntimeSnapshot) HasImage() bool {
	return s.ImageWidth > 0 && s.ImageHeight > 0 && len(s.ImagePixels) > 0
}

// Image returns the pixel data of the presented frame as width, height,
// and RGBA pixel slice. Returns zero values when HasImage() is false.
func (s RuntimeSnapshot) Image() (width, height int, pixels []byte) {
	if !s.HasImage() {
		return 0, 0, nil
	}
	return s.ImageWidth, s.ImageHeight, s.ImagePixels
}

// Snapshot returns a deep copy of the RuntimeSnapshot for safe access.
func (s RuntimeSnapshot) Snapshot() RuntimeSnapshot {
	cp := s
	cp.DrawOps.Ops = append([]string(nil), s.DrawOps.Ops...)
	cp.Texts.Lines = append([]string(nil), s.Texts.Lines...)
	cp.Diagnostics.Metrics.Frames = append([]FrameInfo(nil), s.Diagnostics.Metrics.Frames...)
	cp.ImagePixels = append([]byte(nil), s.ImagePixels...)
	cp.components = make([]ComponentSnapshot, len(s.components))
	for i, c := range s.components {
		cp.components[i] = c.Snapshot()
	}
	return cp
}

// Components returns component-level snapshots derived from this runtime snapshot.
func (s RuntimeSnapshot) Components() []ComponentSnapshot {
	cp := make([]ComponentSnapshot, len(s.components))
	for i, c := range s.components {
		cp[i] = c.Snapshot()
	}
	return cp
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
	if focused != nil {
		b.snap.components = append(b.snap.components, ComponentSnapshot{
			Name:    "focus",
			Kind:    "Focus",
			Focused: true,
		})
	}
	return b
}

// WithSignals adds signal snapshots as component snapshots.
func (b *SnapshotBuilder) WithSignals(signals ...SignalSnapshot) *SnapshotBuilder {
	for _, sig := range signals {
		b.snap.components = append(b.snap.components, ComponentSnapshot{
			Name:    sig.Name,
			Kind:    "Signal",
			Signals: []SignalSnapshot{sig},
		})
	}
	return b
}

// WithInputs adds input snapshots as component snapshots.
func (b *SnapshotBuilder) WithInputs(inputs ...InputSnapshot) *SnapshotBuilder {
	for _, inp := range inputs {
		in := inp
		b.snap.components = append(b.snap.components, ComponentSnapshot{
			Name:  in.Text,
			Kind:  "Input",
			Input: &in,
		})
	}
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
	// Also capture last presented image data if available.
	w, h, pixels := rt.LastImage()
	if w > 0 && h > 0 && len(pixels) > 0 {
		b.snap.ImageWidth = w
		b.snap.ImageHeight = h
		b.snap.ImagePixels = append([]byte(nil), pixels...)
	}
	return b
}

// WithMetrics sets the metrics in diagnostics.
func (b *SnapshotBuilder) WithMetrics(m Metrics) *SnapshotBuilder {
	b.snap.Diagnostics.Metrics = m
	return b
}

// WithImage sets the presented pixel data directly on the snapshot.
// Useful for tests that build snapshots without a live RasterTarget.
func (b *SnapshotBuilder) WithImage(width, height int, pixels []byte) *SnapshotBuilder {
	b.snap.ImageWidth = width
	b.snap.ImageHeight = height
	b.snap.ImagePixels = append([]byte(nil), pixels...)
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
	if a.Texts.String() != b.Texts.String() {
		return false
	}
	if len(a.DrawOps.Ops) != len(b.DrawOps.Ops) {
		return false
	}
	for i := range a.DrawOps.Ops {
		if a.DrawOps.Ops[i] != b.DrawOps.Ops[i] {
			return false
		}
	}
	if !diagSnapshotsEqual(a.Diagnostics, b.Diagnostics) {
		return false
	}
	if !metricsEqual(a.Diagnostics.Metrics, b.Diagnostics.Metrics) {
		return false
	}
	if !componentsEqual(a.Components(), b.Components()) {
		return false
	}
	return true
}

func diagSnapshotsEqual(a, b DiagnosticsSnapshot) bool {
	return a.TotalFrames == b.TotalFrames &&
		a.IdleFrames == b.IdleFrames &&
		a.DroppedFrames == b.DroppedFrames &&
		a.FrameBudget == b.FrameBudget
}

func metricsEqual(am, bm Metrics) bool {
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

func componentsEqual(aComps, bComps []ComponentSnapshot) bool {
	aMap := make(map[string]ComponentSnapshot)
	for _, c := range aComps {
		aMap[c.Name] = c
	}
	bMap := make(map[string]ComponentSnapshot)
	for _, c := range bComps {
		bMap[c.Name] = c
	}
	if len(aMap) != len(bMap) {
		return false
	}
	for name, ac := range aMap {
		bc, ok := bMap[name]
		if !ok {
			return false
		}
		if !ComponentSnapshotEqual(ac, bc) {
			return false
		}
	}
	return true
}
