package app

import (
	"testing"
	"time"

	"toolkit/core"
	"toolkit/flex"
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
	if w != "360px" || h != "380px" {
		t.Fatalf("DefaultSize = (%q,%q), want (360px,380px)", w, h)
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

	root := a.Render(flex.Rect{Width: 360, Height: 380})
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

	root := a.Render(flex.Rect{Width: 360, Height: 380})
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

	root := a.Render(flex.Rect{Width: 360, Height: 380})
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

	root := a.Render(flex.Rect{Width: 360, Height: 380})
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

func findDay(t *testing.T, picker *ui.Node, label string) *ui.Node {
	t.Helper()
	for i := 2; i < len(picker.Children); i++ {
		week := picker.Children[i].(*ui.Node)
		for _, child := range week.Children {
			day := child.(*ui.Node)
			bp, ok := day.Props.(*ui.ButtonProps)
			if ok && bp.Label == label {
				return day
			}
		}
	}
	t.Fatalf("day %s not found", label)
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
