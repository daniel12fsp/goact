package x11

import (
	"fmt"

	xrender "github.com/jezek/xgb/render"
	"github.com/jezek/xgb/shape"
	"github.com/jezek/xgb/xproto"

	"toolkit/log"
)

func (r *realX11Conn) prepareVisual(screen *xproto.ScreenInfo) (surfaceVisual, error) {
	fallback := surfaceVisual{depth: screen.RootDepth, visual: screen.RootVisual}
	if err := r.requireShape(); err != nil {
		return fallback, err
	}
	composited, err := r.hasCompositor()
	if err != nil {
		return fallback, err
	}
	if !composited {
		return fallback, nil
	}
	visual, err := r.alphaVisual()
	if err != nil {
		log.Warn("x11: ARGB unavailable, using rounded SHAPE fallback", "error", err)
		return fallback, nil
	}
	return r.allocateVisual(screen.Root, visual)
}

// These request-only operations use core errors and no extension events.
// xgb's generated Init writes process-global decoder maps without synchronizing
// its connection readers. Register only the per-connection opcode we need.
func (r *realX11Conn) enableRequestExtension(name string) error {
	reply, err := xproto.QueryExtension(r.conn, uint16(len(name)), name).Reply()
	if err != nil {
		return fmt.Errorf("toolkit/displayer/x11: query %s: %w", name, err)
	}
	if reply == nil || !reply.Present {
		return fmt.Errorf("toolkit/displayer/x11: %s extension unavailable", name)
	}
	r.conn.ExtLock.Lock()
	r.conn.Extensions[name] = reply.MajorOpcode
	r.conn.ExtLock.Unlock()
	return nil
}

func (r *realX11Conn) requireShape() error {
	if err := r.enableRequestExtension("SHAPE"); err != nil {
		return fmt.Errorf("toolkit/displayer/x11: SHAPE extension: %w", err)
	}
	version, err := shape.QueryVersion(r.conn).Reply()
	if err != nil {
		return fmt.Errorf("toolkit/displayer/x11: SHAPE version: %w", err)
	}
	if version == nil || version.MajorVersion < 1 || (version.MajorVersion == 1 && version.MinorVersion < 1) {
		return fmt.Errorf("toolkit/displayer/x11: SHAPE 1.1 required for rounded input regions")
	}
	return nil
}

func (r *realX11Conn) hasCompositor() (bool, error) {
	// The backend currently uses setup.Roots[0]; compositor selections are screen-local.
	atom, err := r.InternAtom(true, "_NET_WM_CM_S0")
	if err != nil {
		return false, fmt.Errorf("toolkit/displayer/x11: compositor atom: %w", err)
	}
	if atom == 0 {
		return false, nil
	}
	owner, err := r.GetSelectionOwnerReply(atom)
	if err != nil {
		return false, fmt.Errorf("toolkit/displayer/x11: compositor owner: %w", err)
	}
	return owner != nil && owner.Owner != 0, nil
}

func (r *realX11Conn) alphaVisual() (xproto.Visualid, error) {
	if err := r.enableRequestExtension("RENDER"); err != nil {
		return 0, fmt.Errorf("toolkit/displayer/x11: RENDER extension: %w", err)
	}
	formats, err := xrender.QueryPictFormats(r.conn).Reply()
	if err != nil {
		return 0, fmt.Errorf("toolkit/displayer/x11: RENDER formats: %w", err)
	}
	visual := selectAlphaVisual(formats)
	if visual == 0 {
		return 0, fmt.Errorf("toolkit/displayer/x11: no standard ARGB32 visual")
	}
	return visual, nil
}

func selectAlphaVisual(formats *xrender.QueryPictFormatsReply) xproto.Visualid {
	if formats == nil || len(formats.Screens) == 0 {
		return 0
	}
	alpha := alphaFormats(formats.Formats)
	for _, depth := range formats.Screens[0].Depths {
		if depth.Depth != 32 {
			continue
		}
		for _, visual := range depth.Visuals {
			if alpha[visual.Format] {
				return visual.Visual
			}
		}
	}
	return 0
}

func alphaFormats(formats []xrender.Pictforminfo) map[xrender.Pictformat]bool {
	alpha := make(map[xrender.Pictformat]bool)
	standard := xrender.Directformat{RedShift: 16, RedMask: 255, GreenShift: 8, GreenMask: 255, BlueMask: 255, AlphaShift: 24, AlphaMask: 255}
	for _, format := range formats {
		if format.Depth == 32 && format.Type == xrender.PictTypeDirect && format.Direct == standard {
			alpha[format.Id] = true
		}
	}
	return alpha
}

func (r *realX11Conn) allocateVisual(root xproto.Window, visual xproto.Visualid) (surfaceVisual, error) {
	colormap, err := xproto.NewColormapId(r.conn)
	if err != nil {
		return surfaceVisual{}, fmt.Errorf("toolkit/displayer/x11: colormap id: %w", err)
	}
	if err := xproto.CreateColormapChecked(r.conn, xproto.ColormapAllocNone, colormap, root, visual).Check(); err != nil {
		return surfaceVisual{}, fmt.Errorf("toolkit/displayer/x11: create colormap: %w", err)
	}
	return surfaceVisual{depth: 32, visual: visual, colormap: colormap, alpha: true}, nil
}

func (r *realX11Conn) releaseVisual(visual surfaceVisual) error {
	if visual.colormap != 0 {
		if err := xproto.FreeColormapChecked(r.conn, visual.colormap).Check(); err != nil {
			return fmt.Errorf("toolkit/displayer/x11: free colormap: %w", err)
		}
	}
	return nil
}

func (r *realX11Conn) applyShape(window xproto.Window, bounds, input []xproto.Rectangle) error {
	if err := shape.RectanglesChecked(r.conn, shape.SoSet, shape.SkBounding, xproto.ClipOrderingUnsorted, window, 0, 0, bounds).Check(); err != nil {
		return fmt.Errorf("toolkit/displayer/x11: bounding shape: %w", err)
	}
	if err := shape.RectanglesChecked(r.conn, shape.SoSet, shape.SkInput, xproto.ClipOrderingUnsorted, window, 0, 0, input).Check(); err != nil {
		return fmt.Errorf("toolkit/displayer/x11: input shape: %w", err)
	}
	return nil
}
