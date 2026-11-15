package wm

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"
)

func swayWMServer(t *testing.T, sessions ...func(net.Conn)) string {
	t.Helper()
	socket := filepath.Join(t.TempDir(), "sway.sock")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for _, session := range sessions {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
			session(conn)
			_ = conn.Close()
		}
	}()
	t.Cleanup(func() { _ = listener.Close(); <-done })
	return socket
}

func wmReadRequest(t *testing.T, conn net.Conn, kind uint32, payload string) bool {
	t.Helper()
	header := make([]byte, 14)
	if _, err := io.ReadFull(conn, header); err != nil {
		t.Error(err)
		return false
	}
	size := binary.LittleEndian.Uint32(header[6:10])
	if size > 1<<20 {
		t.Error("oversized request")
		return false
	}
	body := make([]byte, size)
	if _, err := io.ReadFull(conn, body); err != nil {
		t.Error(err)
		return false
	}
	if string(header[:6]) != i3Magic || binary.LittleEndian.Uint32(header[10:]) != kind || string(body) != payload {
		t.Errorf("request type=%d payload=%q, want %d %q", binary.LittleEndian.Uint32(header[10:]), body, kind, payload)
		return false
	}
	return true
}

func wmWriteReply(t *testing.T, conn net.Conn, kind uint32, payload string) {
	t.Helper()
	header := make([]byte, 14)
	copy(header, i3Magic)
	binary.LittleEndian.PutUint32(header[6:10], uint32(len(payload)))
	binary.LittleEndian.PutUint32(header[10:], kind)
	if _, err := conn.Write(append(header, payload...)); err != nil {
		t.Error(err)
	}
}

func TestSwayNamedWorkspaces(t *testing.T) {
	socket := swayWMServer(t, func(conn net.Conn) {
		if !wmReadRequest(t, conn, 1, "") {
			return
		}
		wmWriteReply(t, conn, 1, `[{"num":-1,"name":"chat","output":"DP-1"},{"num":-1,"name":"web"},{"num":2,"name":"2:code"}]`)
		if !wmReadRequest(t, conn, 0, `workspace "chat"`) {
			return
		}
		wmWriteReply(t, conn, 0, `[{"success":true}]`)
		if !wmReadRequest(t, conn, 0, `workspace "web"`) {
			return
		}
		wmWriteReply(t, conn, 0, `[{"success":false,"error":"denied"}]`)
		_, _ = conn.Read(make([]byte, 1))
	})
	t.Setenv("SWAYSOCK", socket)
	t.Setenv("I3SOCK", "/must/not/use/i3")
	adapter, err := NewI3Adapter()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = adapter.Close() }()
	workspaces, err := adapter.GetWorkspaces()
	if err != nil {
		t.Fatal(err)
	}
	want := []Workspace{{ID: "chat", Name: "chat", Output: "DP-1"}, {ID: "web", Name: "web"}, {ID: "2", Name: "2:code"}}
	if !reflect.DeepEqual(workspaces, want) {
		t.Fatalf("workspaces = %+v, want %+v", workspaces, want)
	}

	if err := adapter.SwitchWorkspace(workspaces[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := adapter.SwitchWorkspace(workspaces[1].ID); err == nil {
		t.Fatal("expected rejected command")
	}
}

func TestSwayStableSubscriptionReconnect(t *testing.T) {
	release := make(chan struct{})
	socket := swayWMServer(t,
		func(conn net.Conn) {
			if !wmReadRequest(t, conn, 2, `["workspace","window"]`) {
				return
			}
			wmWriteReply(t, conn, 2, `{"success":true}`)
			<-release
		},
		func(conn net.Conn) {
			if !wmReadRequest(t, conn, 2, `["workspace","window"]`) {
				return
			}
			wmWriteReply(t, conn, 2, `{"success":true}`)
			wmWriteReply(t, conn, 1<<31, `{"change":"init","current":{"name":"chat","num":-1}}`)
			wmWriteReply(t, conn, 1<<31|3, `{"change":"focus"}`)
			_, _ = conn.Read(make([]byte, 1))
		},
	)
	t.Setenv("SWAYSOCK", socket)
	adapter, err := NewI3Adapter()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = adapter.Close() }()
	events := adapter.Subscribe()
	close(release)
	event := receiveSwayEvent(t, events, EventWorkspaceChange)
	workspace, ok := event.Data.(Workspace)
	if !ok || workspace.ID != "chat" {
		t.Fatalf("workspace = %+v", event.Data)
	}
	receiveSwayEvent(t, events, EventWindowFocus)
}

func TestSwayConcurrentCommands(t *testing.T) {
	socket := swayWMServer(t, func(conn net.Conn) {
		for range 8 {
			if !wmReadRequest(t, conn, 1, "") {
				return
			}
			wmWriteReply(t, conn, 1, `[]`)
		}
		_, _ = conn.Read(make([]byte, 1))
	})
	adapter, err := newI3Adapter(I3AdapterConfig{SocketFinder: func() (string, error) { return socket, nil }})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = adapter.Close() }()
	var group sync.WaitGroup
	for range 8 {
		group.Add(1)
		go func() {
			defer group.Done()
			if _, err := adapter.GetWorkspaces(); err != nil {
				t.Error(err)
			}
		}()
	}
	group.Wait()
}

func TestSwayReplyValidation(t *testing.T) {
	for _, payload := range []string{`[]`, `null`, `{}`, `[{}]`, `[{"success":false}]`, `[{"success":true},{"success":false}]`, `invalid`} {
		if err := validateSuccess([]byte(payload), true); err == nil {
			t.Errorf("accepted command reply %s", payload)
		}
	}
	for _, payload := range []string{`null`, `{}`, `{"success":false}`, `[]`, `invalid`} {
		if err := validateSuccess([]byte(payload), false); err == nil {
			t.Errorf("accepted subscribe reply %s", payload)
		}
	}
	if err := validateSuccess([]byte(`{"success":true}`), false); err != nil {
		t.Fatal(err)
	}
}

func TestSwayDiscovery(t *testing.T) {
	t.Setenv("SWAYSOCK", "/explicit/sway")
	t.Setenv("I3SOCK", "/explicit/i3")
	socket, err := findI3Socket()
	if err != nil || socket != "/explicit/sway" {
		t.Fatalf("socket=%s err=%v", socket, err)
	}
	t.Setenv("SWAYSOCK", "")
	t.Setenv("I3SOCK", "")
	directory := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", directory)
	listener, err := net.Listen("unix", filepath.Join(directory, fmt.Sprintf("sway-ipc.%d.123.sock", os.Getuid())))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	if _, err := findI3Socket(); err != nil {
		t.Fatal(err)
	}
}

func TestSwayConnectionLifecycle(t *testing.T) {
	adapter := newMockAdapter(nil)
	adapter.conn = nil
	if err := adapter.Close(); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(adapter.ensureConnected(), ErrNoConnection) {
		t.Fatal("closed adapter reconnected")
	}
	if !errors.Is(adapter.reconnect(), ErrNoConnection) {
		t.Fatal("closed adapter dialed")
	}
	if err := adapter.SwitchWorkspace("1"); err == nil {
		t.Fatal("command on closed adapter succeeded")
	}
	adapter = newMockAdapter(nil)
	adapter.conn = nil
	adapter.readerDone = make(chan struct{})
	if !errors.Is(adapter.ensureConnected(), ErrNoConnection) {
		t.Fatal("caller must not compete with reader reconnect")
	}
	adapter.readerDone = nil
	connection := newMockI3Conn()
	adapter.dialer = func(string, string) (net.Conn, error) {
		_ = adapter.Close()
		return connection, nil
	}
	if !errors.Is(adapter.reconnect(), ErrNoConnection) {
		t.Fatal("installed connection after close")
	}
	if !connection.closed {
		t.Fatal("late connection leaked")
	}
}

func TestSwayEventRoutingAndClosedChannel(t *testing.T) {
	adapter := newMockAdapter(newMockI3Conn())
	adapter.handleEvent(&i3Reply{Type: 1<<31 | 3, Payload: []byte(`{"change":"move"}`)})
	if event := <-adapter.events; event.Type != EventWindowMove {
		t.Fatalf("event = %+v", event)
	}
	for _, message := range []*i3Reply{
		{Type: 1<<31 | 3, Payload: []byte(`{"change":"title"}`)},
		{Type: 1<<31 | 2, Payload: []byte(`{"change":"focus"}`)},
	} {
		adapter.handleEvent(message)
	}
	if len(adapter.events) != 0 {
		t.Fatal("unexpected event")
	}
	adapter.closeEvents()
	adapter.handleEvent(&i3Reply{Type: 1 << 31, Payload: []byte(`{"change":"focus"}`)})
	_ = adapter.Close()
}

func TestSwayRejectedResubscription(t *testing.T) {
	adapter := newMockAdapter(newMockI3Conn())
	adapter.resubscribeReply = true
	adapter.handleReply(&i3Reply{Type: 2, Payload: []byte(`{"success":false,"error":"rejected"}`)})
	if adapter.conn != nil || adapter.resubscribeReply {
		t.Fatal("rejected resubscription left connection active")
	}
	_ = adapter.Close()
}

func TestSwayMalformedFrames(t *testing.T) {
	for _, size := range []int{6, 10, 14, 15} {
		header := make([]byte, size)
		copy(header, i3Magic)
		if size >= 10 {
			binary.LittleEndian.PutUint32(header[6:10], 10)
		}
		adapter := newMockAdapter(nil)
		adapter.reader = bufio.NewReader(bytes.NewReader(header))
		if _, err := adapter.readMessage(); err == nil {
			t.Fatal("accepted truncated frame")
		}
	}
	header := make([]byte, 14)
	copy(header, i3Magic)
	binary.LittleEndian.PutUint32(header[6:10], 16<<20+1)
	adapter := newMockAdapter(nil)
	adapter.reader = bufio.NewReader(bytes.NewReader(header))
	if _, err := adapter.readMessage(); err == nil {
		t.Fatal("accepted oversized frame")
	}
}

func TestSwayWorkspaceQuoting(t *testing.T) {
	for _, target := range []string{"x\ncommand", "x\rcommand", "x\x00command"} {
		if _, err := workspaceSwitchCommand(target); err == nil {
			t.Fatalf("accepted control character in %q", target)
		}
	}
	command, err := workspaceSwitchCommand(" chat; web ")
	if err != nil || command != `workspace " chat; web "` {
		t.Fatalf("command = %q, err = %v", command, err)
	}
}

func receiveSwayEvent(t *testing.T, events <-chan Event, expected EventType) Event {
	t.Helper()
	select {
	case event, ok := <-events:
		if !ok || event.Type != expected {
			t.Fatalf("event = %+v, open = %v", event, ok)
		}
		return event
	case <-time.After(2 * time.Second):
		t.Fatal("no event after reconnect on original subscription")
	}
	return Event{}
}

func TestSwayUnexpectedReplyType(t *testing.T) {
	adapter := newMockAdapter(newMockI3Conn())
	defer func() { _ = adapter.Close() }()
	waiting := &pendingReply{replyChan: make(chan *i3Reply, 1), errChan: make(chan error, 1)}
	adapter.pending[1] = waiting
	adapter.handleReply(&i3Reply{Type: 9, Payload: []byte(`[]`)})
	select {
	case err := <-waiting.errChan:
		if err == nil {
			t.Fatal("expected mismatched reply error")
		}
	default:
		t.Fatal("mismatched reply left request blocked")
	}
	if len(adapter.pending) != 0 {
		t.Fatal("request remained pending")
	}
}
