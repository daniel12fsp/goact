package framework

import "toolkit/core"

// LaunchOpts configures framework.Launch. Zero values trigger sensible defaults:
// dimensions from app.DefaultSize(), mode "x11", 60 FPS.
type LaunchOpts struct {
	// Width overrides the app's default width expression (e.g. "640px", "100%").
	Width string

	// Height overrides the app's default height expression (e.g. "480px", "32px").
	Height string

	// FPS is the target frames per second. 0 means default (60).
	FPS int

	// Mode selects the runtime execution mode: "x11" or "headless".
	// Empty defaults to "x11".
	Mode string

	// Snapshot names the output PNG file for single-frame capture.
	// When empty, no snapshot is taken and the render loop starts.
	Snapshot string

	// Diagnostics enables per-frame JSON Lines diagnostics on stdout.
	Diagnostics bool

	// ImageProviders supplies pixel image sources for rasterisation.
	// When nil, image nodes are rendered as placeholders.
	ImageProviders map[string]core.PixelImageProvider
}
