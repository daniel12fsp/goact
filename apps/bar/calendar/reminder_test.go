package calendar

import (
	"testing"
	"time"
)

func TestResolveLead_DefaultAndOverride(t *testing.T) {
	t.Parallel()
	spec := CalendarSpec{
		ID: "work",
		Reminders: []ReminderRule{
			{Pattern: "standup", Lead: 10 * time.Minute},
			{Pattern: "(?i)flight", IsRegex: true, Lead: 24 * time.Hour},
		},
	}
	// No match → default.
	if got := ResolveLead(spec, Event{Summary: "lunch"}, 5*time.Minute); got != 5*time.Minute {
		t.Errorf("default lead = %v, want 5m", got)
	}
	// Substring match overrides default.
	if got := ResolveLead(spec, Event{Summary: "Daily standup"}, 5*time.Minute); got != 10*time.Minute {
		t.Errorf("standup lead = %v, want 10m", got)
	}
	// Regex match overrides with the longer lead.
	if got := ResolveLead(spec, Event{Summary: "Flight to Lisbon"}, 5*time.Minute); got != 24*time.Hour {
		t.Errorf("flight lead = %v, want 24h", got)
	}
}

func TestResolveLead_MalformedRegexSkipped(t *testing.T) {
	t.Parallel()
	spec := CalendarSpec{ID: "x", Reminders: []ReminderRule{
		{Pattern: "(", IsRegex: true, Lead: time.Hour},
		{Pattern: "ok", Lead: 7 * time.Minute},
	}}
	if got := ResolveLead(spec, Event{Summary: "ok"}, 5*time.Minute); got != 7*time.Minute {
		t.Errorf("after skipping bad regex = %v, want 7m", got)
	}
}

func TestDueReminders_WithinWindow(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 7, 1, 8, 55, 0, 0, time.UTC)
	occs := []Occurrence{
		{Event: Event{Summary: "soon"}, Start: now.Add(4 * time.Minute)},  // starts 09:00 → due at 5m lead
		{Event: Event{Summary: "later"}, Start: now.Add(2 * time.Hour)},   // not due
		{Event: Event{Summary: "past"}, Start: now.Add(-1 * time.Minute)}, // already started
	}
	due := DueReminders(occs, now, func(Occurrence) time.Duration { return 5 * time.Minute })
	if len(due) != 1 {
		t.Fatalf("got %d due, want 1 (only 'soon')", len(due))
	}
	if due[0].Occurrence.Event.Summary != "soon" {
		t.Errorf("due summary = %q, want 'soon'", due[0].Occurrence.Event.Summary)
	}
}
