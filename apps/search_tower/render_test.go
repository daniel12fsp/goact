package searchtower

import (
	"testing"

	"toolkit/apputil"
)

// The launcher consumes the same lifecycle/provider interface on every backend.
var _ apputil.AppRuntime = (*Runtime)(nil)

func TestLauncherWindowContract(t *testing.T) {
	rt := NewRuntime(DefaultConfig(), nil, nil)
	root := rt.RuntimeRoot()
	// A bar role reserves screen space and disables Wayland keyboard input.
	// Request a normal window; each backend owns placement and focus policy.
	if got := root.GetProp("windowRole"); got != "normal" {
		t.Fatalf("window role = %v, want normal launcher", got)
	}
	if got := root.GetProp("backendTarget"); got != nil {
		t.Fatalf("application must not select a platform backend: %v", got)
	}
	if radius := root.GetProp("windowRadius"); radius != 12 {
		t.Fatalf("launcher window radius = %v, want transparent 12px corners", radius)
	}
	width, height, center := rt.RuntimeWindowGeometry(nil)
	if width != root.GetProp("width") || height != root.GetProp("height") || !center {
		t.Fatalf("launcher geometry = %dx%d center=%v", width, height, center)
	}
}
