// Package calendar provides the headless calendar sync core: ICS parsing,
// recurrence expansion, diffing, reminder matching, a sync status state
// machine, the production HTTP Fetcher, and the bar-facing Service. Rendering
// stays out of this package; network is confined to HTTPFetcher so logic stays
// deterministic and fake-testable through the Fetcher interface.
package calendar

import "time"

// Color is an RGBA calendar/event color. Decoupled from ui/styles so this
// package stays rendering-agnostic; the bar converts to ui.RGBA at render time.
type Color struct {
	R, G, B, A uint8
}

// ReminderRule overrides the default lead time for events whose summary matches.
type ReminderRule struct {
	// Pattern matches the event Summary. When IsRegex is false it is a
	// case-insensitive substring; otherwise a compiled regex source.
	Pattern string
	IsRegex bool
	// Lead is how far before the event start the reminder fires.
	Lead time.Duration
}

// CalendarSpec is the resolved per-calendar configuration. It carries no URL —
// this package is network-free; the service owns fetch.
type CalendarSpec struct {
	ID        string
	Color     Color
	Reminders []ReminderRule
}

// Event is a parsed calendar event before occurrence expansion. Recurring
// masters carry RRules/ExDates/RDates; exception instances carry RecurrenceID.
type Event struct {
	UID          string
	CalendarID   string
	Summary      string
	Location     string
	Description  string
	Start        time.Time
	End          time.Time
	AllDay       bool
	Color        Color
	RRules       []string // raw RRULE value strings (without the "RRULE:" prefix)
	ExDates      []time.Time
	RDates       []time.Time
	RecurrenceID time.Time // zero when this event is not an exception instance
}

// IsRecurring reports whether the event has any recurrence rule or added dates.
func (e Event) IsRecurring() bool {
	return len(e.RRules) > 0 || len(e.RDates) > 0
}

// IsOverride reports whether this event is a recurrence exception (has a
// RECURRENCE-ID, i.e. a modified instance of a recurring master).
func (e Event) IsOverride() bool {
	return !e.RecurrenceID.IsZero()
}

// Occurrence is a concrete event instance with resolved start/end times. It is
// the unit the UI renders and reminders evaluate.
type Occurrence struct {
	Event  Event
	Start  time.Time
	End    time.Time
	AllDay bool
}

// ChangeKind classifies a diff entry.
type ChangeKind int

const (
	ChangeNone ChangeKind = iota
	ChangeAdded
	ChangeUpdated
	ChangeRemoved
)

// EventFieldDiff describes one mutable event field changed during sync.
type EventFieldDiff struct {
	Field    string
	Previous string
	Current  string
}

// EventUpdateDiff describes field-level changes for one updated event.
type EventUpdateDiff struct {
	Event  Event
	Fields []EventFieldDiff
}

// SyncResult summarizes one calendar's diff between the previous baseline and
// the newly fetched version.
type SyncResult struct {
	CalendarID  string
	FirstSync   bool
	Added       []Event
	Updated     []Event
	UpdateDiffs []EventUpdateDiff
	Removed     []Event
	Changed     bool
	HTTPStatus  int    // HTTP response status code (0 when not HTTP)
	ETag        string // ETag from response (empty if not sent)
	Headers     string // response headers in compact form (empty if not available)
	RawBody     []byte // raw ICS or error response body for diagnostics; nil on success
}

// HasChanges reports whether the sync produced any add/update/remove.
func (r SyncResult) HasChanges() bool {
	return len(r.Added) > 0 || len(r.Updated) > 0 || len(r.Removed) > 0
}
