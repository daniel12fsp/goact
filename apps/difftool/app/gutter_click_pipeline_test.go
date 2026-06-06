package app

import (
	"context"
	"testing"
	"time"

	"toolkit/core"
	"toolkit/flex"
	toolkitimage "toolkit/image"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/ui"
)

func TestDiffGutterButtonCoordinateClickMergesChunk(t *testing.T) {
	m := NewMeldWithFiles("testdata/file_a.txt", "testdata/file_b.txt", 600)
	m.view.Set(MeldViewDiff)

	vp := flex.Rect{Width: 960, Height: 600}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	imgLoader := toolkitimage.NewLoader(toolkitimage.DefaultProvider(0))

	ui.Convert(m.Render(vp), ctx, imgLoader)
	waitForDiffResult(t, m)

	converted, _ := ui.Convert(m.Render(vp), ctx, imgLoader)
	action := findFirstClickActionByExactText(&converted.Root, "→")
	if action == "" {
		t.Fatal("expected selected chunk to render a left-to-right gutter button")
	}

	_, regions := layout.LayoutNode(&converted.Root, vp)
	var buttonRegion *layout.HitRegion
	for i := range regions {
		if string(regions[i].Action) == action {
			buttonRegion = &regions[i]
			break
		}
	}
	if buttonRegion == nil {
		t.Fatalf("hit region for gutter button action %q not found", action)
	}
	if buttonRegion.Rect.Width <= 0 || buttonRegion.Rect.Height <= 0 {
		t.Fatalf("gutter button hit region is not clickable: %+v", buttonRegion.Rect)
	}
	t.Logf("gutter LR button region: x=%.1f y=%.1f w=%.1f h=%.1f action=%s", buttonRegion.Rect.X, buttonRegion.Rect.Y, buttonRegion.Rect.Width, buttonRegion.Rect.Height, action)

	hits := make([]core.HitResult, len(regions))
	pipeline := core.NewEventPipeline()
	for i, r := range regions {
		target := m.TargetForRegion(r)
		hits[i] = core.HitResult{Target: target, Region: r}
		if r.AutoFocus {
			pipeline.SetAutoFocusTarget(target, true)
		}
	}
	pipeline.UpdateTree(hits)

	if !pipeline.Process([]core.Event{{
		Type: core.EventClick,
		Data: core.PointerEventData{
			X:      buttonRegion.Rect.X + buttonRegion.Rect.Width/2,
			Y:      buttonRegion.Rect.Y + buttonRegion.Rect.Height/2,
			Button: 1,
			Source: "test",
		},
	}}, m) {
		t.Fatal("coordinate click on gutter button was not handled")
	}

	if !m.Diff().State().IsDirtyRight() {
		t.Fatal("coordinate click on LR gutter button did not dirty right buffer")
	}
	if len(m.Diff().State().GetChunks()) != 1 {
		t.Fatalf("coordinate click did not merge selected chunk, chunks=%d (expected 1 remaining)", len(m.Diff().State().GetChunks()))
	}
}

func waitForDiffResult(t *testing.T, m *Meld) {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for m.Diff() == nil || m.Diff().Result().Get() == nil {
		select {
		case <-deadline:
			t.Fatal("timed out waiting for async diff computation")
		default:
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func findFirstClickActionByExactText(rn *render.RenderNode, text string) string {
	if rn == nil {
		return ""
	}
	if rn.Text == text && rn.EventActions != nil {
		if action, ok := rn.EventActions["click"]; ok {
			return string(action)
		}
	}
	for i := range rn.Children {
		if action := findFirstClickActionByExactText(&rn.Children[i], text); action != "" {
			return action
		}
	}
	return ""
}
