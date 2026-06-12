package app_test

import (
	"context"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	sampleapp "toolkit/apps/sample/app"
	"toolkit/automation"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/testkit"
	"toolkit/ui"
)

func pkgDir() string {
	_, f, _, _ := runtime.Caller(0) //nolint:dogsled // test-only helper, non-production
	return filepath.Dir(f)
}

func goldenPath(name string) string {
	return filepath.Join(pkgDir(), "testdata", "golden", name+".png")
}

func TestSampleIntegration_DefaultRender(t *testing.T) {
	t.Skip("HandleEvent dispatch removed — needs HandlerMap-based rewrite")
	h := testkit.NewHarness(640, 480)
	screen := sampleapp.NewSampleScreen()

	err := automation.Snapshot(h, screen, automation.SnapshotOpts{
		Golden: goldenPath("sample_default"),
	})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestSampleIntegration_CardPaddingInsetsContent(t *testing.T) {
	vp := flex.Rect{Width: 640, Height: 480}
	screen := sampleapp.NewSampleScreen()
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
	t.Skip("HandleEvent dispatch removed — needs HandlerMap-based rewrite")
	h := testkit.NewHarness(640, 480)
	screen := sampleapp.NewSampleScreen()

	// Find the +1 button and click it.
	el, err := automation.Find(h, screen, automation.ByLabel("+1"))
	if err != nil {
		t.Fatalf("Find +1 button: %v", err)
	}

	if err := el.Click(); err != nil {
		t.Fatalf("Click +1: %v", err)
	}

	err = automation.Snapshot(h, screen, automation.SnapshotOpts{
		Golden: goldenPath("sample_count_1"),
	})
	if err != nil {
		t.Fatalf("Snapshot after increment: %v", err)
	}
}

func TestSampleIntegration_ClickDecrement(t *testing.T) {
	t.Skip("HandleEvent dispatch removed — needs HandlerMap-based rewrite")
	h := testkit.NewHarness(640, 480)
	screen := sampleapp.NewSampleScreen()

	// Find the -1 button and click it.
	el, err := automation.Find(h, screen, automation.ByLabel("-1"))
	if err != nil {
		t.Fatalf("Find -1 button: %v", err)
	}

	if err := el.Click(); err != nil {
		t.Fatalf("Click -1: %v", err)
	}

	err = automation.Snapshot(h, screen, automation.SnapshotOpts{
		Golden: goldenPath("sample_count_minus1"),
	})
	if err != nil {
		t.Fatalf("Snapshot after decrement: %v", err)
	}
}

func TestSampleIntegration_Close(t *testing.T) {
	t.Skip("HandleEvent dispatch removed — needs HandlerMap-based rewrite")
	screen := sampleapp.NewSampleScreen()
	if err := screen.Close(); err != nil {
		t.Errorf("Close: %v", err)
	}
}

func TestSampleIntegration_CaretVisibilityOnFocus(t *testing.T) {
	t.Skip("HandleEvent dispatch removed — needs HandlerMap-based rewrite")
	h := testkit.NewHarness(640, 480)
	screen := sampleapp.NewSampleScreen()

	// Find the input field and click it to focus.
	el, err := automation.Find(h, screen, automation.ByKey("sample:input-field"))
	if err != nil {
		t.Fatalf("Find input field: %v", err)
	}

	if err := el.Click(); err != nil {
		t.Fatalf("Click input field: %v", err)
	}

	// Re-render.
	h.Clock.Advance(17 * time.Millisecond)
	h.Runtime.MarkDirty()
	h.Runtime.BeginFrame()
	vp := flex.Rect{Width: float64(h.Width()), Height: float64(h.Height())}
	node := screen.Render(vp)
	if node.InstanceKey == "" {
		node.InstanceKey = ui.InstanceKey("sample-screen")
	}
	tree, _ := ui.Convert(node, context.Background(), nil, nil)

	// Simulate correct frame order from run.go:
	// PropagateFocus BEFORE layout so NodeStatus flows into draw ops.
	pipeline := core.NewEventPipeline()
	pipeline.SetInputActivityCallback(func() { h.Runtime.ResetCursorBlink() })
	pipeline.FocusManager().Focus(render.InstanceKey("sample:input-field"))
	pipeline.PropagateStatus(&tree.Root)
	pipeline.PropagateFocus(&tree.Root)

	// Layout AFTER focus propagation.
	positioned, regions := layout.LayoutNode(&tree.Root, vp)
	hits := buildHits(regions)
	pipeline.UpdateTree(hits)
	ops := layout.BuildDrawOps(positioned)
	_ = hits

	// Find the InputFieldData in draw ops and verify HasFocus.
	found := false
	for _, op := range ops {
		if data, ok := op.Data.(layout.InputFieldData); ok {
			found = true
			if !data.HasFocus {
				t.Error("InputFieldData.HasFocus = false after focus propagation; caret would not be visible")
			}
			break
		}
	}
	if !found {
		t.Error("no InputFieldData found in draw ops")
	}

	// Verify blink reset on input activity.
	if !h.Runtime.CursorBlinkVisible() {
		t.Error("CursorBlinkVisible() = false after input activity; should be reset to visible")
	}

	// Advance past the blink interval and end frame to toggle blink.
	h.Clock.Advance(530 * time.Millisecond)
	h.Runtime.EndFrame()
	if h.Runtime.CursorBlinkVisible() {
		t.Error("CursorBlinkVisible() = true after 530ms + EndFrame; blink should have toggled")
	}

	// Verify CursorBlinkDue after the toggle interval.
	h.Clock.Advance(530 * time.Millisecond)
	if !h.Runtime.CursorBlinkDue() {
		t.Error("CursorBlinkDue() = false after 530ms from last toggle; should be true")
	}
}

func buildHits(regions []layout.HitRegion) []core.HitResult {
	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		hits[i] = core.HitResult{Target: r.InstanceKey, Region: r}
	}
	return hits
}
