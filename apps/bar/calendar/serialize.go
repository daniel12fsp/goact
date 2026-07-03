package calendar

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"

	ical "github.com/arran4/golang-ical"
)

// consolidatedProdID identifies the toolkit-generated display calendar.
const consolidatedProdID = "-//toolkit//bar calendar//EN"

// BuildConsolidated serializes expanded occurrences into a flat ICS calendar
// (no RRULE). Each occurrence becomes a standalone VEVENT carrying its source
// calendar id, summary, times, and the resolved COLOR, so the file is the
// single source of truth for what the UI renders.
func BuildConsolidated(occs []Occurrence) ([]byte, error) {
	cal := ical.NewCalendar()
	cal.SetProductId(consolidatedProdID)
	cal.SetMethod(ical.MethodPublish)
	for _, o := range occs {
		ev := cal.AddEvent(occurrenceUID(o))
		ev.SetSummary(o.Event.Summary)
		if o.Event.Location != "" {
			ev.SetLocation(o.Event.Location)
		}
		if o.AllDay {
			ev.SetAllDayStartAt(o.Start)
			ev.SetAllDayEndAt(o.End)
		} else {
			ev.SetStartAt(o.Start)
			ev.SetEndAt(o.End)
		}
		ev.SetColor(FormatHexColor(o.Event.Color))
		ev.SetProperty(ical.ComponentPropertyExtended("X-TOOLKIT-CALENDAR"), o.Event.CalendarID)
	}
	var buf bytes.Buffer
	if err := cal.SerializeTo(&buf); err != nil {
		return nil, fmt.Errorf("serialize consolidated: %w", err)
	}
	return buf.Bytes(), nil
}

// ParseConsolidated reads the consolidated ICS back into flat events. Color is
// recovered from the COLOR property; calendar id from X-TOOLKIT-CALENDAR.
func ParseConsolidated(r io.Reader) ([]Event, error) {
	cal, err := ical.ParseCalendar(r)
	if err != nil {
		return nil, fmt.Errorf("parse consolidated: %w", err)
	}
	out := make([]Event, 0, len(cal.Events()))
	for _, ev := range cal.Events() {
		summary := propValue(ev, ical.ComponentPropertySummary)
		location := propValue(ev, ical.ComponentPropertyLocation)
		start, allDay, ok := readStart(ev)
		if !ok {
			continue
		}
		end, endOK := readEnd(ev, start)
		if !endOK {
			end = start
			if allDay {
				end = start.AddDate(0, 0, 1)
			}
		}
		e := Event{
			UID:        propValue(ev, ical.ComponentPropertyUniqueId),
			CalendarID: propValue(ev, ical.ComponentPropertyExtended("X-TOOLKIT-CALENDAR")),
			Summary:    summary,
			Location:   location,
			Start:      start,
			End:        end,
			AllDay:     allDay,
		}
		if c := propValue(ev, ical.ComponentPropertyColor); c != "" {
			if col, ok := ParseHexColor(c); ok {
				e.Color = col
			}
		}
		out = append(out, e)
	}
	return out, nil
}

// occurrenceUID synthesizes a stable unique id for a materialized occurrence so
// the consolidated file round-trips deterministically.
func occurrenceUID(o Occurrence) string {
	return fmt.Sprintf("%s-%s@toolkit", o.Event.UID, o.Start.UTC().Format("20060102T150405Z"))
}

// FormatHexColor renders a Color as "#RRGGBBAA" (8 digits) — the consolidated
// COLOR property value.
func FormatHexColor(c Color) string {
	if c.A == 255 {
		return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02X%02X%02X%02X", c.R, c.G, c.B, c.A)
}

// ParseHexColor parses "#RGB", "#RRGGBB", or "#RRGGBBAA" (case-insensitive,
// leading # optional). Returns ok=false for malformed input.
func ParseHexColor(s string) (Color, bool) {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "#")
	if len(s) != 3 && len(s) != 6 && len(s) != 8 {
		return Color{}, false
	}
	expanded := s
	if len(s) == 3 {
		expanded = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	parseByte := func(a, b byte) (uint8, bool) {
		v, err := strconv.ParseUint(string([]byte{a, b}), 16, 16)
		if err != nil {
			return 0, false
		}
		return uint8(v), true
	}
	r, ok := parseByte(expanded[0], expanded[1])
	if !ok {
		return Color{}, false
	}
	g, ok := parseByte(expanded[2], expanded[3])
	if !ok {
		return Color{}, false
	}
	b, ok := parseByte(expanded[4], expanded[5])
	if !ok {
		return Color{}, false
	}
	a := uint8(255)
	if len(expanded) == 8 {
		if av, ok2 := parseByte(expanded[6], expanded[7]); ok2 {
			a = av
		}
	}
	return Color{R: r, G: g, B: b, A: a}, true
}
