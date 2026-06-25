package daemon

import (
	"encoding/json"
	"fmt"
	"net"
	"path/filepath"
	"testing"

	"toolkit/apps/notification/internal"
)

func TestServerCount(t *testing.T) {
	q, sock := setupServer(t)

	q.Put(&internal.Notification{Urgency: internal.UrgencyCritical})
	q.Put(&internal.Notification{Urgency: internal.UrgencyNormal})

	total, crit := clientCount(t, sock)
	if total != 2 {
		t.Errorf("expected total=2, got %d", total)
	}
	if crit != 1 {
		t.Errorf("expected critical=1, got %d", crit)
	}
}

func TestServerList(t *testing.T) {
	q, sock := setupServer(t)

	q.Put(&internal.Notification{Application: "app-a", Summary: "s1"})
	q.Put(&internal.Notification{Application: "app-b", Summary: "s2"})

	notifications := clientList(t, sock)
	if len(notifications) != 2 {
		t.Fatalf("expected 2 notifications, got %d", len(notifications))
	}

	summaries := make(map[string]bool)
	for _, n := range notifications {
		summaries[n.Summary] = true
	}
	if !summaries["s1"] || !summaries["s2"] {
		t.Errorf("missing expected summaries, got %v", summaries)
	}
}

func TestServerDelete(t *testing.T) {
	q, sock := setupServer(t)

	n := &internal.Notification{Application: "test"}
	q.Put(n)

	clientSend(t, sock, fmt.Sprintf("%s:%d", internal.CmdDel, n.ID))

	total, _ := q.Count()
	if total != 0 {
		t.Errorf("expected empty after delete, got total=%d", total)
	}
}

func TestServerDeleteMulti(t *testing.T) {
	q, sock := setupServer(t)

	q.Put(&internal.Notification{Application: "a"})
	q.Put(&internal.Notification{Application: "b"})
	q.Put(&internal.Notification{Application: "c"})

	clientSend(t, sock, fmt.Sprintf("%s:1,3", internal.CmdDelM))

	list := q.List()
	if len(list) != 1 {
		t.Fatalf("expected 1 remaining, got %d", len(list))
	}
	if list[0].Application != "b" {
		t.Errorf("expected app=b, got %q", list[0].Application)
	}
}

func TestServerDeleteAll(t *testing.T) {
	q, sock := setupServer(t)

	q.Put(&internal.Notification{Application: "app-x"})
	q.Put(&internal.Notification{Application: "app-y"})
	q.Put(&internal.Notification{Application: "app-x"})

	clientSend(t, sock, fmt.Sprintf("%s:app-x", internal.CmdDelA))

	list := q.List()
	if len(list) != 1 {
		t.Fatalf("expected 1 remaining, got %d", len(list))
	}
	if list[0].Application != "app-y" {
		t.Errorf("expected app-y, got %q", list[0].Application)
	}
}

func TestServerSee(t *testing.T) {
	q, sock := setupServer(t)

	n := &internal.Notification{Application: "test", Urgency: internal.UrgencyCritical}
	q.Put(n)

	clientSend(t, sock, fmt.Sprintf("%s:%d", internal.CmdSee, n.ID))

	if n.Urgency != internal.UrgencyNormal {
		t.Errorf("expected UrgencyNormal after see, got %d", n.Urgency)
	}
}

func TestServerClear(t *testing.T) {
	q, sock := setupServer(t)
	q.Put(&internal.Notification{Application: "a"})
	q.Put(&internal.Notification{Application: "b"})

	clientSend(t, sock, internal.CmdClear)

	if total, _ := q.Count(); total != 0 {
		t.Fatalf("count after clear = %d, want 0", total)
	}
}

func TestServerClearPersistsEmptyQueue(t *testing.T) {
	dir := t.TempDir()
	sock := filepath.Join(dir, "test.sock")
	queueFile := filepath.Join(dir, internal.QueueFileName)
	q := NewQueue()
	q.Put(&internal.Notification{Application: "a"})
	q.Put(&internal.Notification{Application: "b"})

	srv := NewServerWithQueueFile(q, sock, queueFile)
	if err := srv.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	t.Cleanup(func() { srv.Shutdown() })

	clientSend(t, sock, internal.CmdClear)

	loaded := LoadQueue(queueFile)
	if total, _ := loaded.Count(); total != 0 {
		t.Fatalf("persisted count after clear = %d, want 0", total)
	}
}

func TestServerEmptyCount(t *testing.T) {
	_, sock := setupServer(t)

	total, crit := clientCount(t, sock)
	if total != 0 || crit != 0 {
		t.Errorf("expected 0,0 got %d,%d", total, crit)
	}
}

func setupServer(t *testing.T) (*NotificationQueue, string) {
	t.Helper()
	dir := t.TempDir()
	sock := filepath.Join(dir, "test.sock")

	q := NewQueue()
	srv := NewServer(q, sock)
	if err := srv.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	t.Cleanup(func() { srv.Shutdown() })

	return q, sock
}

func clientDial(t *testing.T, sock string) net.Conn {
	t.Helper()
	conn, err := net.Dial("unix", sock)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	return conn
}

func clientSend(t *testing.T, sock, msg string) {
	t.Helper()
	conn := clientDial(t, sock)
	defer conn.Close()
	if _, err := fmt.Fprintf(conn, "%s\n", msg); err != nil {
		t.Fatalf("send failed: %v", err)
	}
	// Drain until EOF to synchronize with server handler completion.
	var buf [1]byte
	for {
		if _, err := conn.Read(buf[:]); err != nil {
			break
		}
	}
}

func clientCount(t *testing.T, sock string) (total, critical int) {
	t.Helper()
	conn := clientDial(t, sock)
	defer conn.Close()
	if _, err := fmt.Fprintf(conn, internal.CmdNum+"\n"); err != nil {
		t.Fatalf("send num failed: %v", err)
	}
	var buf [64]byte
	n, err := conn.Read(buf[:])
	if err != nil {
		t.Fatalf("read num response failed: %v", err)
	}
	_, err = fmt.Sscanf(string(buf[:n]), "%d,%d", &total, &critical)
	if err != nil {
		t.Fatalf("parse num response failed: %v (response=%q)", err, string(buf[:n]))
	}
	return
}

func clientList(t *testing.T, sock string) []internal.Notification {
	t.Helper()
	conn := clientDial(t, sock)
	defer conn.Close()
	if _, err := fmt.Fprintf(conn, internal.CmdList+"\n"); err != nil {
		t.Fatalf("send list failed: %v", err)
	}
	var notifications []internal.Notification
	if err := json.NewDecoder(conn).Decode(&notifications); err != nil {
		t.Fatalf("decode list failed: %v", err)
	}
	return notifications
}
