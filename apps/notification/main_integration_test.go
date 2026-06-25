package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	renderhless "toolkit/renderer/headless"
	"toolkit/testkit"
)

type notificationFixture struct {
	ID          uint32            `json:"id"`
	Summary     string            `json:"summary,omitempty"`
	Body        string            `json:"body,omitempty"`
	Application string            `json:"application,omitempty"`
	Icon        string            `json:"icon,omitempty"`
	Urgency     uint8             `json:"urgency"`
	Actions     []string          `json:"actions,omitempty"`
	Hints       map[string]string `json:"hints,omitempty"`
	Timestamp   float64           `json:"timestamp,omitempty"`
}

func TestNotificationMainSnapshotBaseline(t *testing.T) {
	notifications := []notificationFixture{
		{
			ID:          1,
			Summary:     "Package updates ready",
			Body:        "Three packages can be installed.",
			Application: "system",
			Urgency:     1,
			Timestamp:   1760000400,
		},
		{
			ID:          2,
			Summary:     "Battery low",
			Body:        "Plug in soon.",
			Application: "power",
			Urgency:     2,
			Timestamp:   1760000700,
		},
	}

	assertNotificationMainGolden(t, "notification_main_default", notifications)
}

func TestNotificationMainSnapshotBaselineWithIcon(t *testing.T) {
	iconPath := filepath.Join(repoRoot(t), "image", "testdata", "icon.svg")
	notifications := []notificationFixture{
		{
			ID:          1,
			Summary:     "Screenshot saved",
			Body:        "Saved to Pictures/Screenshots.",
			Application: "capture",
			Icon:        iconPath,
			Urgency:     1,
			Timestamp:   1760000400,
		},
		{
			ID:          2,
			Summary:     "Backup completed",
			Body:        "Repository archive is current.",
			Application: "backup",
			Urgency:     0,
			Timestamp:   1760000700,
		},
	}

	assertNotificationMainGolden(t, "notification_main_with_icon", notifications)
}

func assertNotificationMainGolden(t *testing.T, goldenName string, notifications []notificationFixture) {
	t.Helper()
	socketPath := startNotificationSocket(t, notifications)
	snapshotPath := filepath.Join(t.TempDir(), goldenName+".png")
	runNotificationMainSnapshot(t, socketPath, snapshotPath)

	pb, err := renderhless.LoadPNG(snapshotPath)
	if err != nil {
		t.Fatalf("load snapshot %s: %v", snapshotPath, err)
	}
	if err := testkit.AssertPNGGolden(pb.Pixels, pb.Width, pb.Height, goldenPath(goldenName)); err != nil {
		t.Fatalf("golden %s: %v", goldenName, err)
	}
}

func startNotificationSocket(t *testing.T, notifications []notificationFixture) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "notif-sock-*")
	if err != nil {
		t.Fatalf("socket temp dir: %v", err)
	}
	socketPath := filepath.Join(dir, "sock")
	ln, err := net.Listen("unix", socketPath)
	if err != nil {
		if removeErr := os.RemoveAll(dir); removeErr != nil {
			t.Logf("remove socket temp dir after listen failure: %v", removeErr)
		}
		t.Fatalf("listen unix %s: %v", socketPath, err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			conn, err := ln.Accept()
			if err != nil {
				select {
				case <-ctx.Done():
					return
				default:
					t.Logf("notification test socket accept: %v", err)
					return
				}
			}
			go serveNotificationConn(conn, notifications)
		}
	}()

	t.Cleanup(func() {
		cancel()
		if err := ln.Close(); err != nil {
			t.Logf("close notification test socket: %v", err)
		}
		<-done
		if err := os.RemoveAll(dir); err != nil {
			t.Logf("remove notification test socket dir: %v", err)
		}
	})

	return socketPath
}

func serveNotificationConn(conn net.Conn, notifications []notificationFixture) {
	defer func() {
		_ = conn.Close()
	}()

	scanner := bufio.NewScanner(conn)
	if !scanner.Scan() {
		return
	}
	line := scanner.Text()
	switch {
	case line == "list":
		_ = json.NewEncoder(conn).Encode(notifications)
	case line == "num":
		critical := 0
		for _, n := range notifications {
			if n.Urgency == 2 {
				critical++
			}
		}
		_, _ = fmt.Fprintf(conn, "%d,%d\n", len(notifications), critical)
	case strings.HasPrefix(line, "del:"),
		strings.HasPrefix(line, "delm:"),
		strings.HasPrefix(line, "dela:"),
		strings.HasPrefix(line, "see:"):
		return
	default:
		_, _ = fmt.Fprintln(conn, "[]")
	}
}

func runNotificationMainSnapshot(t *testing.T, socketPath, snapshotPath string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "go", "run", "apps/notification/main.go")
	cmd.Dir = repoRoot(t)
	cmd.Env = append(os.Environ(),
		"GOACT_OPTIONS=--headless --snapshot="+snapshotPath,
		notificationSocketPathEnv+"="+socketPath,
	)
	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		t.Fatalf("go run apps/notification/main.go timed out\n%s", out)
	}
	if err != nil {
		t.Fatalf("go run apps/notification/main.go: %v\n%s", err, out)
	}
}

func goldenPath(name string) string {
	return filepath.Join(pkgDir(), "testdata", "golden", name+".png")
}

func pkgDir() string {
	_, f, _, _ := runtime.Caller(0)
	return filepath.Dir(f)
}

func repoRoot(t *testing.T) string {
	t.Helper()
	return filepath.Clean(filepath.Join(pkgDir(), "..", ".."))
}
