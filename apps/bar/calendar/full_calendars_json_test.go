package calendar

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestBuildFullCalendarsJSON_RedactsEmailsAndIgnoresBefore2024(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 7, 2, 9, 0, 0, 0, time.UTC)
	old := time.Date(2023, 12, 31, 23, 0, 0, 0, time.UTC)
	out := SyncOutcome{
		At:     now,
		Status: StatusOK,
		Results: []SyncResult{{
			CalendarID: "team@example.com",
			Added: []Event{{
				UID:        "new@example.com",
				CalendarID: "team@example.com",
				Summary:    "Planning bob@example.com",
				Start:      now,
			}},
			Updated: []Event{{
				UID:        "old-update",
				CalendarID: "team@example.com",
				Summary:    "Old update",
				Start:      old,
			}},
			Removed: []Event{{
				UID:        "gone",
				CalendarID: "team@example.com",
				Summary:    "Gone",
				Start:      now.Add(time.Hour),
			}},
		}},
		Occurrences: []Occurrence{
			{Event: Event{UID: "new@example.com", CalendarID: "team@example.com", Summary: "Planning bob@example.com", Location: "alice@example.com", Start: now, End: now.Add(time.Hour), Color: Color{R: 1, G: 2, B: 3, A: 255}}, Start: now, End: now.Add(time.Hour)},
			{Event: Event{UID: "ancient", CalendarID: "team@example.com", Summary: "Ancient", Start: old, End: old.Add(time.Hour)}, Start: old, End: old.Add(time.Hour)},
		},
	}
	data, err := BuildFullCalendarsJSON(out, []Source{{
		ID: "team@example.com",
		Spec: CalendarSpec{
			ID:        "team@example.com",
			Color:     Color{R: 1, G: 2, B: 3, A: 255},
			Reminders: []ReminderRule{{Pattern: "planning", Lead: time.Minute}},
		},
	}}, now, nil)
	if err != nil {
		t.Fatalf("BuildFullCalendarsJSON: %v", err)
	}
	text := string(data)
	for _, leaked := range []string{"team@example.com", "new@example.com", "bob@example.com", "alice@example.com", "Ancient", "Old update"} {
		if strings.Contains(text, leaked) {
			t.Fatalf("export leaked %q in:\n%s", leaked, text)
		}
	}
	var export FullCalendarsExport
	if err := json.Unmarshal(data, &export); err != nil {
		t.Fatalf("unmarshal export: %v", err)
	}
	if export.Metadata.Changes.Added != 1 || export.Metadata.Changes.Changed != 0 || export.Metadata.Changes.Deleted != 1 {
		t.Fatalf("changes = %+v, want added=1 changed=0 deleted=1", export.Metadata.Changes)
	}
	if len(export.Events) != 1 {
		t.Fatalf("events = %d, want 1", len(export.Events))
	}
	if export.Events[0].Title != "Planning <redacted-email>" || export.Events[0].Location != "<redacted-email>" {
		t.Fatalf("sanitized event = %+v", export.Events[0])
	}
	if len(export.Calendars) != 1 || export.Calendars[0].ID != "<redacted-email>" || export.Calendars[0].ReminderRules != 1 {
		t.Fatalf("calendar source metadata = %+v", export.Calendars)
	}
}

func TestBuildFullCalendarsJSON_PersistsSourceETags(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 7, 2, 9, 0, 0, 0, time.UTC)
	out := SyncOutcome{At: now, Status: StatusOK}
	data, err := BuildFullCalendarsJSON(out, []Source{{
		ID:  "work",
		URL: "https://example.com/work.ics",
		Spec: CalendarSpec{
			ID: "work",
		},
	}}, now, map[string]string{"work": `"abc123"`})
	if err != nil {
		t.Fatalf("BuildFullCalendarsJSON: %v", err)
	}
	var export FullCalendarsExport
	if err := json.Unmarshal(data, &export); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if export.Metadata.SourceETags == nil {
		t.Fatal("source_etags is nil in output")
	}
	if got := export.Metadata.SourceETags["work"]; got != `"abc123"` {
		t.Fatalf("source_etags[\"work\"] = %q, want %q", got, `"abc123"`)
	}
}
