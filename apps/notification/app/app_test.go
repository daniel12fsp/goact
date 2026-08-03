package app

import (
	"path/filepath"
	"testing"
	"time"

	"toolkit/apps/notification/daemon"
	"toolkit/apps/notification/internal"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/render"
	"toolkit/ui"
)

// startDaemonServer starts a real in-process notification daemon on a temp socket.
func startDaemonServer(t *testing.T) (*daemon.NotificationQueue, string) {
	t.Helper()
	sock := tempSocketPath(t)
	q := daemon.NewQueue()
	srv := daemon.NewServer(q, sock)
	if err := srv.Start(); err != nil {
		t.Fatalf("daemon Start: %v", err)
	}
	t.Cleanup(srv.Shutdown)
	return q, sock
}

func newAppWithDaemon(t *testing.T) (*App, *daemon.NotificationQueue) {
	t.Helper()
	q, sock := startDaemonServer(t)
	a := newTestApp()
	a.client = internal.NewClient(sock)
	return a, q
}

func keyEvt(key string) render.Event {
	return core.Event{Type: core.EventKeyDown, Data: core.KeyEventData{Key: key}}
}

func tempSocketPath(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "notif.sock")
}

// --- keyboard handler branches ---

func TestAppKeyDownArrowKeysMoveSelection(t *testing.T) {
	a := newTestApp()
	a.list.SetNotifications([]internal.Notification{{ID: 1}, {ID: 2}, {ID: 3}})

	a.handleKeyDown(keyEvt("ArrowDown"))
	if id, _ := a.list.Selected(); id.ID != 2 {
		t.Fatalf("ArrowDown: selected id = %d, want 2", id.ID)
	}
	a.handleKeyDown(keyEvt("ArrowUp"))
	if id, _ := a.list.Selected(); id.ID != 1 {
		t.Fatalf("ArrowUp: selected id = %d, want 1", id.ID)
	}
}

func TestAppKeyDownReturnSeesAndCloses(t *testing.T) {
	a, q := newAppWithDaemon(t)
	n := &internal.Notification{Urgency: internal.UrgencyCritical}
	q.Put(n)
	a.refresh() // load into list; selected = first

	closed := false
	a.SetRequestClose(func() { closed = true })

	a.handleKeyDown(keyEvt("Return"))

	if !closed {
		t.Fatal("Return did not request close")
	}
	// See hit the daemon: the selected notification's urgency is now Normal.
	seen := false
	for _, e := range q.List() {
		if e.ID == n.ID && e.Urgency == internal.UrgencyNormal {
			seen = true
		}
	}
	if !seen {
		t.Fatal("Return did not mark the selected notification as seen via the daemon")
	}
}

func TestAppKeyDownReturnWithoutSelectionIsNoOp(t *testing.T) {
	a, _ := newAppWithDaemon(t)
	a.list.SetNotifications(nil) // empty → no selection
	closed := false
	a.SetRequestClose(func() { closed = true })

	a.handleKeyDown(keyEvt("Return"))
	if closed {
		t.Fatal("Return closed with no selection")
	}
}

func TestAppKeyDownDeleteDismissesAndRefreshes(t *testing.T) {
	a, q := newAppWithDaemon(t)
	n := &internal.Notification{Summary: "only"}
	q.Put(n)
	a.refresh() // selected = the single notification

	a.handleKeyDown(keyEvt("Delete"))

	// Delete hit the daemon: the selected entry is gone.
	if total, _ := q.Count(); total != 0 {
		t.Fatalf("queue count after Delete = %d, want 0", total)
	}
	// Refresh followed: the list is now empty (no selection).
	if _, ok := a.list.Selected(); ok {
		t.Fatal("list still has a selection after Delete+refresh, want empty")
	}
}

func TestAppKeyDownBackSpaceDismissesSameAsDelete(t *testing.T) {
	a, q := newAppWithDaemon(t)
	n := &internal.Notification{Summary: "only"}
	q.Put(n)
	a.refresh()

	a.handleKeyDown(keyEvt("BackSpace"))

	if total, _ := q.Count(); total != 0 {
		t.Fatalf("queue count after BackSpace = %d, want 0", total)
	}
}

func TestAppKeyDownDeleteWithoutSelectionIsNoOp(t *testing.T) {
	a, q := newAppWithDaemon(t)
	q.Put(&internal.Notification{Summary: "keep"})
	a.list.SetNotifications(nil)
	closed := false
	a.SetRequestClose(func() { closed = true })

	a.handleKeyDown(keyEvt("Delete"))
	if closed {
		t.Fatal("Delete closed with no selection")
	}
	if total, _ := q.Count(); total != 1 {
		t.Fatalf("queue count = %d, want 1 (nothing dismissed)", total)
	}
}

func TestAppKeyDownRRefreshesFromDaemon(t *testing.T) {
	a, q := newAppWithDaemon(t)
	q.Put(&internal.Notification{Summary: "initial"})
	a.refresh()
	if rows := rowCountForApp(a); rows != 1 {
		t.Fatalf("initial rows = %d, want 1", rows)
	}

	// Add a second notification after the initial load, then press r.
	q.Put(&internal.Notification{Summary: "added"})
	a.handleKeyDown(keyEvt("r"))

	if rows := rowCountForApp(a); rows != 2 {
		t.Fatalf("rows after r = %d, want 2", rows)
	}
}

func TestAppKeyDownUnknownKeyIsNoOp(t *testing.T) {
	a := newTestApp()
	a.list.SetNotifications([]internal.Notification{{ID: 1}, {ID: 2}})
	closed := false
	a.SetRequestClose(func() { closed = true })

	a.handleKeyDown(keyEvt("F12")) // unhandled key
	if closed {
		t.Fatal("unhandled key closed the app")
	}
	if id, _ := a.list.Selected(); id.ID != 1 {
		t.Errorf("selection changed on unhandled key, id = %d", id.ID)
	}
}

func TestAppKeyDownIgnoresNonKeyEvent(t *testing.T) {
	a := newTestApp()
	a.list.SetNotifications([]internal.Notification{{ID: 1}})
	closed := false
	a.SetRequestClose(func() { closed = true })

	// Not a core.Event payload type.
	a.handleKeyDown(nil)
	// core.Event with a non-key payload type.
	a.handleKeyDown(core.Event{Type: core.EventKeyDown, Data: core.PointerEventData{}})
	if closed {
		t.Fatal("non-key events caused a close")
	}
}

// rowCountForApp renders the notification list and returns the visible row count.
func rowCountForApp(a *App) int {
	a.list.Viewport.Set(flex.Rect{Width: 480, Height: 600 - headerHeight})
	root := a.list.Render(nil)
	return len(listRows(findListCol(root)))
}

// --- lifecycle / placement / size ---

func TestAppDefaultSize(t *testing.T) {
	a := newTestApp()
	w, h := a.DefaultSize()
	if w != "480px" || h != "600px" {
		t.Errorf("DefaultSize = (%q,%q), want (480px,600px)", w, h)
	}
}

func TestAppWindowPlacement(t *testing.T) {
	a := newTestApp()
	if got := a.WindowPlacement(); got != core.PlaceFloatingCentered {
		t.Errorf("WindowPlacement = %v, want PlaceFloatingCentered", got)
	}
}

func TestAppRenderHeaderAndZeroHeightSafe(t *testing.T) {
	a := newTestApp()
	a.list.SetNotifications([]internal.Notification{{ID: 1}, {ID: 2}})
	// Normal render surfaces the header title and unread count.
	root := a.Render(flex.Rect{Width: 480, Height: 600})
	if hdr := findTextExact(root, "Notifications"); hdr == "" {
		t.Error("header title 'Notifications' not visible")
	}
	if count := findTextExact(root, "2 unread"); count == "" {
		t.Error("header unread count '2 unread' not visible")
	}
	if btn := findButtonByInstanceKey(root, "notification:mark-all-read"); btn == nil {
		t.Error("mark-all-read button not visible")
	}
	// Zero viewport must not panic (listHeight clamped to >=0).
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Render panicked on zero height: %v", r)
		}
	}()
	_ = a.Render(flex.Rect{Width: 480, Height: 0})
}

func TestAppMarkAllReadButtonClearsDaemonAndList(t *testing.T) {
	a, q := newAppWithDaemon(t)
	q.Put(&internal.Notification{Summary: "one"})
	q.Put(&internal.Notification{Summary: "two"})
	a.refresh()

	root := a.Render(flex.Rect{Width: 480, Height: 600})
	btn := findButtonByInstanceKey(root, "notification:mark-all-read")
	if btn == nil || btn.OnClick == nil {
		t.Fatal("mark-all-read button missing click handler")
	}
	btn.OnClick()

	if total, _ := q.Count(); total != 0 {
		t.Fatalf("queue count after mark all read = %d, want 0", total)
	}
	if got := a.list.UnreadCount(); got != 0 {
		t.Fatalf("list unread count after mark all read = %d, want 0", got)
	}
}

func findTextExact(n *ui.Node, want string) string {
	for _, t := range collectText(n) {
		if t == want {
			return t
		}
	}
	return ""
}

func findButtonByInstanceKey(n *ui.Node, key string) *ui.ButtonProps {
	var found *ui.ButtonProps
	walkNodes(n, func(x *ui.Node) {
		if found != nil || x.InstanceKey != ui.InstanceKey(key) {
			return
		}
		if bp, ok := x.Props.(*ui.ButtonProps); ok {
			found = bp
		}
	})
	return found
}

// --- New / poll integration ---

func TestAppNewWithDaemonLoadsInitialNotifications(t *testing.T) {
	q, sock := startDaemonServer(t)
	q.Put(&internal.Notification{Summary: "pre-existing"})

	a, err := New(Config{SocketPath: sock, PollInterval: time.Hour})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = a.Close() }()

	if rows := rowCountForApp(a); rows != 1 {
		t.Fatalf("initial rows = %d, want 1", rows)
	}
}

func TestAppNewWithBadSocketShowsDaemonDown(t *testing.T) {
	a, err := New(Config{SocketPath: tempSocketPath(t), PollInterval: time.Hour})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = a.Close() }()

	root := a.list.Render(nil)
	if got := collectText(root); len(got) != 1 || got[0] != "Notification daemon not running" {
		t.Fatalf("daemon-down text = %v, want [Notification daemon not running]", got)
	}
}

func TestAppPollLoopRefreshesPeriodically(t *testing.T) {
	_, sock := startDaemonServer(t)
	a, err := New(Config{SocketPath: sock, PollInterval: 15 * time.Millisecond})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = a.Close() }()

	before := a.refreshTick.Get()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if a.refreshTick.Get() > before {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if a.refreshTick.Get() <= before {
		t.Fatal("poll loop did not refresh within deadline")
	}
}
