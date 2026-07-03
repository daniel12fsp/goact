package calendar

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// Diff compares two event sets for one calendar, keyed by VEVENT identity
// (UID + RECURRENCE-ID). prev is the baseline (last synced), next is the
// freshly parsed version. The returned SyncResult reports added, updated, and
// removed events. FirstSync should be set by the caller when prev is empty
// (cold populate).
func Diff(prev, next []Event) SyncResult {
	prevByKey := indexByEventKey(prev)
	nextByKey := indexByEventKey(next)

	res := SyncResult{}
	for key, ne := range nextByKey {
		pe, ok := prevByKey[key]
		if !ok {
			res.Added = append(res.Added, ne)
			continue
		}
		diffs := eventFieldDiffs(pe, ne)
		if len(diffs) > 0 {
			res.Updated = append(res.Updated, ne)
			res.UpdateDiffs = append(res.UpdateDiffs, EventUpdateDiff{Event: ne, Fields: diffs})
		}
	}
	for key, pe := range prevByKey {
		if _, ok := nextByKey[key]; !ok {
			res.Removed = append(res.Removed, pe)
		}
	}

	sortByEventKey(res.Added)
	sortByEventKey(res.Updated)
	sortUpdateDiffs(res.UpdateDiffs)
	sortByEventKey(res.Removed)
	res.Changed = res.HasChanges()
	return res
}

func indexByEventKey(events []Event) map[string]Event {
	m := make(map[string]Event, len(events))
	for _, e := range events {
		m[eventKey(e)] = e
	}
	return m
}

func eventKey(e Event) string {
	return e.UID + "\x00" + formatDiffTime(e.RecurrenceID)
}

func eventFieldDiffs(prev, next Event) []EventFieldDiff {
	diffs := make([]EventFieldDiff, 0, 9)
	appendStringDiff := func(field, previous, current string) {
		if previous != current {
			diffs = append(diffs, EventFieldDiff{Field: field, Previous: previous, Current: current})
		}
	}
	appendStringDiff("summary", prev.Summary, next.Summary)
	appendStringDiff("location", prev.Location, next.Location)
	appendStringDiff("start", formatDiffTime(prev.Start), formatDiffTime(next.Start))
	appendStringDiff("end", formatDiffTime(prev.End), formatDiffTime(next.End))
	appendStringDiff("all_day", fmt.Sprintf("%t", prev.AllDay), fmt.Sprintf("%t", next.AllDay))
	appendStringDiff("recurrence_id", formatDiffTime(prev.RecurrenceID), formatDiffTime(next.RecurrenceID))
	appendStringDiff("rrules", sortedStrings(prev.RRules), sortedStrings(next.RRules))
	appendStringDiff("exdates", instants(prev.ExDates), instants(next.ExDates))
	appendStringDiff("rdates", instants(prev.RDates), instants(next.RDates))
	return diffs
}

func formatDiffTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339Nano)
}

func sortedStrings(values []string) string {
	out := append([]string(nil), values...)
	sort.Strings(out)
	return strings.Join(out, ";")
}

func instants(ts []time.Time) string {
	out := make([]string, 0, len(ts))
	for _, t := range ts {
		out = append(out, formatDiffTime(t))
	}
	sort.Strings(out)
	return strings.Join(out, ";")
}

func sortByEventKey(events []Event) {
	sort.Slice(events, func(i, j int) bool { return eventKey(events[i]) < eventKey(events[j]) })
}

func sortUpdateDiffs(diffs []EventUpdateDiff) {
	sort.Slice(diffs, func(i, j int) bool { return eventKey(diffs[i].Event) < eventKey(diffs[j].Event) })
}
