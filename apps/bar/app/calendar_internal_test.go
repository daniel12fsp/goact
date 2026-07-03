package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"toolkit/apps/bar/app/services"
	"toolkit/apps/bar/calendar"
)

type fakeCalendarSvc struct {
	mu        sync.Mutex
	occs      []calendar.Occurrence
	status    calendar.Status
	lastSync  time.Time
	location  *time.Location
	syncCount int
	lead      time.Duration
	out       calendar.SyncOutcome
}

func (f *fakeCalendarSvc) Sync() calendar.SyncOutcome {
	f.mu.Lock()
	f.syncCount++
	out := f.out
	if out.Status == calendar.StatusIdle {
		out.Status = f.status
	}
	if out.Occurrences == nil {
		out.Occurrences = append([]calendar.Occurrence(nil), f.occs...)
	}
	f.mu.Unlock()
	return out
}
func (f *fakeCalendarSvc) Occurrences() []calendar.Occurrence {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]calendar.Occurrence, len(f.occs))
	copy(out, f.occs)
	return out
}
func (f *fakeCalendarSvc) Status() calendar.Status {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.status
}
func (f *fakeCalendarSvc) LastSync() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.lastSync
}
func (f *fakeCalendarSvc) Location() *time.Location {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.location == nil {
		return time.Local
	}
	return f.location
}
func (f *fakeCalendarSvc) LeadFor(calendar.Occurrence) time.Duration {
	if f.lead > 0 {
		return f.lead
	}
	return calendar.DefaultReminderLead
}
func (f *fakeCalendarSvc) setOccs(occs []calendar.Occurrence) {
	f.mu.Lock()
	f.occs = occs
	f.mu.Unlock()
}
func (f *fakeCalendarSvc) setStatus(s calendar.Status) {
	f.mu.Lock()
	f.status = s
	f.mu.Unlock()
}
func (f *fakeCalendarSvc) setSyncOutcome(out calendar.SyncOutcome) {
	f.mu.Lock()
	f.out = out
	f.mu.Unlock()
}
func (f *fakeCalendarSvc) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.syncCount
}

type fakeNotifier struct {
	mu    sync.Mutex
	calls []string
}

func (n *fakeNotifier) Notify(summary, body string) error {
	n.mu.Lock()
	n.calls = append(n.calls, summary)
	n.mu.Unlock()
	return nil
}
func (n *fakeNotifier) callCount() int {
	n.mu.Lock()
	defer n.mu.Unlock()
	return len(n.calls)
}

func newCalendarTestApp(t *testing.T, svc services.CalendarService, notifier services.Notifier) *App {
	t.Helper()
	app, err := New(Config{CalendarService: svc, Notifier: notifier})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return app
}

func TestApp_CalendarEnablesStatusDot(t *testing.T) {
	t.Parallel()
	fake := &fakeCalendarSvc{status: calendar.StatusOK}
	app := newCalendarTestApp(t, fake, nil)
	if app.DateTime.Status == nil {
		t.Fatal("EnableCalendarStatus not called")
	}
	if app.DateTime.Status.Get() != calendar.StatusOK {
		t.Errorf("status = %v, want OK", app.DateTime.Status.Get())
	}
}

func TestApp_CalendarNoServiceLeavesDotOff(t *testing.T) {
	t.Parallel()
	app, _ := New(Config{})
	if app.DateTime.Status != nil {
		t.Error("DateTime.Status should be nil when no CalendarService is wired")
	}
}

func TestApp_CalendarSyncReflectsStatus(t *testing.T) {
	t.Parallel()
	fake := &fakeCalendarSvc{status: calendar.StatusOK}
	app := newCalendarTestApp(t, fake, nil)
	app.syncCalendars()
	if app.DateTime.Status.Get() != calendar.StatusOK {
		t.Errorf("after sync status = %v, want OK", app.DateTime.Status.Get())
	}
	fake.setStatus(calendar.StatusDegraded)
	app.syncCalendars()
	if app.DateTime.Status.Get() != calendar.StatusDegraded {
		t.Errorf("after degraded sync status = %v, want Degraded", app.DateTime.Status.Get())
	}
}

func TestApp_CalendarReminderFiresOnce(t *testing.T) {
	t.Parallel()
	fake := &fakeCalendarSvc{status: calendar.StatusOK}
	notif := &fakeNotifier{}
	app := newCalendarTestApp(t, fake, notif)

	now := time.Date(2026, 7, 2, 9, 0, 0, 0, time.UTC)
	due := calendar.Occurrence{
		Event: calendar.Event{UID: "e1", Summary: "Standup", Start: now.Add(4 * time.Minute)},
		Start: now.Add(4 * time.Minute),
	}
	fake.setOccs([]calendar.Occurrence{due})

	app.checkReminders(now)
	if got := notif.callCount(); got != 1 {
		t.Fatalf("first check notifications = %d, want 1", got)
	}
	if !app.DateTime.HasImminent() {
		t.Error("expected imminent event after due check")
	}
	// Second check at the same time must not re-fire (dedup).
	app.checkReminders(now)
	if got := notif.callCount(); got != 1 {
		t.Errorf("second check notifications = %d, want 1 (dedup)", got)
	}
}

func TestApp_ForceSyncTriggersSync(t *testing.T) {
	t.Parallel()
	fake := &fakeCalendarSvc{status: calendar.StatusOK}
	app := newCalendarWorkerTestApp(t, fake)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := app.Mount(ctx); err != nil {
		t.Fatalf("Mount: %v", err)
	}
	defer func() { _ = app.Close() }()

	waitForCalendarSyncCount(t, fake, 1)
	before := fake.count()
	app.forceSyncCalendar()
	waitForCalendarSyncCount(t, fake, before+1)
}

func TestApp_CalendarWorkerStartsOnMountAndStopsOnClose(t *testing.T) {
	t.Parallel()
	fake := &fakeCalendarSvc{status: calendar.StatusOK}
	app := newCalendarWorkerTestApp(t, fake)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if fake.count() != 0 {
		t.Fatalf("sync count before Mount = %d, want 0", fake.count())
	}
	if err := app.Mount(ctx); err != nil {
		t.Fatalf("Mount: %v", err)
	}
	waitForCalendarSyncCount(t, fake, 1)
	if err := app.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	data, err := os.ReadFile(app.calendarSyncLogPath)
	if err != nil {
		t.Fatalf("read calendar sync log: %v", err)
	}
	logText := string(data)
	for _, want := range []string{"operation=worker_start", "operation=sync_start trigger=initial", "operation=sync_complete trigger=initial status=ok", "operation=worker_stop"} {
		if !strings.Contains(logText, want) {
			t.Fatalf("calendar sync log missing %q in:\n%s", want, logText)
		}
	}
}

func TestCalendarSyncLogRedactsURLs(t *testing.T) {
	t.Parallel()
	got := sanitizeCalendarSyncLogValue("fetch private: Get \"https://example.invalid/cal.ics?token=secret\": boom")
	if strings.Contains(got, "token=secret") || !strings.Contains(got, "<redacted-url>") {
		t.Fatalf("sanitized value = %q", got)
	}
}

func TestCalendarSyncLogIncludesChangeCountsAndSanitizedEvents(t *testing.T) {
	t.Parallel()
	fake := &fakeCalendarSvc{status: calendar.StatusOK}
	now := time.Date(2026, 7, 2, 9, 0, 0, 0, time.UTC)
	fake.setSyncOutcome(calendar.SyncOutcome{
		Status: calendar.StatusOK,
		At:     now,
		Results: []calendar.SyncResult{{
			CalendarID: "work",
			Added: []calendar.Event{{
				UID:        "added@example.com",
				CalendarID: "work",
				Summary:    "Meet alice@example.com",
				Start:      now,
			}},
			Updated: []calendar.Event{{
				UID:        "updated",
				CalendarID: "work",
				Summary:    "Renamed",
				Start:      now.Add(time.Hour),
			}},
			UpdateDiffs: []calendar.EventUpdateDiff{{
				Event: calendar.Event{UID: "updated"},
				Fields: []calendar.EventFieldDiff{{
					Field:    "summary",
					Previous: "Meet alice@example.com",
					Current:  "Renamed",
				}},
			}},
			Removed: []calendar.Event{{
				UID:        "old",
				CalendarID: "work",
				Summary:    "Ancient",
				Start:      time.Date(2023, 12, 31, 23, 0, 0, 0, time.UTC),
			}},
		}},
	})
	app := newCalendarWorkerTestApp(t, fake)
	logFile, err := os.OpenFile(app.calendarSyncLogPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatalf("open log: %v", err)
	}
	app.runLoggedCalendarSync(logFile, "force")
	if err := logFile.Close(); err != nil {
		t.Fatalf("close log: %v", err)
	}
	data, err := os.ReadFile(app.calendarSyncLogPath)
	if err != nil {
		t.Fatalf("read log: %v", err)
	}
	logText := string(data)
	for _, want := range []string{"added=1", "changed=1", "deleted=0", "added:work:", "changed:work:", "Meet <redacted-email>", "fields=summary[Meet <redacted-email>=>Renamed]"} {
		if !strings.Contains(logText, want) {
			t.Fatalf("calendar sync log missing %q in:\n%s", want, logText)
		}
	}
	if strings.Contains(logText, "alice@example.com") || strings.Contains(logText, "added@example.com") || strings.Contains(logText, "Ancient") {
		t.Fatalf("calendar sync log leaked excluded or email data:\n%s", logText)
	}
}

func newCalendarWorkerTestApp(t *testing.T, svc services.CalendarService) *App {
	t.Helper()
	app, err := New(Config{
		CalendarService:     svc,
		CalendarSyncLogPath: filepath.Join(t.TempDir(), "calendar_sync.log"),
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return app
}

func waitForCalendarSyncCount(t *testing.T, fake *fakeCalendarSvc, want int) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) && fake.count() < want {
		time.Sleep(5 * time.Millisecond)
	}
	if got := fake.count(); got < want {
		t.Fatalf("calendar sync count = %d, want at least %d", got, want)
	}
}
