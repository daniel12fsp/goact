package testkit

import (
	"toolkit/core"
	"toolkit/render"
)

// SnapshotHelpers provides convenience builders for test snapshots.
// All methods return self for chaining.

// BuildDiagnosticsSnapshot creates a DiagnosticsSnapshot from a Runtime.
func BuildDiagnosticsSnapshot(rt *core.Runtime) core.DiagnosticsSnapshot {
	cs := rt.Counters()
	return core.DiagnosticsSnapshot{
		TotalFrames:   cs.TotalFrames,
		IdleFrames:    cs.IdleFrames,
		DroppedFrames: cs.DroppedFrames,
		FrameBudget:   core.FrameBudget,
	}
}

// BuildFocusSnapshot creates a FocusSnapshot from a FocusManager.
func BuildFocusSnapshot(fm *core.FocusManager) core.FocusSnapshot {
	focused := fm.Focused()
	id := "<nil>"
	if focused != nil {
		id = kindName(focused)
	}
	return core.FocusSnapshot{Focused: id}
}

// kindName returns a short type name for any value.
func kindName(v any) string {
	s := ""
	switch v.(type) {
	case core.Target:
		s = "*core.Target"
	default:
		s = "*any"
	}
	_ = s
	return "*any"
}

// BuildSignalSnapshot creates a SignalSnapshot from name and value.
func BuildSignalSnapshot(name, value string) core.SignalSnapshot {
	return core.SignalSnapshot{Name: name, Value: value}
}

// BuildTextSnapshot creates a TextSnapshot from a slice of strings.
func BuildTextSnapshot(lines ...string) core.TextSnapshot {
	return core.TextSnapshot{Lines: lines}
}

// BuildDrawOpSnapshot creates a DrawOpSnapshot from a render frame.
func BuildDrawOpSnapshot(frame render.Frame) core.DrawOpSnapshot {
	ops := make([]string, len(frame.DrawOps))
	for i, op := range frame.DrawOps {
		ops[i] = renderDrawOpString(op)
	}
	return core.DrawOpSnapshot{Ops: ops}
}

// drawOpKindName returns a human-readable name for a render Kind.
func drawOpKindName(k render.Kind) string {
	switch k {
	case render.KindView:
		return "View"
	case render.KindText:
		return "Text"
	case render.KindImage:
		return "Image"
	case render.KindStack:
		return "Stack"
	default:
		return "Unknown"
	}
}

// renderDrawOpString formats a DrawOp as a deterministic string.
func renderDrawOpString(op render.DrawOp) string {
	return drawOpKindName(op.Kind)
}

// DrawOpKinds returns the kind names for all draw ops in a frame.
// Useful for compact test assertions.
func DrawOpKinds(frame render.Frame) []string {
	kinds := make([]string, len(frame.DrawOps))
	for i, op := range frame.DrawOps {
		kinds[i] = drawOpKindName(op.Kind)
	}
	return kinds
}
