package traybar

import (
	"errors"
	"io"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

func TestRemoveStaleSocket_RetriesUntilSuccess(t *testing.T) {
	origRemove := removeSocketPathFn
	origSleep := sleepFn
	defer func() {
		removeSocketPathFn = origRemove
		sleepFn = origSleep
	}()

	attempts := 0
	sleeps := 0
	removeSocketPathFn = func(string) error {
		attempts++
		if attempts < 3 {
			return errors.New("busy")
		}
		return nil
	}
	sleepFn = func(time.Duration) {
		sleeps++
	}

	if !RemoveStaleSocket("/tmp/fake.sock") {
		t.Fatal("expected RemoveStaleSocket to eventually succeed")
	}
	if attempts != 3 {
		t.Fatalf("remove attempts = %d, want 3", attempts)
	}
	if sleeps != 2 {
		t.Fatalf("sleep calls = %d, want 2", sleeps)
	}
}

func TestSendBarWindow_UsesInjectedDialerAndClock(t *testing.T) {
	origDial := dialBarSocketFn
	origNow := nowFn
	defer func() {
		dialBarSocketFn = origDial
		nowFn = origNow
	}()

	fixedNow := time.Unix(1700000000, 0)
	nowFn = func() time.Time { return fixedNow }

	conn := &fakeConn{}
	dialBarSocketFn = func(socketPath string) (net.Conn, error) {
		if socketPath != "/tmp/test.sock" {
			t.Fatalf("unexpected socket path: %s", socketPath)
		}
		return conn, nil
	}

	tp := &TrayProcess{socketPath: "/tmp/test.sock"}
	if err := tp.SendBarWindow(xproto.Window(0x01020304)); err != nil {
		t.Fatalf("SendBarWindow failed: %v", err)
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

func TestStart_UsesInjectedX11Connector(t *testing.T) {
	origConn := newX11ConnFn
	defer func() { newX11ConnFn = origConn }()

	newX11ConnFn = func(string) (*xgb.Conn, error) {
		return nil, errors.New("x unavailable")
	}

	tp := NewTrayProcess(TrayConfig{})
	err := tp.Start()
	if err == nil {
		t.Fatal("expected Start to fail when X11 connector fails")
	}
	if !strings.Contains(err.Error(), "failed to connect to X11") {
		t.Fatalf("unexpected error: %v", err)
	}
	if tp.IsRunning() {
		t.Fatal("tray process should not be running after failed start")
	}
}

type fakeConn struct {
	mu       sync.Mutex
	writes   [][]byte
	deadline time.Time
	closed   bool
}

func (f *fakeConn) Read([]byte) (int, error) { return 0, io.EOF }
func (f *fakeConn) LocalAddr() net.Addr      { return fakeAddr("local") }
func (f *fakeConn) RemoteAddr() net.Addr     { return fakeAddr("remote") }
func (f *fakeConn) SetReadDeadline(time.Time) error {
	return nil
}
func (f *fakeConn) SetWriteDeadline(time.Time) error {
	return nil
}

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
