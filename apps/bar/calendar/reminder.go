package calendar

import (
	"regexp"
	"strings"
	"time"
)

// ResolveLead returns the reminder lead time for an event: the longest lead
// among matching ReminderRules, falling back to defaultLead when none match.
// A malformed regex rule is skipped (non-fatal) rather than dropping the event.
func ResolveLead(spec CalendarSpec, ev Event, defaultLead time.Duration) time.Duration {
	best := defaultLead
	matched := false
	for _, r := range spec.Reminders {
		if !ruleMatches(r, ev.Summary) {
			continue
		}
		matched = true
		if r.Lead > best {
			best = r.Lead
		}
	}
	if !matched {
		return defaultLead
	}
	return best
}

func ruleMatches(r ReminderRule, summary string) bool {
	if r.Pattern == "" {
		return false
	}
	if r.IsRegex {
		re, err := regexp.Compile(r.Pattern)
		if err != nil {
			return false
		}
		return re.MatchString(summary)
	}
	return strings.Contains(strings.ToLower(summary), strings.ToLower(r.Pattern))
}

// DueReminder is an occurrence whose reminder window has opened but whose event
// has not started yet, evaluated at a fixed instant.
type DueReminder struct {
	Occurrence Occurrence
	Lead       time.Duration
}

// DueReminders returns occurrences whose reminder is due at now: the current
// time is at or past (Start - Lead) and strictly before Start. Firing/dedup is
// the caller's responsibility; this function is pure and deterministic.
func DueReminders(occs []Occurrence, now time.Time, leadFor func(Occurrence) time.Duration) []DueReminder {
	var due []DueReminder
	for _, o := range occs {
		if o.Start.IsZero() {
			continue
		}
		lead := DefaultReminderLead
		if leadFor != nil {
			if l := leadFor(o); l > 0 {
				lead = l
			}
		}
		fireAt := o.Start.Add(-lead)
		if !now.Before(fireAt) && now.Before(o.Start) {
			due = append(due, DueReminder{Occurrence: o, Lead: lead})
		}
	}
	return due
}

// DefaultReminderLead is the default fire-before-start lead (5 minutes).
const DefaultReminderLead = 5 * time.Minute
