// Package render provides frame and render pipeline contracts.
package render

// Size represents logical rendering dimensions.
// Width and Height must be positive for a valid rendering target.
type Size struct {
	Width  int
	Height int
}

// Valid reports whether the size has positive dimensions.
func (s Size) Valid() bool {
	return s.Width > 0 && s.Height > 0
}

// RenderFrame is the full render pipeline output for one frame.
// It carries app identity, logical size, ordered draw operations,
// and a dirty flag used by the frame loop to determine whether
// presentation is required.
//
// This is the platform-neutral contract consumed by both headless
// and X11 renderers.
type RenderFrame struct {
	AppIdentity string // identifies the producing app ("bar", "sample", etc.)
	LogicalSize Size   // render output dimensions
	DrawOps     []DrawOp
	Dirty       bool // true when app/runtime state requires presentation
}

// Valid reports whether the render frame has a valid positive size.
// A frame presented to a renderer must have a valid logical size.
func (rf RenderFrame) Valid() bool {
	return rf.LogicalSize.Valid()
}

// FrameFromRenderFrame converts a RenderFrame to the simpler Frame
// used for timing-aware operations. The Delta field is left at zero
// and should be set by the caller.
func FrameFromRenderFrame(rf RenderFrame) Frame {
	return Frame{
		DrawOps: rf.DrawOps,
	}
}

// RenderFrameFromFrame promotes a Frame to a RenderFrame with the
// given identity and size. Dirty defaults to true.
func RenderFrameFromFrame(f Frame, identity string, size Size) RenderFrame {
	return RenderFrame{
		AppIdentity: identity,
		LogicalSize: size,
		DrawOps:     f.DrawOps,
		Dirty:       true,
	}
}

// IsBlankFrame returns true when the RenderFrame has no draw operations.
// An intentionally blank frame is valid; a frame that should have content
// but has zero draw ops may indicate an error.
func (rf RenderFrame) IsBlankFrame() bool {
	return len(rf.DrawOps) == 0
}
