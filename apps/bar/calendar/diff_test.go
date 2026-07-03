package calendar

import (
	"testing"
	"time"
)

func TestDiffReportsFieldLevelUpdateDiffs(t *testing.T) {
	t.Parallel()
	prev := Event{
		UID:      "a",
		Summary:  "Meet",
		Location: "Room A",
		Start:    time.Date(2026, 7, 1, 10, 0, 0, 0, time.UTC),
		End:      time.Date(2026, 7, 1, 11, 0, 0, 0, time.UTC),
		RRules:   []string{"FREQ=WEEKLY", "COUNT=2"},
	}
	next := prev
	next.Summary = "Meet renamed"
	next.Start = time.Date(2026, 7, 1, 10, 30, 0, 0, time.UTC)
	next.RRules = []string{"COUNT=3", "FREQ=WEEKLY"}

	res := Diff([]Event{prev}, []Event{next})
	if len(res.Updated) != 1 {
		t.Fatalf("Updated = %d, want 1", len(res.Updated))
	}
	if len(res.UpdateDiffs) != 1 {
		t.Fatalf("UpdateDiffs = %d, want 1", len(res.UpdateDiffs))
	}
	fields := map[string]EventFieldDiff{}
	for _, diff := range res.UpdateDiffs[0].Fields {
		fields[diff.Field] = diff
	}
	for _, field := range []string{"summary", "start", "rrules"} {
		if _, ok := fields[field]; !ok {
			t.Fatalf("missing field diff %q in %+v", field, res.UpdateDiffs[0].Fields)
		}
	}
	if fields["summary"].Previous != "Meet" || fields["summary"].Current != "Meet renamed" {
		t.Fatalf("summary diff = %+v", fields["summary"])
	}
	if fields["rrules"].Previous != "COUNT=2;FREQ=WEEKLY" || fields["rrules"].Current != "COUNT=3;FREQ=WEEKLY" {
		t.Fatalf("rrules diff = %+v", fields["rrules"])
	}
}

func TestDiffDoesNotReportUpdateDiffsForUnchangedEvents(t *testing.T) {
	t.Parallel()
	ev := Event{UID: "a", Summary: "Meet", Start: time.Date(2026, 7, 1, 10, 0, 0, 0, time.UTC)}
	res := Diff([]Event{ev}, []Event{ev})
	if len(res.Updated) != 0 || len(res.UpdateDiffs) != 0 || res.Changed {
		t.Fatalf("Diff reported change for unchanged event: %+v", res)
	}
}

func TestDiffKeysRecurringOverridesByRecurrenceID(t *testing.T) {
	t.Parallel()
	master := Event{
		UID:     "series",
		Summary: "Daily",
		Start:   time.Date(2026, 3, 12, 16, 35, 0, 0, time.UTC),
		End:     time.Date(2026, 3, 12, 17, 0, 0, 0, time.UTC),
		RRules:  []string{"FREQ=WEEKLY;UNTIL=20260623T045959Z;BYDAY=TU,TH;WKST=MO"},
	}
	override := Event{
		UID:          "series",
		Summary:      "Daily",
		Start:        time.Date(2026, 6, 9, 16, 35, 0, 0, time.UTC),
		End:          time.Date(2026, 6, 9, 17, 0, 0, 0, time.UTC),
		RecurrenceID: time.Date(2026, 6, 9, 16, 35, 0, 0, time.UTC),
	}

	res := Diff([]Event{override, master}, []Event{master, override})
	if res.HasChanges() || len(res.UpdateDiffs) != 0 {
		t.Fatalf("Diff should not compare master with override sharing UID: %+v", res)
	}
}
