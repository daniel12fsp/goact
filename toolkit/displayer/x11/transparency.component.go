package x11

import (
	"fmt"
	"image"
	"image/color"

	"github.com/jezek/xgb/xproto"

	display "toolkit/displayer"
	"toolkit/log"
	"toolkit/render"
)

type transparentSurface struct {
	connection transparencyConnection
	visual     surfaceVisual
}

func transparencyError(operation string, err error) error {
	wrapped := fmt.Errorf("toolkit/displayer/x11: %s: %w", operation, err)
	log.Error("x11: transparency", "error", wrapped)
	return wrapped
}

func prepareTransparentSurface(conn Conn, screen *xproto.ScreenInfo, enabled bool) (*transparentSurface, error) {
	if !enabled {
		return nil, nil
	}
	connection, ok := conn.(transparencyConnection)
	if !ok {
		return nil, transparencyError("prepare rounded surface", fmt.Errorf("connection does not support window shaping"))
	}
	visual, err := connection.prepareVisual(screen)
	if err != nil {
		return nil, transparencyError("prepare rounded surface", err)
	}
	return &transparentSurface{connection: connection, visual: visual}, nil
}

func (b *backend) createSurfaceWindow(window xproto.Window, opts display.BarOptions, x, y, width, height int, background, override uint32) (*transparentSurface, error) {
	appearance, err := prepareTransparentSurface(b.conn, b.screen, opts.Transparent)
	if err != nil {
		return nil, err
	}
	depth, visual := b.screen.RootDepth, b.screen.RootVisual
	mask := uint32(xproto.CwBackPixel | xproto.CwOverrideRedirect | xproto.CwEventMask)
	values := []uint32{background, override, xproto.EventMaskButtonPress | xproto.EventMaskButtonRelease | xproto.EventMaskPointerMotion | xproto.EventMaskKeyPress | xproto.EventMaskLeaveWindow}
	if appearance != nil {
		depth, visual = appearance.visual.depth, appearance.visual.visual
		if appearance.visual.alpha {
			mask |= xproto.CwBorderPixel | xproto.CwColormap
			values = []uint32{0, 0, override, values[2], uint32(appearance.visual.colormap)}
		}
	}
	err = b.conn.CreateWindowChecked(depth, window, b.screen.Root, safeIntToInt16(x), safeIntToInt16(y), safeIntToUint16(width), safeIntToUint16(height), 0, xproto.WindowClassInputOutput, visual, mask, values)
	if err != nil {
		appearance.close()
		return nil, transparencyError("create surface", err)
	}
	return appearance, nil
}

func (t *transparentSurface) close() {
	if t == nil {
		return
	}
	if err := t.connection.releaseVisual(t.visual); err != nil {
		log.Error("x11: release surface visual", "error", err)
	}
}

func (s *barSurface) releaseAppearance() {
	s.appearance.close()
	s.appearance = nil
}

func (s *barSurface) imageDepth() byte {
	if s.appearance != nil {
		return s.appearance.visual.depth
	}
	return s.screen.RootDepth
}

func (s *barSurface) prepareImage(img image.Image) (*image.RGBA, error) {
	rgba, ok := img.(*image.RGBA)
	if !ok {
		rgba = convertToRGBA(img)
	}
	return s.shapeImage(rgba)
}

func (s *barSurface) shapeImage(img *image.RGBA) (*image.RGBA, error) {
	if s.appearance == nil {
		return img, nil
	}
	input := xShapeRectangles(render.AlphaRegions(img, 128))
	bounds := input
	if s.appearance.visual.alpha {
		bounds = xShapeRectangles(render.AlphaRegions(img, 1))
	}
	if err := s.appearance.connection.applyShape(s.window, bounds, input); err != nil {
		return nil, transparencyError("apply window shape", err)
	}
	if !s.appearance.visual.alpha {
		return opaqueShapeImage(img), nil
	}
	return img, nil
}

func xShapeRectangles(regions []image.Rectangle) []xproto.Rectangle {
	result := make([]xproto.Rectangle, 0, len(regions))
	for _, rect := range regions {
		result = append(result, xproto.Rectangle{X: safeIntToInt16(rect.Min.X), Y: safeIntToInt16(rect.Min.Y), Width: safeIntToUint16(rect.Dx()), Height: safeIntToUint16(rect.Dy())})
	}
	return result
}

// A shaped depth-24 window has binary coverage. Unpremultiply surviving edge
// pixels instead of painting a dark alpha fringe in the non-composited fallback.
func opaqueShapeImage(img *image.RGBA) *image.RGBA {
	result := image.NewRGBA(img.Bounds())
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			pixel := img.RGBAAt(x, y)
			if pixel.A > 0 {
				alpha := uint32(pixel.A)
				pixel = color.RGBA{R: uint8(uint32(pixel.R) * 255 / alpha), G: uint8(uint32(pixel.G) * 255 / alpha), B: uint8(uint32(pixel.B) * 255 / alpha), A: 255}
			}
			result.SetRGBA(x, y, pixel)
		}
	}
	return result
}
