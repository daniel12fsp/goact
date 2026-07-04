//go:build !nox11

package app_test

import (
	"errors"
	"testing"

	"github.com/BurntSushi/xgb/xproto"

	x11driver "toolkit/adapter/x11"
	"toolkit/core"
	"toolkit/testkit"
)

func TestSearchTowerStartupX11CentersInMonitor(t *testing.T) {
	xh := testkit.NewXvfbHarness(testkit.XvfbPolicyXvfbOnly)
	if err := xh.Start(); err != nil {
		if errors.Is(err, testkit.ErrXvfbUnavailable) {
			t.Skip("Xvfb not available on PATH; skipping SearchTower X11 placement test")
		}
		t.Fatalf("XvfbHarness.Start: %v", err)
	}
	defer xh.Close()
	t.Setenv("DISPLAY", xh.Display())

	st := newTestApp(t, &integrationFakeMode{name: "empty"})
	if got := st.WindowPlacement(); got != core.PlaceFloatingCentered {
		t.Fatalf("WindowPlacement = %v, want %v", got, core.PlaceFloatingCentered)
	}

	d := x11driver.NewDriver()
	d.SetPlacement(st.WindowPlacement())
	if err := d.Init(core.WindowConfig{Width: 600, Height: 600, Title: "searchtower-placement-test"}); err != nil {
		if errors.Is(err, x11driver.ErrX11Unavailable) {
			t.Skip("X11 unavailable; skipping SearchTower X11 placement test")
		}
		t.Fatalf("x11 Init: %v", err)
	}
	defer d.Close()

	conn, screen, err := x11driver.OpenX11Display("")
	if err != nil {
		t.Fatalf("OpenX11Display: %v", err)
	}
	defer conn.Close()

	origin, err := xproto.TranslateCoordinates(conn, xproto.Window(d.WindowID()), screen.Root, 0, 0).Reply()
	if err != nil {
		t.Fatalf("TranslateCoordinates: %v", err)
	}
	want := core.ComputeWindowPosition(int(screen.WidthInPixels), int(screen.HeightInPixels), 600, 600, st.WindowPlacement())
	if int(origin.DstX) != want.X || int(origin.DstY) != want.Y {
		t.Fatalf("x11 window origin = (%d,%d), want (%d,%d) for monitor %dx%d", origin.DstX, origin.DstY, want.X, want.Y, screen.WidthInPixels, screen.HeightInPixels)
	}
}
