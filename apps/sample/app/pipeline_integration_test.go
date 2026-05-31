package app

import (
	"testing"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
)

func TestPipelineIntegration_ClickUpdatesCounter(t *testing.T) {
	t.Parallel()

	screen := NewSampleScreen()
	pipeline := core.NewEventPipeline()

	dirty := false
	pipeline.SetDirtyCallback(func() { dirty = true })

	// Build initial render tree and register hit regions.
	node := screen.Render()
	_, layoutRegions := layout.LayoutNode(&node, flex.Rect{Width: 640, Height: 480})

	regions := make([]core.HitResult, len(layoutRegions))
	for i, r := range layoutRegions {
		regions[i] = core.HitResult{Target: screen, Region: r}
	}
	pipeline.UpdateTree(regions)

	// Simulate a click on the centered +1 button.
	// At 640x480 the counter row starts at x=200,y=196; +1 starts at x=252,y=200.
	events := []core.Event{{
		Type: core.EventClick,
		Data: core.PointerEventData{X: 260, Y: 210, Button: 1, Source: "test"},
	}}

	handled := pipeline.Process(events, screen)
	if !handled {
		t.Error("click on +1 should be handled")
	}
	if !dirty {
		t.Error("counter change should mark dirty")
	}

	// Verify the count incremented.
	count := screen.Count().CountSignal().Get()
	if count != 1 {
		t.Errorf("count = %d, want 1 after +1 click", count)
	}
}

func TestPipelineIntegration_ClickOnMinus(t *testing.T) {
	t.Parallel()

	screen := NewSampleScreen()
	pipeline := core.NewEventPipeline()

	// Pre-set count to 5.
	screen.Count().CountSignal().Set(5)

	node := screen.Render()
	_, layoutRegions := layout.LayoutNode(&node, flex.Rect{Width: 640, Height: 480})

	regions := make([]core.HitResult, len(layoutRegions))
	for i, r := range layoutRegions {
		regions[i] = core.HitResult{Target: screen, Region: r}
	}
	pipeline.UpdateTree(regions)

	// Click on the centered -1 button.
	// At 640x480 the counter row starts at x=200,y=196; -1 starts at x=340,y=200.
	events := []core.Event{{
		Type: core.EventClick,
		Data: core.PointerEventData{X: 350, Y: 210, Button: 1, Source: "test"},
	}}

	pipeline.Process(events, screen)

	count := screen.Count().CountSignal().Get()
	if count != 4 {
		t.Errorf("count = %d, want 4 after -1 click", count)
	}
}

func TestPipelineIntegration_ClickMissLeavesCountUnchanged(t *testing.T) {
	t.Parallel()

	screen := NewSampleScreen()
	pipeline := core.NewEventPipeline()

	node := screen.Render()
	_, layoutRegions := layout.LayoutNode(&node, flex.Rect{Width: 640, Height: 480})

	regions := make([]core.HitResult, len(layoutRegions))
	for i, r := range layoutRegions {
		regions[i] = core.HitResult{Target: screen, Region: r}
	}
	pipeline.UpdateTree(regions)

	// Click outside all hit regions (below the row).
	events := []core.Event{{
		Type: core.EventClick,
		Data: core.PointerEventData{X: 300, Y: 400, Button: 1, Source: "test"},
	}}

	pipeline.Process(events, screen)

	// Count should still be 0.
	count := screen.Count().CountSignal().Get()
	if count != 0 {
		t.Errorf("count = %d, want 0 — miss should not change counter", count)
	}
}
