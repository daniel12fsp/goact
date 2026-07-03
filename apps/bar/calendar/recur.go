package calendar

import (
	"time"

	ical "github.com/arran4/golang-ical"
)

// Expansion caps bound work for pathological or infinite series. 50k per rule
// is well above any realistic monthly-series window (a daily series over the
// ~3-year display horizon is ~1100 occurrences).
const maxOccurrencesPerRule = 50000

// Expand materializes concrete Occurrences for every event overlapping
// [from,to]. Recurring masters are expanded from their series start (so COUNT
// semantics hold), then window-filtered; RDates add occurrences, ExDates and
// recurrence overrides (RECURRENCE-ID) remove the master's slot and emit their
// own moved instance.
func Expand(events []Event, from, to time.Time) []Occurrence {
	overrides := indexOverrides(events)
	masters := make([]Event, 0, len(events))
	for _, e := range events {
		if e.IsOverride() {
			continue
		}
		masters = append(masters, e)
	}

	out := make([]Occurrence, 0, len(masters))
	for _, m := range masters {
		ovForUID := overrides[m.UID]
		exSet := exDateSet(m.ExDates)
		dur := m.End.Sub(m.Start)
		if m.AllDay && dur < 0 {
			dur = 24 * time.Hour
		}

		emit := func(start time.Time) {
			occ := Occurrence{Event: m, Start: start, End: start.Add(dur), AllDay: m.AllDay}
			if overlapsWindow(occ, from, to) && !skippedBy(exSet, ovForUID, start, m.AllDay) {
				out = append(out, occ)
			}
		}

		if !m.IsRecurring() {
			emit(m.Start)
			continue
		}
		for _, raw := range m.RRules {
			rule, err := ical.ParseRecurrenceRule(raw)
			if err != nil {
				continue // malformed rule: skip rather than drop the whole calendar
			}
			expandRule(rule, m, emit)
		}
		for _, rd := range m.RDates {
			emit(rd)
		}
	}

	// Overrides emit at their own (possibly moved) start.
	for _, byRID := range overrides {
		for _, ov := range byRID {
			occ := Occurrence{Event: ov, Start: ov.Start, End: ov.End, AllDay: ov.AllDay}
			if overlapsWindow(occ, from, to) {
				out = append(out, occ)
			}
		}
	}
	return out
}

func indexOverrides(events []Event) map[string]map[time.Time]Event {
	m := make(map[string]map[time.Time]Event)
	for _, e := range events {
		if !e.IsOverride() {
			continue
		}
		byRID, ok := m[e.UID]
		if !ok {
			byRID = make(map[time.Time]Event)
			m[e.UID] = byRID
		}
		byRID[e.RecurrenceID] = e
	}
	return m
}

func exDateSet(ex []time.Time) map[time.Time]struct{} {
	s := make(map[time.Time]struct{}, len(ex))
	for _, t := range ex {
		s[instantKey(t)] = struct{}{}
	}
	return s
}

// skippedBy reports whether the master occurrence at start is removed by an
// EXDATE or replaced by a recurrence override.
func skippedBy(ex map[time.Time]struct{}, overrides map[time.Time]Event, start time.Time, allDay bool) bool {
	if _, ok := ex[instantKey(start)]; ok {
		return true
	}
	for rid := range overrides {
		if sameInstantOrDate(rid, start, allDay) {
			return true
		}
	}
	return false
}

func overlapsWindow(o Occurrence, from, to time.Time) bool {
	return !o.Start.After(to) && !o.End.Before(from)
}

// instantKey normalizes a time for EXDATE matching. EXDATE values may carry a
// different location than the generated occurrence; compare on the wall-clock
// minute to avoid missing a match across zones.
func instantKey(t time.Time) time.Time {
	t = t.Local()
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), 0, 0, time.Local)
}

func sameInstantOrDate(a, b time.Time, allDay bool) bool {
	if allDay {
		a, b = a.Local(), b.Local()
		return a.Year() == b.Year() && a.Month() == b.Month() && a.Day() == b.Day()
	}
	return instantKey(a).Equal(instantKey(b))
}

// expandRule drives a single RRULE, invoking emit for each candidate start
// (including pre-window ones, since COUNT counts from the series start).
func expandRule(rule *ical.RecurrenceRule, m Event, emit func(time.Time)) {
	count := rule.Count
	until := rule.Until
	generated := 0

	shouldStop := func(t time.Time) bool {
		if !until.IsZero() && t.After(until) {
			return true
		}
		return generated >= maxOccurrencesPerRule
	}
	// emitCandidate honors COUNT and bounds; returns false to stop the series.
	emitCandidate := func(t time.Time) bool {
		generated++
		if count > 0 && generated > count {
			return false
		}
		if shouldStop(t) {
			// UNTIL is inclusive: emit if exactly at/under, then stop.
			if !until.IsZero() && !t.After(until) {
				emit(t)
			}
			return false
		}
		emit(t)
		return true
	}

	switch rule.Freq {
	case ical.FrequencyDaily:
		for t := m.Start; ; t = t.AddDate(0, 0, intervalOr(rule.Interval)) {
			if !emitCandidate(t) {
				return
			}
			if t.After(m.Start.AddDate(0, 0, intervalOr(rule.Interval)*maxOccurrencesPerRule)) {
				return
			}
		}
	case ical.FrequencyWeekly:
		expandWeekly(rule, m, emitCandidate)
	case ical.FrequencyMonthly:
		expandMonthly(rule, m, emitCandidate)
	case ical.FrequencyYearly:
		for t := m.Start; ; t = t.AddDate(intervalOr(rule.Interval), 0, 0) {
			if !emitCandidate(t) {
				return
			}
			if t.After(m.Start.AddDate(intervalOr(rule.Interval)*maxOccurrencesPerRule, 0, 0)) {
				return
			}
		}
	default:
		// SECONDLY/MINUTELY/HOURLY are unsupported; emit the seed once.
		emit(m.Start)
	}
}

func expandWeekly(rule *ical.RecurrenceRule, m Event, emit func(time.Time) bool) {
	interval := intervalOr(rule.Interval)
	wkst := weekdayIndex(rule.Wkst) // 0=Monday..6=Sunday; default Monday
	if wkst < 0 {
		wkst = 0
	}

	if len(rule.ByDay) == 0 {
		for t := m.Start; ; t = addWeeks(t, interval) {
			if !emit(t) {
				return
			}
		}
	}

	// Sort BYDAY weekdays by their position after WKST.
	offsets := bydayOffsets(rule.ByDay, wkst)
	weekStart := weekStartOf(m.Start, wkst)
	loc := m.Start.Location()
	hh, mm, ss := m.Start.Clock()
	stampTime := func(day time.Time) time.Time {
		return time.Date(day.Year(), day.Month(), day.Day(), hh, mm, ss, 0, loc)
	}
	for w := 0; ; w++ {
		ws := addWeeks(weekStart, w*interval)
		for _, off := range offsets {
			t := stampTime(ws.AddDate(0, 0, off))
			if t.Before(m.Start) {
				continue // occurrences before DTSTART are not part of the set
			}
			if !emit(t) {
				return
			}
		}
		// Guard against unbounded loops when COUNT/UNTIL absent.
		if ws.After(m.Start.AddDate(0, 0, interval*7*maxOccurrencesPerRule)) {
			return
		}
	}
}

func expandMonthly(rule *ical.RecurrenceRule, m Event, emit func(time.Time) bool) {
	interval := intervalOr(rule.Interval)
	if len(rule.ByDay) == 0 && len(rule.ByMonthDay) == 0 {
		for t := m.Start; ; t = t.AddDate(0, interval, 0) {
			if !emit(t) {
				return
			}
		}
	}
	for months := 0; ; months++ {
		base := m.Start.AddDate(0, months*interval, 0)
		year, month := base.Year(), base.Month()
		cands := monthlyCandidates(year, month, m, rule)
		for _, t := range cands {
			if t.Before(m.Start) {
				continue
			}
			if !emit(t) {
				return
			}
		}
		if base.After(m.Start.AddDate(0, interval*maxOccurrencesPerRule, 0)) {
			return
		}
	}
}

func monthlyCandidates(year int, month time.Month, m Event, rule *ical.RecurrenceRule) []time.Time {
	var out []time.Time
	if len(rule.ByMonthDay) > 0 {
		for _, d := range rule.ByMonthDay {
			t := time.Date(year, month, d, m.Start.Hour(), m.Start.Minute(), 0, 0, m.Start.Location())
			if t.Month() != month || d < 1 {
				continue // invalid day-of-month (e.g. Feb 30) normalizes; skip
			}
			out = append(out, t)
		}
	}
	for _, wn := range rule.ByDay {
		wd := icalWeekdayToTime(wn.Day)
		if wn.OrdWeek == 0 {
			// Every matching weekday in the month.
			for d := 1; d <= daysIn(year, month); d++ {
				t := time.Date(year, month, d, m.Start.Hour(), m.Start.Minute(), 0, 0, m.Start.Location())
				if t.Weekday() == wd {
					out = append(out, t)
				}
			}
			continue
		}
		if t, ok := nthWeekdayOfMonth(year, month, wd, wn.OrdWeek, m.Start); ok {
			out = append(out, t)
		}
	}
	return out
}

func nthWeekdayOfMonth(year int, month time.Month, wd time.Weekday, ord int, seed time.Time) (time.Time, bool) {
	hh, mm := seed.Hour(), seed.Minute()
	if ord > 0 {
		first := time.Date(year, month, 1, hh, mm, 0, 0, seed.Location())
		delta := (int(wd) - int(first.Weekday()) + 7) % 7
		day := 1 + delta + (ord-1)*7
		t := time.Date(year, month, day, hh, mm, 0, 0, seed.Location())
		if t.Month() != month {
			return time.Time{}, false
		}
		return t, true
	}
	// ord < 0: count from the last day backward.
	last := daysIn(year, month)
	lastDate := time.Date(year, month, last, hh, mm, 0, 0, seed.Location())
	delta := (int(lastDate.Weekday()) - int(wd) + 7) % 7
	day := last - delta - (-ord-1)*7
	t := time.Date(year, month, day, hh, mm, 0, 0, seed.Location())
	if t.Month() != month || day < 1 {
		return time.Time{}, false
	}
	return t, true
}

func intervalOr(i int) int {
	if i <= 0 {
		return 1
	}
	return i
}

func addWeeks(t time.Time, n int) time.Time { return t.AddDate(0, 0, 7*n) }

// goWeekdayToISO maps Go's time.Weekday (Sunday=0..Saturday=6) to ISO order
// (Monday=0..Sunday=6).
func goWeekdayToISO(w time.Weekday) int {
	return (int(w) + 6) % 7
}

// weekdayIndex maps an ical.Weekday ("MO".."SU") to ISO order (Monday=0..6),
// or -1 when empty/unknown.
func weekdayIndex(w ical.Weekday) int {
	return icalWeekdayToISOIndex(w)
}

func icalWeekdayToISOIndex(w ical.Weekday) int {
	switch w {
	case ical.WeekdayMonday:
		return 0
	case ical.WeekdayTuesday:
		return 1
	case ical.WeekdayWednesday:
		return 2
	case ical.WeekdayThursday:
		return 3
	case ical.WeekdayFriday:
		return 4
	case ical.WeekdaySaturday:
		return 5
	case ical.WeekdaySunday:
		return 6
	}
	return -1
}

func icalWeekdayToTime(w ical.Weekday) time.Weekday {
	switch w {
	case ical.WeekdaySunday:
		return time.Sunday
	case ical.WeekdayMonday:
		return time.Monday
	case ical.WeekdayTuesday:
		return time.Tuesday
	case ical.WeekdayWednesday:
		return time.Wednesday
	case ical.WeekdayThursday:
		return time.Thursday
	case ical.WeekdayFriday:
		return time.Friday
	case ical.WeekdaySaturday:
		return time.Saturday
	}
	return time.Sunday
}

// bydayOffsets returns, for each BYDAY entry, its day-offset after the week's
// WKST anchor. Ordinal parts of BYDAY are ignored at the weekly frequency.
func bydayOffsets(byday []ical.WeekdayNum, wkst int) []int {
	out := make([]int, 0, len(byday))
	for _, wn := range byday {
		idx := icalWeekdayToISOIndex(wn.Day)
		if idx < 0 {
			continue
		}
		off := (idx - wkst + 7) % 7
		out = append(out, off)
	}
	return out
}

func weekStartOf(t time.Time, wkstISO int) time.Time {
	// Anchor to the most recent wkst at/before t, in t's own location so the
	// wall-clock date is preserved across zones.
	loc := t.Location()
	midnight := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
	delta := (goWeekdayToISO(midnight.Weekday()) - wkstISO + 7) % 7
	return midnight.AddDate(0, 0, -delta)
}

func daysIn(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}
