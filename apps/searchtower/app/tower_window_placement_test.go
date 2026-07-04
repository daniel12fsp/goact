package app_test

import (
	"context"
	"testing"

	headlessdriver "toolkit/adapter/headless"
	searchtower "toolkit/apps/searchtower/app"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/ui"
)

func TestSearchTowerStartupHeadlessCentersInExplicitMonitor(t *testing.T) {
	st := newTestApp(t, &integrationFakeMode{name: "empty"})
	if got := st.WindowPlacement(); got != core.PlaceFloatingCentered {
		t.Fatalf("WindowPlacement = %v, want %v", got, core.PlaceFloatingCentered)
	}

	d := headlessdriver.NewDriver(600, 600)
	d.SetPlacement(st.WindowPlacement())
	if err := d.Init(core.WindowConfig{Width: 600, Height: 600, MonitorW: 1024, MonitorH: 768}); err != nil {
		t.Fatalf("headless Init: %v", err)
	}

	x, y, ok := d.Position()
	if !ok {
		t.Fatal("headless Position ok = false, want true")
	}
	if x != 212 || y != 84 {
		t.Fatalf("headless Position = (%d,%d), want (212,84)", x, y)
	}

	vp := flex.Rect{Width: 600, Height: 600}
	tree, _ := ui.Convert(st.Render(vp), context.Background(), nil, nil)
	positioned, _ := layout.LayoutNode(&tree.Root, vp)
	ops := layout.BuildDrawOps(positioned)
	if len(ops) == 0 {
		t.Fatal("startup render produced no draw ops")
	}
}

func TestSearchTowerStartupHeadlessWithoutMonitorHasNoPosition(t *testing.T) {
	st := newTestApp(t, &integrationFakeMode{name: "empty"})
	d := headlessdriver.NewDriver(600, 600)
	d.SetPlacement(st.WindowPlacement())
	if err := d.Init(core.WindowConfig{Width: 600, Height: 600}); err != nil {
		t.Fatalf("headless Init: %v", err)
	}
	if x, y, ok := d.Position(); ok {
		t.Fatalf("headless Position = (%d,%d,true), want ok=false", x, y)
	}
}

func TestSearchTowerStartupDefaultSizeIsSmallWindow(t *testing.T) {
	st, err := searchtower.New(searchtower.Config{Modes: []searchtower.Mode{&integrationFakeMode{name: "empty"}}})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	w, h := st.DefaultSize()
	if w != "600px" || h != "600px" {
		t.Fatalf("DefaultSize = (%q,%q), want (600px,600px)", w, h)
	}
}
