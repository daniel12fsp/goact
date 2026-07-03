// Package config loads the user calendar configuration file and resolves it
// into engine inputs (calendar.Source values). The real config lives outside
// the repo (normally ~/.config/bar/calendars.json); repo examples must use
// placeholder URLs only. Runtime-fetched ICS lives in the cache dir.
package config

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"toolkit/apps/bar/calendar"
)

// File is the JSON shape of the calendars config file.
type File struct {
	Calendars []Calendar `json:"calendars"`
}

// Calendar describes one configured calendar source.
type Calendar struct {
	ID        string     `json:"id"`
	URL       string     `json:"url"`
	Color     string     `json:"color"` // "#RRGGBB" or "#RRGGBBAA"
	Reminders []Reminder `json:"reminders,omitempty"`
}

// Reminder overrides the default lead time for matching events.
type Reminder struct {
	Match       string `json:"match"`        // SUMMARY pattern
	Regex       bool   `json:"regex"`        // treat Match as a regexp when true
	LeadMinutes int    `json:"lead_minutes"` // fire this many minutes before start
}

// Load reads and validates the config file, returning engine Sources. A missing
// file is not an error: it yields an empty source list so the bar still runs
// (the calendar segment then shows red via the service's config-missing path).
func Load(path string) ([]calendar.Source, error) {
	data, err := readFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read calendar config %q: %w", path, err)
	}
	var f File
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("parse calendar config %q: %w", path, err)
	}
	srcs := make([]calendar.Source, 0, len(f.Calendars))
	seen := make(map[string]struct{}, len(f.Calendars))
	for i, c := range f.Calendars {
		if c.ID == "" {
			return nil, fmt.Errorf("calendar config entry %d: missing id", i)
		}
		if c.URL == "" {
			return nil, fmt.Errorf("calendar %q: missing url", c.ID)
		}
		if _, dup := seen[c.ID]; dup {
			return nil, fmt.Errorf("calendar %q: duplicate id", c.ID)
		}
		seen[c.ID] = struct{}{}

		color, _ := calendar.ParseHexColor(c.Color) // zero color is acceptable fallback
		spec := calendar.CalendarSpec{ID: c.ID, Color: color}
		for j, r := range c.Reminders {
			if r.Match == "" || r.LeadMinutes <= 0 {
				return nil, fmt.Errorf("calendar %q reminder %d: match and lead_minutes are required", c.ID, j)
			}
			spec.Reminders = append(spec.Reminders, calendar.ReminderRule{
				Pattern: r.Match,
				IsRegex: r.Regex,
				Lead:    time.Duration(r.LeadMinutes) * time.Minute,
			})
		}
		srcs = append(srcs, calendar.Source{ID: c.ID, URL: c.URL, Spec: spec})
	}
	return srcs, nil
}

func readFile(path string) ([]byte, error) {
	clean := filepath.Clean(path)
	return fs.ReadFile(os.DirFS(filepath.Dir(clean)), filepath.Base(clean))
}
