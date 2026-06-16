package main

import (
	"context"
	"strconv"
	"testing"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/ui"
)

func buildHits(regions []layout.HitRegion) []core.HitResult {
	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		hits[i] = core.HitResult{Target: r.InstanceKey, Region: r}
	}
	return hits
}

// findCountText walks the render tree and returns the Text field of the
// first KindText node whose content is a valid integer.
func findCountText(n *render.RenderNode) string {
	if n.Kind == render.KindText {
		if _, err := strconv.Atoi(n.Text); err == nil {
			return n.Text
		}
	}
	for i := range n.Children {
		if t := findCountText(&n.Children[i]); t != "" {
			return t
		}
	}
	return ""
}

func setupPipeline(app *App, vp flex.Rect) (*core.EventPipeline, []layout.HitRegion) {
	node := app.Render(vp)
	tree, _ := ui.Convert(node, context.Background(), nil, nil)
	_, regions := layout.LayoutNode(&tree.Root, vp)

	hits := buildHits(regions)
	pipeline := core.NewEventPipeline()
	pipeline.SetHandlerMap(tree.HandlerMap)
	pipeline.UpdateTree(hits)
	pipeline.PropagateStatus(&tree.Root)
	pipeline.PropagateFocus(&tree.Root)
	return pipeline, regions
}

func findRegion(regions []layout.HitRegion, key render.InstanceKey) *layout.HitRegion {
	for i := range regions {
		if regions[i].InstanceKey == key {
			return &regions[i]
		}
	}
	return nil
}

func TestClickIncrement(t *testing.T) {
	app := New()
	vp := flex.Rect{Width: 640, Height: 480}

	pipeline, regions := setupPipeline(app, vp)
	incRegion := findRegion(regions, "sample:increment-button")
	if incRegion == nil {
		t.Fatal("increment button region not found")
	}

	pipeline.Process([]core.Event{{
		Type: core.EventClick,
		Data: core.PointerEventData{
			X:      incRegion.Rect.X + incRegion.Rect.Width/2,
			Y:      incRegion.Rect.Y + incRegion.Rect.Height/2,
			Button: 1,
			Source: "test",
		},
	}}, render.InstanceKey("sample-screen"))

	// Re-render and check the count text in the new tree.
	node := app.Render(vp)
	tree, _ := ui.Convert(node, context.Background(), nil, nil)
	countText := findCountText(&tree.Root)
	if countText != "1" {
		t.Fatalf("count text after increment click = %q, want %q", countText, "1")
	}
}

func TestClickDecrement(t *testing.T) {
	app := New()
	vp := flex.Rect{Width: 640, Height: 480}

	pipeline, regions := setupPipeline(app, vp)
	decRegion := findRegion(regions, "sample:decrement-button")
	if decRegion == nil {
		t.Fatal("decrement button region not found")
	}

	pipeline.Process([]core.Event{{
		Type: core.EventClick,
		Data: core.PointerEventData{
			X:      decRegion.Rect.X + decRegion.Rect.Width/2,
			Y:      decRegion.Rect.Y + decRegion.Rect.Height/2,
			Button: 1,
			Source: "test",
		},
	}}, render.InstanceKey("sample-screen"))

	node := app.Render(vp)
	tree, _ := ui.Convert(node, context.Background(), nil, nil)
	countText := findCountText(&tree.Root)
	if countText != "-1" {
		t.Fatalf("count text after decrement click = %q, want %q", countText, "-1")
	}
}

func TestClickMultipleIncrements(t *testing.T) {
	app := New()
	vp := flex.Rect{Width: 640, Height: 480}

	for i := 0; i < 3; i++ {
		pipeline, regions := setupPipeline(app, vp)
		incRegion := findRegion(regions, "sample:increment-button")
		if incRegion == nil {
			t.Fatal("increment button region not found")
		}
		pipeline.Process([]core.Event{{
			Type: core.EventClick,
			Data: core.PointerEventData{
				X:      incRegion.Rect.X + incRegion.Rect.Width/2,
				Y:      incRegion.Rect.Y + incRegion.Rect.Height/2,
				Button: 1,
				Source: "test",
			},
		}}, render.InstanceKey("sample-screen"))
	}

	node := app.Render(vp)
	tree, _ := ui.Convert(node, context.Background(), nil, nil)
	countText := findCountText(&tree.Root)
	if countText != "3" {
		t.Fatalf("count text after 3 increment clicks = %q, want %q", countText, "3")
	}
}

func TestStatePreservedAcrossRenders(t *testing.T) {
	app := New()
	vp := flex.Rect{Width: 640, Height: 480}

	// Render once, then render again without clicking — count should still be 0.
	node := app.Render(vp)
	tree, _ := ui.Convert(node, context.Background(), nil, nil)
	countText := findCountText(&tree.Root)
	if countText != "0" {
		t.Fatalf("initial count = %q, want %q", countText, "0")
	}

	node2 := app.Render(vp)
	tree2, _ := ui.Convert(node2, context.Background(), nil, nil)
	countText2 := findCountText(&tree2.Root)
	if countText2 != "0" {
		t.Fatalf("count after re-render = %q, want %q", countText2, "0")
	}
}
