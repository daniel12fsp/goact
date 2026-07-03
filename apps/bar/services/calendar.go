package services

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"toolkit/apps/bar/calendar"
)

// httpRequestTimeout caps a single ICS fetch. Calendars can be large over slow
// links, but a hung connection must not pin the sync goroutine indefinitely.
const httpRequestTimeout = 20 * time.Second

// httpFetcher implements calendar.Fetcher over net/http with conditional
// requests (ETag / Last-Modified). A 304 returns the last known body unchanged.
type httpFetcher struct {
	client *http.Client
	mu     sync.Mutex
	cache  map[string]fetchCache
}

type fetchCache struct {
	etag         string
	lastModified string
	body         []byte
}

func newHTTPFetcher() *httpFetcher {
	return &httpFetcher{
		client: &http.Client{Timeout: httpRequestTimeout},
		cache:  make(map[string]fetchCache),
	}
}

func (f *httpFetcher) Fetch(url string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Accept", "text/calendar, application/calendar, */*")

	f.mu.Lock()
	c := f.cache[url]
	f.mu.Unlock()
	if c.etag != "" {
		req.Header.Set("If-None-Match", c.etag)
	}
	if c.lastModified != "" {
		req.Header.Set("If-Modified-Since", c.lastModified)
	}

	resp, err := f.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http get: %w", err)
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil {
			fmt.Fprintf(os.Stderr, "bar: calendar fetch response close: %v\n", cerr)
		}
	}()

	if resp.StatusCode == http.StatusNotModified {
		return c.body, nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("http status %d for %s", resp.StatusCode, url)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	etag := resp.Header.Get("ETag")
	lm := resp.Header.Get("Last-Modified")
	if etag != "" || lm != "" {
		f.mu.Lock()
		f.cache[url] = fetchCache{etag: etag, lastModified: lm, body: body}
		f.mu.Unlock()
	}
	return body, nil
}

// CalendarSvc is the production CalendarService. It wraps the headless engine
// and memoizes the last sync's display snapshot for cheap render reads.
type CalendarSvc struct {
	engine            *calendar.Engine
	specs             map[string]calendar.CalendarSpec // by calendar id
	sources           []calendar.Source
	fullCalendarsPath string

	mu       sync.Mutex
	occs     []calendar.Occurrence
	lastSync time.Time

	clock func() time.Time
}

// NewCalendar builds a CalendarService from resolved engine sources and storage.
// clock may be nil (wall clock).
func NewCalendar(sources []calendar.Source, storage calendar.Storage, clock func() time.Time, fullCalendarsPath string) *CalendarSvc {
	specs := make(map[string]calendar.CalendarSpec, len(sources))
	for _, s := range sources {
		specs[s.ID] = s.Spec
	}
	if clock == nil {
		clock = time.Now
	}
	engine := calendar.NewEngine(newHTTPFetcher(), storage, sources, calendar.DefaultChronicThreshold)
	engine.SetClock(clock)
	svc := &CalendarSvc{
		engine:            engine,
		specs:             specs,
		sources:           append([]calendar.Source(nil), sources...),
		fullCalendarsPath: fullCalendarsPath,
		clock:             clock,
		occs:              engine.LoadOccurrences(), // hydrate from consolidated file before first sync
	}
	return svc
}

// Sync runs one engine pass and caches the outcome. The returned error is nil
// only when every calendar synced cleanly; otherwise it carries the joined
// causes so callers can emit a diagnostic (status still reflects health).
func (s *CalendarSvc) Sync() calendar.SyncOutcome {
	out := s.engine.Sync()
	lastOK := s.engine.LastOK()
	s.mu.Lock()
	s.occs = out.Occurrences
	s.lastSync = lastOK
	s.mu.Unlock()
	if s.fullCalendarsPath != "" {
		data, err := calendar.BuildFullCalendarsJSON(out, s.sources, lastOK)
		if err != nil {
			out.Err = errors.Join(out.Err, fmt.Errorf("build full calendars export: %w", err))
		} else if err := writeFullCalendarsJSON(s.fullCalendarsPath, data); err != nil {
			out.Err = errors.Join(out.Err, fmt.Errorf("write full calendars export: %w", err))
		}
	}
	return out
}

// Occurrences returns the current display snapshot (a copy).
func (s *CalendarSvc) Occurrences() []calendar.Occurrence {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]calendar.Occurrence, len(s.occs))
	copy(out, s.occs)
	return out
}

// Status returns the current sync health.
func (s *CalendarSvc) Status() calendar.Status { return s.engine.Status() }

// LastSync returns the last fully-successful sync time.
func (s *CalendarSvc) LastSync() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastSync
}

// LeadFor resolves the reminder lead for an occurrence using its calendar's
// configured overrides, falling back to the default.
func (s *CalendarSvc) LeadFor(o calendar.Occurrence) time.Duration {
	spec, ok := s.specs[o.Event.CalendarID]
	if !ok {
		return calendar.DefaultReminderLead
	}
	return calendar.ResolveLead(spec, o.Event, calendar.DefaultReminderLead)
}

func writeFullCalendarsJSON(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create export dir %q: %w", dir, err)
	}
	tmp, err := os.CreateTemp(dir, ".full_calendars-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp export in %q: %w", dir, err)
	}
	tmpName := tmp.Name()
	closed := false
	defer func() {
		if !closed {
			if err := tmp.Close(); err != nil {
				fmt.Fprintf(os.Stderr, "bar: close temp full calendar export %q: %v\n", tmpName, err)
			}
		}
		if err := os.Remove(tmpName); err != nil && !errors.Is(err, os.ErrNotExist) {
			fmt.Fprintf(os.Stderr, "bar: remove temp full calendar export %q: %v\n", tmpName, err)
		}
	}()
	if err := tmp.Chmod(0o600); err != nil {
		return fmt.Errorf("chmod temp export %q: %w", tmpName, err)
	}
	if _, err := tmp.Write(data); err != nil {
		return fmt.Errorf("write temp export %q: %w", tmpName, err)
	}
	if err := tmp.Close(); err != nil {
		closed = true
		return fmt.Errorf("close temp export %q: %w", tmpName, err)
	}
	closed = true
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("rename temp export %q to %q: %w", tmpName, path, err)
	}
	return nil
}
