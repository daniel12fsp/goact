package x11

import (
	"image"
	"testing"

	"github.com/jezek/xgb/xproto"
)

func TestPopupInputRouting(t *testing.T) {
	b := newBackend()
	if b.routePopupClick(xproto.ButtonPressEvent{}) {
		t.Fatal("inactive popup intercepted click")
	}
	b.popupBounds = image.Rect(100, 100, 400, 400)
	x, y, button := 0, 0, 0
	b.popupHandler = func(px, py, pb int) { x, y, button = px, py, pb }
	if !b.routePopupClick(xproto.ButtonPressEvent{RootX: 125, RootY: 135, Detail: 1}) || x != 25 || y != 35 || button != 1 {
		t.Fatal("popup-local click not delivered")
	}
	if !b.routePopupClick(xproto.ButtonPressEvent{RootX: 99, RootY: 135, Detail: 1}) || x != -1 || y != -1 {
		t.Fatal("outside click not delivered")
	}
}
