//go:build wayland && !x11

package wayland

import (
	"fmt"
	"image"
	"reflect"
	"testing"
)

type popupTestHost struct {
	*fakeSurface
	overlay *fakeSurface
	bottom  bool
	err     error
}

func (h *popupTestHost) createPopup(_ int) (nativeSurface, bool, error) {
	h.overlay = &fakeSurface{w: 800, h: 600, configuredValue: true}
	return h.overlay, h.bottom, h.err
}

func TestPopupClicksAndDismissal(t *testing.T) {
	b, _, s := testBackend(t)
	host := &popupTestHost{fakeSurface: &fakeSurface{w: 800, h: 32, configuredValue: true}}
	s.native = host
	var clicks []image.Point
	s.SetPopupHandler(func(x, y, button int) {
		if button != 1 {
			t.Errorf("button = %d", button)
		}
		clicks = append(clicks, image.Pt(x, y))
		if x < 0 {
			tooltipOK(t, s.ShowPopup(nil, 0, 0))
		}
	})
	img := image.NewRGBA(image.Rect(0, 0, 280, 300))
	tooltipOK(t, s.ShowPopup(img, 400, 0))
	p := s.popup
	if len(host.overlay.input) != 1 || host.overlay.input[0] != image.Rect(0, 0, 800, 600) {
		t.Fatal("overlay does not capture outside clicks")
	}
	b.click = func(interface{}) error { t.Error("popup click leaked to bar"); return nil }
	for _, point := range []image.Point{p.popupBounds.Min.Add(image.Pt(20, 20)), image.Pt(1, 500)} {
		for _, cb := range p.callbacks(inputEvent{kind: 2, x: point.X, y: point.Y, button: 1}) {
			tooltipOK(t, cb())
		}
	}
	if !reflect.DeepEqual(clicks, []image.Point{image.Pt(20, 20), image.Pt(-1, -1)}) {
		t.Fatalf("clicks = %v", clicks)
	}
	checkPopupDismissed(t, b, s, host.overlay)
}

func checkPopupDismissed(t *testing.T, b *backend, s *surface, native *fakeSurface) {
	t.Helper()
	if s.popup != nil || !native.destroyed {
		t.Fatal("outside click left popup mapped")
	}
	if len(b.surfaces) != 1 {
		t.Fatal("overlay leaked")
	}
}

func TestPopupCreationFailure(t *testing.T) {
	_, _, s := testBackend(t)
	s.native = &popupTestHost{fakeSurface: &fakeSurface{w: 800, h: 32}, err: fmt.Errorf("test: popup unavailable")}
	if err := s.ShowPopup(image.NewRGBA(image.Rect(0, 0, 280, 300)), 400, 0); err == nil {
		t.Fatal("expected native popup failure")
	}
	if s.popup != nil {
		t.Fatal("failed popup registered")
	}
}

func checkNativePopup(t *testing.T, b *backend, s *surface) {
	t.Helper()
	tooltipOK(t, s.ShowPopup(image.NewRGBA(image.Rect(0, 0, 280, 300)), 400, 0))
	p := s.popup
	if p == nil {
		t.Fatal("native popup missing")
	}
	tick(t, b)
	if p.dirty {
		t.Fatal("native popup not presented")
	}
	tooltipOK(t, s.ShowPopup(nil, 0, 0))
	if s.popup != nil {
		t.Fatal("native popup not dismissed")
	}
}

func TestPopupPositionAndLifecycle(t *testing.T) {
	for _, bottom := range []bool{false, true} {
		b, _, s := testBackend(t)
		host := &popupTestHost{fakeSurface: &fakeSurface{w: 800, h: 32, configuredValue: true}, bottom: bottom}
		s.native = host
		img := image.NewRGBA(image.Rect(0, 0, 280, 300))
		tooltipOK(t, s.ShowPopup(img, 799, 0))
		expectedY := 38
		if bottom {
			expectedY = 262
		}
		if s.popup.popupBounds != image.Rect(520, expectedY, 800, expectedY+300) {
			t.Fatalf("bounds = %v", s.popup.popupBounds)
		}
		first := host.overlay
		tooltipOK(t, s.ShowPopup(img, 400, 0))
		if host.overlay != first {
			t.Fatal("navigation recreated overlay")
		}
		tooltipOK(t, s.Hide())
		if !first.destroyed || len(b.surfaces) != 1 {
			t.Fatal("hiding bar leaked popup")
		}
		tooltipOK(t, s.Close())
	}
}
