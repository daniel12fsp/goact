// Package x11 geometry provides screen-aware window positioning
// for X11 applications.
//
// Bar windows are placed at the bottom-left corner of the primary
// screen. Sample windows are centred on the primary screen.
//
// These functions are pure computations with no X11 dependency,
// enabling deterministic testing in any environment.
package x11

// ScreenGeometry describes the usable area of the primary X11 screen
// in physical pixels.
type ScreenGeometry struct {
	Width  int
	Height int
}

// WindowPosition describes where to place a window on screen.
type WindowPosition struct {
	X int
	Y int
}

// WindowPlacement specifies how a window should be positioned.
type WindowPlacement int

const (
	// PlaceBarBottomLeft places the window at the bottom-left of the screen.
	PlaceBarBottomLeft WindowPlacement = iota
	// PlaceSampleCentered places the window centred on screen.
	PlaceSampleCentered
)

// ComputePosition computes the on-screen (X, Y) position for a window
// of the given dimensions and placement strategy.
//
// screenW and screenH are the usable area of the primary screen.
// winW and winH are the window dimensions.
//
// BarBottomLeft: window sits at (0, screenH - winH).
// SampleCentered: window sits at ((screenW - winW) / 2, (screenH - winH) / 2).
//
// When the window is larger than the screen area, the position clamps
// to (0, 0) to keep the origin visible.
func ComputePosition(screenW, screenH, winW, winH int, placement WindowPlacement) WindowPosition {
	switch placement {
	case PlaceBarBottomLeft:
		x := 0
		y := screenH - winH
		if y < 0 {
			y = 0
		}
		return WindowPosition{X: x, Y: y}

	case PlaceSampleCentered:
		x := (screenW - winW) / 2
		y := (screenH - winH) / 2
		if x < 0 {
			x = 0
		}
		if y < 0 {
			y = 0
		}
		return WindowPosition{X: x, Y: y}

	default:
		return WindowPosition{X: 0, Y: 0}
	}
}

// DefaultScreenSize returns a sensible fallback screen geometry when
// the real X11 display geometry is unavailable or during testing.
//
// Returns 1920x1080, a common Full HD resolution.
func DefaultScreenSize() ScreenGeometry {
	return ScreenGeometry{Width: 1920, Height: 1080}
}
