package x11

import "github.com/jezek/xgb/xproto"

type surfaceVisual struct {
	depth    byte
	visual   xproto.Visualid
	colormap xproto.Colormap
	alpha    bool
}

type transparencyConnection interface {
	prepareVisual(*xproto.ScreenInfo) (surfaceVisual, error)
	applyShape(xproto.Window, []xproto.Rectangle, []xproto.Rectangle) error
	releaseVisual(surfaceVisual) error
}
