//go:build nox11

package x11

import (
	"toolkit/ferror"
	"toolkit/font"
	"toolkit/layout"
	"toolkit/styles"

	adapter "toolkit/adapter/headless"
)

// ErrX11Unavailable is returned by all stub renderer methods to indicate
// that the X11 renderer backend is not available in this build.
var ErrX11Unavailable = ferror.Sentinel("x11", "NewRenderer", "no_X11_build")

// Rasterizer is a stub that implements the rendering primitives required
// by the toolkit but returns ErrX11Unavailable for any operation that
// would touch a display or GPU.
type Rasterizer struct {
	registry     *styles.Registry
	fontProvider font.Provider
}

// NewRasterizer creates a new stub X11 rasterizer.
// Dependencies are accepted for API compatibility but are not used.
func NewRasterizer(registry *styles.Registry, fontProvider font.Provider) *Rasterizer {
	return &Rasterizer{
		registry:     registry,
		fontProvider: fontProvider,
	}
}

// Rasterize returns ErrX11Unavailable. A real X11 rasterizer would
// process the draw ops and composite the frame into an X11 window.
func (r *Rasterizer) Rasterize(_ *adapter.PixelBuffer, _ []layout.DrawOp) error {
	return ErrX11Unavailable
}
