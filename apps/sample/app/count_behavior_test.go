package app_test

import (
	"context"
	"strconv"
	"testing"

	sampleapp "toolkit/apps/sample/app"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/ui"
)

// These tests verify user-visible counter behavior by driving the real event
// pipeline: click hit-tested buttons and assert the rendered count text.
// They cover the OnClick closures in SampleCount.Render that the structural
// render tests do not exercise.

func buildCountHits(regions []layout.HitRegion) []core.HitResult {
	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		hits[i] = core.HitResult{Target: r.InstanceKey, Region: r}
	}
	return hits
}

func findCountRegion(regions []layout.HitRegion, key string) *layout.HitRegion {
	for i := range regions {
		if regions[i].InstanceKey == render.InstanceKey(key) {
			return &regions[i]
		}
	}
	return nil
}

// firstCountText returns the Text of the first KindText node whose content
// is a valid integer (the counter display).
func firstCountText(n *render.RenderNode) string {
	if n.Kind == render.KindText {
		if _, err := strconv.Atoi(n.Text); err == nil {
			return n.Text
		}
	}
	for i := range n.Children {
		if t := firstCountText(&n.Children[i]); t != "" {
			return t
		}
	}
	return ""
}

func setupCountPipeline(c *sampleapp.SampleCount, vp flex.Rect) (*core.EventPipeline, []layout.HitRegion) {
	node := c.Render(nil)
	tree, _ := ui.Convert(node, context.Background(), nil, nil)
	_, regions := layout.LayoutNode(&tree.Root, vp)

	pipeline := core.NewEventPipeline()
	pipeline.SetHandlerMap(tree.HandlerMap)
	pipeline.UpdateTree(buildCountHits(regions))
	pipeline.PropagateStatus(&tree.Root)
	pipeline.PropagateFocus(&tree.Root)
	return pipeline, regions
}

func clickCountCenter(pipeline *core.EventPipeline, region *layout.HitRegion, appID render.InstanceKey) {
	pipeline.Process([]core.Event{{
		Type: core.EventClick,
		Data: core.PointerEventData{
			X:      region.Rect.X + region.Rect.Width/2,
			Y:      region.Rect.Y + region.Rect.Height/2,
			Button: 1,
			Source: "test",
		},
	}}, appID)
}

func countDisplayText(c *sampleapp.SampleCount) string {
	node := c.Render(nil)
	tree, _ := ui.Convert(node, context.Background(), nil, nil)
	return firstCountText(&tree.Root)
}

func TestBehavior_ClickIncrement_IncreasesCount(t *testing.T) {
	c := sampleapp.NewSampleCount()
	vp := flex.Rect{Width: 640, Height: 480}

	pipeline, regions := setupCountPipeline(c, vp)
	inc := findCountRegion(regions, "sample:increment-button")
	if inc == nil {
		t.Fatal("increment button region not found")
	}

	clickCountCenter(pipeline, inc, "sample:increment-button")

	if got := countDisplayText(c); got != "1" {
		t.Fatalf("count after increment click = %q, want %q", got, "1")
	}
}

func TestBehavior_ClickDecrement_DecreasesCount(t *testing.T) {
	c := sampleapp.NewSampleCount()
	vp := flex.Rect{Width: 640, Height: 480}

	pipeline, regions := setupCountPipeline(c, vp)
	dec := findCountRegion(regions, "sample:decrement-button")
	if dec == nil {
		t.Fatal("decrement button region not found")
	}

	clickCountCenter(pipeline, dec, "sample:decrement-button")

	if got := countDisplayText(c); got != "-1" {
		t.Fatalf("count after decrement click = %q, want %q", got, "-1")
	}
}

func TestBehavior_ClickIncrementThenDecrement_ReturnsToZero(t *testing.T) {
	c := sampleapp.NewSampleCount()
	vp := flex.Rect{Width: 640, Height: 480}

	// +1 then -1 via fresh pipelines (each click resolves the current count).
	inc := func() *layout.HitRegion {
		_, regions := setupCountPipeline(c, vp)
		return findCountRegion(regions, "sample:increment-button")
	}
	dec := func() *layout.HitRegion {
		_, regions := setupCountPipeline(c, vp)
		return findCountRegion(regions, "sample:decrement-button")
	}

	p1, _ := setupCountPipeline(c, vp)
	clickCountCenter(p1, inc(), "sample:increment-button")
	if got := countDisplayText(c); got != "1" {
		t.Fatalf("count after +1 = %q, want %q", got, "1")
	}

	p2, _ := setupCountPipeline(c, vp)
	clickCountCenter(p2, dec(), "sample:decrement-button")
	if got := countDisplayText(c); got != "0" {
		t.Fatalf("count after +1 then -1 = %q, want %q", got, "0")
	}
}
