package x11

import (
	"testing"

	"github.com/jezek/xgb"
	display "ui_toolkit/displayer"
)

func TestComputeStrutPartial_Top(t *testing.T) {
	got := computeStrutPartial(PositionTop, 100, 20, 10, 0)
	if got[2] != 20 || got[8] != 10 || got[9] != 109 {
		t.Fatalf("unexpected top strut partial: %v", got)
	}
}

func TestComputeStrut_Left(t *testing.T) {
	got := computeStrut(PositionLeft, 30, 200, 0, 5)
	if len(got) != 4 {
		t.Fatalf("expected 4 entries, got %d", len(got))
	}
	if got[0] != 30 || got[1] != 0 || got[2] != 0 || got[3] != 0 {
		t.Fatalf("unexpected left strut: %v", got)
	}
}

func TestX11BarSurfaceGetWindow_RegistersEventHook(t *testing.T) {
	backend := &X11Backend{}
	surface := &X11BarSurface{backend: backend}

	hookCalled := false
	winAny := surface.GetWindow()
	registrar, ok := winAny.(interface{ RegisterTrayEventHandler(func(xgb.Event) bool) })
	if !ok {
		t.Fatal("window handle does not implement tray event registration")
	}

	registrar.RegisterTrayEventHandler(func(xgb.Event) bool {
		hookCalled = true
		return true
	})

	if backend.eventHook == nil {
		t.Fatal("expected backend event hook to be set")
	}
	backend.eventHook(nil)
	if !hookCalled {
		t.Fatal("expected registered hook to be invoked")
	}
}

func TestComputeStrutPartial_UsesAllPositions(t *testing.T) {
	cases := []display.Position{PositionTop, PositionBottom, PositionLeft, PositionRight}
	for _, pos := range cases {
		got := computeStrutPartial(pos, 50, 10, 1, 2)
		if len(got) != 12 {
			t.Fatalf("position %v: expected 12 entries, got %d", pos, len(got))
		}
	}
}
