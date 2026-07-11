//go:build !nox11

package x11

import (
	"testing"

	"toolkit/core"
)

func TestChooseMonitorGeometryUsesActiveWindowMonitor(t *testing.T) {
	monitors := []monitorGeometry{
		{x: 0, y: 0, w: 1920, h: 1080},
		{x: 1920, y: 0, w: 1280, h: 1024},
	}

	got := chooseMonitorGeometry(monitors, 2200, 500, true, 100, 100, true, 0, monitorGeometry{w: 3200, h: 1080})
	want := monitors[1]
	if got != want {
		t.Fatalf("monitor = %+v, want %+v", got, want)
	}
}

func TestChooseMonitorGeometryUsesPointerMonitor(t *testing.T) {
	monitors := []monitorGeometry{
		{x: 0, y: 0, w: 1920, h: 1080},
		{x: 1920, y: 0, w: 1280, h: 1024},
	}

	got := chooseMonitorGeometry(monitors, 0, 0, false, 2200, 500, true, 0, monitorGeometry{w: 3200, h: 1080})
	want := monitors[1]
	if got != want {
		t.Fatalf("monitor = %+v, want %+v", got, want)
	}
}

func TestComputePositionUsesChosenMonitorWidth(t *testing.T) {
	monitors := []monitorGeometry{
		{x: 0, y: 0, w: 1920, h: 1080},
		{x: 1920, y: 0, w: 1280, h: 1024},
	}

	mon := chooseMonitorGeometry(monitors, 100, 500, true, 0, 0, false, -1, monitorGeometry{w: 3200, h: 1080})
	pos := ComputePosition(mon.w, mon.h, 600, 600, core.PlaceFloatingCentered)
	pos.X += mon.x
	pos.Y += mon.y
	if pos.X != 660 || pos.X+600 > mon.x+mon.w {
		t.Fatalf("popup x range = [%d,%d), want inside HDMI-1 [%d,%d)", pos.X, pos.X+600, mon.x, mon.x+mon.w)
	}
}

func TestChooseMonitorGeometryFallsBackToPrimary(t *testing.T) {
	monitors := []monitorGeometry{
		{x: 0, y: 0, w: 1920, h: 1080},
		{x: 1920, y: 0, w: 1280, h: 1024},
	}

	got := chooseMonitorGeometry(monitors, 0, 0, false, 4000, 500, true, 1, monitorGeometry{w: 3200, h: 1080})
	want := monitors[1]
	if got != want {
		t.Fatalf("monitor = %+v, want %+v", got, want)
	}
}

func TestChooseMonitorGeometryFallsBackToFirstMonitor(t *testing.T) {
	monitors := []monitorGeometry{
		{x: 0, y: 0, w: 1920, h: 1080},
		{x: 1920, y: 0, w: 1280, h: 1024},
	}

	got := chooseMonitorGeometry(monitors, 0, 0, false, 0, 0, false, -1, monitorGeometry{w: 3200, h: 1080})
	want := monitors[0]
	if got != want {
		t.Fatalf("monitor = %+v, want %+v", got, want)
	}
}

func TestChooseMonitorGeometryFallsBackWhenNoMonitors(t *testing.T) {
	fallback := monitorGeometry{w: 3200, h: 1080}
	got := chooseMonitorGeometry(nil, 0, 0, false, 0, 0, false, -1, fallback)
	if got != fallback {
		t.Fatalf("monitor = %+v, want fallback %+v", got, fallback)
	}
}

func TestPointInMonitorExcludesRightAndBottomEdges(t *testing.T) {
	mon := monitorGeometry{x: 10, y: 20, w: 100, h: 50}
	for _, pt := range []struct {
		x      int
		y      int
		inside bool
	}{
		{x: 10, y: 20, inside: true},
		{x: 109, y: 69, inside: true},
		{x: 110, y: 69, inside: false},
		{x: 109, y: 70, inside: false},
		{x: 9, y: 20, inside: false},
		{x: 10, y: 19, inside: false},
	} {
		if got := pointInMonitor(pt.x, pt.y, mon); got != pt.inside {
			t.Fatalf("pointInMonitor(%d,%d) = %v, want %v", pt.x, pt.y, got, pt.inside)
		}
	}
}
