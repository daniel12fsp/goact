package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"toolkit/core"
	"toolkit/flex"
	toolkitimage "toolkit/image"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/ui"
)

type listFakeImageProvider struct {
	loads chan string
}

type listFakeMode struct {
	entries []Entry
}

func (m *listFakeMode) Name() string { return "fake" }

func (m *listFakeMode) Entries() ([]Entry, error) { return m.entries, nil }

func (m *listFakeMode) Execute(Entry) error { return nil }

func (p *listFakeImageProvider) Load(src string) ([]byte, int, int, error) {
	select {
	case p.loads <- src:
	default:
	}
	return []byte{255, 255, 255, 255}, 1, 1, nil
}

func TestResultListHighlightSegmentsDoNotInsertGap(t *testing.T) {
	rl := NewResultList()
	rl.Viewport.Set(flex.Rect{Width: 0, Height: 400})
	rl.SetEntries([]RankedEntry{
		{
			Entry:  Entry{ID: "1", Label: "Zen Browser"},
			Ranges: []MatchRange{{Start: 0, End: 2}},
		},
	})

	ops := resultListDrawOps(t, rl, flex.Rect{Width: 600, Height: 400})
	first, ok := findTextOp(ops, "Ze")
	if !ok {
		t.Fatal("missing highlighted text op")
	}
	second, ok := findTextOp(ops, "n Browser")
	if !ok {
		t.Fatal("missing unhighlighted text op")
	}

	if gap := second.Rect.X - (first.Rect.X + first.Rect.Width); gap != 0 {
		t.Fatalf("highlight segment gap = %.0f, want 0", gap)
	}
	for _, op := range ops {
		if op.Kind == layout.DrawOpRect && op.Rect == first.Rect {
			t.Fatal("highlight text emitted a box rect")
		}
		if op.Kind == layout.DrawOpRect && op.Rect == second.Rect {
			t.Fatal("unhighlighted text emitted a box rect")
		}
	}
}

func TestResultListRendersBadgeOnRight(t *testing.T) {
	rl := NewResultList()
	rl.Viewport.Set(flex.Rect{Width: 0, Height: 400})
	rl.SetEntries([]RankedEntry{{Entry: Entry{ID: "1", Label: "~/projects", Badge: "history"}}})

	ops := resultListDrawOps(t, rl, flex.Rect{Width: 600, Height: 400})
	label, ok := findTextOp(ops, "~/projects")
	if !ok {
		t.Fatal("missing label text op")
	}
	badge, ok := findTextOp(ops, "history")
	if !ok {
		t.Fatal("missing badge text op")
	}
	if badge.Rect.X <= label.Rect.X+label.Rect.Width {
		t.Fatalf("badge x = %.0f, want right of label ending at %.0f", badge.Rect.X, label.Rect.X+label.Rect.Width)
	}
}

func TestResultListOmitsEmptyBadge(t *testing.T) {
	rl := NewResultList()
	rl.Viewport.Set(flex.Rect{Width: 0, Height: 400})
	rl.SetEntries([]RankedEntry{{Entry: Entry{ID: "1", Label: "App"}}})

	ops := resultListDrawOps(t, rl, flex.Rect{Width: 600, Height: 400})
	if _, ok := findTextOp(ops, "history"); ok {
		t.Fatal("empty badge emitted history text op")
	}
	if _, ok := findTextOp(ops, "miniapp"); ok {
		t.Fatal("empty badge emitted miniapp text op")
	}
}

func TestResultListPreloadsOffscreenIcons(t *testing.T) {
	provider := &listFakeImageProvider{loads: make(chan string, 4)}
	toolkitimage.SetDefaultProvider(provider)
	defer toolkitimage.SetDefaultProvider(nil)

	const offscreenIcon = "offscreen.png"
	rl := NewResultList()
	rl.Viewport.Set(flex.Rect{Width: 0, Height: 36})
	rl.SetEntries([]RankedEntry{
		{Entry: Entry{ID: "1", Label: "Visible"}},
		{Entry: Entry{ID: "2", Label: "Offscreen", Icon: offscreenIcon}},
	})

	select {
	case got := <-provider.loads:
		if got != offscreenIcon {
			t.Fatalf("loaded icon = %q, want %q", got, offscreenIcon)
		}
	case <-time.After(time.Second):
		t.Fatal("offscreen icon was not preloaded")
	}

	rl.MoveSelection(1)
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		ops := resultListDrawOps(t, rl, flex.Rect{Width: 600, Height: 36})
		for _, op := range ops {
			if op.Kind == layout.DrawOpImage {
				return
			}
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("offscreen row rendered without preloaded image op")
}

func TestResultListBoundsInitialIconPreload(t *testing.T) {
	provider := &listFakeImageProvider{loads: make(chan string, 32)}
	toolkitimage.SetDefaultProvider(provider)
	defer toolkitimage.SetDefaultProvider(nil)

	rl := NewResultList()
	rl.Viewport.Set(flex.Rect{Width: 0, Height: resultRowHeight})

	preloadLimit := 1 + iconPreloadBufferRows
	entries := make([]RankedEntry, preloadLimit+1)
	for i := range entries {
		icon := fmt.Sprintf("icon-%d.png", i)
		entries[i] = RankedEntry{Entry: Entry{ID: fmt.Sprintf("%d", i), Label: fmt.Sprintf("Item %d", i), Icon: icon}}
	}
	rl.SetEntries(entries)

	for i := 0; i < preloadLimit; i++ {
		if _, ok := rl.iconCache[entries[i].Icon]; !ok {
			t.Fatalf("icon %d was not preloaded", i)
		}
	}
	distantIcon := entries[preloadLimit].Icon
	if _, ok := rl.iconCache[distantIcon]; ok {
		t.Fatalf("distant offscreen icon %q was preloaded", distantIcon)
	}

	rl.MoveSelection(preloadLimit)
	_ = resultListDrawOps(t, rl, flex.Rect{Width: 600, Height: resultRowHeight})
	if _, ok := rl.iconCache[distantIcon]; !ok {
		t.Fatalf("newly visible icon %q was not loaded on render", distantIcon)
	}
}

func resultListDrawOps(t *testing.T, rl *ResultList, vp flex.Rect) []layout.DrawOp {
	t.Helper()
	tree, _ := ui.Convert(rl.Render(nil), context.Background(), nil, nil)
	positioned, _ := layout.LayoutNode(&tree.Root, vp)
	return layout.BuildDrawOps(positioned)
}

func resultListTreeAndRegions(t *testing.T, rl *ResultList, vp flex.Rect) (render.RenderTree, []layout.HitRegion) {
	t.Helper()
	tree, _ := ui.Convert(rl.Render(nil), context.Background(), nil, nil)
	_, regions := layout.LayoutNode(&tree.Root, vp)
	return tree, regions
}

func findTextOp(ops []layout.DrawOp, text string) (layout.DrawOp, bool) {
	for _, op := range ops {
		if op.Kind == layout.DrawOpText && op.Data == text {
			return op, true
		}
	}
	return layout.DrawOp{}, false
}

func findScrollbarOp(ops []layout.DrawOp) (layout.DrawOp, bool) {
	for _, op := range ops {
		if op.Kind == layout.DrawOpRect && op.InstanceKey == "search-tower:scrollbar:thumb" {
			return op, true
		}
	}
	return layout.DrawOp{}, false
}

func findScrollbarTrackOp(ops []layout.DrawOp) (layout.DrawOp, bool) {
	for _, op := range ops {
		if op.Kind == layout.DrawOpRect && op.InstanceKey == "search-tower:scrollbar" {
			return op, true
		}
	}
	return layout.DrawOp{}, false
}

func TestResultListScrollbarVisibleWhenOverflow(t *testing.T) {
	// 20 entries at rowHeight=36 -> 720px. ViewHeight=200 -> ~5 visible rows.
	rl := NewResultList()
	rl.Viewport.Set(flex.Rect{Width: 0, Height: 200})
	entries := make([]RankedEntry, 20)
	for i := range entries {
		entries[i] = RankedEntry{Entry: Entry{ID: fmt.Sprintf("%d", i), Label: fmt.Sprintf("Item %d", i)}}
	}
	rl.SetEntries(entries)

	ops := resultListDrawOps(t, rl, flex.Rect{Width: 600, Height: 200})
	_, ok := findScrollbarOp(ops)
	if !ok {
		t.Fatal("scrollbar thumb rect missing when list overflows")
	}
	_, ok = findScrollbarTrackOp(ops)
	if !ok {
		t.Fatal("scrollbar track rect missing when list overflows")
	}
}

func TestResultListScrollbarHiddenWhenFit(t *testing.T) {
	// 3 entries at rowHeight=36 -> 108px. ViewHeight=400 -> all fit.
	rl := NewResultList()
	rl.Viewport.Set(flex.Rect{Width: 0, Height: 400})
	entries := make([]RankedEntry, 3)
	for i := range entries {
		entries[i] = RankedEntry{Entry: Entry{ID: fmt.Sprintf("%d", i), Label: fmt.Sprintf("Item %d", i)}}
	}
	rl.SetEntries(entries)

	ops := resultListDrawOps(t, rl, flex.Rect{Width: 600, Height: 400})
	_, ok := findScrollbarOp(ops)
	if ok {
		t.Fatal("scrollbar thumb rect present when list fits viewport")
	}
}

func TestResultListSingleEntryDoesNotStretchRow(t *testing.T) {
	rl := NewResultList()
	rl.Viewport.Set(flex.Rect{Width: 0, Height: 400})
	rl.SetEntries([]RankedEntry{{Entry: Entry{ID: "1", Label: "Only App"}}})

	_, regions := resultListTreeAndRegions(t, rl, flex.Rect{Width: 600, Height: 400})
	rowRects := make([]flex.Rect, 0, 1)
	for _, region := range regions {
		if _, ok := region.EventActions["click"]; ok {
			rowRects = append(rowRects, region.Rect)
		}
	}
	if len(rowRects) != 1 {
		t.Fatalf("clickable row regions = %d, want 1", len(rowRects))
	}
	if rowRects[0].Height != resultRowHeight {
		t.Fatalf("single row height = %.0f, want %.0f", rowRects[0].Height, float64(resultRowHeight))
	}
}

func TestResultListScrollbarUpdatesOnMove(t *testing.T) {
	rl := NewResultList()
	rl.Viewport.Set(flex.Rect{Width: 0, Height: 72})
	entries := make([]RankedEntry, 10)
	for i := range entries {
		entries[i] = RankedEntry{Entry: Entry{ID: fmt.Sprintf("%d", i), Label: fmt.Sprintf("Item %d", i)}}
	}
	rl.SetEntries(entries)

	// At selection 0, scrollOff=0 -> thumb at top.
	ops := resultListDrawOps(t, rl, flex.Rect{Width: 600, Height: 72})
	topThumb, _ := findScrollbarOp(ops)

	// Move down 5 times to force scrolling.
	for range 5 {
		rl.MoveSelection(1)
	}
	ops = resultListDrawOps(t, rl, flex.Rect{Width: 600, Height: 72})
	movedThumb, ok := findScrollbarOp(ops)
	if !ok {
		t.Fatal("scrollbar thumb missing after move")
	}
	if topThumb.Rect.Y >= movedThumb.Rect.Y {
		t.Errorf("thumb did not move down after scroll: was Y=%.0f, now Y=%.0f", topThumb.Rect.Y, movedThumb.Rect.Y)
	}
}

func TestResultListRowContentSizing(t *testing.T) {
	rl := NewResultList()
	rl.Viewport.Set(flex.Rect{Width: 0, Height: 400})
	row := rl.renderRow(0, RankedEntry{Entry: Entry{ID: "1", Label: "App", Description: "Useful app"}}, false)
	if len(row.Children) < 5 {
		t.Fatalf("row children = %d, want accent + icon + text block", len(row.Children))
	}
	icon := row.Children[2].(*ui.Node)
	textBlock := row.Children[4].(*ui.Node)
	if icon.Item == nil || textBlock.Item == nil {
		t.Fatal("row content missing flex item sizing")
	}
	if icon.Item.Height != resultIconFrameSize {
		t.Fatalf("icon frame height = %.0f, want %.0f", icon.Item.Height, float64(resultIconFrameSize))
	}
	if textBlock.Item.Height != resultTextBlockH {
		t.Fatalf("text block height = %.0f, want %.0f", textBlock.Item.Height, float64(resultTextBlockH))
	}
}

func TestResultListHideIconsOmitsIconColumn(t *testing.T) {
	rl := NewResultList()
	rl.SetShowIcons(false)
	row := rl.renderRow(0, RankedEntry{Entry: Entry{ID: "1", Label: "~/projects", Description: "path"}}, false)

	for _, child := range row.Children {
		node, ok := child.(*ui.Node)
		if !ok || node.Item == nil {
			continue
		}
		if node.Item.Width == resultIconFrameSize && node.Item.Height == resultIconFrameSize {
			t.Fatal("hidden-icons row rendered an icon frame")
		}
	}
}

func TestResultListWheelScrollsBrowserStepAndClamps(t *testing.T) {
	rl := NewResultList()
	rl.Viewport.Set(flex.Rect{Width: 0, Height: 72})
	entries := make([]RankedEntry, 10)
	for i := range entries {
		entries[i] = RankedEntry{Entry: Entry{ID: fmt.Sprintf("%d", i), Label: fmt.Sprintf("Item %d", i)}}
	}
	rl.SetEntries(entries)

	tree, regions := resultListTreeAndRegions(t, rl, flex.Rect{Width: 600, Height: 72})
	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		hits[i] = core.HitResult{Target: render.InstanceKey(listKey), Region: r}
	}
	pipeline := core.NewEventPipeline()
	pipeline.SetHandlerMap(tree.HandlerMap)
	pipeline.UpdateTree(hits)

	pipeline.Process([]core.Event{{
		Type: core.EventScroll,
		Data: core.PointerEventData{X: 8, Y: 8, Button: 5},
	}}, render.InstanceKey(listKey))
	if rl.scrollOff != scrollWheelRows {
		t.Fatalf("scroll offset after wheel down = %d, want %d", rl.scrollOff, scrollWheelRows)
	}

	for range 10 {
		pipeline.Process([]core.Event{{
			Type: core.EventScroll,
			Data: core.PointerEventData{X: 8, Y: 8, Button: 5},
		}}, render.InstanceKey(listKey))
	}
	if rl.scrollOff != rl.maxScrollOffset() {
		t.Fatalf("scroll offset after repeated wheel down = %d, want max %d", rl.scrollOff, rl.maxScrollOffset())
	}
}

func TestAppRenderUpdatesListViewportHeight(t *testing.T) {
	st := newInternalTestApp(t, &listFakeMode{entries: []Entry{{ID: "1", Label: "App"}}})
	st.Render(flex.Rect{Width: 600, Height: 600})
	// List height = total - chrome - input bar - section heading.
	want := float64(600 - headerHeight - footerHeight - 2*dividerHeight - inputBarHeight - resultSectionHeight)
	if st.List.Viewport.Get().Height != want {
		t.Fatalf("list view height = %.0f, want %.0f", st.List.Viewport.Get().Height, want)
	}
}

func TestAppRenderHidesListIconsInPathMode(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.WriteFile(filepath.Join(home, "note.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	st := newInternalTestApp(t, &listFakeMode{entries: []Entry{{ID: "cmd", Label: "Run"}}})
	st.lockedCommand = Entry{ID: "cmd", Label: "Run"}
	st.mode.Set(modePath)
	st.Input.SetText("~/")
	st.rebuildFiltered()
	st.Render(flex.Rect{Width: 600, Height: 600})

	if st.List.showIcons {
		t.Fatal("path mode rendered with list icons enabled")
	}
}

func TestResultListCalcRowRendersTwoLineText(t *testing.T) {
	rl := NewResultList()
	rl.Viewport.Set(flex.Rect{Width: 0, Height: 400})
	rl.SetEntries([]RankedEntry{{
		Entry: Entry{ID: "calc:1+1", Label: "1+1", Meta: "2", Kind: kindCalc},
	}})

	ops := resultListDrawOps(t, rl, flex.Rect{Width: 600, Height: 400})
	// The calc row emits one text op carrying both lines, proving the row uses a
	// single multi-line leaf rather than two separate single-line nodes.
	if _, ok := findTextOp(ops, "1+1\n2"); !ok {
		t.Fatalf("missing two-line calc text op; got %d text ops", countTextOps(ops))
	}
}

func countTextOps(ops []layout.DrawOp) int {
	n := 0
	for _, op := range ops {
		if op.Kind == layout.DrawOpText {
			n++
		}
	}
	return n
}
