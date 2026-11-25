//go:build wayland && !x11

package wayland

import (
	"image"
	"image/draw"
)

// SetPopupHandler receives popup-local clicks without changing keyboard focus.
func (s *surface) SetPopupHandler(handler func(int, int, int)) {
	s.backend.mu.Lock()
	defer s.backend.mu.Unlock()
	s.popupHandler = handler
}

// ShowPopup uses a transparent output-local overlay. Unlike hover tooltips, its
// input region includes the transparent background so desktop clicks dismiss it.
func (s *surface) ShowPopup(img image.Image, x, _ int) error {
	s.backend.mu.Lock()
	defer s.backend.mu.Unlock()
	if err := s.alive(); err != nil {
		return err
	}
	if img == nil {
		s.closePopup()
		return nil
	}
	if !validSize(img.Bounds().Dx(), img.Bounds().Dy()) {
		return failure("invalid popup dimensions")
	}
	if s.popup == nil {
		if err := s.createPopup(); err != nil {
			return err
		}
	}
	p := s.popup
	w, h := p.native.size()
	_, barHeight := s.native.size()
	p.popupBounds = popupPosition(w, h, barHeight, x, img.Bounds().Size(), p.popupBottom)
	p.popupHandler = s.popupHandler
	frame := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(frame, p.popupBounds, img, img.Bounds().Min, draw.Src)
	return p.updateImage(frame, imagePixels(frame), nil, nil, nil)
}

func popupPosition(w, h, barHeight, x int, size image.Point, bottom bool) image.Rectangle {
	px := max(0, min(x-size.X/2, w-size.X))
	py := barHeight + 6
	if bottom {
		py = h - barHeight - 6 - size.Y
	}
	py = max(0, min(py, h-size.Y))
	return image.Rect(px, py, px+size.X, py+size.Y)
}

func (s *surface) createPopup() error {
	host, ok := s.native.(popupHost)
	if !ok {
		return failure("native surface does not support interactive popups")
	}
	s.backend.nextID++
	id := s.backend.nextID
	n, bottom, err := host.createPopup(id)
	if err != nil {
		return report(err)
	}
	if n == nil {
		return failure("create native popup failed")
	}
	if err := waitFor(s.backend.conn, n.configured); err != nil {
		n.destroy()
		return report(err)
	}
	w, h := n.size()
	if !validSize(w, h) {
		n.destroy()
		return failure("invalid popup overlay dimensions")
	}
	if err := n.inputRegion([]image.Rectangle{image.Rect(0, 0, w, h)}); err != nil {
		n.destroy()
		return report(err)
	}
	s.hideTooltip()
	p := &surface{backend: s.backend, native: n, id: id, width: w, height: h, visible: true, popupBottom: bottom, popupOverlay: true}
	s.backend.surfaces[id] = p
	s.popup = p
	return nil
}

// closePopup requires the backend connection lock.
func (s *surface) closePopup() {
	if s.popup != nil {
		s.popup.native.destroy()
		delete(s.backend.surfaces, s.popup.id)
		s.popup = nil
	}
}

func (s *surface) popupCallback(e inputEvent) func() error {
	if !s.popupOverlay {
		return nil
	}
	// Never forward overlay hover, key or scroll events to the underlying bar.
	if e.kind != 2 {
		return func() error { return nil }
	}
	handler := s.popupHandler
	x, y := -1, -1
	if image.Pt(e.x, e.y).In(s.popupBounds) {
		x, y = e.x-s.popupBounds.Min.X, e.y-s.popupBounds.Min.Y
	}
	return func() error {
		if handler != nil {
			handler(x, y, e.button)
		}
		return nil
	}
}
