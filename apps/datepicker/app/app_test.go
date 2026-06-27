package app

import (
	"context"
	"testing"
	"time"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/ui"
)

func TestAppDefaults(t *testing.T) {
	t.Parallel()
	a, err := New(Config{Today: time.Date(2026, 6, 24, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if a.NodeIdentity() != appKey {
		t.Fatalf("NodeIdentity = %q, want %q", a.NodeIdentity(), appKey)
	}
	w, h := a.DefaultSize()
	if w != "560px" || h != "562px" {
		t.Fatalf("DefaultSize = (%q,%q), want (560px,562px)", w, h)
	}
	if a.WindowPlacement() != core.PlaceFloatingBottomRight {
		t.Fatalf("WindowPlacement = %v, want floating bottom-right", a.WindowPlacement())
	}
	if !a.CloseOnOutsideClick() {
		t.Fatal("CloseOnOutsideClick = false, want true")
	}
}

func TestRenderSelectsAndRequestsClose(t *testing.T) {
	a, err := New(Config{Today: time.Date(2026, 6, 24, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	closed := false
	a.SetRequestClose(func() { closed = true })

	root := a.Render(flex.Rect{Width: 560, Height: 562})
	picker := root.Children[0].(*ui.Node)
	day := findDay(t, picker, "25")
	bp := day.Props.(*ui.ButtonProps)
	if bp.OnClick == nil {
		t.Fatal("expected enabled day click handler")
	}
	bp.OnClick()

	want := time.Date(2026, 6, 25, 0, 0, 0, 0, time.UTC)
	if !a.SelectedDate().Equal(want) {
		t.Fatalf("SelectedDate = %s, want %s", a.SelectedDate(), want)
	}
	if !closed {
		t.Fatal("selection must request close")
	}
}

func TestRenderEscapeRequestsClose(t *testing.T) {
	a, err := New(Config{Today: time.Date(2026, 6, 24, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	closed := false
	a.SetRequestClose(func() { closed = true })

	root := a.Render(flex.Rect{Width: 560, Height: 562})
	picker := root.Children[0].(*ui.Node)
	fp := picker.Props.(*ui.FlexProps)
	fp.OnKeyDown(core.Event{Type: core.EventKeyDown, Data: core.KeyEventData{Key: "Escape"}})
	if !closed {
		t.Fatal("Escape must request close")
	}
}

func TestRenderBackdropClickRequestsClose(t *testing.T) {
	a, err := New(Config{Today: time.Date(2026, 6, 24, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	closed := false
	a.SetRequestClose(func() { closed = true })

	root := a.Render(flex.Rect{Width: 560, Height: 562})
	fp := root.Props.(*ui.FlexProps)
	if fp.OnClick == nil {
		t.Fatal("backdrop must have click handler")
	}
	fp.OnClick()
	if !closed {
		t.Fatal("backdrop click must request close")
	}
}

func TestRenderCalendarClickDoesNotRequestClose(t *testing.T) {
	a, err := New(Config{Today: time.Date(2026, 6, 24, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	closed := false
	a.SetRequestClose(func() { closed = true })

	root := a.Render(flex.Rect{Width: 560, Height: 562})
	picker := root.Children[0].(*ui.Node)
	fp := picker.Props.(*ui.FlexProps)
	if fp.OnClick == nil {
		t.Fatal("calendar card must have click handler to stop backdrop close")
	}
	fp.OnClick()
	if closed {
		t.Fatal("calendar card click must not request close")
	}
}

func TestRenderNavButtonsHandleQueuedPipelineClicks(t *testing.T) {
	a, err := New(Config{Today: time.Date(2026, 6, 24, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	vp := flex.Rect{Width: 560, Height: 562}
	pipeline, regions := setupDatePickerPipeline(t, a, vp)
	next := findDatePickerRegion(t, regions, "datepicker:calendar:next")

	dirty := pipeline.Process([]core.Event{
		clickEvent(next),
		clickEvent(next),
	}, render.InstanceKey(appKey))
	if !dirty {
		t.Fatal("queued nav clicks must dirty the app")
	}

	want := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	if got := firstOfMonth(a.month.Get()); !got.Equal(want) {
		t.Fatalf("month after queued next clicks = %s, want %s", got, want)
	}
}

func setupDatePickerPipeline(t *testing.T, a *App, vp flex.Rect) (*core.EventPipeline, []layout.HitRegion) {
	t.Helper()
	tree, _, err := ui.ConvertWithMountScope(a.Render(vp), context.Background(), nil, nil, ui.NewMountScope())
	if err != nil {
		t.Fatalf("ConvertWithMountScope: %v", err)
	}
	_, regions := layout.LayoutNode(&tree.Root, vp)
	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		hits[i] = core.HitResult{Target: r.InstanceKey, Region: r}
	}
	pipeline := core.NewEventPipeline()
	pipeline.SetHandlerMap(tree.HandlerMap)
	pipeline.UpdateTree(hits)
	return pipeline, regions
}

func findDatePickerRegion(t *testing.T, regions []layout.HitRegion, key render.InstanceKey) layout.HitRegion {
	t.Helper()
	for _, r := range regions {
		if r.InstanceKey == key {
			return r
		}
	}
	t.Fatalf("region %s not found", key)
	return layout.HitRegion{}
}

func clickEvent(region layout.HitRegion) core.Event {
	return core.Event{
		Type: core.EventClick,
		Data: core.PointerEventData{
			X:      region.Rect.X + region.Rect.Width/2,
			Y:      region.Rect.Y + region.Rect.Height/2,
			Button: 1,
			Source: "test",
		},
	}
}

func findDay(t *testing.T, picker *ui.Node, label string) *ui.Node {
	t.Helper()
	if day := findDayInNode(picker, label); day != nil {
		return day
	}
	t.Fatalf("day %s not found", label)
	return nil
}

func findDayInNode(node *ui.Node, label string) *ui.Node {
	if bp, ok := node.Props.(*ui.ButtonProps); ok && bp.Label == label {
		return node
	}
	for _, child := range node.Children {
		childNode, ok := child.(*ui.Node)
		if !ok {
			continue
		}
		if day := findDayInNode(childNode, label); day != nil {
			return day
		}
	}
	return nil
}

func TestCustomizeWindowConfig_SetsMonitorGeometry(t *testing.T) {
	a, err := New(Config{
		Today:    time.Date(2026, 6, 24, 0, 0, 0, 0, time.UTC),
		MonitorX: 1920,
		MonitorY: 0,
		MonitorW: 1920,
		MonitorH: 1080,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	cfg := &core.WindowConfig{}
	a.CustomizeWindowConfig(cfg)
	if cfg.MonitorX != 1920 || cfg.MonitorY != 0 || cfg.MonitorW != 1920 || cfg.MonitorH != 1080 {
		t.Fatalf("CustomizeWindowConfig = (%d,%d,%d,%d), want (1920,0,1920,1080)",
			cfg.MonitorX, cfg.MonitorY, cfg.MonitorW, cfg.MonitorH)
	}
}

func TestCustomizeWindowConfig_NoMonitorSkips(t *testing.T) {
	a, err := New(Config{Today: time.Date(2026, 6, 24, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	cfg := &core.WindowConfig{}
	a.CustomizeWindowConfig(cfg)
	if cfg.MonitorW != 0 {
		t.Fatalf("CustomizeWindowConfig with no monitor should leave MonitorW=0, got %d", cfg.MonitorW)
	}
}
