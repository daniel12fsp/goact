package x11

import (
	"fmt"
	"image"
	"image/color"
	"testing"

	xrender "github.com/jezek/xgb/render"
	"github.com/jezek/xgb/xproto"
	display "toolkit/displayer"
)

type transparencyTestConn struct {
	*mockX11Conn
	visual               surfaceVisual
	prepareErr, shapeErr error
	bounds, input        []xproto.Rectangle
	released             int
	depth                byte
}

func (c *transparencyTestConn) prepareVisual(_ *xproto.ScreenInfo) (surfaceVisual, error) {
	return c.visual, c.prepareErr
}
func (c *transparencyTestConn) applyShape(_ xproto.Window, bounds, input []xproto.Rectangle) error {
	c.bounds, c.input = bounds, input
	return c.shapeErr
}
func (c *transparencyTestConn) releaseVisual(_ surfaceVisual) error { c.released++; return nil }
func (c *transparencyTestConn) CreateWindowChecked(depth byte, _ xproto.Window, _ xproto.Window, _, _ int16, _, _ uint16, _ uint16, _ uint16, _ xproto.Visualid, _ uint32, _ []uint32) error {
	c.depth = depth
	return c.createWindowErr
}

func TestTransparentSurfaceVisualAndCleanup(t *testing.T) {
	conn := &transparencyTestConn{mockX11Conn: newMockX11Conn(), visual: surfaceVisual{depth: 32, visual: 7, colormap: 9, alpha: true}}
	backend := &backend{conn: conn, screen: &xproto.ScreenInfo{Root: 1, RootDepth: 24, RootVisual: 2}}
	appearance, err := backend.createSurfaceWindow(10, display.BarOptions{Transparent: true}, 0, 0, 40, 30, 0, 0)
	if err != nil || conn.depth != 32 {
		t.Fatalf("visual depth=%d err=%v", conn.depth, err)
	}
	surface := &barSurface{appearance: appearance, screen: backend.screen}
	if surface.imageDepth() != 32 {
		t.Fatal("upload depth does not match ARGB visual")
	}
	surface.releaseAppearance()
	surface.releaseAppearance()
	if conn.released != 1 {
		t.Fatalf("visual released %d times", conn.released)
	}
}

func TestTransparentSurfaceShapeAndFallback(t *testing.T) {
	for _, alpha := range []bool{false, true} {
		conn := &transparencyTestConn{mockX11Conn: newMockX11Conn()}
		surface := &barSurface{window: 10, appearance: &transparentSurface{connection: conn, visual: surfaceVisual{alpha: alpha}}}
		img := image.NewRGBA(image.Rect(0, 0, 3, 1))
		img.SetRGBA(1, 0, color.RGBA{R: 32, A: 64})
		img.SetRGBA(2, 0, color.RGBA{R: 90, A: 255})
		got, err := surface.shapeImage(img)
		if err != nil || len(conn.input) != 1 || conn.input[0].X != 2 {
			t.Fatalf("input=%v err=%v", conn.input, err)
		}
		if alpha && got != img {
			t.Fatal("ARGB upload unexpectedly flattened")
		}
		if !alpha && got.RGBAAt(1, 0) != (color.RGBA{R: 127, A: 255}) {
			t.Fatalf("fallback alpha fringe = %v", got.RGBAAt(1, 0))
		}
	}
}

func TestTransparentSurfaceErrors(t *testing.T) {
	screen := &xproto.ScreenInfo{RootDepth: 24}
	if _, err := prepareTransparentSurface(newMockX11Conn(), screen, true); err == nil {
		t.Fatal("unsupported shape connection accepted")
	}
	failure := fmt.Errorf("injected failure")
	conn := &transparencyTestConn{mockX11Conn: newMockX11Conn(), prepareErr: failure}
	if _, err := prepareTransparentSurface(conn, screen, true); err == nil {
		t.Fatal("visual error ignored")
	}
	conn.prepareErr = nil
	conn.createWindowErr = failure
	backend := &backend{conn: conn, screen: screen}
	if _, err := backend.createSurfaceWindow(10, display.BarOptions{Transparent: true}, 0, 0, 20, 20, 0, 0); err == nil || conn.released != 1 {
		t.Fatal("failed window creation leaked visual")
	}
	conn.shapeErr = failure
	surface := &barSurface{appearance: &transparentSurface{connection: conn}}
	if _, err := surface.shapeImage(image.NewRGBA(image.Rect(0, 0, 2, 2))); err == nil {
		t.Fatal("shape error ignored")
	}
}

func TestSelectAlphaVisual(t *testing.T) {
	standard := xrender.Directformat{RedShift: 16, RedMask: 255, GreenShift: 8, GreenMask: 255, BlueMask: 255, AlphaShift: 24, AlphaMask: 255}
	formats := &xrender.QueryPictFormatsReply{
		Formats: []xrender.Pictforminfo{{Id: 5, Type: xrender.PictTypeDirect, Depth: 32, Direct: standard}},
		Screens: []xrender.Pictscreen{{Depths: []xrender.Pictdepth{{Depth: 24}, {Depth: 32, Visuals: []xrender.Pictvisual{{Visual: 8, Format: 5}}}}}},
	}
	if selectAlphaVisual(nil) != 0 || selectAlphaVisual(formats) != 8 {
		t.Fatal("ARGB visual selection failed")
	}
	formats.Formats = nil
	if selectAlphaVisual(formats) != 0 {
		t.Fatal("visual without alpha format accepted")
	}
}
