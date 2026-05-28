package testkit

import (
	"fmt"
	"toolkit/render"
)

// Renderer records frames for deterministic testing.
//
// This replaces the deprecated renderer/fake package.
type Renderer struct {
	frames       []render.Frame
	lastRenderID string // app identity from last RecordRenderFrame
}

// NewRenderer creates a Renderer with no recorded frames.
func NewRenderer() *Renderer {
	return &Renderer{}
}

// RecordFrame appends a render frame to the internal store.
func (r *Renderer) RecordFrame(frame render.Frame) {
	r.frames = append(r.frames, frame)
}

// RecordRenderFrame converts a render.RenderFrame to a render.Frame
// and appends it to the internal store. The app identity is stored
// so LastRenderFrame can reconstruct a meaningful RenderFrame.
func (r *Renderer) RecordRenderFrame(rf render.RenderFrame) {
	r.frames = append(r.frames, render.FrameFromRenderFrame(rf))
	r.lastRenderID = rf.AppIdentity
}

// Frames returns all recorded frames.
func (r *Renderer) Frames() []render.Frame { return r.frames }

// LastFrame returns the most recent frame, or zero value if none recorded.
func (r *Renderer) LastFrame() render.Frame {
	if len(r.frames) == 0 {
		return render.Frame{}
	}
	return r.frames[len(r.frames)-1]
}

// FrameCount returns the number of recorded frames.
func (r *Renderer) FrameCount() int { return len(r.frames) }

// Reset clears all recorded frames.
func (r *Renderer) Reset() {
	r.frames = nil
	r.lastRenderID = ""
}

// LastRenderFrame returns the most recent frame as a RenderFrame.
// Uses the app identity recorded during RecordRenderFrame. Returns
// zero value if none recorded.
func (r *Renderer) LastRenderFrame() render.RenderFrame {
	if len(r.frames) == 0 {
		return render.RenderFrame{}
	}
	f := r.frames[len(r.frames)-1]
	return render.RenderFrameFromFrame(f, r.lastRenderID, render.Size{})
}

// FrameDrawOps returns the draw ops from a specific frame as strings.
// Returns nil if the frame index is out of range.
func (r *Renderer) FrameDrawOps(frameIdx int) []string {
	if frameIdx < 0 || frameIdx >= len(r.frames) {
		return nil
	}
	f := r.frames[frameIdx]
	ops := make([]string, len(f.DrawOps))
	for i, op := range f.DrawOps {
		ops[i] = fmt.Sprintf("DrawOp{Kind:%d,Z:%d}", op.Kind, op.Z)
	}
	return ops
}

// AllDrawOps returns all draw ops across all frames as strings.
func (r *Renderer) AllDrawOps() []string {
	var all []string
	for _, f := range r.frames {
		for _, op := range f.DrawOps {
			all = append(all, fmt.Sprintf("DrawOp{Kind:%d,Z:%d}", op.Kind, op.Z))
		}
	}
	return all
}

// compile-time check that Renderer satisfies expected behavior.
var _ interface{ RecordFrame(render.Frame) } = (*Renderer)(nil)
