//go:build !nox11

package tray

import (
	"errors"
	"testing"

	"github.com/BurntSushi/xgb/xproto"
)

func TestGetTrayAtomWithoutConnectionReturnsError(t *testing.T) {
	h := NewHost(16, 0, 36)

	_, err := h.getTrayAtom()
	if !errors.Is(err, ErrNoX11Connection) {
		t.Fatalf("getTrayAtom error = %v, want ErrNoX11Connection", err)
	}
}

func TestHandleSelectionClearUsesCachedAtomWithoutConnection(t *testing.T) {
	h := NewHost(16, 0, 36)
	h.trayAtom = xproto.Atom(123)
	h.owning = true

	h.handleSelectionClear(xproto.SelectionClearEvent{Selection: xproto.Atom(123)})

	if h.owning {
		t.Fatal("owning = true, want false after matching SelectionClear")
	}
}

func TestHandleSelectionClearIgnoresOtherSelectionWithoutConnection(t *testing.T) {
	h := NewHost(16, 0, 36)
	h.trayAtom = xproto.Atom(123)
	h.owning = true

	h.handleSelectionClear(xproto.SelectionClearEvent{Selection: xproto.Atom(456)})

	if !h.owning {
		t.Fatal("owning = false, want true after non-matching SelectionClear")
	}
}

func TestStoppedHostHandlersIgnoreX11EventsWithoutConnection(t *testing.T) {
	h := NewHost(16, 0, 36)
	h.trayAtom = xproto.Atom(123)
	h.atoms = map[string]xproto.Atom{AtomNetSystemTrayOpcode: xproto.Atom(456)}
	h.ownerWindow = xproto.Window(10)
	h.barWindow = xproto.Window(20)
	h.icons = iconList{newTrayIcon(xproto.Window(30), "icon")}

	h.handleEvent(xproto.ClientMessageEvent{Type: xproto.Atom(456), Window: xproto.Window(10)})
	h.handleEvent(xproto.ConfigureRequestEvent{Window: xproto.Window(30)})
	h.handleEvent(xproto.ReparentNotifyEvent{Window: xproto.Window(30), Parent: xproto.Window(99)})
	h.handleEvent(xproto.DestroyNotifyEvent{Window: xproto.Window(30)})
	h.handleEvent(xproto.SelectionClearEvent{Selection: xproto.Atom(123)})
}

func TestDockIconIgnoredWithoutConnection(t *testing.T) {
	h := NewHost(16, 0, 36)
	h.started = true
	h.owning = true
	h.barWindow = xproto.Window(20)

	h.dockIcon(xproto.Window(30))

	if len(h.icons) != 0 {
		t.Fatalf("icons len = %d, want 0", len(h.icons))
	}
}
