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

// ShowPopup shares the transient window with hover details. Popup lifetime is
// controlled by clicks in the runtime rather than pointer motion.
func (s *barSurface) ShowPopup(img image.Image, x, y int) error {
	if img == nil {
		if grab, ok := s.conn.(interface{ releasePopup() error }); ok {
			if err := grab.releasePopup(); err != nil {
				return tooltipError("release popup", err)
			}
		}
		if s.backend != nil {
			s.backend.mu.Lock()
			s.backend.popupBounds = image.Rectangle{}
			s.backend.mu.Unlock()
		}
		return s.ShowTooltip(nil, x, y)
	}
	if err := s.ShowTooltip(img, x, y); err != nil {
		return err
	}
	px, py := tooltipPosition(s.x, s.y, s.height, x, img.Bounds().Dx(), img.Bounds().Dy(), int(s.screen.WidthInPixels), int(s.screen.HeightInPixels))
	s.backend.mu.Lock()
	s.backend.popupBounds = image.Rect(px, py, px+img.Bounds().Dx(), py+img.Bounds().Dy())
	s.backend.mu.Unlock()
	if grab, ok := s.conn.(interface{ grabPopup(xproto.Window) error }); ok {
		if err := grab.grabPopup(s.tooltip.window); err != nil {
			return tooltipError("grab popup", err)
		}
	}
	return nil
}

// SetPopupHandler connects popup input without coupling the backend to content.
func (s *barSurface) SetPopupHandler(handler func(int, int, int)) {
	if s.backend != nil {
		s.backend.mu.Lock()
		s.backend.popupHandler = handler
		s.backend.mu.Unlock()
	}
}

func (b *backend) dispatchButton(e xproto.ButtonPressEvent) {
	if !b.routePopupClick(e) {
		b.handleButtonPress(int(e.EventX), int(e.EventY), int(e.Detail))
	}
}

func (b *backend) routePopupClick(event xproto.ButtonPressEvent) bool {
	b.mu.RLock()
	handler, bounds := b.popupHandler, b.popupBounds
	b.mu.RUnlock()
	if handler == nil || bounds.Empty() {
		return false
	}
	point := image.Pt(int(event.RootX), int(event.RootY))
	if !point.In(bounds) {
		handler(-1, -1, int(event.Detail))
	} else {
		handler(point.X-bounds.Min.X, point.Y-bounds.Min.Y, int(event.Detail))
	}
	return true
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
