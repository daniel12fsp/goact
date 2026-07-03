package calendar

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeFetcher struct {
	mu        sync.Mutex
	responses map[string]string // url -> ics body
	errors    map[string]error  // url -> fetch error
	calls     int
}

func (f *fakeFetcher) Fetch(url string) (FetchResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if err, ok := f.errors[url]; ok {
		return FetchResponse{}, err
	}
	if body, ok := f.responses[url]; ok {
		return FetchResponse{Body: []byte(body), Status: 200}, nil
	}
	return FetchResponse{}, errors.New("not found")
}

func ics(summary string) string {
	return fmt.Sprintf(`BEGIN:VCALENDAR
VERSION:2.0
BEGIN:VEVENT
UID:a
SUMMARY:%s
DTSTART:20260701T100000Z
DTEND:20260701T100000Z
END:VEVENT
END:VCALENDAR`, summary)
}

func newTestEngine(t *testing.T, f *fakeFetcher) *Engine {
	t.Helper()
	dir := t.TempDir()
	storage, err := NewFileStorage(dir)
	if err != nil {
		t.Fatalf("storage: %v", err)
	}
	src := Source{ID: "work", URL: "https://cal/work", Spec: CalendarSpec{ID: "work", Color: Color{R: 1, G: 2, B: 3, A: 255}}}
	e := NewEngine(f, storage, []Source{src}, 3)
	e.SetClock(func() time.Time { return time.Date(2026, 7, 1, 9, 0, 0, 0, time.UTC) })
	return e
}

func TestSync_FirstSyncPopulates(t *testing.T) {
	t.Parallel()
	f := &fakeFetcher{responses: map[string]string{
		"https://cal/work": ics("Meet"),
	}}
	e := newTestEngine(t, f)
	out := e.Sync()
	if out.Status != StatusOK {
		t.Fatalf("status = %v, want OK", out.Status)
	}
	if len(out.Results) != 1 || !out.Results[0].FirstSync {
		t.Fatalf("expected FirstSync, got %+v", out.Results)
	}
	if len(out.Results[0].Added) != 1 {
		t.Errorf("Added = %+v", out.Results[0].Added)
	}
	if len(out.Occurrences) != 1 {
		t.Fatalf("occurrences = %d, want 1", len(out.Occurrences))
	}
	if out.Occurrences[0].Event.Color != (Color{1, 2, 3, 255}) {
		t.Errorf("spec color not stamped: %+v", out.Occurrences[0].Event.Color)
	}
}

func TestSync_SecondSyncDetectsUpdate(t *testing.T) {
	t.Parallel()
	f := &fakeFetcher{responses: map[string]string{
		"https://cal/work": ics("Meet"),
	}}
	e := newTestEngine(t, f)
	e.Sync()

	// Change the event summary.
	f.responses["https://cal/work"] = ics("Meet (renamed)")
	out := e.Sync()
	if len(out.Results[0].Updated) != 1 {
		t.Fatalf("Updated = %+v, want 1", out.Results[0].Updated)
	}
	if len(out.Results[0].UpdateDiffs) != 1 || len(out.Results[0].UpdateDiffs[0].Fields) != 1 || out.Results[0].UpdateDiffs[0].Fields[0].Field != "summary" {
		t.Fatalf("UpdateDiffs = %+v, want summary diff", out.Results[0].UpdateDiffs)
	}
	if !strings.Contains(out.Occurrences[0].Event.Summary, "renamed") {
		t.Errorf("consolidated not refreshed: %q", out.Occurrences[0].Event.Summary)
	}
}

func TestSync_TransientFailureKeepsEventsAndDegrades(t *testing.T) {
	t.Parallel()
	f := &fakeFetcher{responses: map[string]string{
		"https://cal/work": ics("Meet"),
	}, errors: map[string]error{}}
	e := newTestEngine(t, f)
	e.Sync() // seed

	f.errors["https://cal/work"] = errors.New("network down")
	out := e.Sync()
	if !out.Status.IsYellow() {
		t.Fatalf("status = %v, want yellow", out.Status)
	}
	// Previous event still served from the raw baseline.
	if len(out.Occurrences) != 1 {
		t.Fatalf("occurrences = %d, want 1 (retained)", len(out.Occurrences))
	}
}

func TestSync_ChronicFailureGoesRed(t *testing.T) {
	t.Parallel()
	f := &fakeFetcher{responses: map[string]string{
		"https://cal/work": ics("Meet"),
	}, errors: map[string]error{}}
	e := newTestEngine(t, f)
	e.Sync()
	f.errors["https://cal/work"] = errors.New("network down")
	for i := 0; i < 3; i++ {
		if out := e.Sync(); i < 2 && !out.Status.IsYellow() {
			t.Fatalf("sync %d status = %v, want yellow", i, out.Status)
		}
	}
	if out := e.Sync(); !out.Status.IsRed() {
		t.Fatalf("after 4 failures status = %v, want red", out.Status)
	}
}

func TestSync_ParseFailureIsFatal(t *testing.T) {
	t.Parallel()
	f := &fakeFetcher{responses: map[string]string{
		"https://cal/work": "BEGIN:VCALENDAR\nVERSION:2.0\nBROKEN",
	}}
	e := newTestEngine(t, f)
	out := e.Sync()
	if !out.Status.IsRed() {
		t.Fatalf("status = %v, want red (fatal)", out.Status)
	}
}

func TestEngine_LoadOccurrencesFromConsolidated(t *testing.T) {
	t.Parallel()
	f := &fakeFetcher{responses: map[string]string{
		"https://cal/work": ics("Meet"),
	}}
	e := newTestEngine(t, f)
	e.Sync()
	loaded := e.LoadOccurrences()
	if len(loaded) != 1 {
		t.Fatalf("loaded = %d, want 1", len(loaded))
	}
	if loaded[0].Event.Summary != "Meet" {
		t.Errorf("loaded summary = %q", loaded[0].Event.Summary)
	}
}
