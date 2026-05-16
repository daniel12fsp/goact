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

func TestFindByID_FindsByExactPayload(t *testing.T) {
	loc := NewRegionLocator([]renderpkg.ClickRegion{{
		Bounds:       image.Rect(0, 0, 50, 50),
		EventPayload: "my-btn",
		Interactive:  true,
	}})
	pos := loc.FindByID("my-btn")
	if pos == nil {
		t.Fatal("expected non-nil position")
	}
	if pos.X != 25 || pos.Y != 25 {
		t.Fatalf("pos=(%d,%d), want (25,25)", pos.X, pos.Y)
	}
}

func TestFindByID_NilReceiver(t *testing.T) {
	var loc *RegionLocator
	if pos := loc.FindByID("x"); pos != nil {
		t.Error("expected nil")
	}
}

func TestFindByID_EmptyID(t *testing.T) {
	loc := NewRegionLocator([]renderpkg.ClickRegion{{
		Bounds:       image.Rect(0, 0, 10, 10),
		EventPayload: "test",
		Interactive:  true,
	}})
	if pos := loc.FindByID(""); pos != nil {
		t.Error("expected nil")
	}
}

func TestFindByText_NilReceiver(t *testing.T) {
	var loc *RegionLocator
	if pos := loc.FindByText("x"); pos != nil {
		t.Error("expected nil")
	}
}

func TestFindByText_EmptyText(t *testing.T) {
	loc := NewRegionLocator([]renderpkg.ClickRegion{{
		Bounds:       image.Rect(0, 0, 10, 10),
		EventPayload: "test",
		Interactive:  true,
	}})
	if pos := loc.FindByText(""); pos != nil {
		t.Error("expected nil")
	}
}
