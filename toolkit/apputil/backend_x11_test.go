//go:build !wayland

package apputil

import (
	"strings"
	"testing"
)

func TestDefaultBackendSelection(t *testing.T) {
	t.Setenv("UI_TOOLKIT_PNG_OUTPUT", "/tmp/apputil-default.png")
	for _, target := range []string{"auto", "x11", "png"} {
		t.Run(target, func(t *testing.T) {
			backend, err := (defaultDepsBuilder{}).BuildBackend(target)
			if err != nil {
				t.Fatalf("BuildBackend(%q): %v", target, err)
			}
			want := target
			if target == "auto" {
				want = "png"
			}
			if backend.Name() != want {
				t.Errorf("Name() = %q, want %q", backend.Name(), want)
			}
			if err := backend.Close(); err != nil {
				t.Errorf("Close(): %v", err)
			}
		})
	}
}

func TestDefaultBackendRejectsUnknownTarget(t *testing.T) {
	backend, err := (defaultDepsBuilder{}).BuildBackend("unknown")
	if backend != nil || err == nil {
		t.Fatalf("BuildBackend(unknown) = %v, %v; want nil backend and error", backend, err)
	}
	if !strings.Contains(err.Error(), "toolkit/apputil:") || !strings.Contains(err.Error(), "unknown") {
		t.Errorf("error lacks component/target context: %v", err)
	}
}
