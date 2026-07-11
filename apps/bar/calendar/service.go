package calendar

import (
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"toolkit/persist"
)

// Service is the production calendar service. It wraps the headless engine
// with the HTTP fetcher, persists the full-calendars export (including ETags),
// and memoizes the last sync's display snapshot for cheap render reads.
//
// Service satisfies the bar's CalendarService interface structurally; the bar
// imports this package and injects a *Service.
type Service struct {
	engine            *Engine
	fetcher           *HTTPFetcher
	storage           Storage
	specs             map[string]CalendarSpec // by calendar id
	sources           []Source
	fullCalendarsPath string
	location          *time.Location

	mu       sync.Mutex
	occs     []Occurrence
	lastSync time.Time

	clock func() time.Time
}

// NewService builds a calendar service from resolved engine sources and storage.
// clock may be nil (wall clock). location may be nil (time.Local).
func NewService(sources []Source, storage Storage, clock func() time.Time, fullCalendarsPath string, location *time.Location) *Service {
	specs := make(map[string]CalendarSpec, len(sources))
	for _, s := range sources {
		specs[s.ID] = s.Spec
	}
	if clock == nil {
		clock = time.Now
	}
	if location == nil {
		location = time.Local
	}
	fetcher := NewHTTPFetcher()
	engine := NewEngine(fetcher, storage, sources, DefaultChronicThreshold)
	engine.SetClock(clock)
	svc := &Service{
		engine:            engine,
		fetcher:           fetcher,
		storage:           storage,
		specs:             specs,
		sources:           append([]Source(nil), sources...),
		fullCalendarsPath: fullCalendarsPath,
		location:          location,
		clock:             clock,
		occs:              engine.LoadOccurrences(), // hydrate from consolidated file before first sync
	}
	svc.seedFetcherFromStoredETags()
	return svc
}

// seedFetcherFromStoredETags restores persisted ETags from full_calendars.json
// so that the first sync after restart sends If-None-Match and gets a 304 when
// content hasn't changed.
func (s *Service) seedFetcherFromStoredETags() {
	if s.fullCalendarsPath == "" {
		return
	}
	data, err := os.ReadFile(s.fullCalendarsPath)
	if err != nil {
		return
	}
	export, err := ParseFullCalendarsExport(data)
	if err != nil || export.Metadata.SourceETags == nil {
		return
	}
	for _, src := range s.sources {
		etag, ok := export.Metadata.SourceETags[src.ID]
		if !ok || etag == "" {
			continue
		}
		body, err := s.storage.ReadRaw(src.ID)
		if err != nil {
			continue
		}
		s.fetcher.SeedCache(src.URL, etag, body)
	}
}

// Sync runs one engine pass and caches the outcome. The returned error is nil
// only when every calendar synced cleanly; otherwise it carries the joined
// causes so callers can emit a diagnostic (status still reflects health).
func (s *Service) Sync() SyncOutcome {
	out := s.engine.Sync()
	lastOK := s.engine.LastOK()
	s.mu.Lock()
	s.occs = out.Occurrences
	s.lastSync = lastOK
	s.mu.Unlock()
	if s.fullCalendarsPath != "" {
		data, err := BuildFullCalendarsJSON(out, s.sources, lastOK, s.collectSourceETags())
		if err != nil {
			out.Err = errors.Join(out.Err, fmt.Errorf("build full calendars export: %w", err))
		} else if err := writeFullCalendarsJSON(s.fullCalendarsPath, data); err != nil {
			out.Err = errors.Join(out.Err, fmt.Errorf("write full calendars export: %w", err))
		}
	}
	return out
}

// collectSourceETags reads the current ETags from the fetcher and maps them
// from URL → source ID so they can be stored in full_calendars.json.
func (s *Service) collectSourceETags() map[string]string {
	urlToID := make(map[string]string, len(s.sources))
	for _, src := range s.sources {
		urlToID[src.URL] = src.ID
	}
	fetched := s.fetcher.ETags()
	out := make(map[string]string, len(fetched))
	for url, etag := range fetched {
		if id, ok := urlToID[url]; ok {
			out[id] = etag
		}
	}
	return out
}

// Occurrences returns the current display snapshot (a copy).
func (s *Service) Occurrences() []Occurrence {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Occurrence, len(s.occs))
	copy(out, s.occs)
	return out
}

// Status returns the current sync health.
func (s *Service) Status() Status { return s.engine.Status() }

// LastSync returns the last fully-successful sync time.
func (s *Service) LastSync() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastSync
}

// Location returns the configured calendar display timezone.
func (s *Service) Location() *time.Location {
	if s.location == nil {
		return time.Local
	}
	return s.location
}

// LeadFor resolves the reminder lead for an occurrence using its calendar's
// configured overrides, falling back to the default.
func (s *Service) LeadFor(o Occurrence) time.Duration {
	spec, ok := s.specs[o.Event.CalendarID]
	if !ok {
		return DefaultReminderLead
	}
	return ResolveLead(spec, o.Event, DefaultReminderLead)
}

func writeFullCalendarsJSON(path string, data []byte) error {
	return persist.WriteFile(path, data, 0o600)
}
