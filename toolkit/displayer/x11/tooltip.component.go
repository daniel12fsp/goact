package x11

import (
	"fmt"
	"image"

	"github.com/jezek/xgb/xproto"
	display "toolkit/displayer"
	"toolkit/log"
)

func (b *backend) notifyHover(x, y int) {
	b.mu.RLock()
	handler := b.hoverHandler
	text := ""
	point := image.Pt(x, y)
	// Children are recorded after parents. Ignore empty child tooltips so they
	// don't hide details attached to a whole metric row.
	for i := len(b.regions) - 1; i >= 0; i-- {
		region := b.regions[i]
		if region.Tooltip != "" && point.In(region.Bounds) {
			text = region.Tooltip
			break
		}
	}
	b.mu.RUnlock()
	if handler != nil {
		handler(x, y, text)
	}
}

// ShowTooltip presents an unfocusable override-redirect popup without changing
// the bar's geometry, struts, hit regions, or keyboard focus.
func (s *barSurface) ShowTooltip(img image.Image, x, _ int) error {
	if img == nil {
		if s.tooltip != nil {
			return s.tooltip.Hide()
		}
		return nil
	}
	if s.backend == nil || s.conn == nil || s.screen == nil {
		return tooltipError("show", fmt.Errorf("surface is not initialized"))
	}
	width, height := img.Bounds().Dx(), img.Bounds().Dy()
	if s.tooltip == nil {
		if err := s.createTooltip(width, height); err != nil {
			return err
		}
	}
	return s.paintTooltip(img, x)
}

func (s *barSurface) paintTooltip(img image.Image, x int) error {
	width, height := img.Bounds().Dx(), img.Bounds().Dy()
	px, py := tooltipPosition(s.x, s.y, s.height, x, width, height, int(s.screen.WidthInPixels), int(s.screen.HeightInPixels))
	if err := s.tooltip.SetSize(width, height); err != nil {
		return tooltipError("resize", err)
	}
	if err := s.tooltip.SetPosition(px, py); err != nil {
		return tooltipError("position", err)
	}
	if err := s.tooltip.Update(img, nil, nil, nil); err != nil {
		return tooltipError("paint", err)
	}
	if err := s.tooltip.Show(); err != nil {
		return tooltipError("map", err)
	}
	return nil
}

func (s *barSurface) createTooltip(width, height int) error {
	window, err := s.conn.NewWindowID()
	if err != nil {
		return tooltipError("allocate", err)
	}
	appearance, err := s.backend.createSurfaceWindow(window, display.BarOptions{}, 0, 0, width, height, s.screen.BlackPixel, 1)
	if err != nil {
		return tooltipError("create", err)
	}
	s.tooltip = newBarSurface(s.conn, window, s.screen, width, height, nil)
	s.tooltip.appearance = appearance
	// No events/focus are requested for this purely visual popup.
	if err := s.conn.ChangeWindowAttributesChecked(window, xproto.CwEventMask, []uint32{0}); err != nil {
		if closeErr := s.tooltip.Close(); closeErr != nil {
			log.Error("x11: discard tooltip", "error", closeErr)
		}
		s.tooltip = nil
		return tooltipError("disable input", err)
	}
	return nil
}

func tooltipPosition(sx, sy, surfaceHeight, x, width, height, screenWidth, screenHeight int) (int, int) {
	px := max(0, min(sx+x-width/2, screenWidth-width))
	py := sy - height - 6
	if py < 0 {
		py = sy + surfaceHeight + 6
	}
	return px, max(0, min(py, screenHeight-height))
}

func tooltipError(operation string, err error) error {
	wrapped := fmt.Errorf("toolkit/displayer/x11: tooltip %s: %w", operation, err)
	log.Error("x11: tooltip", "error", wrapped)
	return wrapped
}
