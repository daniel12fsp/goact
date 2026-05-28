//go:build !nox11

// Package x11 — real X11 app-tree raster path.
//
// Rasterizer processes layout.DrawOp slices and draws them into
// an X11 window using xgb/xproto primitives. This is the real
// raster path that replaces the placeholder-only renderer.
//
// Supported ops:
//   - DrawOpRect:  filled rectangles via PolyFillRectangle
//   - DrawOpBorder: border strips via PolyFillRectangle
//   - DrawOpClip / DrawOpClipPop: rectangle clip tracking
//
// Text and image ops are no-ops in this minimal pass. The clip
// stack is local to each Rasterize call.

package x11

import (
	"fmt"
	"image"
	"math"

	xgb "github.com/BurntSushi/xgb"
	"github.com/BurntSushi/xgb/xproto"

	"toolkit/layout"
	"toolkit/styles"
)

// Rasterizer draws layout.DrawOp slices into an X11 window using
// xgb/xproto primitives. A styles.Registry is optional for resolving
// style IDs to concrete colours.
type Rasterizer struct {
	conn     *xgb.Conn
	window   xproto.Window
	width    int
	height   int
	registry *styles.Registry
}

// NewRasterizer creates an X11 Rasterizer that draws into the given
// window. The connection and window must already be initialised by
// the X11 driver. If registry is nil, style IDs are not resolved.
func NewRasterizer(conn *xgb.Conn, window xproto.Window, width, height int, registry *styles.Registry) *Rasterizer {
	return &Rasterizer{
		conn:     conn,
		window:   window,
		width:    width,
		height:   height,
		registry: registry,
	}
}

// Rasterize renders ops into the X11 window using the given graphics
// context. If gc is 0, a temporary GC is created for the call and
// freed before return.
func (r *Rasterizer) Rasterize(ops []layout.DrawOp, gc xproto.Gcontext) error {
	if r.conn == nil {
		return fmt.Errorf("x11: rasterizer: nil connection")
	}
	if len(ops) == 0 {
		return nil
	}

	paintGC := gc
	if paintGC == 0 {
		newGC, err := xproto.NewGcontextId(r.conn)
		if err != nil {
			return fmt.Errorf("x11: rasterizer: NewGcontextId: %w", err)
		}
		err = xproto.CreateGCChecked(r.conn, newGC, xproto.Drawable(r.window), 0, nil).Check()
		if err != nil {
			return fmt.Errorf("x11: rasterizer: CreateGC: %w", err)
		}
		paintGC = newGC
		defer xproto.FreeGC(r.conn, paintGC)
	}

	clipStack := newRasterClipStack(r.width, r.height)

	for i := range ops {
		op := &ops[i]
		switch op.Kind {
		case layout.DrawOpRect:
			if err := r.rasterizeRect(op, paintGC, clipStack); err != nil {
				return err
			}
		case layout.DrawOpBorder:
			if err := r.rasterizeBorder(op, paintGC, clipStack); err != nil {
				return err
			}
		case layout.DrawOpText:
			// No-op: minimal pass.
		case layout.DrawOpImage:
			// No-op: minimal pass.
		case layout.DrawOpClip:
			clipStack.push(rectFromLayoutOp(op))
		case layout.DrawOpClipPop:
			clipStack.pop()
		}
	}

	return nil
}

// rasterizeRect fills a rectangle with the resolved style colour.
func (r *Rasterizer) rasterizeRect(op *layout.DrawOp, gc xproto.Gcontext, cs *rasterClipStack) error {
	pixel, err := r.resolvePixelColor(op.Style)
	if err != nil {
		return nil
	}

	rr := rectFromLayoutOp(op)
	cr := cs.current()
	rr = rr.Intersect(cr)
	if rr.Dx() <= 0 || rr.Dy() <= 0 {
		return nil
	}

	xproto.ChangeGC(r.conn, gc, xproto.GcForeground, []uint32{pixel})
	return xproto.PolyFillRectangleChecked(r.conn, xproto.Drawable(r.window), gc, []xproto.Rectangle{
		{X: int16(rr.Min.X), Y: int16(rr.Min.Y), Width: uint16(rr.Dx()), Height: uint16(rr.Dy())},
	}).Check()
}

// rasterizeBorder fills a border strip rectangle.
func (r *Rasterizer) rasterizeBorder(op *layout.DrawOp, gc xproto.Gcontext, cs *rasterClipStack) error {
	pixel, err := r.resolvePixelColor(op.Style)
	if err != nil {
		pixel = 0x808080 // default medium gray
	}

	rr := rectFromLayoutOp(op)
	cr := cs.current()
	rr = rr.Intersect(cr)
	if rr.Dx() <= 0 || rr.Dy() <= 0 {
		return nil
	}

	xproto.ChangeGC(r.conn, gc, xproto.GcForeground, []uint32{pixel})
	return xproto.PolyFillRectangleChecked(r.conn, xproto.Drawable(r.window), gc, []xproto.Rectangle{
		{X: int16(rr.Min.X), Y: int16(rr.Min.Y), Width: uint16(rr.Dx()), Height: uint16(rr.Dy())},
	}).Check()
}

// resolvePixelColor resolves a style ID to an X11 pixel value (BGR).
// Returns error when no colour can be resolved (caller skips the op).
func (r *Rasterizer) resolvePixelColor(sid styles.ID) (uint32, error) {
	if sid == "" || r.registry == nil {
		return 0, fmt.Errorf("x11: no colour for style %q", sid)
	}
	rs, ok := r.registry.Resolve(sid)
	if !ok {
		return 0, fmt.Errorf("x11: style %q not found", sid)
	}

	_, _, _, a := rs.Background.RGBA()
	if a > 0 {
		return colorToPixel(rs.Background), nil
	}

	_, _, _, a = rs.Foreground.RGBA()
	if a > 0 {
		return colorToPixel(rs.Foreground), nil
	}

	return 0, fmt.Errorf("x11: style %q has no visible colour", sid)
}

// colorToPixel converts a styles.Color to an X11 pixel (BGR order).
func colorToPixel(c styles.Color) uint32 {
	r, g, b, _ := c.RGBA()
	return uint32(b)<<16 | uint32(g)<<8 | uint32(r)
}

// rectFromLayoutOp converts a layout.DrawOp Rect to image.Rectangle.
func rectFromLayoutOp(op *layout.DrawOp) image.Rectangle {
	x := int(math.Round(op.Rect.X))
	y := int(math.Round(op.Rect.Y))
	w := int(math.Round(op.Rect.Width))
	h := int(math.Round(op.Rect.Height))
	return image.Rect(x, y, x+w, y+h)
}

// --- clip stack ---

type rasterClipStack struct {
	stack       []image.Rectangle
	defaultClip image.Rectangle
}

func newRasterClipStack(bufW, bufH int) *rasterClipStack {
	return &rasterClipStack{
		stack:       nil,
		defaultClip: image.Rect(0, 0, bufW, bufH),
	}
}

func (cs *rasterClipStack) push(r image.Rectangle) {
	cs.stack = append(cs.stack, cs.current().Intersect(r))
}

func (cs *rasterClipStack) pop() {
	if len(cs.stack) > 0 {
		cs.stack = cs.stack[:len(cs.stack)-1]
	}
}

func (cs *rasterClipStack) current() image.Rectangle {
	if len(cs.stack) == 0 {
		return cs.defaultClip
	}
	return cs.stack[len(cs.stack)-1]
}
