package app

import (
	"testing"
	"time"

	"toolkit/apps/bar/calendar"
	"toolkit/styles"
	"toolkit/ui"
)

// statusDotColor maps each sync health status to its UI color.
func TestStatusDotColor(t *testing.T) {
	t.Parallel()
	cases := []struct {
		status calendar.Status
		want   styles.Color
	}{
		{calendar.StatusSyncing, calDotGreen},
		{calendar.StatusOK, calDotGreen},
		{calendar.StatusDegraded, calDotYellow},
		{calendar.StatusFailed, calDotRed},
		{calendar.StatusIdle, calDotGray},
	}
	for _, tc := range cases {
		if got := statusDotColor(tc.status); got != tc.want {
			t.Errorf("statusDotColor(%v) = %v, want %v", tc.status, got, tc.want)
		}
	}
}

// nearestImminent returns the occurrence with the earliest start time.
func TestNearestImminent(t *testing.T) {
	t.Parallel()
	early := calendar.Occurrence{Event: calendar.Event{Summary: "early"}, Start: parseCalTime("2026-07-06T09:00:00Z")}
	late := calendar.Occurrence{Event: calendar.Event{Summary: "late"}, Start: parseCalTime("2026-07-06T11:00:00Z")}
	got := nearestImminent([]calendar.Occurrence{late, early})
	if got.Event.Summary != "early" {
		t.Fatalf("nearestImminent = %q, want %q", got.Event.Summary, "early")
	}
}

// marquee renders short names unchanged, empty as empty, and scrolls long ones
// after a hold period.
func TestMarquee(t *testing.T) {
	t.Parallel()
	if got := marquee("", 0); got != "" {
		t.Errorf("marquee(empty) = %q, want empty", got)
	}
	short := "Standup"
	if got := marquee(short, 0); got != short {
		t.Errorf("marquee(short) = %q, want %q", got, short)
	}
	long := "Very Long Event Name That Exceeds The Window Width Limit"
	// Before the hold elapses, the prefix is shown unchanged.
	hold := marquee(long, 0)
	if hold == long {
		t.Errorf("marquee(long, 0) = full name, want truncated window")
	}
	// After the hold, the rotation advances with the tick.
	scrolled := marquee(long, 100)
	if scrolled == hold {
		t.Errorf("marquee(long, 100) == hold; expected rotation to advance")
	}
}

// DateTime.Render renders the sync-status dot only when calendar status wired.
func TestDateTimeRender_NoCalendarStatusHasNoDot(t *testing.T) {
	t.Parallel()
	d := NewDateTime()
	d.Time.Set("12:00")
	node := d.Render(nil)
	if !hasDot(node) {
		t.Fatal("baseline render should still be a row; checking shape")
	}
	if countDots(node) != 0 {
		t.Fatalf("expected no status dot without calendar status, got %d", countDots(node))
	}
}

func TestDateTimeRender_CalendarStatusRendersDot(t *testing.T) {
	t.Parallel()
	d := NewDateTime()
	d.Time.Set("12:00")
	d.EnableCalendarStatus(calendar.StatusOK)
	node := d.Render(nil)
	if got := countDots(node); got != 1 {
		t.Fatalf("expected 1 status dot, got %d", got)
	}
}

// Tick advances the animation counter, which drives the blink phase.
func TestDateTimeTick_AdvancesAnimation(t *testing.T) {
	t.Parallel()
	d := NewDateTime()
	before := d.anim.Generation()
	d.Tick()
	if after := d.anim.Generation(); after != before+1 {
		t.Fatalf("Tick advanced gen %d -> %d, want +1", before, after)
	}
}

// blinkOn is false without imminent events; toggles with the animation counter
// when an event is imminent.
func TestDateTimeBlinkOn(t *testing.T) {
	t.Parallel()
	d := NewDateTime()
	if d.blinkOn() {
		t.Fatal("blinkOn = true without imminent events, want false")
	}
	d.SetImminent([]calendar.Occurrence{{
		Event: calendar.Event{Summary: "Soon"},
		Start: parseCalTime("2026-07-06T09:00:00Z"),
	}})
	if !d.blinkOn() {
		t.Fatal("blinkOn = false at the start of an imminent window, want true")
	}
	// Advance past one blink half-cycle: the dot should turn off.
	for i := 0; i < calBlinkPeriod; i++ {
		d.Tick()
	}
	if d.blinkOn() {
		t.Fatal("blinkOn = true after a half-cycle, want false")
	}
}

// With an imminent event, the datetime content shows the marquee name rather
// than the plain clock text.
func TestDateTimeRender_ImminentShowsMarquee(t *testing.T) {
	t.Parallel()
	d := NewDateTime()
	d.Time.Set("12:00")
	d.EnableCalendarStatus(calendar.StatusOK)
	d.SetImminent([]calendar.Occurrence{{
		Event: calendar.Event{Summary: "Dentist"},
		Start: parseCalTime("2026-07-06T09:00:00Z"),
	}})
	node := d.Render(nil)
	if !containsText(node, "Dentist") {
		t.Fatal("expected marquee text 'Dentist' in datetime render")
	}
}

// HasImminent reflects the reminder window state.
func TestDateTimeHasImminent(t *testing.T) {
	t.Parallel()
	d := NewDateTime()
	if d.HasImminent() {
		t.Fatal("HasImminent = true before SetImminent, want false")
	}
	d.SetImminent([]calendar.Occurrence{{
		Event: calendar.Event{Summary: "Soon"},
		Start: parseCalTime("2026-07-06T09:00:00Z"),
	}})
	if !d.HasImminent() {
		t.Fatal("HasImminent = false after SetImminent, want true")
	}
}

// --- helpers ---

func parseCalTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func containsText(node *ui.Node, want string) bool {
	if node == nil {
		return false
	}
	if node.Kind == ui.KindText {
		if tp, ok := node.Props.(*ui.TextProps); ok && tp.Content == want {
			return true
		}
	}
	for _, c := range node.Children {
		if n, ok := c.(*ui.Node); ok && containsText(n, want) {
			return true
		}
	}
	return false
}

func hasDot(node *ui.Node) bool { return node != nil && node.Kind == ui.KindRow }

func countDots(node *ui.Node) int {
	count := 0
	if node == nil {
		return count
	}
	for _, c := range node.Children {
		n, ok := c.(*ui.Node)
		if !ok {
			continue
		}
		if string(n.InstanceKey) == "bar:datetime:dot" {
			count++
		}
	}
	return count
}
