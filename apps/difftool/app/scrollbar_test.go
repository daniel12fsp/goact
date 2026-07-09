package app

import (
	"context"
	"fmt"
	"testing"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/ui"
)

func TestMeldDiffViewUsesSharedScrollbar(t *testing.T) {
	m := newTestAppWithResult(t, &DiffResult{Lines: makeScrollbarDiffLines(100)})
	_, regions := renderMeldForScrollbarTest(t, m)
	if findRegionByKey(regions, "difftool:scrollbar:thumb") == nil {
		t.Fatal("missing shared scrollbar thumb in difftool diff view")
	}
}

func TestMeldScrollbarTrackClickPagesDown(t *testing.T) {
	m := newTestAppWithResult(t, &DiffResult{Lines: makeScrollbarDiffLines(100)})
	tree, regions := renderMeldForScrollbarTest(t, m)
	trackAfter := findRegionByKey(regions, "difftool:scrollbar:track-after")
	if trackAfter == nil {
		t.Fatal("missing scrollbar track-after region")
	}

	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		hits[i] = core.HitResult{Target: r.InstanceKey, Region: r}
	}
	pipeline := core.NewEventPipeline()
	pipeline.SetHandlerMap(tree.HandlerMap)
	pipeline.UpdateTree(hits)

	pipeline.Process([]core.Event{{
		Type: core.EventClick,
		Data: core.PointerEventData{
			X:      trackAfter.Rect.X + trackAfter.Rect.Width/2,
			Y:      trackAfter.Rect.Y + trackAfter.Rect.Height/2,
			Button: 1,
			Source: "test",
		},
	}}, render.InstanceKey("meld"))

	want := m.visibleLines()
	if m.Offset().Get() != want {
		t.Fatalf("offset after scrollbar page-down = %d, want %d", m.Offset().Get(), want)
	}
}

func renderMeldForScrollbarTest(t *testing.T, m *App) (render.RenderTree, []layout.HitRegion) {
	t.Helper()
	vp := flex.Rect{Width: 1280, Height: 720}
	tree, _ := ui.Convert(m.Render(vp), context.Background(), nil, nil)
	_, regions := layout.LayoutNode(&tree.Root, vp)
	return tree, regions
}

func makeScrollbarDiffLines(n int) []DiffLine {
	lines := make([]DiffLine, n)
	for i := range lines {
		lines[i] = DiffLine{
			Op:          DiffContext,
			LeftLineNo:  i + 1,
			RightLineNo: i + 1,
			LeftText:    fmt.Sprintf("line %d", i+1),
			RightText:   fmt.Sprintf("line %d", i+1),
		}
	}
	return lines
}

// TestMeldScrollActionCallbacks verifies the scrollDown/scrollUp action entry
// points (wired as the diff view's onScrollDown/onScrollUp callbacks) move the
// offset by exactly one line in each direction.
func TestMeldScrollActionCallbacks(t *testing.T) {
	m := newTestAppWithResult(t, &DiffResult{Lines: makeScrollbarDiffLines(100)})
	renderMeldForScrollbarTest(t, m)

	m.scrollDown()
	if m.Offset().Get() != 1 {
		t.Fatalf("scrollDown: offset = %d, want 1", m.Offset().Get())
	}
	m.scrollUp()
	if m.Offset().Get() != 0 {
		t.Fatalf("scrollUp: offset = %d, want 0", m.Offset().Get())
	}
}

func findRegionByKey(regions []layout.HitRegion, key render.InstanceKey) *layout.HitRegion {
	for i := range regions {
		if regions[i].InstanceKey == key {
			return &regions[i]
		}
	}
	return nil
}
