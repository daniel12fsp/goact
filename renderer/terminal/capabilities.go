// Package terminal renders into a terminal cell grid.
//
// The terminal renderer uses capability profiles from adapter/terminal
// to configure rendering width, color depth, and input handling.
package terminal

import (
	"toolkit/adapter/terminal"
)

// RenderInfo describes the rendering configuration derived from a terminal
// capability profile.
type RenderInfo struct {
	// CellWidth is the number of visible columns for layout.
	CellWidth int
	// CellHeight is the number of visible rows for layout.
	CellHeight int
	// ColorDepth is the max color depth the renderer should output.
	ColorDepth terminal.ColorDepth
	// MouseEnabled indicates whether mouse event rendering is active.
	MouseEnabled bool
}

// FromProfile converts a terminal capability profile into renderer
// configuration. This is the boundary between adapter capability
// descriptions and renderer behavior.
func FromProfile(p terminal.Profile) RenderInfo {
	return RenderInfo{
		CellWidth:    p.Grid.Cols,
		CellHeight:   p.Grid.Rows,
		ColorDepth:   p.Color,
		MouseEnabled: p.Input.Mouse,
	}
}
