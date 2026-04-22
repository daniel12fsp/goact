package ui

import (
	"testing"

	"my_bar/internal/ui_toolkit/flex"
)

func TestSelectChildRect_UsesPerChildLayoutRect(t *testing.T) {
	parent := flex.Rect{X: 10, Y: 5, W: 300, H: 40}
	layout := []flex.Rect{
		{X: 10, Y: 5, W: 80, H: 40},
		{X: 90, Y: 5, W: 120, H: 40},
		{X: 210, Y: 5, W: 100, H: 40},
	}

	second := selectChildRect(layout, 1, parent)
	if second != layout[1] {
		t.Fatalf("expected second rect %+v, got %+v", layout[1], second)
	}

	third := selectChildRect(layout, 2, parent)
	if third != layout[2] {
		t.Fatalf("expected third rect %+v, got %+v", layout[2], third)
	}
}

func TestSelectChildRect_FallsBackToParentBounds(t *testing.T) {
	parent := flex.Rect{X: 0, Y: 0, W: 800, H: 30}
	layout := []flex.Rect{{X: 1, Y: 2, W: 3, H: 4}}

	fallback := selectChildRect(layout, 3, parent)
	if fallback != parent {
		t.Fatalf("expected fallback rect %+v, got %+v", parent, fallback)
	}
}

func TestRenderBounds_UsesWindowExtents(t *testing.T) {
	r := &Renderer{
		windows: []WindowInfo{
			{Rect: flex.Rect{X: 20, Y: 0, W: 200, H: 20}},
			{Rect: flex.Rect{X: 850, Y: 5, W: 120, H: 25}},
		},
	}

	w, h := r.renderBounds()
	if w != 970 {
		t.Fatalf("expected width 970 from max X+W, got %d", w)
	}
	if h != 30 {
		t.Fatalf("expected height 30 from max Y+H, got %d", h)
	}
}
