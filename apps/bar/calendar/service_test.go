package calendar

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func icsBody(summary string) string {
	return "BEGIN:VCALENDAR\nVERSION:2.0\n" +
		"BEGIN:VEVENT\nUID:evt-1\nSUMMARY:" + summary + "\n" +
		"DTSTART:20260706T100000Z\nDTEND:20260706T110000Z\nEND:VEVENT\nEND:VCALENDAR\n"
}

// fixedClock anchors the engine at a date inside the event window.
func fixedClock() time.Time { return time.Date(2026, 7, 6, 9, 0, 0, 0, time.UTC) }

// TestService_SyncOverHTTP covers the production fetch+engine+persist path
// using a local HTTP server as a fake upstream.
func TestService_SyncOverHTTP(t *testing.T) {
	t.Parallel()
	const etag = "v1"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", etag)
		_, _ = w.Write([]byte(icsBody("Standup")))
	}))
	defer srv.Close()

	dir := t.TempDir()
	storage, err := NewFileStorage(dir)
	if err != nil {
		t.Fatalf("storage: %v", err)
	}
	fullPath := filepath.Join(dir, "full_calendars.json")
	src := Source{ID: "work", URL: srv.URL, Spec: CalendarSpec{ID: "work"}}

	svc := NewService([]Source{src}, storage, fixedClock, fullPath, time.UTC)

	out := svc.Sync()
	if out.Status != StatusOK {
		t.Fatalf("first sync status = %v, want OK: %+v", out.Status, out)
	}
	if occs := svc.Occurrences(); len(occs) != 1 || occs[0].Event.Summary != "Standup" {
		t.Fatalf("occurrences = %+v, want one Standup", svc.Occurrences())
	}
	if svc.Status() != StatusOK {
		t.Fatalf("Status = %v, want OK", svc.Status())
	}
	if svc.LastSync().IsZero() {
		t.Fatal("LastSync = zero after successful sync")
	}
	if svc.Location() != time.UTC {
		t.Fatalf("Location = %v, want UTC", svc.Location())
	}

	// LeadFor falls back to the default lead for events without a rule match.
	if lead := svc.LeadFor(svc.Occurrences()[0]); lead != DefaultReminderLead {
		t.Errorf("LeadFor = %v, want %v", lead, DefaultReminderLead)
	}

	// The full calendars export (with ETag) was written to disk.
	if _, err := ParseFullCalendarsExport(readFile(t, fullPath)); err != nil {
		t.Fatalf("export not parseable: %v", err)
	}

	// Second sync hits the 304 path via the cached ETag and stays healthy.
	if out2 := svc.Sync(); out2.Status != StatusOK {
		t.Fatalf("second sync status = %v, want OK (304)", out2.Status)
	}
}

// TestService_SeedETagsFromExport verifies a fresh service restores ETags
// from full_calendars.json so the next sync sends If-None-Match.
func TestService_SeedETagsFromExport(t *testing.T) {
	t.Parallel()
	const etag = "v1"
	gotIfNoneMatch := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotIfNoneMatch = r.Header.Get("If-None-Match")
		if gotIfNoneMatch == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", etag)
		_, _ = w.Write([]byte(icsBody("Review")))
	}))
	defer srv.Close()

	dir := t.TempDir()
	storage, err := NewFileStorage(dir)
	if err != nil {
		t.Fatalf("storage: %v", err)
	}
	fullPath := filepath.Join(dir, "full_calendars.json")
	src := Source{ID: "work", URL: srv.URL, Spec: CalendarSpec{ID: "work"}}

	// First service syncs and persists the ETag in full_calendars.json.
	first := NewService([]Source{src}, storage, fixedClock, fullPath, time.UTC)
	if out := first.Sync(); out.Status != StatusOK {
		t.Fatalf("first sync: %v", out.Status)
	}

	// A brand-new service hydrates the fetcher cache from the persisted export.
	second := NewService([]Source{src}, storage, fixedClock, fullPath, time.UTC)
	if out := second.Sync(); out.Status != StatusOK {
		t.Fatalf("seeded sync: %v", out.Status)
	}
	if gotIfNoneMatch != etag {
		t.Fatalf("seeded sync did not send If-None-Match; got %q, want %q", gotIfNoneMatch, etag)
	}
}

// TestService_FetchErrorOnClosedServer covers the transport-error branch
// of HTTPFetcher.Fetch.
func TestService_FetchErrorOnClosedServer(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(icsBody("X")))
	}))
	url := srv.URL
	srv.Close() // close before use → connection refused

	f := NewHTTPFetcher()
	if _, err := f.Fetch(url); err == nil {
		t.Fatal("Fetch on closed server = nil error, want transport error")
	}
}

// TestService_FetchNon2xx covers the HTTP error-status branch.
func TestService_FetchNon2xx(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	f := NewHTTPFetcher()
	resp, err := f.Fetch(srv.URL)
	if err == nil {
		t.Fatal("Fetch 500 = nil error, want error")
	}
	if resp.Status != http.StatusInternalServerError {
		t.Errorf("Fetch 500 status = %d, want 500", resp.Status)
	}
}

// TestHTTPFetcher_ETagsAndSeedCache covers cache seeding and reporting.
func TestHTTPFetcher_ETagsAndSeedCache(t *testing.T) {
	t.Parallel()
	f := NewHTTPFetcher()
	// Empty etag is ignored.
	f.SeedCache("https://example/cal", "", []byte("body"))
	if got := f.ETags(); len(got) != 0 {
		t.Fatalf("ETags after empty seed = %v, want empty", got)
	}
	f.SeedCache("https://example/cal", "etag-1", []byte("body"))
	got := f.ETags()
	if got["https://example/cal"] != "etag-1" {
		t.Fatalf("ETags = %v, want {url: etag-1}", got)
	}
}

// TestSerializeResponseHeaders covers empty and populated headers.
func TestSerializeResponseHeaders(t *testing.T) {
	t.Parallel()
	if got := serializeResponseHeaders(http.Header{}); got != "" {
		t.Errorf("empty headers = %q, want empty", got)
	}
	h := http.Header{}
	h.Set("Content-Type", "text/calendar")
	got := serializeResponseHeaders(h)
	if !containsStr(got, "Content-Type=") || !containsStr(got, "text/calendar") {
		t.Errorf("serialized headers = %q, want Content-Type=text/calendar", got)
	}
	// Newlines and semicolons in values are sanitized.
	h2 := http.Header{}
	h2.Set("X-Dirty", "a\nb;c")
	got2 := serializeResponseHeaders(h2)
	if containsStr(got2, "\n") || containsStr(got2, ";c") {
		t.Errorf("dirty value not sanitized: %q", got2)
	}
}

// TestService_LocationNilDefaultsToLocal covers the nil-location branch.
func TestService_LocationNilDefaultsToLocal(t *testing.T) {
	t.Parallel()
	svc := &Service{}
	if got := svc.Location(); got == nil {
		t.Fatal("Location = nil, want time.Local")
	}
}

// TestService_LeadForUnknownCalendar covers the spec-not-found branch.
func TestService_LeadForUnknownCalendar(t *testing.T) {
	t.Parallel()
	const etag = "v1"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", etag)
		_, _ = w.Write([]byte(icsBody("Standup")))
	}))
	defer srv.Close()

	dir := t.TempDir()
	storage, err := NewFileStorage(dir)
	if err != nil {
		t.Fatalf("storage: %v", err)
	}
	src := Source{ID: "work", URL: srv.URL, Spec: CalendarSpec{ID: "work"}}
	svc := NewService([]Source{src}, storage, fixedClock, filepath.Join(dir, "full.json"), time.UTC)

	unknown := Occurrence{Event: Event{CalendarID: "does-not-exist"}}
	if lead := svc.LeadFor(unknown); lead != DefaultReminderLead {
		t.Errorf("LeadFor unknown calendar = %v, want %v", lead, DefaultReminderLead)
	}
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return data
}

func containsStr(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
