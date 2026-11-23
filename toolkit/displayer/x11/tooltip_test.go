package x11

import (
	"github.com/jezek/xgb/xproto"
	"image"
	"testing"
	"toolkit/render"
)

func TestHoverUsesParentTooltipAndClearsOnLeave(t *testing.T) {
	b := newBackend()
	b.barWindow = 10
	var texts []string
	b.hoverHandler = func(_, _ int, text string) { texts = append(texts, text) }
	b.regions = []render.ClickRegion{
		{Bounds: image.Rect(0, 0, 100, 32), Tooltip: "4 / 8 GiB"},
		{Bounds: image.Rect(0, 0, 100, 32)},
	}
	if b.dispatchEvent(xproto.MotionNotifyEvent{Event: 10, EventX: 10, EventY: 10}) {
		t.Fatal("unexpected event hook")
	}
	if b.dispatchEvent(xproto.MotionNotifyEvent{Event: 10, EventX: 11, EventY: 10}) {
		t.Fatal("unexpected event hook")
	}
	if b.dispatchEvent(xproto.LeaveNotifyEvent{Event: 10}) {
		t.Fatal("unexpected event hook")
	}
	if len(texts) != 3 || texts[0] != "4 / 8 GiB" || texts[1] != texts[0] || texts[2] != "" {
		t.Fatalf("hover callbacks: %v", texts)
	}
}

func TestTooltipPopupPaintsOutsideBarAndCleansUp(t *testing.T) {
	conn := newMockX11Conn()
	conn.newWindowIDResult = 20
	screen := &xproto.ScreenInfo{RootDepth: 24, WidthInPixels: 800, HeightInPixels: 600}
	b := newBackend()
	b.conn, b.screen = conn, screen
	s := newBarSurface(conn, 10, screen, 800, 32, b)
	s.y = 568
	b.regions = []render.ClickRegion{{Tooltip: "preserved"}}
	img := image.NewRGBA(image.Rect(0, 0, 200, 32))
	if err := s.ShowTooltip(img, 400, 10); err != nil {
		t.Fatal(err)
	}
	if !tooltipPainted(s, conn) {
		t.Fatal("popup was not painted above bar")
	}
	if b.regions[0].Tooltip != "preserved" {
		t.Fatal("popup replaced bar regions")
	}
	if err := s.ShowTooltip(nil, 0, 0); err != nil {
		t.Fatal(err)
	}
	if len(conn.unmapWindowCalls) != 1 {
		t.Fatal("popup not hidden on leave")
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if len(conn.destroyWindowCalls) != 2 {
		t.Fatal("popup leaked on close")
	}
}

func tooltipPainted(s *barSurface, conn *mockX11Conn) bool {
	return s.tooltip != nil && s.tooltip.y < s.y && conn.putImageCalls > 0 && len(conn.mapWindowCalls) > 0
}

func TestTooltipPosition(t *testing.T) {
	x, y := tooltipPosition(0, 0, 32, 0, 200, 32, 800, 600)
	if x != 0 || y != 38 {
		t.Fatalf("top bar popup: %d,%d", x, y)
	}
	x, y = tooltipPosition(0, 568, 32, 799, 200, 32, 800, 600)
	if x != 600 || y != 530 {
		t.Fatalf("bottom bar popup: %d,%d", x, y)
	}
}
