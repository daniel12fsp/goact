package core

// WindowPosition describes where to place a window on a monitor.
type WindowPosition struct {
	X int
	Y int
}

// ComputeWindowPosition computes the window origin inside a monitor-sized area.
// The returned position is relative to the monitor origin; callers that track a
// monitor offset should add it after this calculation.
func ComputeWindowPosition(monitorW, monitorH, winW, winH int, placement WindowPlacement) WindowPosition {
	const bottomRightMargin = 8
	const bottomRightBarGap = 44 // bar height (36px) + margin (8px)

	switch placement {
	case PlaceBarBottomLeft:
		x := 0
		y := monitorH - winH
		if y < 0 {
			y = 0
		}
		return WindowPosition{X: x, Y: y}

	case PlaceFloatingBottomRight:
		x := monitorW - winW - bottomRightMargin
		y := monitorH - winH - bottomRightBarGap
		if x < 0 {
			x = 0
		}
		if y < 0 {
			y = 0
		}
		return WindowPosition{X: x, Y: y}

	default: // PlaceCentered, PlaceFloatingCentered, and unknown values.
		x := (monitorW - winW) / 2
		y := (monitorH - winH) / 2
		if x < 0 {
			x = 0
		}
		if y < 0 {
			y = 0
		}
		return WindowPosition{X: x, Y: y}
	}
}
