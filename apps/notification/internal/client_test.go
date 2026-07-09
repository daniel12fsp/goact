package internal

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// fakeDaemon is a minimal in-process Unix-socket server speaking the
// notification protocol. It records every command line received and keeps
// mutable notification state so client mutations can be verified.
type fakeDaemon struct {
	socket string
	ln     net.Listener

	mu            sync.Mutex
	notifications []Notification
	cmds          []string // raw command lines received, in arrival order
	badNum        string   // when set, num responds with this instead of "total,critical"
	badList       bool     // when set, list responds with non-JSON
	dropNum       bool     // when set, num closes without writing

	wg sync.WaitGroup
}

func startFakeDaemon(t *testing.T, ns []Notification) *fakeDaemon {
	t.Helper()
	sock := filepath.Join(t.TempDir(), "notif.sock")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatalf("listen unix: %v", err)
	}
	d := &fakeDaemon{socket: sock, ln: ln, notifications: append([]Notification(nil), ns...)}
	d.wg.Add(1)
	go d.accept()
	t.Cleanup(d.stop)
	return d
}

func (d *fakeDaemon) stop() {
	_ = d.ln.Close()
	d.wg.Wait()
}

func (d *fakeDaemon) accept() {
	defer d.wg.Done()
	for {
		conn, err := d.ln.Accept()
		if err != nil {
			return
		}
		d.wg.Add(1)
		go func(c net.Conn) {
			defer d.wg.Done()
			d.handle(c)
		}(conn)
	}
}

func (d *fakeDaemon) commands() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := make([]string, len(d.cmds))
	copy(out, d.cmds)
	return out
}

func (d *fakeDaemon) count() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.notifications)
}

func (d *fakeDaemon) handle(conn net.Conn) {
	defer conn.Close()
	scanner := bufio.NewScanner(conn)
	if !scanner.Scan() {
		return
	}
	line := scanner.Text()
	cmd, arg := splitCmd(line)

	d.mu.Lock()
	d.cmds = append(d.cmds, line)
	switch cmd {
	case CmdList:
		ns := append([]Notification(nil), d.notifications...)
		badList := d.badList
		d.mu.Unlock()
		if badList {
			_, _ = conn.Write([]byte("not-json"))
			return
		}
		_ = json.NewEncoder(conn).Encode(ns)
		return
	case CmdNum:
		badNum := d.badNum
		dropNum := d.dropNum
		ns := append([]Notification(nil), d.notifications...)
		d.mu.Unlock()
		if dropNum {
			return // close without writing
		}
		if badNum != "" {
			_, _ = conn.Write([]byte(badNum))
			return
		}
		total := len(ns)
		crit := 0
		for _, n := range ns {
			if n.Urgency == UrgencyCritical {
				crit++
			}
		}
		_, _ = fmt.Fprintf(conn, "%d,%d\n", total, crit)
		return
	case CmdDel:
		d.removeByID(parseUint(arg))
	case CmdDelM:
		for _, p := range strings.Split(arg, ",") {
			d.removeByID(parseUint(strings.TrimSpace(p)))
		}
	case CmdDelA:
		kept := d.notifications[:0]
		for _, n := range d.notifications {
			if n.Application != arg {
				kept = append(kept, n)
			}
		}
		d.notifications = kept
	case CmdClear:
		d.notifications = nil
	case CmdSee:
		// no state change needed for the fake
	}
	d.mu.Unlock()
}

func (d *fakeDaemon) removeByID(id uint32) {
	kept := d.notifications[:0]
	for _, n := range d.notifications {
		if n.ID != id {
			kept = append(kept, n)
		}
	}
	d.notifications = kept
}

func splitCmd(line string) (cmd, arg string) {
	line = strings.TrimSpace(line)
	if i := strings.IndexByte(line, ':'); i >= 0 {
		return line[:i], line[i+1:]
	}
	return line, ""
}

func parseUint(s string) uint32 {
	id, _ := strconv.ParseUint(s, 10, 32)
	return uint32(id)
}

// --- NewClient ---

func TestNewClientDefaultsEmptyPath(t *testing.T) {
	c := NewClient("")
	if c.SocketPath != DefaultSocketPath {
		t.Fatalf("SocketPath = %q, want %q", c.SocketPath, DefaultSocketPath)
	}
}

func TestNewClientPreservesPath(t *testing.T) {
	c := NewClient("/custom/socket")
	if c.SocketPath != "/custom/socket" {
		t.Fatalf("SocketPath = %q, want %q", c.SocketPath, "/custom/socket")
	}
}

// --- List ---

func TestClientListDecodesNotifications(t *testing.T) {
	ns := []Notification{
		{ID: 1, Summary: "first", Urgency: UrgencyNormal},
		{ID: 2, Summary: "second", Urgency: UrgencyCritical},
	}
	d := startFakeDaemon(t, ns)
	c := NewClient(d.socket)

	got, err := c.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d notifications, want 2", len(got))
	}
	if got[0].Summary != "first" || got[1].Summary != "second" {
		t.Errorf("summaries = %q %q", got[0].Summary, got[1].Summary)
	}
}

func TestClientListDecodeErrorWrapped(t *testing.T) {
	d := startFakeDaemon(t, nil)
	d.badList = true
	c := NewClient(d.socket)

	if _, err := c.List(); err == nil {
		t.Fatal("List with bad JSON returned nil error")
	}
}

// --- Count ---

func TestClientCountParsesTotalCritical(t *testing.T) {
	ns := []Notification{
		{ID: 1, Urgency: UrgencyCritical},
		{ID: 2, Urgency: UrgencyNormal},
		{ID: 3, Urgency: UrgencyCritical},
	}
	d := startFakeDaemon(t, ns)
	c := NewClient(d.socket)

	total, crit, err := c.Count()
	if err != nil {
		t.Fatalf("Count: %v", err)
	}
	if total != 3 || crit != 2 {
		t.Fatalf("total,crit = %d,%d, want 3,2", total, crit)
	}
}

func TestClientCountMalformedResponseErrors(t *testing.T) {
	cases := map[string]string{
		"missing comma":    "garbage",
		"bad critical":     "2,xx",
		"trailing garbage": "2,3extra",
	}
	for name, resp := range cases {
		t.Run(name, func(t *testing.T) {
			d := startFakeDaemon(t, nil)
			d.badNum = resp
			c := NewClient(d.socket)
			if _, _, err := c.Count(); err == nil {
				t.Fatalf("Count(%q) returned nil error", resp)
			}
		})
	}
}

func TestClientCountEmptyResponseErrors(t *testing.T) {
	d := startFakeDaemon(t, nil)
	d.dropNum = true
	c := NewClient(d.socket)

	if _, _, err := c.Count(); err == nil {
		t.Fatal("Count with no response returned nil error")
	}
}

// --- Mutating commands ---

func TestClientDeleteSendsCommand(t *testing.T) {
	d := startFakeDaemon(t, []Notification{{ID: 7}, {ID: 8}})
	c := NewClient(d.socket)

	if err := c.Delete(7); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if got := d.commands(); len(got) != 1 || got[0] != "del:7" {
		t.Fatalf("commands = %v, want [del:7]", got)
	}
	if d.count() != 1 {
		t.Fatalf("count after delete = %d, want 1", d.count())
	}
}

func TestClientDeleteMultiSendsCSV(t *testing.T) {
	d := startFakeDaemon(t, []Notification{{ID: 1}, {ID: 2}, {ID: 3}})
	c := NewClient(d.socket)

	if err := c.DeleteMulti([]uint32{1, 3}); err != nil {
		t.Fatalf("DeleteMulti: %v", err)
	}
	if got := d.commands(); len(got) != 1 || got[0] != "delm:1,3" {
		t.Fatalf("commands = %v, want [delm:1,3]", got)
	}
	if d.count() != 1 {
		t.Fatalf("count after delm = %d, want 1", d.count())
	}
}

func TestClientDeleteAllSendsApp(t *testing.T) {
	d := startFakeDaemon(t, []Notification{
		{ID: 1, Application: "x"},
		{ID: 2, Application: "y"},
	})
	c := NewClient(d.socket)

	if err := c.DeleteAll("x"); err != nil {
		t.Fatalf("DeleteAll: %v", err)
	}
	if got := d.commands(); len(got) != 1 || got[0] != "dela:x" {
		t.Fatalf("commands = %v, want [dela:x]", got)
	}
	if d.count() != 1 {
		t.Fatalf("count after dela = %d, want 1", d.count())
	}
}

func TestClientSeeSendsCommand(t *testing.T) {
	d := startFakeDaemon(t, []Notification{{ID: 5}})
	c := NewClient(d.socket)

	if err := c.See(5); err != nil {
		t.Fatalf("See: %v", err)
	}
	if got := d.commands(); len(got) != 1 || got[0] != "see:5" {
		t.Fatalf("commands = %v, want [see:5]", got)
	}
}

// --- Clear ---

func TestClientClearListsDeletesThenPersists(t *testing.T) {
	d := startFakeDaemon(t, []Notification{{ID: 1}, {ID: 2}, {ID: 3}})
	c := NewClient(d.socket)

	if err := c.Clear(); err != nil {
		t.Fatalf("Clear: %v", err)
	}
	cmds := d.commands()
	// Clear: list → delm:1,2,3 → clear.
	if len(cmds) != 3 {
		t.Fatalf("commands = %v, want 3 entries", cmds)
	}
	if cmds[0] != "list" {
		t.Errorf("first cmd = %q, want list", cmds[0])
	}
	if cmds[1] != "delm:1,2,3" {
		t.Errorf("second cmd = %q, want delm:1,2,3", cmds[1])
	}
	if cmds[2] != "clear" {
		t.Errorf("third cmd = %q, want clear", cmds[2])
	}
	if d.count() != 0 {
		t.Fatalf("count after clear = %d, want 0", d.count())
	}
}

func TestClientClearSkipsDeleteMultiWhenEmpty(t *testing.T) {
	d := startFakeDaemon(t, nil)
	c := NewClient(d.socket)

	if err := c.Clear(); err != nil {
		t.Fatalf("Clear: %v", err)
	}
	cmds := d.commands()
	// Empty list: list → clear (no delm).
	if len(cmds) != 2 || cmds[0] != "list" || cmds[1] != "clear" {
		t.Fatalf("commands = %v, want [list clear]", cmds)
	}
}

func TestClientClearListErrorAborts(t *testing.T) {
	d := startFakeDaemon(t, []Notification{{ID: 1}})
	d.badList = true
	c := NewClient(d.socket)

	if err := c.Clear(); err == nil {
		t.Fatal("Clear with bad list returned nil error")
	}
	cmds := d.commands()
	if len(cmds) != 1 || cmds[0] != "list" {
		t.Fatalf("commands = %v, want only [list] (must abort before delete)", cmds)
	}
	if d.count() != 1 {
		t.Fatalf("count = %d, want 1 (delete must not run)", d.count())
	}
}

// --- Dial failure ---

func TestClientDialFailurePropagates(t *testing.T) {
	c := NewClient(filepath.Join(t.TempDir(), "missing.sock"))

	if _, err := c.List(); err == nil {
		t.Error("List with missing socket returned nil error")
	}
	if _, _, err := c.Count(); err == nil {
		t.Error("Count with missing socket returned nil error")
	}
	if err := c.Delete(1); err == nil {
		t.Error("Delete with missing socket returned nil error")
	}
}
