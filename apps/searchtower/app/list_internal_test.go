package app

import (
	"context"
	"testing"
	"time"

	"toolkit/flex"
	toolkitimage "toolkit/image"
	"toolkit/layout"
	"toolkit/ui"
)

type listFakeImageProvider struct {
	loads chan string
}

func (p *listFakeImageProvider) Load(src string) ([]byte, int, int, error) {
	select {
	case p.loads <- src:
	default:
	}
	return []byte{255, 255, 255, 255}, 1, 1, nil
}

func TestResultListHighlightSegmentsDoNotInsertGap(t *testing.T) {
	rl := NewResultList(400)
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

func TestResultListPreloadsOffscreenIcons(t *testing.T) {
	provider := &listFakeImageProvider{loads: make(chan string, 4)}
	toolkitimage.SetDefaultProvider(provider)
	defer toolkitimage.SetDefaultProvider(nil)

	const offscreenIcon = "offscreen.png"
	rl := NewResultList(36)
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

func resultListDrawOps(t *testing.T, rl *ResultList, vp flex.Rect) []layout.DrawOp {
	t.Helper()
	tree, _ := ui.Convert(rl.Render(nil), context.Background(), nil)
	positioned, _ := layout.LayoutNode(&tree.Root, vp)
	return layout.BuildDrawOps(positioned)
}

func findTextOp(ops []layout.DrawOp, text string) (layout.DrawOp, bool) {
	for _, op := range ops {
		if op.Kind == layout.DrawOpText && op.Data == text {
			return op, true
		}
	}
	return layout.DrawOp{}, false
}
