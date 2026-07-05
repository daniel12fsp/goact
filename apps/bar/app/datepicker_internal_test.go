package app

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"toolkit/apps/bar/calendar"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/styles"
	"toolkit/ui"
)

// newTestPopup constructs a popup fixed at a known date. The clock is nil so
// the popup falls back to wall-clock time (the tween cadence is driven by a
// real time.Ticker regardless).
func newTestPopup() *datepickerPopup {
	return newDatepickerPopup(time.Date(2026, 6, 24, 0, 0, 0, 0, time.UTC), nil)
}

type fixedAnimationClock struct{ now time.Time }

func (f fixedAnimationClock) Now() time.Time                  { return f.now }
func (f fixedAnimationClock) Since(t time.Time) time.Duration { return f.now.Sub(t) }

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

// pickerNode returns the calendar card node by recursively searching instance keys.
func pickerNode(t *testing.T, root *ui.Node) *ui.Node {
	t.Helper()
	picker := findNodeByKey(root, "datepicker:calendar")
	if picker == nil {
		t.Fatal("calendar picker node not found")
	}
	return picker
}

// findNodeByKey recursively searches for a node whose InstanceKey contains key.
func findNodeByKey(node *ui.Node, key string) *ui.Node {
	if strings.Contains(string(node.InstanceKey), key) {
		return node
	}
	for _, child := range node.Children {
		if cn, ok := child.(*ui.Node); ok {
			if found := findNodeByKey(cn, key); found != nil {
				return found
			}
		}
	}
	return nil
}

func TestPopupAppear_ProgressMapsToPaddingTop(t *testing.T) {
	t.Parallel()
	cases := []struct {
		progress float64
		wantPad  float64
	}{
		{0, 9},     // just opened: full slide offset, calendar pushed down
		{0.5, 4.5}, // mid: half offset
		{1, 0},     // settled: no offset, calendar at top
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
	vp := flex.Rect{Width: 728, Height: datepickerSurfaceHeight}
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
			if r.X < -0.5 || r.X+r.Width > vp.Width+0.5 {
				t.Errorf("progress=%v node %q rect x=%.0f right=%.0f outside surface [0,%.0f]",
					prog, string(n.Node.InstanceKey), r.X, r.X+r.Width, vp.Width)
			}
			if r.Y < -0.5 || r.Y+r.Height > vp.Height+0.5 {
				t.Errorf("progress=%v node %q rect y=%.0f bottom=%.0f outside surface [0,%.0f]",
					prog, string(n.Node.InstanceKey), r.Y, r.Y+r.Height, vp.Height)
			}
		}
	}
}

func TestPopupLayout_CalendarGridFitsWithLongEventTitle(t *testing.T) {
	p := newTestPopup()
	date := time.Date(2026, 7, 14, 0, 0, 0, 0, time.UTC)
	p.selected.Set(date)
	p.month.Set(firstOfMonth(date))
	p.occurrences = func() []calendar.Occurrence {
		return []calendar.Occurrence{{
			Event: calendar.Event{Summary: "Copa 2026: Brasil (Possivel Semifinal)"},
			Start: date.Add(12 * time.Hour),
			End:   date.Add(13 * time.Hour),
		}}
	}
	vp := flex.Rect{Width: 728, Height: datepickerSurfaceHeight}
	tree, _, err := ui.ConvertWithMountScope(p.Render(vp), context.Background(), nil, nil, ui.NewMountScope())
	if err != nil {
		t.Fatalf("convert: %v", err)
	}
	pos, _ := layout.LayoutNode(&tree.Root, vp)
	calendar := positionedNodeByKey(pos, "datepicker:calendar")
	if calendar == nil {
		t.Fatal("calendar node not found")
	}
	if calendar.Rect.X < 0 || calendar.Rect.X+calendar.Rect.Width > vp.Width {
		t.Fatalf("calendar rect %+v outside viewport %+v", calendar.Rect, vp)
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

func TestPopupRender_SelectNoEventDateShowsNoEvents(t *testing.T) {
	p, closed := newTestPopupWithClose()

	root := p.Render(flex.Rect{Width: 860, Height: 562})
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
	if closed() {
		t.Fatal("selection without events must keep popup open")
	}
	rendered := p.Render(flex.Rect{Width: 728, Height: datepickerSurfaceHeight})
	if !hasText(rendered, "THURSDAY") || !hasText(rendered, "Jun. 25, 2026") {
		t.Fatal("selected date title not shown")
	}
	if !hasText(rendered, "No events") {
		t.Fatal("No events message not shown")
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

func TestPopupRender_SelectDateWithEventsShowsDetail(t *testing.T) {
	occs := []calendar.Occurrence{{
		Event: calendar.Event{Summary: "Standup", Description: "Daily sync"},
		Start: time.Date(2026, 6, 25, 9, 0, 0, 0, time.UTC),
		End:   time.Date(2026, 6, 25, 9, 30, 0, 0, time.UTC),
	}}
	p, closed := newTestPopupWithClose()
	p.occurrences = func() []calendar.Occurrence { return occs }

	root := p.Render(flex.Rect{Width: 860, Height: 562})
	day := findDayInUI(t, root, "25")
	bp := day.Props.(*ui.ButtonProps)
	bp.OnClick()

	want := time.Date(2026, 6, 25, 0, 0, 0, 0, time.UTC)
	if !p.SelectedDate().Equal(want) {
		t.Fatalf("SelectedDate = %s, want %s", p.SelectedDate(), want)
	}
	if closed() {
		t.Fatal("clicking date with events must not close")
	}
	rendered := p.Render(flex.Rect{Width: 860, Height: 562})
	if findNodeByKey(rendered, datepickerSurfaceID+":event:0") == nil {
		t.Fatal("event card 0 not found after selecting event date")
	}
}

func TestPopupRender_UTCEventShowsOnLocalSelectedDate(t *testing.T) {
	t.Parallel()
	loc, err := time.LoadLocation("America/Manaus")
	if err != nil {
		t.Fatalf("load timezone: %v", err)
	}
	occs := []calendar.Occurrence{{
		Event: calendar.Event{Summary: "Consulta Médica - Cora"},
		Start: time.Date(2026, 7, 3, 19, 0, 0, 0, time.UTC),
		End:   time.Date(2026, 7, 3, 20, 0, 0, 0, time.UTC),
	}}
	p := newDatepickerPopup(time.Date(2026, 7, 2, 0, 0, 0, 0, loc), nil)
	p.location = loc
	p.occurrences = func() []calendar.Occurrence { return occs }
	p.selected.Set(time.Date(2026, 7, 3, 0, 0, 0, 0, loc))
	p.month.Set(time.Date(2026, 7, 1, 0, 0, 0, 0, loc))

	root := p.Render(flex.Rect{Width: 860, Height: 562})
	if findNodeByKey(root, datepickerSurfaceID+":event:0") == nil {
		t.Fatal("UTC event card not found for same local selected date")
	}
	if findNodeByKey(root, "datepicker:calendar:daywrap:2026-07-03") == nil {
		t.Fatal("UTC event dot not found for same local calendar date")
	}
	if !hasText(root, "• 15:00 – 16:00") {
		t.Fatal("UTC event time was not rendered in configured display timezone")
	}
}

func TestPopupRender_EventDetailTitleShowsEventCount(t *testing.T) {
	date := time.Date(2026, 7, 5, 0, 0, 0, 0, time.UTC)
	occs := []calendar.Occurrence{{
		Event: calendar.Event{Summary: "One"},
		Start: date.Add(9 * time.Hour),
		End:   date.Add(10 * time.Hour),
	}}
	p := newTestPopup()
	p.occurrences = func() []calendar.Occurrence { return occs }
	p.selected.Set(date)

	root := p.Render(flex.Rect{Width: 860, Height: 562})
	if !hasText(root, "SUNDAY(1)") || !hasText(root, "Jul. 5, 2026") {
		t.Fatal("event count title not shown")
	}
}

func TestPopupRender_EventDetailEventsSortedByStartTime(t *testing.T) {
	date := time.Date(2026, 6, 25, 0, 0, 0, 0, time.UTC)
	occs := []calendar.Occurrence{
		{
			Event: calendar.Event{Summary: "Late"},
			Start: date.Add(16 * time.Hour),
			End:   date.Add(17 * time.Hour),
		},
		{
			Event: calendar.Event{Summary: "Early"},
			Start: date.Add(9 * time.Hour),
			End:   date.Add(10 * time.Hour),
		},
		{
			Event: calendar.Event{Summary: "Noon"},
			Start: date.Add(12 * time.Hour),
			End:   date.Add(13 * time.Hour),
		},
	}
	p := newTestPopup()
	p.occurrences = func() []calendar.Occurrence { return occs }
	p.selected.Set(date)

	root := p.Render(flex.Rect{Width: 860, Height: 562})
	cases := []struct {
		key  string
		want string
	}{
		{datepickerSurfaceID + ":event:0:name", "Early"},
		{datepickerSurfaceID + ":event:1:name", "Noon"},
		{datepickerSurfaceID + ":event:2:name", "Late"},
	}
	for idx, tc := range cases {
		name := findNodeByKey(root, tc.key)
		if name == nil {
			t.Fatalf("event name %d not found", idx)
		}
		props, ok := name.Props.(*ui.TextProps)
		if !ok {
			t.Fatalf("event name %d props = %T, want *ui.TextProps", idx, name.Props)
		}
		if props.Content != tc.want {
			t.Fatalf("event name %d = %q, want %q", idx, props.Content, tc.want)
		}
	}
}

func TestPopupRender_EventDetailPanelRenders(t *testing.T) {
	occs := []calendar.Occurrence{{
		Event: calendar.Event{
			Summary:     "Standup",
			Description: "Daily sync",
			Location:    "Room 3",
		},
		Start: time.Date(2026, 6, 25, 9, 0, 0, 0, time.UTC),
		End:   time.Date(2026, 6, 25, 9, 30, 0, 0, time.UTC),
	}}
	p := newTestPopup()
	p.occurrences = func() []calendar.Occurrence { return occs }
	p.selected.Set(time.Date(2026, 6, 25, 0, 0, 0, 0, time.UTC))

	root := p.Render(flex.Rect{Width: 860, Height: 562})

	// Detail panel should be present.
	detail := findNodeByKey(root, datepickerSurfaceID+":detail")
	if detail == nil {
		t.Fatal("detail panel not found")
	}
	// Event cards inside detail panel.
	event0 := findNodeByKey(root, datepickerSurfaceID+":event:0")
	if event0 == nil {
		t.Fatal("event card 0 not found")
	}
	// Event name should be present.
	name := findNodeByKey(root, datepickerSurfaceID+":event:0:name")
	if name == nil {
		t.Fatal("event name node not found")
	}
	// Description should be present and opt into style-driven wrapping.
	desc := findNodeByKey(root, datepickerSurfaceID+":event:0:desc")
	if desc == nil {
		t.Fatal("event description node not found")
	}
	props, ok := desc.Props.(*ui.TextProps)
	if !ok {
		t.Fatalf("description props = %T, want *ui.TextProps", desc.Props)
	}
	if props.Style.TextWrap != styles.TextWrapWrap {
		t.Fatalf("description TextWrap = %v, want TextWrapWrap", props.Style.TextWrap)
	}
}

func TestPopupRender_LongEventDetailUsesMultilineHeights(t *testing.T) {
	longDescription := "This is a long description that should occupy multiple visible lines inside the event panel instead of being rendered as one clipped line."
	occs := []calendar.Occurrence{{
		Event: calendar.Event{
			Summary:     "A long event title that should also be allowed to wrap inside the detail card",
			Description: longDescription,
		},
		Start: time.Date(2026, 6, 25, 9, 0, 0, 0, time.UTC),
		End:   time.Date(2026, 6, 25, 9, 30, 0, 0, time.UTC),
	}}
	p := newTestPopup()
	p.occurrences = func() []calendar.Occurrence { return occs }
	p.selected.Set(time.Date(2026, 6, 25, 0, 0, 0, 0, time.UTC))

	root := p.Render(flex.Rect{Width: 860, Height: 562})
	desc := findNodeByKey(root, datepickerSurfaceID+":event:0:desc")
	if desc == nil || desc.Item == nil {
		t.Fatal("event description node or item not found")
	}
	if desc.Item.Height <= datepickerDetailTextLineH {
		t.Fatalf("description height = %.1f, want multiline height > %.1f", desc.Item.Height, datepickerDetailTextLineH)
	}
	name := findNodeByKey(root, datepickerSurfaceID+":event:0:name")
	if name == nil || name.Item == nil {
		t.Fatal("event name node or item not found")
	}
	if name.Item.Height <= datepickerDetailNameLineH {
		t.Fatalf("name height = %.1f, want multiline height > %.1f", name.Item.Height, datepickerDetailNameLineH)
	}
}

func TestPopupRender_EventCardBackgroundContainsWrappedTitle(t *testing.T) {
	summary := "Copa 2026: Brasil - Oitavas de final (vs Noruega ou Costa do Marfim)"
	date := time.Date(2026, 7, 5, 0, 0, 0, 0, time.UTC)
	p := newTestPopup()
	p.occurrences = func() []calendar.Occurrence {
		return []calendar.Occurrence{{
			Event: calendar.Event{Summary: summary},
			Start: date.Add(16 * time.Hour),
			End:   date.Add(18 * time.Hour),
		}}
	}
	p.selected.Set(date)

	root := p.Render(flex.Rect{Width: 860, Height: 562})
	name := findNodeByKey(root, datepickerSurfaceID+":event:0:name")
	if name == nil || name.Item == nil {
		t.Fatal("event name node or item not found")
	}
	if name.Item.Height < datepickerDetailNameLineH*4 {
		t.Fatalf("event name height = %.1f, want at least four wrapped lines", name.Item.Height)
	}
	card := findNodeByKey(root, datepickerSurfaceID+":event:0")
	if card == nil || card.Item == nil {
		t.Fatal("event card node or item not found")
	}
	wantMinHeight := datepickerDetailEventCardPad*2 + datepickerDetailTextLineH + datepickerDetailEventCardGap + name.Item.Height
	if card.Item.Height < wantMinHeight {
		t.Fatalf("event card height = %.1f, want at least %.1f to contain wrapped title", card.Item.Height, wantMinHeight)
	}
}

func TestPopupRender_EventDetailScrollbarOnOverflow(t *testing.T) {
	date := time.Date(2026, 6, 25, 0, 0, 0, 0, time.UTC)
	occs := make([]calendar.Occurrence, 0, 20)
	for i := 0; i < 20; i++ {
		occs = append(occs, calendar.Occurrence{
			Event: calendar.Event{Summary: "Event " + string(rune('A'+i))},
			Start: date.Add(time.Duration(i) * time.Hour),
			End:   date.Add(time.Duration(i+1) * time.Hour),
		})
	}
	p := newTestPopup()
	p.occurrences = func() []calendar.Occurrence { return occs }
	p.selected.Set(date)

	root := p.Render(flex.Rect{Width: 860, Height: 562})
	if findNodeByKey(root, datepickerSurfaceID+":detail:scrollbar") == nil {
		t.Fatal("overflowing event detail panel must render a scrollbar")
	}
	row := findNodeByKey(root, datepickerSurfaceID+":detail:events-row")
	if row == nil {
		t.Fatal("scrollable events row not found")
	}
	fp, ok := row.Props.(*ui.FlexProps)
	if !ok || fp.OnScrollDown == nil {
		t.Fatalf("events row props = %T, want scroll-down handler", row.Props)
	}
	fp.OnScrollDown()
	if p.detailScroll.Get() != 1 {
		t.Fatalf("detailScroll after scroll down = %d, want 1", p.detailScroll.Get())
	}
}

func TestPopupRender_EventDetailNoScrollbarWithoutOverflow(t *testing.T) {
	date := time.Date(2026, 6, 25, 0, 0, 0, 0, time.UTC)
	occs := []calendar.Occurrence{{
		Event: calendar.Event{Summary: "Only event"},
		Start: date.Add(9 * time.Hour),
		End:   date.Add(10 * time.Hour),
	}}
	p := newTestPopup()
	p.occurrences = func() []calendar.Occurrence { return occs }
	p.selected.Set(date)

	root := p.Render(flex.Rect{Width: 860, Height: 562})
	if findNodeByKey(root, datepickerSurfaceID+":detail:scrollbar") != nil {
		t.Fatal("non-overflowing event detail panel must not render a scrollbar")
	}
}

func TestPopupRender_SelectDateResetsEventDetailScroll(t *testing.T) {
	date := time.Date(2026, 6, 25, 0, 0, 0, 0, time.UTC)
	p := newTestPopup()
	p.selected.Set(date)
	p.detailScroll.Set(3)

	root := p.Render(flex.Rect{Width: 860, Height: 562})
	day := findDayInUI(t, root, "26")
	bp := day.Props.(*ui.ButtonProps)
	if bp.OnClick == nil {
		t.Fatal("expected enabled day click handler")
	}
	bp.OnClick()
	if p.detailScroll.Get() != 0 {
		t.Fatalf("detailScroll after date change = %d, want 0", p.detailScroll.Get())
	}
}

func TestPopupRender_EventDetailNoEvents(t *testing.T) {
	p := newTestPopup()
	p.selected.Set(time.Date(2026, 5, 21, 0, 0, 0, 0, time.UTC))

	root := p.Render(flex.Rect{Width: 860, Height: 562})

	if !hasText(root, "THURSDAY") || !hasText(root, "May. 21, 2026") {
		t.Fatal("selected date title not shown")
	}
	if !hasText(root, "No events") {
		t.Fatal("No events message not shown")
	}
}

func TestPopupRender_OpenResetsSelectedDateToToday(t *testing.T) {
	want := time.Date(2026, 7, 5, 0, 0, 0, 0, time.UTC)
	p := newDatepickerPopup(time.Date(2026, 6, 24, 0, 0, 0, 0, time.UTC), fixedAnimationClock{now: want})
	p.selected.Set(time.Date(2026, 6, 25, 0, 0, 0, 0, time.UTC))
	p.focused.Set(time.Date(2026, 6, 25, 0, 0, 0, 0, time.UTC))
	p.month.Set(time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC))
	p.detailScroll.Set(3)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p.Open(ctx)
	p.Stop()

	if !p.SelectedDate().Equal(want) {
		t.Fatalf("SelectedDate after Open = %s, want %s", p.SelectedDate(), want)
	}
	if !p.focused.Get().Equal(want) {
		t.Fatalf("focused after Open = %s, want %s", p.focused.Get(), want)
	}
	if !p.month.Get().Equal(firstOfMonth(want)) {
		t.Fatalf("month after Open = %s, want %s", p.month.Get(), firstOfMonth(want))
	}
	if p.detailScroll.Get() != 0 {
		t.Fatalf("detailScroll after Open = %d, want 0", p.detailScroll.Get())
	}
}

func TestCompactEventDescription_UsesShortGoogleMeetLink(t *testing.T) {
	lines, links := compactEventDescription("Notificação de 1h30 min antes\nGoogle Meet: https://meet.google.com/abc-defg-hij")
	if len(lines) != 1 || lines[0] != "Notificação de 1h30 min antes" {
		t.Fatalf("lines = %#v, want reminder text only", lines)
	}
	if len(links) != 1 || links[0].Label != "Google Meet →" || links[0].URL != "https://meet.google.com/abc-defg-hij" {
		t.Fatalf("links = %#v, want compact Google Meet link", links)
	}
}

func TestPopupRender_URLsInDescriptionAreClickable(t *testing.T) {
	var openedURL string
	url := "https://example.com/release/notes/with/a/very/long/path/that/must/wrap"
	occs := []calendar.Occurrence{{
		Event: calendar.Event{
			Summary:     "Release",
			Description: "Check " + url + " for details",
		},
		Start: time.Date(2026, 6, 25, 14, 0, 0, 0, time.UTC),
		End:   time.Date(2026, 6, 25, 15, 0, 0, 0, time.UTC),
	}}
	p := newTestPopup()
	p.occurrences = func() []calendar.Occurrence { return occs }
	p.selected.Set(time.Date(2026, 6, 25, 0, 0, 0, 0, time.UTC))
	p.openURL = func(url string) { openedURL = url }

	root := p.Render(flex.Rect{Width: 860, Height: 562})

	// Find the compact link button by searching for its display label.
	link := findButtonByLabel(root, "example.com →")
	if link == nil {
		t.Fatal("link button not found")
	}
	bp, ok := link.Props.(*ui.ButtonProps)
	if !ok {
		t.Fatalf("link props = %T, want *ui.ButtonProps", link.Props)
	}
	if bp.Style.TextWrap != styles.TextWrapWrap {
		t.Fatalf("link TextWrap = %v, want TextWrapWrap", bp.Style.TextWrap)
	}
	if bp.Hover.IsZero() || bp.Pressed.IsZero() {
		t.Fatal("link button must expose hover and pressed styles")
	}
	if link.Item == nil {
		t.Fatal("link item not found")
	}
	if link.Item.Height != datepickerDetailTextLineH {
		t.Fatalf("link height = %.1f, want compact one-line height %.1f", link.Item.Height, datepickerDetailTextLineH)
	}
	if bp.OnClick == nil {
		t.Fatal("link must have OnClick handler")
	}
	bp.OnClick()
	if openedURL != url {
		t.Fatalf("openURL called with %q, want %q", openedURL, url)
	}
}

func findButtonByLabel(node *ui.Node, label string) *ui.Node {
	if bp, ok := node.Props.(*ui.ButtonProps); ok && bp.Label == label {
		return node
	}
	for _, child := range node.Children {
		if cn, ok := child.(*ui.Node); ok {
			if found := findButtonByLabel(cn, label); found != nil {
				return found
			}
		}
	}
	return nil
}

func hasText(node *ui.Node, want string) bool {
	if tp, ok := node.Props.(*ui.TextProps); ok && tp.Content == want {
		return true
	}
	for _, child := range node.Children {
		if cn, ok := child.(*ui.Node); ok && hasText(cn, want) {
			return true
		}
	}
	return false
}

func TestPopupSurfaceSize_FitsEventPanelAndCalendar(t *testing.T) {
	app := &App{datepicker: newTestPopup()}
	w, h := app.SurfaceSize(datepickerSurfaceID)
	if w != "728px" || h != "548px" {
		t.Fatalf("surface size = (%s,%s), want (728px,548px)", w, h)
	}
}

func TestPopupRender_SyncButtonFitsFooter(t *testing.T) {
	p := newTestPopup()
	p.forceSync = func() {}
	p.lastSync = func() time.Time { return time.Date(2026, 7, 5, 5, 32, 25, 0, time.UTC) }
	root := p.Render(flex.Rect{Width: 728, Height: datepickerSurfaceHeight})
	syncButton := findNodeByKey(root, datepickerSurfaceID+":syncbtn")
	if syncButton == nil {
		t.Fatal("sync button not found")
	}
	bp, ok := syncButton.Props.(*ui.ButtonProps)
	if !ok {
		t.Fatalf("sync button props = %T, want *ui.ButtonProps", syncButton.Props)
	}
	if bp.Hover.IsZero() || bp.Pressed.IsZero() {
		t.Fatal("sync button must expose hover and pressed styles")
	}
	vp := flex.Rect{Width: 728, Height: datepickerSurfaceHeight}
	tree, _, err := ui.ConvertWithMountScope(p.Render(vp), context.Background(), nil, nil, ui.NewMountScope())
	if err != nil {
		t.Fatalf("convert: %v", err)
	}
	pos, _ := layout.LayoutNode(&tree.Root, vp)
	footer := positionedNodeByKey(pos, datepickerSurfaceID+":footer")
	button := positionedNodeByKey(pos, datepickerSurfaceID+":syncbtn")
	if footer == nil || button == nil {
		t.Fatalf("footer=%v button=%v, want both positioned", footer, button)
	}
	if button.Rect.X+button.Rect.Width > footer.Rect.X+footer.Rect.Width+0.5 {
		t.Fatalf("sync button rect %+v overflows footer rect %+v", button.Rect, footer.Rect)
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

func positionedNodeByKey(nodes []layout.PositionedNode, key string) *layout.PositionedNode {
	for i := range nodes {
		if strings.Contains(string(nodes[i].Node.InstanceKey), key) {
			return &nodes[i]
		}
	}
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
