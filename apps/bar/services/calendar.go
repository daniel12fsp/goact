package services

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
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

// SeedCache pre-populates the cache entry for url so that a subsequent 304
// returns the given body. Used after restart to restore persisted ETags.
func (f *httpFetcher) SeedCache(url, etag string, body []byte) {
	if etag == "" {
		return
	}
	f.mu.Lock()
	f.cache[url] = fetchCache{etag: etag, body: body}
	f.mu.Unlock()
}

// ETags returns the current ETag for every cached URL, keyed by URL.
func (f *httpFetcher) ETags() map[string]string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make(map[string]string, len(f.cache))
	for url, c := range f.cache {
		if c.etag != "" {
			out[url] = c.etag
		}
	}
	return out
}

func serializeResponseHeaders(h http.Header) string {
	if len(h) == 0 {
		return ""
	}
	var b strings.Builder
	for key, vals := range h {
		for _, v := range vals {
			if b.Len() > 0 {
				b.WriteByte(';')
			}
			b.WriteString(key)
			b.WriteByte('=')
			// sanitize: newlines and semicolons in values would break log format
			v = strings.ReplaceAll(v, "\n", " ")
			v = strings.ReplaceAll(v, "\r", " ")
			v = strings.ReplaceAll(v, ";", ",")
			b.WriteString(v)
		}
	}
	return b.String()
}

func (f *httpFetcher) Fetch(url string) (calendar.FetchResponse, error) {
	req, err := http.NewRequest(http.MethodGet, url, http.NoBody)
	if err != nil {
		return calendar.FetchResponse{}, fmt.Errorf("build request: %w", err)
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
		return calendar.FetchResponse{}, fmt.Errorf("http get: %w", err)
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil {
			fmt.Fprintf(os.Stderr, "bar: calendar fetch response close: %v\n", cerr)
		}
	}()

	headers := serializeResponseHeaders(resp.Header)
	etag := resp.Header.Get("ETag")
	if resp.StatusCode == http.StatusNotModified {
		return calendar.FetchResponse{Body: c.body, Status: resp.StatusCode, ETag: etag, Headers: headers}, nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, rerr := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if rerr != nil {
			body = nil
		}
		return calendar.FetchResponse{Body: body, Status: resp.StatusCode, ETag: etag, Headers: headers}, fmt.Errorf("http status %d for %s", resp.StatusCode, url)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return calendar.FetchResponse{Status: resp.StatusCode, ETag: etag, Headers: headers}, fmt.Errorf("read body: %w", err)
	}
	lm := resp.Header.Get("Last-Modified")
	if etag != "" || lm != "" {
		f.mu.Lock()
		f.cache[url] = fetchCache{etag: etag, lastModified: lm, body: body}
		f.mu.Unlock()
	}
	return calendar.FetchResponse{Body: body, Status: resp.StatusCode, ETag: etag, Headers: headers}, nil
}

// CalendarSvc is the production CalendarService. It wraps the headless engine
// and memoizes the last sync's display snapshot for cheap render reads.
type CalendarSvc struct {
	engine            *calendar.Engine
	fetcher           *httpFetcher
	storage           calendar.Storage
	specs             map[string]calendar.CalendarSpec // by calendar id
	sources           []calendar.Source
	fullCalendarsPath string
	location          *time.Location

	mu       sync.Mutex
	occs     []calendar.Occurrence
	lastSync time.Time

	clock func() time.Time
}

// NewCalendar builds a CalendarService from resolved engine sources and storage.
// clock may be nil (wall clock). location may be nil (time.Local).
func NewCalendar(sources []calendar.Source, storage calendar.Storage, clock func() time.Time, fullCalendarsPath string, location *time.Location) *CalendarSvc {
	specs := make(map[string]calendar.CalendarSpec, len(sources))
	for _, s := range sources {
		specs[s.ID] = s.Spec
	}
	if clock == nil {
		clock = time.Now
	}
	if location == nil {
		location = time.Local
	}
	fetcher := newHTTPFetcher()
	engine := calendar.NewEngine(fetcher, storage, sources, calendar.DefaultChronicThreshold)
	engine.SetClock(clock)
	svc := &CalendarSvc{
		engine:            engine,
		fetcher:           fetcher,
		storage:           storage,
		specs:             specs,
		sources:           append([]calendar.Source(nil), sources...),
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
func (s *CalendarSvc) seedFetcherFromStoredETags() {
	if s.fullCalendarsPath == "" {
		return
	}
	data, err := os.ReadFile(s.fullCalendarsPath)
	if err != nil {
		return
	}
	export, err := calendar.ParseFullCalendarsExport(data)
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
func (s *CalendarSvc) Sync() calendar.SyncOutcome {
	out := s.engine.Sync()
	lastOK := s.engine.LastOK()
	s.mu.Lock()
	s.occs = out.Occurrences
	s.lastSync = lastOK
	s.mu.Unlock()
	if s.fullCalendarsPath != "" {
		data, err := calendar.BuildFullCalendarsJSON(out, s.sources, lastOK, s.collectSourceETags())
		if err != nil {
			out.Err = errors.Join(out.Err, fmt.Errorf("build full calendars export: %w", err))
		} else if err := writeFullCalendarsJSON(s.fullCalendarsPath, data); err != nil {
			out.Err = errors.Join(out.Err, fmt.Errorf("write full calendars export: %w", err))
		}
	}
	return out
}

// collectSourceETags reads the current ETags from httpFetcher and maps them
// from URL → source ID so they can be stored in full_calendars.json.
func (s *CalendarSvc) collectSourceETags() map[string]string {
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

// Location returns the configured calendar display timezone.
func (s *CalendarSvc) Location() *time.Location {
	if s.location == nil {
		return time.Local
	}
	return s.location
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
