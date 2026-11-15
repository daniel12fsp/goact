//go:build wayland && !x11

package apputil

import (
	"strings"
	"testing"
)

func TestWaylandBackendSelection(t *testing.T) {
	// Auto must not consult X11 or PNG environment detection in this composition.
	t.Setenv("DISPLAY", ":invalid")
	t.Setenv("WAYLAND_DISPLAY", "missing-compositor")
	t.Setenv("UI_TOOLKIT_PNG_OUTPUT", "/tmp/apputil-wayland.png")
	for _, target := range []string{"", "auto", "wayland", "png"} {
		t.Run(target, func(t *testing.T) {
			builder := defaultDepsBuilder{}
			backend, err := builder.BuildBackend(target)
			if err != nil {
				t.Fatalf("BuildBackend(%q): %v", target, err)
			}
			want := "wayland"
			if target == "png" {
				want = "png"
			}
			if backend.Name() != want {
				t.Errorf("Name() = %q, want %q", backend.Name(), want)
			}
			other, err := builder.BuildBackend(target)
			if err != nil {
				t.Fatalf("second BuildBackend(%q): %v", target, err)
			}
			if backend == other {
				t.Error("BuildBackend must return independent instances")
			}
			for _, instance := range []interface{ Close() error }{backend, other} {
				if err := instance.Close(); err != nil {
					t.Errorf("Close(): %v", err)
				}
			}
		})
	}
}

func TestWaylandBackendRejectsUnsupportedTargets(t *testing.T) {
	for _, target := range []string{"x11", "unknown"} {
		t.Run(target, func(t *testing.T) {
			backend, err := (defaultDepsBuilder{}).BuildBackend(target)
			if backend != nil || err == nil {
				t.Fatalf("BuildBackend(%q) = %v, %v; want nil backend and error", target, backend, err)
			}
			if !strings.Contains(err.Error(), "toolkit/apputil:") || !strings.Contains(err.Error(), target) {
				t.Errorf("error lacks component/target context: %v", err)
			}
		})
	}
}
