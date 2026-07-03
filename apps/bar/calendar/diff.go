package calendar

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// Diff compares two event sets for one calendar, keyed by UID. prev is the
// baseline (last synced), next is the freshly parsed version. The returned
// SyncResult reports added, updated, and removed events. FirstSync should be
// set by the caller when prev is empty (cold populate).
func Diff(prev, next []Event) SyncResult {
	prevByUID := indexByUID(prev)
	nextByUID := indexByUID(next)

	res := SyncResult{}
	for uid, ne := range nextByUID {
		pe, ok := prevByUID[uid]
		if !ok {
			res.Added = append(res.Added, ne)
			continue
		}
		if signature(pe) != signature(ne) {
			res.Updated = append(res.Updated, ne)
		}
	}
	for uid, pe := range prevByUID {
		if _, ok := nextByUID[uid]; !ok {
			res.Removed = append(res.Removed, pe)
		}
	}

	sortByUID(res.Added)
	sortByUID(res.Updated)
	sortByUID(res.Removed)
	res.Changed = res.HasChanges()
	return res
}

func indexByUID(events []Event) map[string]Event {
	m := make(map[string]Event, len(events))
	for _, e := range events {
		m[e.UID] = e
	}
	return m
}

// signature returns a deterministic fingerprint of the mutable fields that, if
// changed, should refresh the event's occurrences and reminders.
func signature(e Event) string {
	var b strings.Builder
	fmt.Fprintf(&b, "s=%q|loc=%q|st=%s|en=%s|ad=%t|rid=%s",
		e.Summary, e.Location, e.Start.UTC().Format(time.RFC3339Nano),
		e.End.UTC().Format(time.RFC3339Nano), e.AllDay, e.RecurrenceID.UTC().Format(time.RFC3339Nano))
	rr := append([]string(nil), e.RRules...)
	sort.Strings(rr)
	b.WriteString("|rr=")
	b.WriteString(strings.Join(rr, ";"))
	ex := instants(e.ExDates)
	rd := instants(e.RDates)
	fmt.Fprintf(&b, "|ex=%s|rd=%s", ex, rd)
	return b.String()
}

func instants(ts []time.Time) string {
	out := make([]string, 0, len(ts))
	for _, t := range ts {
		out = append(out, t.UTC().Format(time.RFC3339Nano))
	}
	sort.Strings(out)
	return strings.Join(out, ";")
}

func sortByUID(events []Event) {
	sort.Slice(events, func(i, j int) bool { return events[i].UID < events[j].UID })
}
