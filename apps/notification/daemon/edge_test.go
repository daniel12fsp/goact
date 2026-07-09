package daemon

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/godbus/dbus/v5"

	"toolkit/apps/notification/internal"
)

// --- Queue edges ---

func TestQueuePutExplicitReplacesIDUpdatesInPlace(t *testing.T) {
	q := NewQueue()
	first := &internal.Notification{ID: 1, Application: "a", Summary: "old"}
	q.Put(first) // explicit non-zero ID that does not exist yet → insert

	repl := &internal.Notification{ID: 1, Application: "a", Summary: "new"}
	q.Put(repl) // explicit ID exists → replace in place

	list := q.List()
	if len(list) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(list))
	}
	if list[0].Summary != "new" {
		t.Fatalf("summary = %q, want new (replace in place)", list[0].Summary)
	}
	// lastID must not jump past the replaced ID.
	next := &internal.Notification{Application: "b"}
	q.Put(next)
	if next.ID != 2 {
		t.Fatalf("next assigned ID = %d, want 2 (lastID not bumped by replace)", next.ID)
	}
}

func TestQueueLoadAssignsIDsAndBumpsLastID(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notifications.json")
	// Mix zero-ID entries (must be assigned) and an explicit high ID (must bump lastID).
	entries := []internal.Notification{
		{ID: 0, Application: "zero-a"},
		{ID: 0, Application: "zero-b"},
		{ID: 42, Application: "explicit"},
	}
	data, err := json.Marshal(entries)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}

	q := LoadQueue(path)
	list := q.List()
	if len(list) != 3 {
		t.Fatalf("expected 3 loaded, got %d", len(list))
	}
	// Zero-ID entries get assigned IDs 1 and 2; explicit 42 is kept as-is.
	ids := make(map[uint32]bool)
	for _, n := range list {
		ids[n.ID] = true
	}
	if !ids[1] || !ids[2] || !ids[42] {
		t.Fatalf("loaded IDs = %v, want {1,2,42}", ids)
	}
	// lastID must be 43 after seeing ID 42.
	n := &internal.Notification{Application: "fresh"}
	q.Put(n)
	if n.ID != 43 {
		t.Fatalf("next ID = %d, want 43 (lastID bumped from explicit 42)", n.ID)
	}
}

// --- parseCommand / parseIDs ---

func TestParseCommand(t *testing.T) {
	cases := []struct {
		line    string
		wantCmd string
		wantArg string
	}{
		{"del:7", "del", "7"},
		{"delm:1,2,3", "delm", "1,2,3"},
		{"list", "list", ""},
		{"", "", ""},
		{":", "", ""},
		{"  see:5  ", "see", "5"},
	}
	for _, tc := range cases {
		cmd, arg := parseCommand(tc.line)
		if cmd != tc.wantCmd || arg != tc.wantArg {
			t.Errorf("parseCommand(%q) = (%q,%q), want (%q,%q)", tc.line, cmd, arg, tc.wantCmd, tc.wantArg)
		}
	}
}

func TestParseIDsSkipsBlanksAndNonNumeric(t *testing.T) {
	got := parseIDs("1,,2,bad,3, 4 ")
	want := []uint32{1, 2, 3, 4}
	if len(got) != len(want) {
		t.Fatalf("parseIDs = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("parseIDs[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}

func TestQueueSaveErrorOnUnwritablePath(t *testing.T) {
	q := NewQueue()
	q.Put(&internal.Notification{Application: "a"})
	// Place a regular file where a directory is required, so MkdirAll fails.
	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(blocker, "sub", "notifications.json")
	if err := q.Save(path); err == nil {
		t.Fatal("Save under a file-as-dir returned nil error")
	}
}

func TestQueueSeeUnknownIDIsNoOp(t *testing.T) {
	q := NewQueue()
	called := false
	q.OnSeen = func(*internal.Notification) { called = true }
	q.See(999) // unknown id
	if called {
		t.Error("OnSeen called for unknown id")
	}
}

func TestQueueRemoveUnknownIDIsNoOp(t *testing.T) {
	q := NewQueue()
	q.Remove(999) // must not panic, queue stays empty
	if total, _ := q.Count(); total != 0 {
		t.Fatalf("count = %d, want 0", total)
	}
}

// --- Server robustness ---

func TestServerStartRemovesStaleSocket(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "stale.sock")
	// Pre-create a stale file at the socket path; Start must unlink it.
	if err := os.WriteFile(sock, []byte("stale"), 0o600); err != nil {
		t.Fatal(err)
	}

	q := NewQueue()
	srv := NewServer(q, sock)
	if err := srv.Start(); err != nil {
		t.Fatalf("Start with stale socket: %v", err)
	}
	t.Cleanup(srv.Shutdown)

	// Server is usable on the reused path: a count request returns 0,0.
	total, critical := clientCount(t, sock)
	if total != 0 || critical != 0 {
		t.Fatalf("count = %d,%d, want 0,0", total, critical)
	}
}

func TestServerShutdownRemovesSocketFile(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "gone.sock")
	srv := NewServer(NewQueue(), sock)
	if err := srv.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	srv.Shutdown()

	if _, err := os.Stat(sock); !os.IsNotExist(err) {
		t.Fatalf("socket file after Shutdown: stat err = %v, want IsNotExist", err)
	}
	// A second Shutdown (missing socket file) must not error/panic.
	srv.Shutdown()
}

func TestServerUnknownCommandIsNoOp(t *testing.T) {
	q, sock := setupServer(t)
	q.Put(&internal.Notification{Application: "x"})

	clientSend(t, sock, "bogus-command")

	if total, _ := q.Count(); total != 1 {
		t.Fatalf("count after unknown command = %d, want 1 (unchanged)", total)
	}
}

func TestServerInvalidDeleteIDIsIgnored(t *testing.T) {
	q, sock := setupServer(t)
	q.Put(&internal.Notification{Application: "x"})

	clientSend(t, sock, "del:not-a-number")

	if total, _ := q.Count(); total != 1 {
		t.Fatalf("count after invalid del = %d, want 1 (unchanged)", total)
	}
}

func TestServerInvalidSeeIDIsIgnored(t *testing.T) {
	q, sock := setupServer(t)
	q.Put(&internal.Notification{Application: "x", Urgency: internal.UrgencyCritical})

	clientSend(t, sock, "see:not-a-number")

	if n := q.List()[0]; n.Urgency != internal.UrgencyCritical {
		t.Fatalf("urgency after invalid see = %d, want unchanged Critical", n.Urgency)
	}
}

// --- D-Bus pure helpers ---

func TestDBusGetServerInformation(t *testing.T) {
	svc := &DBusService{queue: NewQueue()}
	name, vendor, version, spec, dbusErr := svc.GetServerInformation()
	if dbusErr != nil {
		t.Fatalf("unexpected dbus error: %v", dbusErr)
	}
	if name != serverName || vendor != serverVendor || version != serverVersion || spec != specVersion {
		t.Errorf("server info = %q/%q/%q/%q", name, vendor, version, spec)
	}
}

func TestDBusGetCapabilities(t *testing.T) {
	svc := &DBusService{queue: NewQueue()}
	caps, dbusErr := svc.GetCapabilities()
	if dbusErr != nil {
		t.Fatalf("unexpected dbus error: %v", dbusErr)
	}
	if len(caps) != 2 || caps[0] != "actions" || caps[1] != "body" {
		t.Errorf("capabilities = %v, want [actions body]", caps)
	}
}

func TestDBusNotifyParsesUrgencyAndPuts(t *testing.T) {
	q := NewQueue()
	svc := &DBusService{queue: q}

	id, dbusErr := svc.Notify(
		"app", uint32(0), "icon", "summary", "body",
		[]string{"default", "Open"},
		map[string]dbus.Variant{"urgency": dbus.MakeVariant(byte(internal.UrgencyCritical))},
		int32(-1),
	)
	if dbusErr != nil {
		t.Fatalf("Notify dbus error: %v", dbusErr)
	}
	if id == 0 {
		t.Fatal("returned ID = 0, want assigned")
	}
	list := q.List()
	if len(list) != 1 {
		t.Fatalf("queue = %d entries, want 1", len(list))
	}
	n := list[0]
	if n.Urgency != internal.UrgencyCritical {
		t.Errorf("urgency = %d, want Critical", n.Urgency)
	}
	if n.Deadline != nil {
		t.Errorf("deadline set for expire -1, want nil")
	}
	if got, ok := n.Hints["urgency"]; !ok || got == "" {
		t.Errorf("hints = %v, want urgency entry", n.Hints)
	}
}

func TestDBusNotifyReplacesID(t *testing.T) {
	q := NewQueue()
	svc := &DBusService{queue: q}

	first, _ := svc.Notify("app", 0, "", "first", "", nil, nil, -1)
	second, dbusErr := svc.Notify("app", first, "", "second", "", nil, nil, -1)
	if dbusErr != nil {
		t.Fatalf("Notify replace dbus error: %v", dbusErr)
	}
	if second != first {
		t.Fatalf("replaced ID = %d, want %d", second, first)
	}
	list := q.List()
	if len(list) != 1 || list[0].Summary != "second" {
		t.Fatalf("queue = %v, want single replaced entry 'second'", list)
	}
}

func TestDBusNotifyDeadlineFromTimeout(t *testing.T) {
	cases := []struct {
		name    string
		timeout int32
		want    bool // whether Deadline should be set (non-nil)
	}{
		{"positive timeout sets deadline", 1000, true},
		{"zero timeout uses default", 0, true},
		{"negative timeout leaves nil", -1, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			q := NewQueue()
			svc := &DBusService{queue: q}
			if _, err := svc.Notify("a", 0, "", "s", "", nil, nil, tc.timeout); err != nil {
				t.Fatalf("Notify: %v", err)
			}
			n := q.List()[0]
			if (n.Deadline != nil) != tc.want {
				t.Fatalf("Deadline set = %v, want %v", n.Deadline != nil, tc.want)
			}
		})
	}
}

func TestDBusCloseNotificationRemoves(t *testing.T) {
	q := NewQueue()
	svc := &DBusService{queue: q}
	id, _ := svc.Notify("app", 0, "", "s", "", nil, nil, -1)

	if err := svc.CloseNotification(id); err != nil {
		t.Fatalf("CloseNotification: %v", err)
	}
	if total, _ := q.Count(); total != 0 {
		t.Fatalf("count after close = %d, want 0", total)
	}
}

func TestDBusVariantToByte(t *testing.T) {
	cases := []struct {
		name    string
		variant dbus.Variant
		want    byte
	}{
		{"byte", dbus.MakeVariant(byte(2)), 2},
		{"int32", dbus.MakeVariant(int32(5)), 5},
		{"float64", dbus.MakeVariant(float64(7)), 7},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := dbusVariantToByte(tc.variant)
			if err != nil {
				t.Fatalf("dbusVariantToByte: unexpected err: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestDBusVariantToByteUnsupportedType(t *testing.T) {
	if _, err := dbusVariantToByte(dbus.MakeVariant("not-a-number")); err == nil {
		t.Fatal("expected error for string variant")
	}
}

func TestContainsAction(t *testing.T) {
	cases := []struct {
		actions []string
		target  string
		want    bool
	}{
		{[]string{"default", "Open", "close", "Close"}, "default", true},
		{[]string{"default", "Open", "close", "Close"}, "close", true},
		{[]string{"default", "Open"}, "close", false},
		{nil, "default", false},
		{[]string{"default"}, "default", true}, // odd length, single pair key
		{[]string{"default"}, "missing", false},
	}
	for _, tc := range cases {
		if got := containsAction(tc.actions, tc.target); got != tc.want {
			t.Errorf("containsAction(%v, %q) = %v, want %v", tc.actions, tc.target, got, tc.want)
		}
	}
}
