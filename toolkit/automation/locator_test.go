package automation

import (
	"image"
	"testing"

	renderpkg "toolkit/render"
)

func TestFindByText_ReturnsNilWhenNotFound(t *testing.T) {
	loc := NewRegionLocator([]renderpkg.ClickRegion{{
		Bounds:       image.Rect(0, 0, 10, 10),
		EventPayload: "ok",
		Interactive:  true,
	}})
	if got := loc.FindByText("missing"); got != nil {
		t.Fatalf("expected nil, got %+v", *got)
	}
}

func TestFindByText_ReturnsCenterPositionWhenFound(t *testing.T) {
	loc := NewRegionLocator([]renderpkg.ClickRegion{{
		Bounds:       image.Rect(10, 10, 30, 30),
		EventPayload: "Close",
		Interactive:  true,
	}})
	pos := loc.FindByText("Close")
	if pos == nil {
		t.Fatal("expected non-nil position")
	}
	if pos.X != 20 || pos.Y != 20 {
		t.Fatalf("pos=(%d,%d), want (20,20)", pos.X, pos.Y)
	}
}

func TestFindByID_FindsInputRegionByID(t *testing.T) {
	loc := NewRegionLocator([]renderpkg.ClickRegion{{
		Bounds:       image.Rect(0, 0, 100, 20),
		EventPayload: "input:demo-input",
		Interactive:  true,
	}})
	pos := loc.FindByID("demo-input")
	if pos == nil {
		t.Fatal("expected non-nil position")
	}
	if pos.X != 50 || pos.Y != 10 {
		t.Fatalf("pos=(%d,%d), want (50,10)", pos.X, pos.Y)
	}
}
