package calendar

import (
	"bytes"
	"errors"
	"fmt"
	"time"
)

// FetchResponse carries the raw ICS bytes and HTTP response metadata from a
// single calendar fetch. Status is 0 when the transport has no HTTP analogue.
type FetchResponse struct {
	Body    []byte
	Status  int    // HTTP status code (0 if not available)
	ETag    string // ETag header value (empty if not sent)
	Headers string // response headers in compact key=val;key=val form
}

// Fetcher retrieves raw ICS bytes for a URL. The production implementation is
// HTTPFetcher (net/http); tests inject a fake.
type Fetcher interface {
	Fetch(url string) (FetchResponse, error)
}

// Source pairs a calendar's network identity (URL) with its display config.
type Source struct {
	ID   string
	URL  string
	Spec CalendarSpec
}

// SyncOutcome is the result of one Engine.Sync pass.
type SyncOutcome struct {
	Results     []SyncResult
	Occurrences []Occurrence // expanded display occurrences (also persisted)
	Status      Status
	At          time.Time
	Err         error // joined fetch/parse errors, nil on full success
}

// DefaultLookback/DefaultHorizon bound occurrence expansion around "now" so the
// popup can navigate nearby months without expanding infinite series forever.
const (
	DefaultLookback = 60 * 24 * time.Hour
	DefaultHorizon  = 400 * 24 * time.Hour
)

// Engine drives the full sync: per-calendar fetch→parse→diff→save raw, then a
// consolidated rebuild from all raw files. It is safe to call Sync from a
// single goroutine (the bar's poller).
type Engine struct {
	fetcher  Fetcher
	storage  Storage
	sources  []Source
	status   *statusMachine
	lookback time.Duration
	horizon  time.Duration
	now      func() time.Time
}

// NewEngine constructs an engine. chronicThreshold flips yellow→red after that
// many consecutive transient failures (0 → default).
func NewEngine(fetcher Fetcher, storage Storage, sources []Source, chronicThreshold int) *Engine {
	return &Engine{
		fetcher:  fetcher,
		storage:  storage,
		sources:  sources,
		status:   newStatusMachine(chronicThreshold),
		lookback: DefaultLookback,
		horizon:  DefaultHorizon,
		now:      time.Now,
	}
}

// SetClock injects a deterministic now (tests). now must be non-nil.
func (e *Engine) SetClock(now func() time.Time) {
	if now != nil {
		e.now = now
	}
}

// SetWindow overrides the expansion lookback/horizon.
func (e *Engine) SetWindow(lookback, horizon time.Duration) {
	if lookback > 0 {
		e.lookback = lookback
	}
	if horizon > 0 {
		e.horizon = horizon
	}
}

// Status returns the current sync health.
func (e *Engine) Status() Status { return e.status.Status() }

// LastOK returns the time of the last fully-successful sync (zero before first).
func (e *Engine) LastOK() time.Time { return e.status.LastOK() }

// LoadOccurrences hydrates display occurrences from the consolidated file with
// no network access. Used on startup to render immediately before first sync.
func (e *Engine) LoadOccurrences() []Occurrence {
	b, err := e.storage.ReadConsolidated()
	if err != nil {
		return nil
	}
	evs, err := ParseConsolidated(bytes.NewReader(b))
	if err != nil {
		return nil
	}
	out := make([]Occurrence, 0, len(evs))
	for _, ev := range evs {
		out = append(out, Occurrence{Event: ev, Start: ev.Start, End: ev.End, AllDay: ev.AllDay})
	}
	return out
}

// Sync performs one full pass. Status is updated to reflect the aggregate
// outcome; the consolidated calendar is always rebuilt from current raw files
// (so a failed fetch keeps the previously known events on screen).
func (e *Engine) Sync() SyncOutcome {
	e.status.Begin()
	at := e.now()

	fatal := false
	transient := 0
	results := make([]SyncResult, 0, len(e.sources))
	fresh := make(map[string][]Event, len(e.sources))
	var errs []error

	for _, src := range e.sources {
		fr, err := e.fetcher.Fetch(src.URL)
		raw := fr.Body
		res := SyncResult{CalendarID: src.ID, HTTPStatus: fr.Status, ETag: fr.ETag, Headers: fr.Headers}
		if err != nil {
			res.RawBody = raw
			transient++
			errs = append(errs, fmt.Errorf("fetch %s: %w", src.ID, err))
			results = append(results, res)
			continue
		}
		next, err := Parse(src.ID, bytes.NewReader(raw))
		if err != nil {
			// A fetched-but-unparseable document is a data fault: blocking.
			fatal = true
			errs = append(errs, fmt.Errorf("parse %s: %w", src.ID, err))
			results = append(results, res)
			continue
		}
		stamp(next, src.Spec)
		fresh[src.ID] = next

		prevRaw, rerr := e.storage.ReadRaw(src.ID)
		var prev []Event
		first := errors.Is(rerr, ErrNotPresent)
		switch {
		case first:
			// cold populate: no baseline
		case rerr == nil:
			prev, err = Parse(src.ID, bytes.NewReader(prevRaw))
			if err != nil {
				fatal = true
				errs = append(errs, fmt.Errorf("parse previous %s: %w", src.ID, err))
				continue
			}
			stamp(prev, src.Spec)
		default:
			fatal = true // storage read fault is blocking
			continue
		}

		res = Diff(prev, next)
		res.CalendarID = src.ID
		res.FirstSync = first
		res.HTTPStatus = fr.Status
		res.ETag = fr.ETag
		results = append(results, res)

		if werr := e.storage.WriteRaw(src.ID, raw); werr != nil {
			fatal = true
		}
	}

	switch {
	case fatal:
		e.status.FatalError()
	case transient > 0:
		e.status.TransientError()
	default:
		e.status.Success(at)
	}

	occs := e.rebuildConsolidated(at, fresh)
	return SyncOutcome{Results: results, Occurrences: occs, Status: e.status.Status(), At: at, Err: errors.Join(errs...)}
}

// rebuildConsolidated expands all known raw events (preferring freshly parsed
// data) into the display window and persists a flat consolidated ICS.
func (e *Engine) rebuildConsolidated(at time.Time, fresh map[string][]Event) []Occurrence {
	from := startOfDay(at).Add(-e.lookback)
	to := startOfDay(at).Add(e.horizon)

	all := make([]Event, 0)
	for _, src := range e.sources {
		if evs, ok := fresh[src.ID]; ok {
			all = append(all, evs...)
			continue
		}
		raw, err := e.storage.ReadRaw(src.ID)
		if err != nil {
			continue
		}
		evs, err := Parse(src.ID, bytes.NewReader(raw))
		if err != nil {
			continue
		}
		stamp(evs, src.Spec)
		all = append(all, evs...)
	}

	occs := Expand(all, from, to)
	data, err := BuildConsolidated(occs)
	if err == nil {
		if werr := e.storage.WriteConsolidated(data); werr != nil {
			// Cannot persist the display calendar: treat as a blocking fault.
			e.status.FatalError()
		}
	} else {
		e.status.FatalError()
	}
	return occs
}

func startOfDay(t time.Time) time.Time {
	t = t.Local()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
}

// stamp applies the per-calendar spec (id + color) to parsed events. Spec color
// wins over any COLOR property present in the source ICS.
func stamp(events []Event, spec CalendarSpec) {
	for i := range events {
		events[i].CalendarID = spec.ID
		events[i].Color = spec.Color
	}
}
