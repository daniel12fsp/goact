package calendar

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

const sampleICS = `BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//Test//EN
BEGIN:VEVENT
UID:meet-1@test
SUMMARY:Team sync
LOCATION:Room A
DTSTART:20260701T090000Z
DTEND:20260701T093000Z
END:VEVENT
BEGIN:VEVENT
UID:meet-2@test
SUMMARY:All-hands
DTSTART;VALUE=DATE:20260704
DTEND;VALUE=DATE:20260705
END:VEVENT
BEGIN:VEVENT
UID:meet-3@test
SUMMARY:Daily standup
DTSTART:20260701T120000Z
DTEND:20260701T121500Z
RRULE:FREQ=DAILY;COUNT=3
END:VEVENT
END:VCALENDAR`

func TestParse_ExtractsEvents(t *testing.T) {
	t.Parallel()
	evs, err := Parse("cal", strings.NewReader(sampleICS))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(evs) != 3 {
		t.Fatalf("got %d events, want 3", len(evs))
	}
	byUID := make(map[string]Event, len(evs))
	for _, ev := range evs {
		byUID[ev.UID] = ev
	}
	m1 := byUID["meet-1@test"]
	if m1.Summary != "Team sync" || m1.Location != "Room A" {
		t.Errorf("meet-1 summary/loc = %q/%q", m1.Summary, m1.Location)
	}
	if m1.AllDay {
		t.Error("timed event parsed as all-day")
	}
	m2 := byUID["meet-2@test"]
	if !m2.AllDay {
		t.Error("all-day event not detected (DTSTART;VALUE=DATE)")
	}
	m3 := byUID["meet-3@test"]
	if len(m3.RRules) != 1 || !strings.Contains(m3.RRules[0], "DAILY") {
		t.Errorf("meet-3 rrules = %v", m3.RRules)
	}
}

func TestParse_DurationProperty(t *testing.T) {
	t.Parallel()
	ics := `BEGIN:VCALENDAR
VERSION:2.0
BEGIN:VEVENT
UID:dl@test
SUMMARY:Lunch
DTSTART:20260701T120000Z
DURATION:PT1H30M
END:VEVENT
END:VCALENDAR`
	evs, err := Parse("cal", strings.NewReader(ics))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(evs) != 1 {
		t.Fatalf("got %d, want 1", len(evs))
	}
	want := time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC).Add(90 * time.Minute)
	if !evs[0].End.Equal(want) {
		t.Errorf("DURATION end = %s, want %s", evs[0].End, want)
	}
}

func TestParse_SyntheticUIDForUIDless(t *testing.T) {
	t.Parallel()
	ics := `BEGIN:VCALENDAR
VERSION:2.0
BEGIN:VEVENT
SUMMARY:No UID event
DTSTART:20260701T090000Z
DTEND:20260701T100000Z
END:VEVENT
END:VCALENDAR`
	evs, err := Parse("cal", strings.NewReader(ics))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(evs) != 1 {
		t.Fatalf("got %d, want 1", len(evs))
	}
	if evs[0].UID == "" {
		t.Error("missing UID got no synthetic fallback")
	}
	if !strings.HasPrefix(evs[0].UID, "synthetic-") {
		t.Errorf("synthetic UID = %q", evs[0].UID)
	}
}

func TestDiff_AddUpdateRemove(t *testing.T) {
	t.Parallel()
	prev := []Event{
		{UID: "a", Summary: "A", Start: at("2026-07-01T09:00:00Z")},
		{UID: "b", Summary: "B old", Start: at("2026-07-02T09:00:00Z")},
		{UID: "c", Summary: "C", Start: at("2026-07-03T09:00:00Z")},
	}
	next := []Event{
		{UID: "a", Summary: "A", Start: at("2026-07-01T09:00:00Z")},     // unchanged
		{UID: "b", Summary: "B new", Start: at("2026-07-02T09:00:00Z")}, // updated
		{UID: "d", Summary: "D", Start: at("2026-07-04T09:00:00Z")},     // added
		// c removed
	}
	res := Diff(prev, next)
	if len(res.Added) != 1 || res.Added[0].UID != "d" {
		t.Errorf("Added = %+v", res.Added)
	}
	if len(res.Updated) != 1 || res.Updated[0].UID != "b" {
		t.Errorf("Updated = %+v", res.Updated)
	}
	if len(res.Removed) != 1 || res.Removed[0].UID != "c" {
		t.Errorf("Removed = %+v", res.Removed)
	}
	if !res.Changed {
		t.Error("Changed flag false")
	}
}

func TestDiff_NoChanges(t *testing.T) {
	t.Parallel()
	prev := []Event{{UID: "a", Summary: "A", Start: at("2026-07-01T09:00:00Z")}}
	next := []Event{{UID: "a", Summary: "A", Start: at("2026-07-01T09:00:00Z")}}
	if res := Diff(prev, next); res.Changed {
		t.Errorf("expected no changes, got %+v", res)
	}
}

func at(s string) time.Time {
	v, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return v
}

func TestSerialize_RoundTrip(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 7, 1, 9, 0, 0, 0, time.UTC)
	occs := []Occurrence{
		{Event: Event{UID: "x", CalendarID: "work", Summary: "S", Color: Color{R: 255, G: 0, B: 0, A: 255}},
			Start: start, End: start.Add(time.Hour)},
	}
	data, err := BuildConsolidated(occs)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	back, err := ParseConsolidated(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("parse back: %v", err)
	}
	if len(back) != 1 {
		t.Fatalf("got %d, want 1", len(back))
	}
	if back[0].Summary != "S" || back[0].CalendarID != "work" {
		t.Errorf("round-trip = %+v", back[0])
	}
	if back[0].Color != (Color{R: 255, G: 0, B: 0, A: 255}) {
		t.Errorf("color round-trip = %+v", back[0].Color)
	}
	if !back[0].Start.Equal(start) {
		t.Errorf("start round-trip = %s want %s", back[0].Start, start)
	}
}

func TestHexColor(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in   string
		want Color
		ok   bool
	}{
		{"#FF0000", Color{255, 0, 0, 255}, true},
		{"#FF000080", Color{255, 0, 0, 128}, true},
		{"#F00", Color{255, 0, 0, 255}, true},
		{"FFAA22", Color{0xFF, 0xAA, 0x22, 255}, true},
		{"nope", Color{}, false},
	}
	for _, c := range cases {
		got, ok := ParseHexColor(c.in)
		if ok != c.ok || (ok && got != c.want) {
			t.Errorf("ParseHexColor(%q) = %+v ok=%v, want %+v ok=%v", c.in, got, ok, c.want, c.ok)
		}
	}
}
