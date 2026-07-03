package calendar

import (
	"fmt"
	"io"
	"strings"
	"time"

	ical "github.com/arran4/golang-ical"
)

// Parse reads an ICS stream and returns the events belonging to calendarID.
// Color and CalendarID are stamped here; recurrence metadata is preserved
// verbatim for later expansion. Events lacking a UID get a stable synthetic UID
// derived from start+summary so they still diff and dedup.
func Parse(calendarID string, r io.Reader) ([]Event, error) {
	cal, err := ical.ParseCalendar(r)
	if err != nil {
		return nil, fmt.Errorf("parse ics: %w", err)
	}
	out := make([]Event, 0, len(cal.Events()))
	for _, ev := range cal.Events() {
		out = append(out, parseEvent(calendarID, ev))
	}
	return out, nil
}

func parseEvent(calendarID string, ev *ical.VEvent) Event {
	uid := propValue(ev, ical.ComponentPropertyUniqueId)
	summary := propValue(ev, ical.ComponentPropertySummary)
	location := propValue(ev, ical.ComponentPropertyLocation)
	description := propValue(ev, ical.ComponentPropertyDescription)

	start, allDay, ok := readStart(ev)
	if !ok {
		// Without a start the event is unusable; skip via zero Start, caller drops.
		return Event{UID: uid, CalendarID: calendarID, Summary: summary, Location: location}
	}

	end, endOK := readEnd(ev, start)
	if !endOK {
		end = start
		if allDay {
			end = start.AddDate(0, 0, 1) // single all-day spans the whole day
		}
	}

	e := Event{
		UID:         stableUID(uid, start, summary),
		CalendarID:  calendarID,
		Summary:     summary,
		Location:    location,
		Description: description,
		Start:       start,
		End:         end,
		AllDay:      allDay,
	}

	if rr, err := ev.GetRRules(); err == nil && len(rr) > 0 {
		e.RRules = make([]string, 0, len(rr))
		for _, r := range rr {
			e.RRules = append(e.RRules, r.String())
		}
	}
	if exDates, err := ev.GetExDates(); err == nil {
		e.ExDates = exDates
	}
	if rDates, err := ev.GetRDates(); err == nil {
		e.RDates = rDates
	}
	if rid, err := ev.GetRecurrenceID(); err == nil && !rid.IsZero() {
		e.RecurrenceID = rid
	}
	if c := propValue(ev, ical.ComponentPropertyColor); c != "" {
		if col, ok := ParseHexColor(c); ok {
			e.Color = col
		}
	}
	return e
}

func readStart(ev *ical.VEvent) (start time.Time, allDay, ok bool) {
	dt := ev.GetProperty(ical.ComponentPropertyDtStart)
	if dt == nil {
		return time.Time{}, false, false
	}
	allDay = !strings.Contains(dt.Value, "T")
	t, err := ev.GetStartAt()
	if err != nil {
		return time.Time{}, false, false
	}
	return t, allDay, true
}

func readEnd(ev *ical.VEvent, start time.Time) (time.Time, bool) {
	if ev.GetProperty(ical.ComponentPropertyDtEnd) != nil {
		t, err := ev.GetEndAt()
		if err == nil {
			return t, true
		}
	}
	if dur := propValue(ev, ical.ComponentPropertyDuration); dur != "" {
		if d, ok := parseDuration(dur); ok {
			return start.Add(d), true
		}
	}
	return time.Time{}, false
}

func propValue(ev *ical.VEvent, prop ical.ComponentProperty) string {
	p := ev.GetProperty(prop)
	if p == nil {
		return ""
	}
	return strings.TrimSpace(p.Value)
}

func stableUID(uid string, start time.Time, summary string) string {
	if uid != "" {
		return uid
	}
	return fmt.Sprintf("synthetic-%s-%s", start.UTC().Format("20060102T150405Z"), sanitizeKey(summary))
}

func sanitizeKey(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			return r
		}
		return '-'
	}, s)
	return strings.Trim(s, "-")
}
