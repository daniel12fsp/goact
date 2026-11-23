//go:build wayland && !x11

package wayland

import (
	"image"

	display "toolkit/displayer"
)

var _ display.TooltipSurface = (*surface)(nil)

func (s *surface) tooltipAt(x, y int) string {
	for i := len(s.regions) - 1; i >= 0; i-- {
		r := s.regions[i]
		if r.Tooltip != "" && image.Pt(x, y).In(r.Bounds) {
			return r.Tooltip
		}
	}
	return ""
}

// ShowTooltip uses a separate overlay so details are not clipped to bar height.
func (s *surface) ShowTooltip(img image.Image, x, _ int) error {
	s.backend.mu.Lock()
	defer s.backend.mu.Unlock()
	if err := s.alive(); err != nil {
		return err
	}
	if img == nil {
		s.hideTooltip()
		return nil
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	if !validSize(w, h) {
		return failure("invalid tooltip dimensions")
	}
	parentWidth, _ := s.native.size()
	x = max(0, min(x-w/2, parentWidth-w))
	if s.tooltip == nil {
		if err := s.createTooltip(w, h, x); err != nil {
			return err
		}
	}
	tip := s.tooltip
	tip.native.resize(w, h)
	if p, ok := tip.native.(tooltipPositioner); ok {
		p.positionTooltip(x)
	}
	if tip.unmapped {
		tip.native.remap()
		tip.unmapped = false
	}
	tip.visible = true
	return tip.updateImage(img, imagePixels(img), nil, nil, nil)
}

func (s *surface) createTooltip(w, h, x int) error {
	host, ok := s.native.(tooltipHost)
	if !ok {
		return failure("native surface does not support tooltips")
	}
	s.backend.nextID++
	id := s.backend.nextID
	n, err := host.createTooltip(id, w, h, x)
	if err != nil {
		return report(err)
	}
	if n == nil {
		return failure("create native tooltip failed")
	}
	if err := n.inputRegion(nil); err != nil {
		n.destroy()
		return report(err)
	}
	tip := &surface{backend: s.backend, native: n, id: id, width: w, height: h}
	s.backend.surfaces[id] = tip
	s.tooltip = tip
	return nil
}

// hideTooltip is called with the connection lock held.
func (s *surface) hideTooltip() {
	if s.tooltip != nil && !s.tooltip.unmapped {
		s.tooltip.native.hide()
		s.tooltip.unmapped = true
		s.tooltip.visible = false
	}
}
