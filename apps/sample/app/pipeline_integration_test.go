package app

import (
	"testing"

	"toolkit/component"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
)

func TestPipelineIntegration_ClickUpdatesCounter(t *testing.T) {
	t.Parallel()

	screen := NewSampleScreen()
	pipeline := core.NewEventPipeline()

	dirty := false
	pipeline.SetDirtyCallback(func() { dirty = true })

	// Build initial render tree and register hit regions.
	node := renderScreen(screen)
	_, layoutRegions := layout.LayoutNode(&node, flex.Rect{Width: 640, Height: 480})

	regions := make([]core.HitResult, len(layoutRegions))
	for i, r := range layoutRegions {
		regions[i] = core.HitResult{Target: screen, Region: r}
	}
	pipeline.UpdateTree(regions)

	plusRegion := findRegionByClickAction(regions, "sample:increment")
	if plusRegion == nil {
		t.Fatal("no +1 hit region found")
	}
	r := plusRegion.Region.Rect
	events := []core.Event{{
		Type: core.EventClick,
		Data: core.PointerEventData{X: r.X + r.Width/2, Y: r.Y + r.Height/2, Button: 1, Source: "test"},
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

	node := renderScreen(screen)
	_, layoutRegions := layout.LayoutNode(&node, flex.Rect{Width: 640, Height: 480})

	regions := make([]core.HitResult, len(layoutRegions))
	for i, r := range layoutRegions {
		regions[i] = core.HitResult{Target: screen, Region: r}
	}
	pipeline.UpdateTree(regions)

	minusRegion := findRegionByClickAction(regions, "sample:decrement")
	if minusRegion == nil {
		t.Fatal("no -1 hit region found")
	}
	r := minusRegion.Region.Rect
	events := []core.Event{{
		Type: core.EventClick,
		Data: core.PointerEventData{X: r.X + r.Width/2, Y: r.Y + r.Height/2, Button: 1, Source: "test"},
	}}

	pipeline.Process(events, screen)

	count := screen.Count().CountSignal().Get()
	if count != 4 {
		t.Errorf("count = %d, want 4 after -1 click", count)
	}
}

func findRegionByClickAction(regions []core.HitResult, action string) *core.HitResult {
	for i := range regions {
		if string(regions[i].Region.EventActions["click"]) == action {
			return &regions[i]
		}
	}
	return nil
}

func TestPipelineIntegration_InputClickFocusesInputAndPropagatesHasFocus(t *testing.T) {
	t.Parallel()

	screen := NewSampleScreen()
	pipeline := core.NewEventPipeline()

	// Build render tree and layout hit regions.
	node := renderScreen(screen)
	_, layoutRegions := layout.LayoutNode(&node, flex.Rect{Width: 640, Height: 480})

	regions := make([]core.HitResult, len(layoutRegions))
	for i, r := range layoutRegions {
		regions[i] = core.HitResult{Target: screen.TargetForRegion(r), Region: r}
	}
	pipeline.UpdateTree(regions)

	// Find the input region.
	var inputRegion *core.HitResult
	for i := range regions {
		if regions[i].Region.InputBinding != nil {
			inputRegion = &regions[i]
			break
		}
	}
	if inputRegion == nil {
		t.Fatal("no input region found in layout")
	}

	// Verify TargetForRegion mapped the input region to SampleInput.
	if inputRegion.Target != screen.Input() {
		t.Errorf("input region Target = %T, want *SampleInput", inputRegion.Target)
	}

	// Simulate a click near the center of the input region.
	r := inputRegion.Region.Rect
	clickEvt := core.Event{
		Type: core.EventClick,
		Data: core.PointerEventData{X: r.X + r.Width/2, Y: r.Y + r.Height/2, Button: 1},
	}
	pipeline.Process([]core.Event{clickEvt}, screen)

	// Verify the SampleInput is now focused.
	focused := pipeline.FocusManager().Focused()
	if focused != screen.Input() {
		t.Errorf("after click on input, focused = %T, want *SampleInput", focused)
	}

	// Now simulate the next frame's render: PropagateFocus on a fresh tree.
	node2 := renderScreen(screen)
	pipeline.PropagateFocus(&node2)

	// Walk the tree and verify the input node has HasFocus=true.
	if !hasFocusedInputNode(&node2) {
		t.Error("no input node with HasFocus=true after PropagateFocus")
	}
}

func hasFocusedInputNode(n *render.RenderNode) bool {
	if n == nil {
		return false
	}
	if n.InputProps != nil && n.NodeStatus&component.StatusFocused != 0 {
		return true
	}
	for i := range n.Children {
		if hasFocusedInputNode(&n.Children[i]) {
			return true
		}
	}
	return false
}

func TestPipelineIntegration_ClickMissLeavesCountUnchanged(t *testing.T) {
	t.Parallel()

	screen := NewSampleScreen()
	pipeline := core.NewEventPipeline()

	node := renderScreen(screen)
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
