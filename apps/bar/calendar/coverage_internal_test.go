package calendar

import (
	"bytes"
	"testing"
	"time"
)

// BuildFullCalendarsJSON then ParseFullCalendarsExport round-trips events and
// metadata; malformed input errors.
func TestParseFullCalendarsExport_RoundTripAndErrors(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 7, 6, 9, 0, 0, 0, time.UTC)
	out := SyncOutcome{
		Status: StatusOK,
		At:     time.Date(2026, 7, 6, 8, 0, 0, 0, time.UTC),
		Occurrences: []Occurrence{{
			Event: Event{UID: "u1", CalendarID: "work", Summary: "Meet alice@example.com"},
			Start: start, End: start.Add(time.Hour),
		}},
	}
	sources := []Source{{ID: "work", Spec: CalendarSpec{ID: "work", Color: Color{R: 1, G: 2, B: 3, A: 255}}}}

	data, err := BuildFullCalendarsJSON(out, sources, out.At, nil)
	if err != nil {
		t.Fatalf("BuildFullCalendarsJSON: %v", err)
	}
	if !bytes.Contains(data, []byte("Meet")) {
		t.Fatalf("export missing event title: %s", data)
	}

	exp, err := ParseFullCalendarsExport(data)
	if err != nil {
		t.Fatalf("ParseFullCalendarsExport: %v", err)
	}
	if len(exp.Events) != 1 {
		t.Fatalf("parsed events = %d, want 1", len(exp.Events))
	}
	if exp.Events[0].Title == "" {
		t.Fatal("parsed event has empty title")
	}
	// Emails are redacted in the export, never round-tripped back.
	if exp.Events[0].Title == "Meet alice@example.com" {
		t.Fatal("email leaked into export title")
	}

	// Malformed JSON must error, not silently return zero state.
	if _, err := ParseFullCalendarsExport([]byte("{not json")); err == nil {
		t.Fatal("ParseFullCalendarsExport expected error for malformed JSON")
	}
}

// statusName covers the failed and unknown statuses.
func TestStatusName(t *testing.T) {
	t.Parallel()
	cases := []struct {
		status Status
		want   string
	}{
		{StatusIdle, "idle"},
		{StatusSyncing, "syncing"},
		{StatusOK, "ok"},
		{StatusDegraded, "degraded"},
		{StatusFailed, "failed"},
		{Status(999), "unknown"},
	}
	for _, tc := range cases {
		if got := statusName(tc.status); got != tc.want {
			t.Errorf("statusName(%v) = %q, want %q", tc.status, got, tc.want)
		}
	}
}

// daysIn reports the day count for month boundaries (incl. leap February).
func TestDaysIn(t *testing.T) {
	t.Parallel()
	cases := []struct {
		year  int
		month time.Month
		want  int
	}{
		{2026, time.February, 28},
		{2024, time.February, 29}, // leap year
		{2026, time.April, 30},
		{2026, time.January, 31},
	}
	for _, tc := range cases {
		if got := daysIn(tc.year, tc.month); got != tc.want {
			t.Errorf("daysIn(%d, %v) = %d, want %d", tc.year, tc.month, got, tc.want)
		}
	}
}

// sameInstantOrDate matches all-day events on the calendar date and timed
// events on the wall-clock minute.
func TestSameInstantOrDate(t *testing.T) {
	t.Parallel()
	dayA := time.Date(2026, 7, 6, 12, 0, 0, 0, time.Local)
	dayB := time.Date(2026, 7, 6, 14, 30, 0, 0, time.Local)
	dayC := time.Date(2026, 7, 7, 12, 0, 0, 0, time.Local)
	if !sameInstantOrDate(dayA, dayB, true) {
		t.Error("all-day: same date should match")
	}
	if sameInstantOrDate(dayA, dayC, true) {
		t.Error("all-day: different date should not match")
	}

	timedA := time.Date(2026, 7, 6, 9, 30, 0, 0, time.UTC)
	timedB := time.Date(2026, 7, 6, 9, 30, 45, 0, time.UTC) // same minute
	timedC := time.Date(2026, 7, 6, 9, 31, 0, 0, time.UTC)  // next minute
	if !sameInstantOrDate(timedA, timedB, false) {
		t.Error("timed: same minute should match")
	}
	if sameInstantOrDate(timedA, timedC, false) {
		t.Error("timed: different minute should not match")
	}
}

// RawExists reports whether a raw calendar baseline is present.
func TestFileStorage_RawExists(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	storage, err := NewFileStorage(dir)
	if err != nil {
		t.Fatalf("NewFileStorage: %v", err)
	}
	if storage.RawExists("work") {
		t.Fatal("RawExists = true before write, want false")
	}
	if err := storage.WriteRaw("work", []byte("BEGIN:VCALENDAR\nEND:VCALENDAR")); err != nil {
		t.Fatalf("WriteRaw: %v", err)
	}
	if !storage.RawExists("work") {
		t.Fatal("RawExists = false after write, want true")
	}
	if storage.RawExists("unknown") {
		t.Fatal("RawExists = true for unknown id, want false")
	}
}

// Engine.SetWindow overrides defaults; Status and LastOK reflect sync outcome.
func TestEngine_SetWindowStatusLastOK(t *testing.T) {
	t.Parallel()
	f := &fakeFetcher{responses: map[string]string{
		"https://cal/work": ics("Meet"),
	}}
	e := newTestEngine(t, f)
	e.SetWindow(time.Hour, 24*time.Hour) // positive lookback + horizon

	out := e.Sync()
	if out.Status != StatusOK {
		t.Fatalf("Sync status = %v, want OK", out.Status)
	}
	if e.Status() != StatusOK {
		t.Fatalf("Status() = %v, want OK", e.Status())
	}
	if e.LastOK().IsZero() {
		t.Fatal("LastOK = zero after successful sync, want set")
	}
}
