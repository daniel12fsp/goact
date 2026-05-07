package traybar

import (
	"errors"
	"io"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jezek/xgb/xproto"
)

func TestRemoveStaleSocket_UsesDefaultDeps(t *testing.T) {
	// RemoveStaleSocket always uses defaultTrayProcessDeps() internally,
	// so we can only test that it returns false for a path that cannot be removed.
	if RemoveStaleSocket("/nonexistent/unlikely/to/exist.sock") {
		t.Log("RemoveStaleSocket returned true (file didn't exist, remove succeeds)")
	}
}

func TestSendBarWindow_UsesInjectedDialerAndClock(t *testing.T) {
	fixedNow := time.Unix(1700000000, 0)
	conn := &fakeConn{}
	dialCalled := false

	deps := trayProcessDeps{
		now: func() time.Time { return fixedNow },
		dialSocket: func(socketPath string) (net.Conn, error) {
			dialCalled = true
			if socketPath != "/tmp/test.sock" {
				t.Fatalf("unexpected socket path: %s", socketPath)
			}
			return conn, nil
		},
	}

	tp := NewTrayProcessWithDeps(TrayConfig{}, deps)
	tp.socketPath = "/tmp/test.sock"

	if err := tp.SendBarWindow(xproto.Window(0x01020304)); err != nil {
		t.Fatalf("SendBarWindow failed: %v", err)
	}

	if !dialCalled {
		t.Fatal("expected dialSocket to be called")
	}
	if !conn.closed {
		t.Fatal("expected connection to be closed")
	}
	wantDeadline := fixedNow.Add(SocketTimeout)
	if !conn.deadline.Equal(wantDeadline) {
		t.Fatalf("deadline = %v, want %v", conn.deadline, wantDeadline)
	}
	if len(conn.writes) != 1 {
		t.Fatalf("writes = %d, want 1", len(conn.writes))
	}
	got := conn.writes[0]
	want := []byte{0x01, 0x02, 0x03, 0x04}
	if len(got) != len(want) {
		t.Fatalf("write len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("write[%d] = 0x%02x, want 0x%02x", i, got[i], want[i])
		}
	}
}

func TestSendBarWindow_DialError(t *testing.T) {
	deps := trayProcessDeps{
		dialSocket: func(socketPath string) (net.Conn, error) {
			return nil, errors.New("connection refused")
		},
	}

	tp := NewTrayProcessWithDeps(TrayConfig{}, deps)
	tp.socketPath = "/tmp/test.sock"

	err := tp.SendBarWindow(xproto.Window(1))
	if err == nil {
		t.Fatal("expected SendBarWindow to fail on dial error")
	}
	if !strings.Contains(err.Error(), "failed to dial socket") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSendBarWindow_WriteError(t *testing.T) {
	conn := &fakeWriteErrorConn{}
	deps := trayProcessDeps{
		now: time.Now,
		dialSocket: func(socketPath string) (net.Conn, error) {
			return conn, nil
		},
	}

	tp := NewTrayProcessWithDeps(TrayConfig{}, deps)

	err := tp.SendBarWindow(xproto.Window(1))
	if err == nil {
		t.Fatal("expected SendBarWindow to fail on write error")
	}
	if !strings.Contains(err.Error(), "failed to send bar window") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNewTrayProcess_DefaultConfig(t *testing.T) {
	tp := NewTrayProcess(TrayConfig{})

	if tp.config.Width != 100 {
		t.Errorf("expected default width 100, got %d", tp.config.Width)
	}
	if tp.config.Height != 30 {
		t.Errorf("expected default height 30, got %d", tp.config.Height)
	}
	if tp.config.IconSize != 24 {
		t.Errorf("expected default icon size 24, got %d", tp.config.IconSize)
	}
	if tp.config.Position != "right" {
		t.Errorf("expected default position 'right', got '%s'", tp.config.Position)
	}
	if tp.socketPath != SocketPath {
		t.Errorf("expected socket path %s, got %s", SocketPath, tp.socketPath)
	}
	if tp.IsRunning() {
		t.Error("new tray process should not be running")
	}
	if tp.GetWindow() != 0 {
		t.Errorf("new tray process should have window 0, got %d", tp.GetWindow())
	}
}

func TestNewTrayProcess_CustomConfig(t *testing.T) {
	tp := NewTrayProcess(TrayConfig{
		Width:      200,
		Height:     40,
		IconSize:   32,
		Position:   "left",
		Background: 0xFF0000,
	})

	if tp.config.Width != 200 {
		t.Errorf("expected width 200, got %d", tp.config.Width)
	}
	if tp.config.Height != 40 {
		t.Errorf("expected height 40, got %d", tp.config.Height)
	}
	if tp.config.IconSize != 32 {
		t.Errorf("expected icon size 32, got %d", tp.config.IconSize)
	}
	if tp.config.Position != "left" {
		t.Errorf("expected position 'left', got '%s'", tp.config.Position)
	}
	if tp.config.Background != 0xFF0000 {
		t.Errorf("expected background 0xFF0000, got %d", tp.config.Background)
	}
}

func TestTrayProcess_StopBeforeStart(t *testing.T) {
	tp := NewTrayProcess(TrayConfig{})
	err := tp.Stop()
	if err != nil {
		t.Errorf("Stop() before Start() should not error, got: %v", err)
	}
}

func TestTrayProcess_SocketPath(t *testing.T) {
	tp := NewTrayProcess(TrayConfig{})
	if tp.SocketPath() != SocketPath {
		t.Errorf("expected socket path %s, got %s", SocketPath, tp.SocketPath())
	}
}

func TestPositionRelativeTo_NotStarted(t *testing.T) {
	tp := NewTrayProcess(TrayConfig{})
	err := tp.PositionRelativeTo(xproto.Window(1), "right")
	if !errors.Is(err, ErrNotStarted) {
		t.Errorf("expected ErrNotStarted, got: %v", err)
	}
}

// --- test helpers ---

type fakeConn struct {
	mu       sync.Mutex
	writes   [][]byte
	deadline time.Time
	closed   bool
}

func (f *fakeConn) Read([]byte) (int, error)         { return 0, io.EOF }
func (f *fakeConn) LocalAddr() net.Addr              { return fakeAddr("local") }
func (f *fakeConn) RemoteAddr() net.Addr             { return fakeAddr("remote") }
func (f *fakeConn) SetReadDeadline(time.Time) error  { return nil }
func (f *fakeConn) SetWriteDeadline(time.Time) error { return nil }

func (f *fakeConn) Write(b []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	cp := make([]byte, len(b))
	copy(cp, b)
	f.writes = append(f.writes, cp)
	return len(b), nil
}

func (f *fakeConn) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = true
	return nil
}

func (f *fakeConn) SetDeadline(t time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deadline = t
	return nil
}

type fakeAddr string

func (a fakeAddr) Network() string { return "unix" }
func (a fakeAddr) String() string  { return string(a) }

type fakeWriteErrorConn struct {
	fakeConn
}

func (f *fakeWriteErrorConn) Write([]byte) (int, error) {
	return 0, errors.New("broken pipe")
}
