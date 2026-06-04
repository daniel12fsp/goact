package app

import (
	"testing"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/ui"
)

func TestSampleInteractionStateAndClickSurviveUIRefactor(t *testing.T) {
	t.Parallel()

	screen := NewSampleScreen()
	pipeline := core.NewEventPipeline()
	_, regions := renderSampleForInteraction(screen, pipeline)
	pipeline.UpdateTree(hitResultsForSample(screen, regions))

	buttonRegion := requireRegionByKey(t, regions, "sample:increment-button")
	cx := buttonRegion.Rect.X + buttonRegion.Rect.Width/2
	cy := buttonRegion.Rect.Y + buttonRegion.Rect.Height/2

	if !pipeline.Process([]core.Event{{Type: core.EventPointer, Data: core.PointerEventData{X: cx, Y: cy}}}, screen) {
		t.Fatal("pointer hover did not mark dirty")
	}
	tree, _ := renderSampleForInteraction(screen, pipeline)
	btn := requireNodeByKey(t, &tree.Root, "sample:increment-button")
	if btn.NodeStatus&render.StatusHovered == 0 {
		t.Fatal("button hover status was not propagated")
	}

	if !pipeline.Process([]core.Event{{Type: core.EventClick, Data: core.PointerEventData{X: cx, Y: cy, Button: 1, Buttons: 1}}}, screen) {
		t.Fatal("click did not mark dirty")
	}
	tree, regions = renderSampleForInteraction(screen, pipeline)
	btn = requireNodeByKey(t, &tree.Root, "sample:increment-button")
	if btn.NodeStatus&render.StatusPressed == 0 {
		t.Fatal("button pressed status was not propagated")
	}
	label := requireCountLabel(t, &tree.Root)
	if got := string(label.Actions["content"]); got != "1" {
		t.Fatalf("click handler count = %q, want 1", got)
	}
	pipeline.UpdateTree(hitResultsForSample(screen, regions))
}

func TestSampleInputFocusAndTypingSurviveUIRefactor(t *testing.T) {
	t.Parallel()

	screen := NewSampleScreen()
	pipeline := core.NewEventPipeline()
	_, regions := renderSampleForInteraction(screen, pipeline)
	pipeline.UpdateTree(hitResultsForSample(screen, regions))

	inputRegion := requireRegionByKey(t, regions, "sample:input-field")
	cx := inputRegion.Rect.X + inputRegion.Rect.Width/2
	cy := inputRegion.Rect.Y + inputRegion.Rect.Height/2

	if !pipeline.Process([]core.Event{{Type: core.EventClick, Data: core.PointerEventData{X: cx, Y: cy, Button: 1, Buttons: 1}}}, screen) {
		t.Fatal("input click did not mark dirty")
	}
	tree, regions := renderSampleForInteraction(screen, pipeline)
	inputNode := requireNodeByKey(t, &tree.Root, "sample:input-field")
	if inputNode.NodeStatus&render.StatusFocused == 0 {
		t.Fatal("input focus status was not propagated")
	}
	pipeline.UpdateTree(hitResultsForSample(screen, regions))

	if !pipeline.Process([]core.Event{{Type: core.EventKeyDown, Data: core.KeyEventData{Rune: 'a', Key: "a"}}}, screen) {
		t.Fatal("input key did not mark dirty")
	}
	if got := screen.Input().LabelSignal().Get(); got != "a" {
		t.Fatalf("input label = %q, want a", got)
	}
}

func renderSampleForInteraction(screen *SampleScreen, pipeline *core.EventPipeline) (render.RenderTree, []layout.HitRegion) {
	node := screen.Render(nil)
	tree := ui.Convert(node)
	pipeline.PropagateStatus(&tree.Root)
	pipeline.PropagateFocus(&tree.Root)
	positioned, regions := layout.LayoutNode(&tree.Root, flex.Rect{Width: 640, Height: 480})
	_ = layout.BuildDrawOps(positioned)
	return tree, regions
}

func hitResultsForSample(screen *SampleScreen, regions []layout.HitRegion) []core.HitResult {
	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		hits[i] = core.HitResult{Target: screen.TargetForRegion(r), Region: r}
	}
	return hits
}

func requireRegionByKey(t *testing.T, regions []layout.HitRegion, key render.InstanceKey) layout.HitRegion {
	t.Helper()
	for _, r := range regions {
		if r.InstanceKey == key {
			return r
		}
	}
	t.Fatalf("missing region %q", key)
	return layout.HitRegion{}
}

func requireNodeByKey(t *testing.T, n *render.RenderNode, key render.InstanceKey) *render.RenderNode {
	t.Helper()
	if n.InstanceKey == key {
		return n
	}
	for i := range n.Children {
		if got := requireNodeByKeyOrNil(&n.Children[i], key); got != nil {
			return got
		}
	}
	t.Fatalf("missing node %q", key)
	return nil
}

func requireNodeByKeyOrNil(n *render.RenderNode, key render.InstanceKey) *render.RenderNode {
	if n.InstanceKey == key {
		return n
	}
	for i := range n.Children {
		if got := requireNodeByKeyOrNil(&n.Children[i], key); got != nil {
			return got
		}
	}
	return nil
}

func requireCountLabel(t *testing.T, root *render.RenderNode) *render.RenderNode {
	t.Helper()
	row := &root.Children[0].Children[0].Children[0]
	labelView := &row.Children[1]
	if len(labelView.Children) == 0 {
		t.Fatal("count label view has no text child")
	}
	return &labelView.Children[0]
}
