package calendar

import (
	"testing"
	"time"
)

func TestExpand_DailyCount(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 7, 1, 9, 0, 0, 0, time.UTC)
	e := Event{UID: "d", Start: start, End: start.Add(time.Hour), RRules: []string{"FREQ=DAILY;COUNT=5"}}
	from := start.AddDate(0, 0, -1)
	to := start.AddDate(0, 0, 30)
	occs := Expand([]Event{e}, from, to)
	if len(occs) != 5 {
		t.Fatalf("got %d occurrences, want 5", len(occs))
	}
	for i, o := range occs {
		want := start.AddDate(0, 0, i)
		if !o.Start.Equal(want) {
			t.Errorf("occ %d start=%s want %s", i, o.Start, want)
		}
	}
}

func TestExpand_DailyUntil(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 7, 1, 9, 0, 0, 0, time.UTC)
	until := time.Date(2026, 7, 4, 9, 0, 0, 0, time.UTC)
	e := Event{UID: "d", Start: start, End: start.Add(time.Hour), RRules: []string{"FREQ=DAILY;UNTIL=20260704T090000Z"}}
	occs := Expand([]Event{e}, start.AddDate(0, 0, -1), start.AddDate(0, 0, 30))
	if len(occs) != 4 { // 1,2,3,4 July inclusive
		t.Fatalf("got %d occurrences, want 4 (UNTIL inclusive)", len(occs))
	}
	if !occs[len(occs)-1].Start.Equal(until) {
		t.Errorf("last occ=%s want UNTIL %s", occs[len(occs)-1].Start, until)
	}
}

func TestExpand_WeeklyByDay(t *testing.T) {
	t.Parallel()
	// Wednesday, 2026-07-01 (a Wed).
	start := time.Date(2026, 7, 1, 10, 0, 0, 0, time.UTC)
	e := Event{UID: "w", Start: start, End: start.Add(time.Hour),
		RRules: []string{"FREQ=WEEKLY;BYDAY=MO,WE,FR;COUNT=6"}}
	occs := Expand([]Event{e}, start.AddDate(0, 0, -1), start.AddDate(0, 0, 30))
	if len(occs) != 6 {
		t.Fatalf("got %d, want 6", len(occs))
	}
	// Series: Wed(1), Fri(3), Mon(6), Wed(8), Fri(10), Mon(13).
	wantDays := []int{1, 3, 6, 8, 10, 13}
	for i, o := range occs {
		if o.Start.Day() != wantDays[i] {
			t.Errorf("occ %d day=%d want %d", i, o.Start.Day(), wantDays[i])
		}
		if o.Start.Weekday() != time.Monday && o.Start.Weekday() != time.Wednesday && o.Start.Weekday() != time.Friday {
			t.Errorf("occ %d weekday=%v not in BYDAY", i, o.Start.Weekday())
		}
	}
}

func TestExpand_MonthlyNthWeekday(t *testing.T) {
	t.Parallel()
	// Second Monday of each month, COUNT=3, starting 2026-07-13 (2nd Mon Jul 2026).
	start := time.Date(2026, 7, 13, 8, 0, 0, 0, time.UTC)
	e := Event{UID: "m", Start: start, End: start.Add(time.Hour),
		RRules: []string{"FREQ=MONTHLY;BYDAY=2MO;COUNT=3"}}
	occs := Expand([]Event{e}, start.AddDate(0, 0, -1), start.AddDate(0, 0, 120))
	if len(occs) != 3 {
		t.Fatalf("got %d, want 3", len(occs))
	}
	want := []time.Time{
		time.Date(2026, 7, 13, 8, 0, 0, 0, time.UTC),
		time.Date(2026, 8, 10, 8, 0, 0, 0, time.UTC),
		time.Date(2026, 9, 14, 8, 0, 0, 0, time.UTC),
	}
	for i, o := range occs {
		if !o.Start.Equal(want[i]) {
			t.Errorf("occ %d start=%s want %s", i, o.Start, want[i])
		}
		if o.Start.Weekday() != time.Monday {
			t.Errorf("occ %d not Monday", i)
		}
	}
}

func TestExpand_ExDateSkipsOccurrence(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 7, 1, 9, 0, 0, 0, time.UTC)
	skip := time.Date(2026, 7, 3, 9, 0, 0, 0, time.UTC)
	e := Event{UID: "e", Start: start, End: start.Add(time.Hour),
		RRules: []string{"FREQ=DAILY;COUNT=5"}, ExDates: []time.Time{skip}}
	occs := Expand([]Event{e}, start.AddDate(0, 0, -1), start.AddDate(0, 0, 30))
	if len(occs) != 4 {
		t.Fatalf("got %d, want 4 (one EXDATE removed)", len(occs))
	}
	for _, o := range occs {
		if o.Start.Day() == 3 {
			t.Error("EXDATE occurrence not skipped")
		}
	}
}

func TestExpand_WindowFilter(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 7, 1, 9, 0, 0, 0, time.UTC)
	e := Event{UID: "f", Start: start, End: start.Add(time.Hour), RRules: []string{"FREQ=DAILY;COUNT=100"}}
	from := time.Date(2026, 7, 5, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 7, 10, 0, 0, 0, 0, time.UTC)
	occs := Expand([]Event{e}, from, to)
	// Overlaps [Jul5, Jul10): occurrences starting Jul5..Jul9 inclusive (end Jul10 10:00 also overlaps but start Jul10>to? start Jul10 9:00 <= to Jul10 0:00? no, Jul10 9:00 > Jul10 0:00 → excluded).
	if len(occs) != 5 {
		t.Fatalf("got %d, want 5 (Jul5..Jul9)", len(occs))
	}
}

func TestExpand_NonRecurring(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 7, 1, 9, 0, 0, 0, time.UTC)
	e := Event{UID: "s", Start: start, End: start.Add(time.Hour)}
	occs := Expand([]Event{e}, start.AddDate(0, 0, -1), start.AddDate(0, 0, 1))
	if len(occs) != 1 || !occs[0].Start.Equal(start) {
		t.Fatalf("got %+v, want single occurrence at start", occs)
	}
}

func TestExpand_AllDayDuration(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	e := Event{UID: "a", Start: start, End: start.AddDate(0, 0, 1), AllDay: true,
		RRules: []string{"FREQ=DAILY;COUNT=2"}}
	occs := Expand([]Event{e}, start.AddDate(0, 0, -1), start.AddDate(0, 0, 5))
	for _, o := range occs {
		if !o.AllDay {
			t.Error("occurrence not all-day")
		}
		if o.End.Equal(o.Start) {
			t.Error("all-day occurrence has zero duration")
		}
	}
}
