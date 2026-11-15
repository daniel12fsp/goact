//go:build wayland && !x11

package monitor

import "testing"

func TestWaylandGetMonitors(t *testing.T) {
	t.Setenv("SWAYSOCK", outputServer(t, `[{"active":true,"name":"DP-1","scale":1.5,"rect":{"width":100,"height":200}}]`, "i3-ipc", 3))
	monitors, err := GetMonitors()
	if err != nil || len(monitors) != 1 || monitors[0].ID != "DP-1" {
		t.Fatalf("monitors = %+v, err = %v", monitors, err)
	}
}

func TestWaylandNeverFallsBack(t *testing.T) {
	t.Setenv("SWAYSOCK", "")
	t.Setenv("I3SOCK", "/unused/i3")
	t.Setenv("PATH", "")
	if _, err := GetMonitors(); err == nil {
		t.Fatal("expected missing SWAYSOCK error, no synthetic or xrandr fallback")
	}
}
