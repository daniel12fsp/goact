package app

import (
	"context"
	"testing"
	"time"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/signal"
	"toolkit/ui"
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

func TestDiffViewLayoutAllocatesPaneWidths(t *testing.T) {
	left := signal.New("left.txt")
	right := signal.New("right.txt")
	offset := signal.New(0)
	dv := NewDiffView(NewDiffEngine(), left, right, offset, 200)
	dv.diffResult.Set(&DiffResult{
		Lines: []DiffLine{
			{Op: DiffContext, LeftLineNo: 1, RightLineNo: 1, LeftText: "same", RightText: "same"},
			{Op: DiffModified, LeftLineNo: 2, RightLineNo: 2, LeftText: "old value", RightText: "new value"},
		},
	})

	tree, _ := ui.Convert(dv.Render(nil), context.Background(), nil)
	nodes, _ := layout.LayoutNode(&tree.Root, flex.Rect{Width: 960, Height: 200})

	leftPane, ok := findPositionedNode(nodes, render.InstanceKey("diff-pane-left"))
	if !ok {
		t.Fatal("left pane not found")
	}
	rightPane, ok := findPositionedNode(nodes, render.InstanceKey("diff-pane-right"))
	if !ok {
		t.Fatal("right pane not found")
	}

	if leftPane.Rect.Width < 400 || rightPane.Rect.Width < 400 {
		t.Fatalf("pane widths too small: left=%0.1f right=%0.1f", leftPane.Rect.Width, rightPane.Rect.Width)
	}
	if rightPane.Rect.X <= leftPane.Rect.X+leftPane.Rect.Width {
		t.Fatalf("right pane should be after left pane: left=%+v right=%+v", leftPane.Rect, rightPane.Rect)
	}
}

func TestDiffViewMountSamePathsComputesOnce(t *testing.T) {
	left := signal.New("left.txt")
	right := signal.New("right.txt")
	offset := signal.New(0)
	engine := &countingDiffEngine{calls: make(chan struct{}, 2)}
	dv := NewDiffView(engine, left, right, offset, 600)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := dv.Mount(ctx); err != nil {
		t.Fatalf("mount: %v", err)
	}
	select {
	case <-engine.calls:
	case <-time.After(time.Second):
		t.Fatal("expected first diff computation")
	}

	if err := dv.Mount(ctx); err != nil {
		t.Fatalf("second mount: %v", err)
	}
	select {
	case <-engine.calls:
		t.Fatal("same path pair must not recompute on repeated Mount")
	case <-time.After(20 * time.Millisecond):
	}
}

type countingDiffEngine struct {
	calls chan struct{}
}

func (e *countingDiffEngine) Diff(leftPath, rightPath string) (*DiffResult, error) {
	e.calls <- struct{}{}
	return &DiffResult{
		LeftFile:  leftPath,
		RightFile: rightPath,
		Lines: []DiffLine{{
			Op:          DiffContext,
			LeftLineNo:  1,
			RightLineNo: 1,
			LeftText:    "same",
			RightText:   "same",
		}},
	}, nil
}

func (e *countingDiffEngine) DiffDirs(leftDir, rightDir string) (*DiffResult, error) {
	return e.Diff(leftDir, rightDir)
}

func TestDiffViewHandleScrollEvent(t *testing.T) {
	left := signal.New("")
	right := signal.New("")
	offset := signal.New(0)

	dv := NewDiffView(NewDiffEngine(), left, right, offset, 600)
	// 100 lines — enough to scroll.
	lines := make([]DiffLine, 100)
	for i := range lines {
		lines[i] = DiffLine{Op: DiffContext, LeftLineNo: i + 1, RightLineNo: i + 1, LeftText: "x", RightText: "x"}
	}
	dv.diffResult.Set(&DiffResult{Lines: lines})

	// Scroll down via EventScroll.
	dv.HandleEvent(core.Event{
		Type: core.EventScroll,
		Data: core.DragEventData{DY: 60},
	})
	if offset.Get() < 1 {
		t.Fatalf("expected offset > 0 after scroll down, got %d", offset.Get())
	}

	// Scroll up via EventScroll.
	cur := offset.Get()
	dv.HandleEvent(core.Event{
		Type: core.EventScroll,
		Data: core.DragEventData{DY: -30},
	})
	if offset.Get() >= cur {
		t.Fatalf("expected offset < %d after scroll up, got %d", cur, offset.Get())
	}
}

func TestDiffViewRenderProducesLineContent(t *testing.T) {
	left := signal.New("")
	right := signal.New("")
	offset := signal.New(0)

	dv := NewDiffView(NewDiffEngine(), left, right, offset, 600)
	dv.diffResult.Set(&DiffResult{
		Lines: []DiffLine{
			{Op: DiffContext, LeftLineNo: 1, RightLineNo: 1, LeftText: "hello", RightText: "hello"},
			{Op: DiffModified, LeftLineNo: 2, RightLineNo: 2, LeftText: "old", RightText: "new"},
			{Op: DiffRemoved, LeftLineNo: 3, RightLineNo: 0, LeftText: "deleted", RightText: ""},
			{Op: DiffAdded, LeftLineNo: 0, RightLineNo: 3, LeftText: "", RightText: "added"},
		},
	})

	ctx := context.Background()
	tree, _ := ui.Convert(dv.Render(nil), ctx, nil)

	// Left pane should contain "hello", "old", "deleted" lines.
	if !findRenderText(&tree.Root, "hello") {
		t.Error("left pane: context line 'hello' not found in rendered output")
	}
	if !findRenderText(&tree.Root, "old") {
		t.Error("left pane: removed line 'old' not found in rendered output")
	}
	// Right pane should contain "new", "added" lines.
	if !findRenderText(&tree.Root, "new") {
		t.Error("right pane: modified line 'new' not found in rendered output")
	}
	if !findRenderText(&tree.Root, "added") {
		t.Error("right pane: added line 'added' not found in rendered output")
	}
}

func TestDiffViewRenderWithEmptyResultShowsMessage(t *testing.T) {
	left := signal.New("")
	right := signal.New("")
	offset := signal.New(0)

	dv := NewDiffView(NewDiffEngine(), left, right, offset, 600)
	dv.diffResult.Set(&DiffResult{Lines: nil})

	ctx := context.Background()
	tree, _ := ui.Convert(dv.Render(nil), ctx, nil)

	if !findRenderText(&tree.Root, "Files are identical") {
		t.Error("expected 'Files are identical' message for empty diff")
	}
}

func TestDiffViewScrollKeyEvents(t *testing.T) {
	left := signal.New("")
	right := signal.New("")
	offset := signal.New(0)

	dv := NewDiffView(NewDiffEngine(), left, right, offset, 600)
	lines := make([]DiffLine, 100)
	for i := range lines {
		lines[i] = DiffLine{Op: DiffContext, LeftLineNo: i + 1, RightLineNo: i + 1, LeftText: "x", RightText: "x"}
	}
	dv.diffResult.Set(&DiffResult{Lines: lines})

	// j scrolls down.
	dv.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "j"},
	})
	if offset.Get() != 1 {
		t.Fatalf("j key: expected offset 1, got %d", offset.Get())
	}

	// k scrolls up.
	dv.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "k"},
	})
	if offset.Get() != 0 {
		t.Fatalf("k key: expected offset 0, got %d", offset.Get())
	}

	// ArrowDown scrolls down.
	dv.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: keyArrowDown},
	})
	if offset.Get() != 1 {
		t.Fatalf("ArrowDown: expected offset 1, got %d", offset.Get())
	}

	// ArrowUp scrolls up.
	dv.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: keyArrowUp},
	})
	if offset.Get() != 0 {
		t.Fatalf("ArrowUp: expected offset 0, got %d", offset.Get())
	}
}

func findPositionedNode(nodes []layout.PositionedNode, key render.InstanceKey) (layout.PositionedNode, bool) {
	for _, n := range nodes {
		if n.Node.InstanceKey == key {
			return n, true
		}
	}
	return layout.PositionedNode{}, false
}
