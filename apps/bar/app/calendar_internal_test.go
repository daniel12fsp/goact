package app

import (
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
	syncCount int
	lead      time.Duration
}

func (f *fakeCalendarSvc) Sync() error {
	f.mu.Lock()
	f.syncCount++
	f.mu.Unlock()
	return nil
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
func (f *fakeCalendarSvc) LastSync() time.Time { return f.lastSync }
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
	app := newCalendarTestApp(t, fake, nil)
	before := fake.count()
	app.forceSyncCalendar()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) && fake.count() == before {
		time.Sleep(5 * time.Millisecond)
	}
	if fake.count() == before {
		t.Fatal("forceSyncCalendar did not trigger a sync")
	}
}
