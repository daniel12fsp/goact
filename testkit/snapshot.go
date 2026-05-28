package testkit

import (
	"fmt"
	"time"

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

// BuildComponentSnapshot creates a ComponentSnapshot with the given name and kind.
func BuildComponentSnapshot(name, kind string) core.ComponentSnapshot {
	return core.ComponentSnapshot{Name: name, Kind: kind}
}

// ComponentSnapshotFromSignal builds a ComponentSnapshot wrapping a single signal.
func ComponentSnapshotFromSignal(sig core.SignalSnapshot) core.ComponentSnapshot {
	return core.ComponentSnapshot{
		Name:    sig.Name,
		Kind:    "Signal",
		Signals: []core.SignalSnapshot{sig},
	}
}

// ComponentSnapshotFromInput builds a ComponentSnapshot wrapping an input state.
func ComponentSnapshotFromInput(text string, cursor int) core.ComponentSnapshot {
	in := &core.InputSnapshot{Text: text, Cursor: cursor}
	return core.ComponentSnapshot{
		Name:  text,
		Kind:  "Input",
		Input: in,
	}
}

// BuildImageSnapshot creates a populated Image snapshot from width, height,
// and RGBA pixel data. The pixel data is deep-copied.
func BuildImageSnapshot(width, height int, pixels []byte) core.RuntimeSnapshot {
	return core.NewSnapshotBuilder(time.Time{}).
		WithImage(width, height, pixels).
		Build()
}

// AssertImagePixel asserts that a specific (x,y) coordinate in a snapshot's
// image data matches the expected RGBA values. Returns an error on mismatch
// or if the snapshot has no image data.
func AssertImagePixel(snap core.RuntimeSnapshot, x, y, r, g, b, a int) error {
	if !snap.HasImage() {
		return fmt.Errorf("snapshot has no image data")
	}
	w, h, pixels := snap.Image()
	if x < 0 || x >= w || y < 0 || y >= h {
		return fmt.Errorf("pixel (%d,%d) out of bounds for %dx%d image", x, y, w, h)
	}
	idx := (y*w + x) * 4
	gotR, gotG, gotB, gotA := int(pixels[idx+0]), int(pixels[idx+1]), int(pixels[idx+2]), int(pixels[idx+3])
	if gotR != r || gotG != g || gotB != b || gotA != a {
		return fmt.Errorf("pixel (%d,%d) = [%d,%d,%d,%d], want [%d,%d,%d,%d]",
			x, y, gotR, gotG, gotB, gotA, r, g, b, a)
	}
	return nil
}
