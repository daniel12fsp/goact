//go:build wayland && !x11

package wayland

import (
	"image"
	"testing"

	"toolkit/render"
)

type tooltipTestHost struct {
	*fakeSurface
	popup *tooltipTestWindow
	err   error
	x     int
}
type tooltipTestWindow struct {
	*fakeSurface
	x int
}

func (s *tooltipTestHost) createTooltip(_, w, h, x int) (nativeSurface, error) {
	s.x = x
	s.popup = &tooltipTestWindow{fakeSurface: &fakeSurface{w: w, h: h, configuredValue: true}, x: x}
	return s.popup, s.err
}
func (s *tooltipTestWindow) positionTooltip(x int) { s.x = x }
func tooltipOK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestTooltipHover(t *testing.T) {
	b, _, s := testBackend(t)
	host := &tooltipTestHost{fakeSurface: &fakeSurface{w: 800, h: 32, configuredValue: true}}
	s.native = host
	s.regions = []render.ClickRegion{
		{Bounds: image.Rect(0, 0, 800, 32), Tooltip: "parent"},
		{Bounds: image.Rect(0, 0, 100, 32), Tooltip: "child"},
		{Bounds: image.Rect(0, 0, 100, 32)},
	}
	img := image.NewRGBA(image.Rect(0, 0, 200, 32))
	s.hover = func(x, y int, text string) {
		if text == "" {
			tooltipOK(t, s.ShowTooltip(nil, x, y))
			return
		}
		if text != "child" {
			t.Fatalf("tooltip=%q", text)
		}
		tooltipOK(t, s.ShowTooltip(img, x, y))
	}
	for _, cb := range s.callbacks(inputEvent{kind: 1, x: 10, y: 10}) {
		tooltipOK(t, cb())
	}
	tick(t, b)
	if host.popup == nil || host.popup.presents != 1 || host.x != 0 || len(host.popup.input) != 0 {
		t.Fatalf("popup not presented as visual-only overlay: %+v", host.popup)
	}
	for _, cb := range s.callbacks(inputEvent{kind: 1, x: -1, y: -1}) {
		tooltipOK(t, cb())
	}
	if host.popup.hides != 1 {
		t.Fatal("leave did not hide tooltip")
	}
}

func TestTooltipLifecycle(t *testing.T) {
	b, _, s := testBackend(t)
	host := &tooltipTestHost{fakeSurface: &fakeSurface{w: 800, h: 32, configuredValue: true}}
	s.native = host
	img := image.NewRGBA(image.Rect(0, 0, 200, 32))
	tooltipOK(t, s.ShowTooltip(img, 10, 10))
	popup := host.popup
	tooltipOK(t, s.ShowTooltip(img, 799, 10))
	if host.popup != popup || popup.x != 600 {
		t.Fatal("popup not reused or clamped")
	}
	tooltipOK(t, s.ShowTooltip(nil, 0, 0))
	tooltipOK(t, s.ShowTooltip(img, 20, 10))
	if popup.remaps != 1 {
		t.Fatal("tooltip not remapped")
	}
	tooltipOK(t, s.Hide())
	if popup.hides != 2 {
		t.Fatal("bar hide left tooltip visible")
	}
	tooltipOK(t, s.Close())
	if !popup.destroyed || len(b.surfaces) != 0 {
		t.Fatal("tooltip leaked on close")
	}
}

func TestTooltipValidation(t *testing.T) {
	_, _, s := testBackend(t)
	tooltipOK(t, s.ShowTooltip(nil, 0, 0))
	if err := s.ShowTooltip(image.NewRGBA(image.Rectangle{}), 0, 0); err == nil {
		t.Fatal("accepted empty tooltip")
	}
	if err := s.ShowTooltip(image.NewRGBA(image.Rect(0, 0, 1, 1)), 0, 0); err == nil {
		t.Fatal("unsupported native host accepted")
	}
	tooltipOK(t, s.Close())
	if err := s.ShowTooltip(nil, 0, 0); err == nil {
		t.Fatal("closed surface accepted")
	}
}

// Exercise actual role configuration, SHM presentation and remapping against
// the native protocol server, not only the socket-free surface doubles.
func checkNativeTooltip(t *testing.T, b *backend, s *surface) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 100, 32))
	tooltipOK(t, s.ShowTooltip(img, 10, 0))
	for range 4 {
		tick(t, b)
	}
	if s.tooltip.dirty || !s.tooltip.native.configured() {
		t.Fatal("native tooltip was not presented")
	}
	tooltipOK(t, s.ShowTooltip(nil, 0, 0))
	tick(t, b)
	tooltipOK(t, s.ShowTooltip(img, 20, 0))
	for range 4 {
		tick(t, b)
	}
	if s.tooltip.dirty || !s.tooltip.native.configured() {
		t.Fatal("native tooltip did not remap")
	}
}
