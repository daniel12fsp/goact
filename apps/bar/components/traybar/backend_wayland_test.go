//go:build wayland && !x11

package traybar

import (
	"context"
	"reflect"
	"testing"
)

func TestWaylandBackendSelection(t *testing.T) {
	component := (Def{}).NewComponent()
	m, ok := component.(*Module)
	backendExpect(t, ok, "unexpected component")
	_, ok = m.backend.(*sessionBackend)
	backendExpect(t, ok, "Wayland component did not select SNI")
	backend := defaultBackend()
	backendExpect(t, len(backend.Items()) == 0, "unstarted backend has icons")
	backendExpect(t, backend.Activate(context.Background(), "missing", 0, 0) != nil, "unstarted activation accepted")
	if err := backend.Close(); err != nil {
		t.Fatal(err)
	}
	legacy := backendModule(nil)
	backendExpect(t, legacy.backend == nil, "explicit XEmbed fallback changed")
}

func TestWaylandIconRoots(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "/custom/data")
	t.Setenv("XDG_DATA_DIRS", "/one::/two")
	want := []string{"/custom/data/icons", "/one/icons", "/one/pixmaps", "/two/icons", "/two/pixmaps"}
	backendExpect(t, reflect.DeepEqual(iconRoots(), want), "XDG roots incorrect")
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("XDG_DATA_DIRS", "")
	backendExpect(t, len(iconRoots()) == 5, "default icon roots missing")
}
