package x11

import (
	"image"
	"os"
	"testing"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
	"github.com/jezek/xgb/xtest"
	display "toolkit/displayer"
)

func popupLiveOK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestPopupReceivesRealPointerClicks(t *testing.T) {
	if os.Getenv("GOACT_POPUP_LIVE_TEST") != "1" {
		t.Skip("requires isolated X server")
	}
	b := newBackend()
	popupLiveOK(t, b.Init(&display.Config{Height: 32}))
	defer func() { popupLiveOK(t, b.Close()) }()
	bar, err := b.CreateBar(display.BarOptions{Width: 800, Height: 32})
	popupLiveOK(t, err)
	popupLiveOK(t, bar.Show())
	s := bar.(*barSurface)
	clicks := make(chan image.Point, 2)
	s.SetPopupHandler(func(x, y, _ int) { clicks <- image.Pt(x, y) })
	popupLiveOK(t, s.ShowPopup(image.NewRGBA(image.Rect(0, 0, 300, 300)), 400, 0))
	sendPopupLiveClicks(t, b)
	collectPopupLiveClicks(t, b, clicks)
}

func sendPopupLiveClicks(t *testing.T, b *backend) {
	t.Helper()
	c, err := xgb.NewConn()
	popupLiveOK(t, err)
	defer c.Close()
	popupLiveOK(t, xtest.Init(c))
	for _, point := range []image.Point{b.popupBounds.Min.Add(image.Pt(20, 20)), image.Pt(1, 500)} {
		popupLiveOK(t, xtest.FakeInputChecked(c, xproto.MotionNotify, 0, 0, b.screen.Root, int16(point.X), int16(point.Y), 0).Check())
		popupLiveOK(t, xtest.FakeInputChecked(c, xproto.ButtonPress, 1, 0, 0, 0, 0, 0).Check())
		popupLiveOK(t, xtest.FakeInputChecked(c, xproto.ButtonRelease, 1, 0, 0, 0, 0, 0).Check())
	}
}

func collectPopupLiveClicks(t *testing.T, b *backend, clicks <-chan image.Point) {
	t.Helper()
	events, errs, stop := b.startEventReader()
	defer close(stop)
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	expected := []image.Point{image.Pt(20, 20), image.Pt(-1, -1)}
	for len(expected) > 0 {
		select {
		case event := <-events:
			if ev, ok := event.(xgb.Event); ok {
				b.dispatchEvent(ev)
			}
		case err := <-errs:
			t.Fatal(err)
		case point := <-clicks:
			if point != expected[0] {
				t.Fatalf("click: got %v, want %v", point, expected[0])
			}
			expected = expected[1:]
		case <-timer.C:
			t.Fatal("popup did not receive pointer clicks")
		}
	}
}
