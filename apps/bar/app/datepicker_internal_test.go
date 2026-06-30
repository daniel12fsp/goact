package app

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/ui"
)

// newTestPopup constructs a popup fixed at a known date. The clock is nil so
// the popup falls back to wall-clock time (the tween cadence is driven by a
// real time.Ticker regardless).
func newTestPopup() *datepickerPopup {
	return newDatepickerPopup(time.Date(2026, 6, 24, 0, 0, 0, 0, time.UTC), nil)
}

// newTestPopupWithClose wires onClose to a flag the test can read. Returns the
// popup and a reporter of whether close was requested.
func newTestPopupWithClose() (*datepickerPopup, func() bool) {
	var closed atomic.Bool
	p := newTestPopup()
	p.onClose = func() { closed.Store(true) }
	return p, closed.Load
}

// surfacePaddingTop extracts the animated top padding on the popup surface.
// The shrinking padding slides the calendar up into place as progress → 1.
func surfacePaddingTop(t *testing.T, root *ui.Node) float64 {
	t.Helper()
	if root.Kind != ui.KindCol {
		t.Fatalf("root kind = %v, want Col", root.Kind)
	}
	fp, ok := root.Props.(*ui.FlexProps)
	if !ok {
		t.Fatal("surface props is not *ui.FlexProps")
	}
	return fp.Style.Padding[0] // top
}

// pickerNode returns the calendar card node, a direct child of the surface.
func pickerNode(t *testing.T, root *ui.Node) *ui.Node {
	t.Helper()
	if len(root.Children) != 1 {
		t.Fatalf("root children = %d, want 1 (calendar)", len(root.Children))
	}
	picker, ok := root.Children[0].(*ui.Node)
	if !ok {
		t.Fatal("picker is not *ui.Node")
	}
	return picker
}

func TestPopupAppear_ProgressMapsToPaddingTop(t *testing.T) {
	t.Parallel()
	cases := []struct {
		progress float64
		wantPad  float64
	}{
		{0, 32},   // just opened: full slide offset, calendar pushed down
		{0.5, 16}, // mid: half offset
		{1, 0},    // settled: no offset, calendar at top
	}
	vp := flex.Rect{Width: 560, Height: datepickerSurfaceHeight}
	for _, c := range cases {
		p := newTestPopup()
		p.progress.Set(c.progress)
		got := surfacePaddingTop(t, p.Render(vp))
		if got != c.wantPad {
			t.Errorf("progress=%v padding top = %v, want %v", c.progress, got, c.wantPad)
		}
	}
}

// TestPopupAppear_NoClipAtAnyProgress asserts the calendar's laid-out rect
// stays fully inside the surface throughout the appear animation. Regression
// guard for the half-cut bug caused by an earlier wrapper-based offset.
func TestPopupAppear_NoClipAtAnyProgress(t *testing.T) {
	t.Parallel()
	vp := flex.Rect{Width: 560, Height: datepickerSurfaceHeight}
	for _, prog := range []float64{0, 0.25, 0.5, 0.75, 1} {
		p := newTestPopup()
		p.progress.Set(prog)
		tree, _, err := ui.ConvertWithMountScope(p.Render(vp), context.Background(), nil, nil, ui.NewMountScope())
		if err != nil {
			t.Fatalf("progress=%v convert: %v", prog, err)
		}
		pos, _ := layout.LayoutNode(&tree.Root, vp)
		for i := range pos {
			n := pos[i]
			r := n.Rect
			if r.Y < -0.5 || r.Y+r.Height > vp.Height+0.5 {
				t.Errorf("progress=%v node %q rect y=%.0f bottom=%.0f outside surface [0,%.0f]",
					prog, string(n.Node.InstanceKey), r.Y, r.Y+r.Height, vp.Height)
			}
		}
	}
}

func TestPopupAppear_OpenSettlesToOne(t *testing.T) {
	p := newTestPopup()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	p.Open(ctx)
	// Poll until the tween reports progress 1 (real-time cadence, short duration).
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if p.progress.Get() == 1 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if p.progress.Get() != 1 {
		t.Fatalf("progress after Open = %v, want 1", p.progress.Get())
	}
	// After settling, the tween goroutine exits and clears its cancel.
	p.mu.Lock()
	got := p.cancel
	p.mu.Unlock()
	if got != nil {
		t.Error("cancel still set after tween completed")
	}
}

func TestPopupAppear_StopCancelsBeforeSettled(t *testing.T) {
	p := newTestPopup()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	p.Open(ctx)
	p.Stop()
	// Give the goroutine a chance to observe cancellation.
	time.Sleep(2 * datepickerInterval)
	if p.progress.Get() >= 1 {
		t.Fatalf("progress = %v after Stop, want < 1", p.progress.Get())
	}
}

func TestPopupAppear_ReopenReplacesTween(t *testing.T) {
	p := newTestPopup()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	p.Open(ctx)
	p.mu.Lock()
	first := p.cancel
	p.mu.Unlock()
	if first == nil {
		t.Fatal("first Open did not register cancel")
	}
	p.Open(ctx) // must cancel the previous tween before starting a new one.
	p.mu.Lock()
	second := p.cancel
	p.mu.Unlock()
	if second == nil {
		t.Fatal("second Open did not register cancel")
	}
	p.Stop()
}

func TestPopupRender_SelectRequestsClose(t *testing.T) {
	p, closed := newTestPopupWithClose()

	root := p.Render(flex.Rect{Width: 560, Height: 562})
	day := findDayInUI(t, pickerNode(t, root), "25")
	bp := day.Props.(*ui.ButtonProps)
	if bp.OnClick == nil {
		t.Fatal("expected enabled day click handler")
	}
	bp.OnClick()

	want := time.Date(2026, 6, 25, 0, 0, 0, 0, time.UTC)
	if !p.SelectedDate().Equal(want) {
		t.Fatalf("SelectedDate = %s, want %s", p.SelectedDate(), want)
	}
	if !closed() {
		t.Fatal("selection must request close")
	}
}

func TestPopupRender_EscapeRequestsClose(t *testing.T) {
	p, closed := newTestPopupWithClose()
	root := p.Render(flex.Rect{Width: 560, Height: 562})
	fp := pickerNode(t, root).Props.(*ui.FlexProps)
	fp.OnKeyDown(core.Event{Type: core.EventKeyDown, Data: core.KeyEventData{Key: "Escape"}})
	if !closed() {
		t.Fatal("Escape must request close")
	}
}

func TestPopupRender_BackdropClickRequestsClose(t *testing.T) {
	p, closed := newTestPopupWithClose()
	root := p.Render(flex.Rect{Width: 560, Height: 562})
	fp := root.Props.(*ui.FlexProps)
	if fp.OnClick == nil {
		t.Fatal("backdrop must have click handler")
	}
	fp.OnClick()
	if !closed() {
		t.Fatal("backdrop click must request close")
	}
}

func TestPopupRender_CalendarCardClickDoesNotClose(t *testing.T) {
	p, closed := newTestPopupWithClose()
	root := p.Render(flex.Rect{Width: 560, Height: 562})
	fp := pickerNode(t, root).Props.(*ui.FlexProps)
	if fp.OnClick == nil {
		t.Fatal("calendar card must have click handler to stop backdrop close")
	}
	fp.OnClick()
	if closed() {
		t.Fatal("calendar card click must not request close")
	}
}

func TestPopupSetMonitor(t *testing.T) {
	p, _ := newTestPopupWithClose()
	p.SetMonitor(100, 200, 1920, 1080)
	if p.monitorX != 100 || p.monitorY != 200 || p.monitorW != 1920 || p.monitorH != 1080 {
		t.Fatalf("SetMonitor = (%d,%d,%d,%d), want (100,200,1920,1080)",
			p.monitorX, p.monitorY, p.monitorW, p.monitorH)
	}
}

func findDayInUI(t *testing.T, root *ui.Node, label string) *ui.Node {
	t.Helper()
	if day := findDayNode(root, label); day != nil {
		return day
	}
	t.Fatalf("day %s not found", label)
	return nil
}

// findDayNode recursively searches for a button node whose label matches.
// Returns nil when not found so sibling subtrees continue to be searched.
func findDayNode(node *ui.Node, label string) *ui.Node {
	if bp, ok := node.Props.(*ui.ButtonProps); ok && bp.Label == label {
		return node
	}
	for _, child := range node.Children {
		cn, ok := child.(*ui.Node)
		if !ok {
			continue
		}
		if found := findDayNode(cn, label); found != nil {
			return found
		}
	}
	return nil
}
