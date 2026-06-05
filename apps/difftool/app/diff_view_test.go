package app

import (
	"testing"

	"toolkit/signal"
)

func TestDiffViewScroll(t *testing.T) {
	left := signal.New("")
	right := signal.New("")
	offset := signal.New(0)

	dv := NewDiffView(NewDiffEngine(), left, right, offset, 600)
	// Set up a result with enough lines to scroll.
	lines := make([]DiffLine, 100)
	for i := range lines {
		lines[i] = DiffLine{Op: DiffContext, LeftLineNo: i + 1, RightLineNo: i + 1}
	}
	dv.diffResult.Set(&DiffResult{Lines: lines})

	// Scroll down
	dv.ScrollBy(5)
	if offset.Get() != 5 {
		t.Fatalf("expected offset 5, got %d", offset.Get())
	}

	// Scroll up
	dv.ScrollBy(-3)
	if offset.Get() != 2 {
		t.Fatalf("expected offset 2, got %d", offset.Get())
	}

	// Scroll below zero should clamp
	dv.ScrollBy(-5)
	if offset.Get() != 0 {
		t.Fatalf("expected offset 0, got %d", offset.Get())
	}
}

func TestDiffViewScrollPastEnd(t *testing.T) {
	left := signal.New("")
	right := signal.New("")
	offset := signal.New(0)
	result := signal.New[*DiffResult](&DiffResult{
		Lines: []DiffLine{
			{Op: DiffContext, LeftLineNo: 1, RightLineNo: 1, LeftText: "a", RightText: "a"},
			{Op: DiffContext, LeftLineNo: 2, RightLineNo: 2, LeftText: "b", RightText: "b"},
		},
	})

	dv := NewDiffView(NewDiffEngine(), left, right, offset, 600)
	dv.diffResult = result

	// 2 lines, viewport=600, lineHeight=20 -> visible=30, maxOffset=0
	dv.ScrollBy(10)
	if offset.Get() != 0 {
		t.Fatalf("expected clamped to 0, got %d", offset.Get())
	}
}

func TestDiffViewHunkNavigationEmpty(t *testing.T) {
	left := signal.New("")
	right := signal.New("")
	offset := signal.New(0)

	dv := NewDiffView(NewDiffEngine(), left, right, offset, 600)
	// No result yet — jumps should be no-ops.
	dv.jumpNextHunk()
	dv.jumpPrevHunk()
}
