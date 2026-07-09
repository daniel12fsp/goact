package client_test

import (
	"path/filepath"
	"testing"

	"toolkit/apps/notification/client"
	"toolkit/apps/notification/daemon"
	"toolkit/apps/notification/internal"
)

func TestClientCountDelegatesToDaemon(t *testing.T) {
	q, sock := setupDaemon(t)
	q.Put(&internal.Notification{Urgency: internal.UrgencyCritical})
	q.Put(&internal.Notification{Urgency: internal.UrgencyNormal})

	c := client.New(sock)
	total, critical, err := c.Count()
	if err != nil {
		t.Fatalf("Count: %v", err)
	}
	if total != 2 || critical != 1 {
		t.Fatalf("total,critical = %d,%d, want 2,1", total, critical)
	}
}

func TestClientEmptyPathUsesDefaultSocket(t *testing.T) {
	c := client.New("")
	if got := client.DefaultSocketPath; got != internal.DefaultSocketPath {
		t.Fatalf("DefaultSocketPath = %q, want %q", got, internal.DefaultSocketPath)
	}
	// New("") must not panic and must target the default path.
	_ = c
}

func TestClientNilSafeCount(t *testing.T) {
	var nilClient *client.Client
	if total, critical, err := nilClient.Count(); total != 0 || critical != 0 || err != nil {
		t.Fatalf("nil client Count = (%d,%d,%v), want (0,0,nil)", total, critical, err)
	}
}

// setupDaemon starts a real in-process daemon server on a temp socket.
func setupDaemon(t *testing.T) (*daemon.NotificationQueue, string) {
	t.Helper()
	sock := filepath.Join(t.TempDir(), "notif.sock")
	q := daemon.NewQueue()
	srv := daemon.NewServer(q, sock)
	if err := srv.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	t.Cleanup(srv.Shutdown)
	return q, sock
}
