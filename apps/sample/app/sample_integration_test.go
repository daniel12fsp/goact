package app_test

import (
	"context"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"toolkit/automation"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/testkit"
	"toolkit/ui"
)

func pkgDir() string {
	_, f, _, _ := runtime.Caller(0)
	return filepath.Dir(f)
}

func goldenPath(name string) string {
	return filepath.Join(pkgDir(), "testdata", "golden", name+".png")
}

func TestSampleIntegration_DefaultRender(t *testing.T) {
	h := testkit.NewHarness(640, 480)
	screen := newTestApp(t)

	err := automation.Snapshot(h, screen, automation.SnapshotOpts{
		Golden: goldenPath("sample_default"),
	})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestSampleIntegration_CardPaddingInsetsContent(t *testing.T) {
	vp := flex.Rect{Width: 640, Height: 480}
	screen := newTestApp(t)
	node := screen.Render(vp)
	tree, _ := ui.Convert(node, context.Background(), nil, nil)

	positioned, _ := layout.LayoutNode(&tree.Root, vp)
	if len(positioned) < 3 {
		t.Fatalf("positioned nodes = %d, want >= 3", len(positioned))
	}
	card := positioned[1].Rect
	content := positioned[2].Rect
	if got := content.X - card.X; got != 12 {
		t.Fatalf("card content left padding = %.0f, want 12", got)
	}
	if got := content.Y - card.Y; got != 12 {
		t.Fatalf("card content top padding = %.0f, want 12", got)
	}
	if got, want := content.Width, card.Width-24; got != want {
		t.Fatalf("card content width = %.0f, want %.0f", got, want)
	}
	if got, want := content.Height, card.Height-24; got != want {
		t.Fatalf("card content height = %.0f, want %.0f", got, want)
	}
}

func TestSampleIntegration_ClickIncrement(t *testing.T) {
	h := testkit.NewHarness(640, 480)
	screen := newTestApp(t)

	// Pre-click snapshot.
	if err := automation.Snapshot(h, screen, automation.SnapshotOpts{
		Golden: goldenPath("sample_default"),
	}); err != nil {
		t.Fatalf("Snapshot before: %v", err)
	}

	// Dispatch click on +1 button via pipeline.
	vp := flex.Rect{Width: 640, Height: 480}
	node := screen.Render(vp)
	tree, _ := ui.Convert(node, context.Background(), nil, nil)
	_, regions := layout.LayoutNode(&tree.Root, vp)

	hits := buildHits(regions)
	pipeline := core.NewEventPipeline()
	pipeline.SetHandlerMap(tree.HandlerMap)
	pipeline.UpdateTree(hits)
	pipeline.PropagateStatus(&tree.Root)
	pipeline.PropagateFocus(&tree.Root)

	// Find the +1 button region by InstanceKey.
	var incRegion *layout.HitRegion
	for i := range regions {
		if string(regions[i].InstanceKey) == "sample:increment-button" {
			r := regions[i]
			incRegion = &r
			break
		}
	}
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

	if screen.Count.Count.Get() != 1 {
		t.Fatalf("count = %d, want 1", screen.Count.Count.Get())
	}

	err := automation.Snapshot(h, screen, automation.SnapshotOpts{
		Golden: goldenPath("sample_count_1"),
	})
	if err != nil {
		t.Fatalf("Snapshot after increment: %v", err)
	}
}

func TestSampleIntegration_ClickDecrement(t *testing.T) {
	h := testkit.NewHarness(640, 480)
	screen := newTestApp(t)

	// Start at count=1 first.
	vp := flex.Rect{Width: 640, Height: 480}
	node := screen.Render(vp)
	tree, _ := ui.Convert(node, context.Background(), nil, nil)
	_, regions := layout.LayoutNode(&tree.Root, vp)

	hits := buildHits(regions)
	pipeline := core.NewEventPipeline()
	pipeline.SetHandlerMap(tree.HandlerMap)
	pipeline.UpdateTree(hits)
	pipeline.PropagateStatus(&tree.Root)
	pipeline.PropagateFocus(&tree.Root)

	// Click -1 button by InstanceKey.
	var decRegion *layout.HitRegion
	for i := range regions {
		if string(regions[i].InstanceKey) == "sample:decrement-button" {
			r := regions[i]
			decRegion = &r
			break
		}
	}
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

	if screen.Count.Count.Get() != -1 {
		t.Fatalf("count = %d, want -1", screen.Count.Count.Get())
	}

	err := automation.Snapshot(h, screen, automation.SnapshotOpts{
		Golden: goldenPath("sample_count_minus1"),
	})
	if err != nil {
		t.Fatalf("Snapshot after decrement: %v", err)
	}
}

func TestSampleIntegration_Close(t *testing.T) {
	screen := newTestApp(t)
	if err := screen.Close(); err != nil {
		t.Errorf("Close: %v", err)
	}
}

func TestSampleIntegration_CaretVisibilityOnFocus(t *testing.T) {
	t.Skip("focus propagation needs HandlerMap-based InputField focus support")
	h := testkit.NewHarness(640, 480)
	screen := newTestApp(t)

	vp := flex.Rect{Width: 640, Height: 480}
	node := screen.Render(vp)
	if node.InstanceKey == "" {
		node.InstanceKey = ui.InstanceKey("sample-screen")
	}
	tree, _ := ui.Convert(node, context.Background(), nil, nil)

	pipeline := core.NewEventPipeline()
	pipeline.SetInputActivityCallback(func() { h.Runtime.ResetCursorBlink() })
	pipeline.FocusManager().Focus(render.InstanceKey("sample:input-field"))
	pipeline.PropagateStatus(&tree.Root)
	pipeline.PropagateFocus(&tree.Root)

	positioned, regions := layout.LayoutNode(&tree.Root, vp)
	hits := buildHits(regions)
	pipeline.UpdateTree(hits)
	ops := layout.BuildDrawOps(positioned)

	found := false
	for _, op := range ops {
		if data, ok := op.Data.(layout.InputFieldData); ok {
			found = true
			if !data.HasFocus {
				t.Error("InputFieldData.HasFocus = false after focus propagation")
			}
			break
		}
	}
	if !found {
		t.Error("no InputFieldData found in draw ops")
	}

	if !h.Runtime.CursorBlinkVisible() {
		t.Error("CursorBlinkVisible() = false after input activity")
	}

	h.Clock.Advance(530 * time.Millisecond)
	h.Runtime.EndFrame()
	if h.Runtime.CursorBlinkVisible() {
		t.Error("CursorBlinkVisible() = true after 530ms + EndFrame")
	}

	h.Clock.Advance(530 * time.Millisecond)
	if !h.Runtime.CursorBlinkDue() {
		t.Error("CursorBlinkDue() = false after 530ms from last toggle")
	}
}

func buildHits(regions []layout.HitRegion) []core.HitResult {
	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		hits[i] = core.HitResult{Target: r.InstanceKey, Region: r}
	}
	return hits
}
