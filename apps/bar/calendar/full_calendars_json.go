package calendar

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

// FullCalendarsMinTime is the oldest event/occurrence start retained in the
// exported full calendar JSON and sync audit summaries.
var FullCalendarsMinTime = time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)

var emailPattern = regexp.MustCompile(`(?i)[A-Z0-9._%+\-]+@[A-Z0-9.\-]+\.[A-Z]{2,}`)

// FullCalendarsExport is the persisted combined calendar JSON shape.
type FullCalendarsExport struct {
	Metadata  FullCalendarsMetadata `json:"metadata"`
	Calendars []FullCalendarSource  `json:"calendars"`
	Events    []FullCalendarEvent   `json:"events"`
}

// FullCalendarsMetadata records where the export came from and what changed in
// the sync pass that produced it.
type FullCalendarsMetadata struct {
	GeneratedAt       time.Time                  `json:"generated_at"`
	LastSync          *time.Time                 `json:"last_sync,omitempty"`
	Status            string                     `json:"status"`
	MinimumEventStart time.Time                  `json:"minimum_event_start"`
	Changes           FullCalendarChangeSummary  `json:"changes"`
	CalendarChanges   []FullCalendarSourceChange `json:"calendar_changes"`
	SourceETags       map[string]string          `json:"source_etags,omitempty"`
}

// FullCalendarChangeSummary is an aggregate sync diff count.
type FullCalendarChangeSummary struct {
	Added   int `json:"added"`
	Changed int `json:"changed"`
	Deleted int `json:"deleted"`
}

// FullCalendarSourceChange is a per-calendar sync diff count.
type FullCalendarSourceChange struct {
	CalendarID string `json:"calendar_id"`
	Added      int    `json:"added"`
	Changed    int    `json:"changed"`
	Deleted    int    `json:"deleted"`
}

// FullCalendarSource describes one configured source from calendars.json without
// copying private URLs or email addresses into the export.
type FullCalendarSource struct {
	ID            string `json:"id"`
	Color         string `json:"color,omitempty"`
	ReminderRules int    `json:"reminder_rules,omitempty"`
}

// FullCalendarEvent is a sanitized expanded occurrence from all configured
// calendars.
type FullCalendarEvent struct {
	ID         string    `json:"id"`
	UID        string    `json:"uid,omitempty"`
	CalendarID string    `json:"calendar_id"`
	Title      string    `json:"title"`
	Location   string    `json:"location,omitempty"`
	Start      time.Time `json:"start"`
	End        time.Time `json:"end"`
	AllDay     bool      `json:"all_day"`
	Color      string    `json:"color,omitempty"`
}

// BuildFullCalendarsJSON serializes the sanitized combined calendar export.
// sourceETags maps calendar source ID → ETag for conditional fetch after restart.
func BuildFullCalendarsJSON(out SyncOutcome, sources []Source, lastSync time.Time, sourceETags map[string]string) ([]byte, error) {
	etags := sourceETags
	if len(etags) == 0 {
		etags = nil // omitempty
	}
	export := FullCalendarsExport{
		Metadata: FullCalendarsMetadata{
			GeneratedAt:       out.At,
			LastSync:          optionalTime(lastSync),
			Status:            statusName(out.Status),
			MinimumEventStart: FullCalendarsMinTime,
			Changes:           CountRelevantChanges(out.Results),
			CalendarChanges:   CountRelevantChangesByCalendar(out.Results),
			SourceETags:       etags,
		},
		Calendars: make([]FullCalendarSource, 0, len(sources)),
		Events:    make([]FullCalendarEvent, 0, len(out.Occurrences)),
	}
	if export.Metadata.GeneratedAt.IsZero() {
		export.Metadata.GeneratedAt = time.Now().UTC()
	}
	for _, src := range sources {
		export.Calendars = append(export.Calendars, FullCalendarSource{
			ID:            RedactEmails(src.ID),
			Color:         FormatHexColor(src.Spec.Color),
			ReminderRules: len(src.Spec.Reminders),
		})
	}
	for _, occ := range out.Occurrences {
		if !RelevantTime(occ.Start) {
			continue
		}
		export.Events = append(export.Events, FullCalendarEvent{
			ID:         EventPublicID(occ.Event),
			UID:        RedactEmails(occ.Event.UID),
			CalendarID: RedactEmails(occ.Event.CalendarID),
			Title:      RedactEmails(occ.Event.Summary),
			Location:   RedactEmails(occ.Event.Location),
			Start:      occ.Start,
			End:        occ.End,
			AllDay:     occ.AllDay,
			Color:      FormatHexColor(occ.Event.Color),
		})
	}
	sort.Slice(export.Events, func(i, j int) bool {
		if !export.Events[i].Start.Equal(export.Events[j].Start) {
			return export.Events[i].Start.Before(export.Events[j].Start)
		}
		if export.Events[i].Title != export.Events[j].Title {
			return export.Events[i].Title < export.Events[j].Title
		}
		return export.Events[i].ID < export.Events[j].ID
	})
	data, err := json.MarshalIndent(export, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal full calendars export: %w", err)
	}
	data = append(data, '\n')
	return data, nil
}

// CountRelevantChanges counts sync changes whose event starts at or after the
// export cutoff.
func CountRelevantChanges(results []SyncResult) FullCalendarChangeSummary {
	var out FullCalendarChangeSummary
	for _, res := range results {
		out.Added += countRelevantEvents(res.Added)
		out.Changed += countRelevantEvents(res.Updated)
		out.Deleted += countRelevantEvents(res.Removed)
	}
	return out
}

// CountRelevantChangesByCalendar counts relevant changes per calendar.
func CountRelevantChangesByCalendar(results []SyncResult) []FullCalendarSourceChange {
	out := make([]FullCalendarSourceChange, 0, len(results))
	for _, res := range results {
		change := FullCalendarSourceChange{
			CalendarID: RedactEmails(res.CalendarID),
			Added:      countRelevantEvents(res.Added),
			Changed:    countRelevantEvents(res.Updated),
			Deleted:    countRelevantEvents(res.Removed),
		}
		out = append(out, change)
	}
	return out
}

// RelevantTime reports whether an event/occurrence start is retained.
func RelevantTime(t time.Time) bool {
	return !t.IsZero() && !t.UTC().Before(FullCalendarsMinTime)
}

// RelevantEvent reports whether an event is retained in logs/export metadata.
func RelevantEvent(e Event) bool {
	if RelevantTime(e.Start) {
		return true
	}
	for _, t := range e.RDates {
		if RelevantTime(t) {
			return true
		}
	}
	return false
}

// EventPublicID returns a stable non-reversible identifier for logs and JSON.
func EventPublicID(e Event) string {
	h := sha256.Sum256([]byte(e.CalendarID + "\x00" + e.UID + "\x00" + e.Start.UTC().Format(time.RFC3339Nano)))
	return hex.EncodeToString(h[:])[:12]
}

// RedactEmails replaces email addresses with a placeholder.
func RedactEmails(value string) string {
	value = emailPattern.ReplaceAllString(value, "<redacted-email>")
	return strings.TrimSpace(value)
}

func countRelevantEvents(events []Event) int {
	count := 0
	for _, ev := range events {
		if RelevantEvent(ev) {
			count++
		}
	}
	return count
}

func optionalTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

func statusName(status Status) string {
	switch status {
	case StatusIdle:
		return "idle"
	case StatusSyncing:
		return "syncing"
	case StatusOK:
		return "ok"
	case StatusDegraded:
		return "degraded"
	case StatusFailed:
		return "failed"
	default:
		return "unknown"
	}
}

// ParseFullCalendarsExport unmarshals the JSON export without file I/O.
func ParseFullCalendarsExport(data []byte) (*FullCalendarsExport, error) {
	var export FullCalendarsExport
	if err := json.Unmarshal(data, &export); err != nil {
		return nil, fmt.Errorf("parse full calendars export: %w", err)
	}
	return &export, nil
}
