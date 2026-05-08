package wm

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

// --- Mock net.Conn for i3 IPC testing ---

type mockI3Conn struct {
	mu       sync.Mutex
	readCond *sync.Cond
	readBuf  *bytes.Buffer
	writeBuf *bytes.Buffer
	writeCh  chan struct{}
	closed   bool
	writeErr error // if set, Write returns this error
	closeErr error // if set, Close returns this error

	// autoReply maps message types to reply payloads that are automatically
	// added to readBuf when a matching command is written. This eliminates
	// race conditions between readerLoop consuming pre-populated data and
	// sendCommand registering pending requests.
	autoReply map[uint32][]byte
}

func newMockI3Conn() *mockI3Conn {
	c := &mockI3Conn{
		readBuf:   new(bytes.Buffer),
		writeBuf:  new(bytes.Buffer),
		writeCh:   make(chan struct{}, 1),
		autoReply: make(map[uint32][]byte),
	}
	c.readCond = sync.NewCond(&c.mu)
	return c
}

func (c *mockI3Conn) Read(b []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for !c.closed && c.readBuf.Len() == 0 {
		c.readCond.Wait()
	}
	if c.closed {
		return 0, io.EOF
	}

	return c.readBuf.Read(b)
}

func (c *mockI3Conn) Write(b []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.writeErr != nil {
		return 0, c.writeErr
	}
	if c.closed {
		return 0, errors.New("use of closed network connection")
	}
	n, err := c.writeBuf.Write(b)
	if err == nil {
		select {
		case c.writeCh <- struct{}{}:
		default:
		}
	}
	// Auto-reply: if a matching auto-reply is registered, feed it to readBuf
	// so the readerLoop can process it after sendCommand registers its pending.
	if reply, ok := c.autoReply[msgTypeFromHeader(b)]; ok {
		c.addReplyLocked(msgTypeFromHeader(b), reply)
	}
	return n, err
}

// msgTypeFromHeader extracts the message type from an i3 IPC header.
// Returns 0 if the header is too short or doesn't start with i3Magic.
func msgTypeFromHeader(b []byte) uint32 {
	if len(b) < 14 || string(b[0:6]) != i3Magic {
		return 0
	}
	return binary.LittleEndian.Uint32(b[10:14])
}

func (c *mockI3Conn) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closed = true
	c.readCond.Broadcast()
	if c.closeErr != nil {
		return c.closeErr
	}
	return nil
}

func (c *mockI3Conn) LocalAddr() net.Addr                { return nil }
func (c *mockI3Conn) RemoteAddr() net.Addr               { return nil }
func (c *mockI3Conn) SetDeadline(t time.Time) error      { return nil }
func (c *mockI3Conn) SetReadDeadline(t time.Time) error  { return nil }
func (c *mockI3Conn) SetWriteDeadline(t time.Time) error { return nil }

func (c *mockI3Conn) WrittenBytes() []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]byte(nil), c.writeBuf.Bytes()...)
}

// addReply adds a properly-formatted i3 IPC reply to the read buffer and
// registers it as an auto-reply for future writes of the same message type.
func (c *mockI3Conn) addReply(msgType uint32, payload []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.autoReply[msgType] = payload
	c.addReplyLocked(msgType, payload)
}

// addReplyLocked appends a reply to readBuf without acquiring the lock.
func (c *mockI3Conn) addReplyLocked(msgType uint32, payload []byte) {
	header := make([]byte, 14)
	copy(header[0:6], i3Magic)
	if len(payload) > math.MaxUint32 {
		panic("payload too large for mock")
	}
	// #nosec G115 -- bounds check above
	binary.LittleEndian.PutUint32(header[6:10], uint32(len(payload)))
	binary.LittleEndian.PutUint32(header[10:14], msgType)
	c.readBuf.Write(header)
	c.readBuf.Write(payload)
	c.readCond.Broadcast()
}

// addSubscribeReply adds the reply for a subscribe command.
func (c *mockI3Conn) addSubscribeReply() {
	payload, err := json.Marshal(map[string]bool{"success": true})
	if err != nil {
		panic(err)
	}
	c.addReply(i3MessageTypeSubscribe, payload)
}

// addWorkspacesReply adds workspaces JSON as a reply.
func (c *mockI3Conn) addWorkspacesReply(workspaces []Workspace) {
	type ws struct {
		Num     int    `json:"num"`
		Name    string `json:"name"`
		Visible bool   `json:"visible"`
		Focused bool   `json:"focused"`
		Urgent  bool   `json:"urgent"`
		Output  string `json:"output"`
	}
	list := make([]ws, 0, len(workspaces))
	for _, w := range workspaces {
		num := 0
		_, _ = fmt.Sscanf(w.ID, "%d", &num) // best-effort parse
		list = append(list, ws{
			Num:     num,
			Name:    w.Name,
			Visible: w.Visible,
			Focused: w.Focused,
			Urgent:  w.Urgent,
			Output:  w.Output,
		})
	}
	payload, err := json.Marshal(list)
	if err != nil {
		panic(err)
	}
	c.addReply(i3MessageTypeGetWorkspaces, payload)
}

// addRunCommandReply adds a generic success reply for run command.
func (c *mockI3Conn) addRunCommandReply() {
	payload, err := json.Marshal([]map[string]interface{}{{"success": true}})
	if err != nil {
		panic(err)
	}
	c.addReply(i3MessageTypeRunCommand, payload)
}

// addEvent adds an event message (type with high bit set to indicate event).
func (c *mockI3Conn) addEvent(change string, wsName string) {
	payload, err := json.Marshal(map[string]interface{}{
		"change": change,
		"current": map[string]interface{}{
			"name": wsName,
			"id":   1,
		},
	})
	if err != nil {
		panic(err)
	}
	c.addReply(1<<31|i3MessageTypeSubscribe, payload)
}

// addPartialHeader writes just the i3 magic + size + type to the read buffer,
// with the size field indicating a payload larger than what's written.
func (c *mockI3Conn) addPartialPayload(size uint32, msgType uint32, partialPayload []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	header := make([]byte, 14)
	copy(header[0:6], i3Magic)
	binary.LittleEndian.PutUint32(header[6:10], size)
	binary.LittleEndian.PutUint32(header[10:14], msgType)
	c.readBuf.Write(header)
	c.readBuf.Write(partialPayload)
	c.readCond.Broadcast()
}

// --- Helper to create I3Adapter with mock dependencies ---

func newMockAdapter(conn *mockI3Conn) *I3Adapter {
	var r *bufio.Reader
	var w *bufio.Writer
	if conn != nil {
		r = bufio.NewReader(conn)
		w = bufio.NewWriter(conn)
	}
	adapter := &I3Adapter{
		socketPath: "/fake/socket",
		conn:       conn,
		reader:     r,
		writer:     w,
		events:     make(chan Event, 10),
		done:       make(chan struct{}),

		pending:      make(map[uint32]*pendingReply),
		socketFinder: func() (string, error) { return "/fake/socket", nil },
		dialer:       func(network, addr string) (net.Conn, error) { return conn, nil },
		MaxRetries:   10,
		MaxBackoff:   10 * time.Second,
	}
	return adapter
}

// --- newI3Adapter tests ---

func TestNewI3Adapter_WithMockDeps(t *testing.T) {
	conn := newMockI3Conn()
	adapter, err := newI3Adapter(I3AdapterConfig{
		SocketFinder: func() (string, error) { return "/fake/sock", nil },
		Dialer:       func(network, addr string) (net.Conn, error) { return conn, nil },
	})
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if adapter == nil {
		t.Fatal("expected non-nil adapter")
	}
	_ = adapter.Close()
}

func TestNewI3Adapter_SocketFinderError(t *testing.T) {
	_, err := newI3Adapter(I3AdapterConfig{
		SocketFinder: func() (string, error) { return "", errors.New("no socket") },
	})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestNewI3Adapter_DialError(t *testing.T) {
	_, err := newI3Adapter(I3AdapterConfig{
		SocketFinder: func() (string, error) { return "/sock", nil },
		Dialer:       func(network, addr string) (net.Conn, error) { return nil, errors.New("dial fail") },
	})
	if err == nil {
		t.Fatal("expected error")
	}
}

// --- Name test ---

func TestI3Adapter_Name(t *testing.T) {
	conn := newMockI3Conn()
	adapter := newMockAdapter(conn)
	defer func() { _ = adapter.Close() }()
	if adapter.Name() != "i3" {
		t.Errorf("expected 'i3', got %q", adapter.Name())
	}
}

// --- GetWorkspaces tests ---

func TestI3Adapter_GetWorkspaces(t *testing.T) {
	conn := newMockI3Conn()
	conn.addWorkspacesReply([]Workspace{
		{ID: "1", Name: "main", Visible: true, Focused: true, Output: "DP-1"},
		{ID: "2", Name: "web", Visible: true, Focused: false, Output: "DP-1"},
	})
	adapter := newMockAdapter(conn)
	defer func() { _ = adapter.Close() }()

	go adapter.readerLoop()

	wss, err := adapter.GetWorkspaces()
	if err != nil {
		t.Fatalf("GetWorkspaces() error: %v", err)
	}
	if len(wss) != 2 {
		t.Fatalf("expected 2 workspaces, got %d", len(wss))
	}
	if wss[0].ID != "1" || wss[0].Name != "main" {
		t.Errorf("unexpected workspace: %v", wss[0])
	}
}

func TestI3Adapter_GetWorkspacesError(t *testing.T) {
	conn := newMockI3Conn()
	conn.addReply(i3MessageTypeGetWorkspaces, []byte(`not json`))
	adapter := newMockAdapter(conn)
	defer func() { _ = adapter.Close() }()
	go adapter.readerLoop()

	_, err := adapter.GetWorkspaces()
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestI3Adapter_GetWorkspacesSendCommandError(t *testing.T) {
	// Force sendCommand to fail by using conn=nil and a socketFinder that
	// returns socket-not-found to avoid retry loop.
	adapter := newMockAdapter(nil)
	adapter.conn = nil
	adapter.writer = nil
	adapter.socketFinder = func() (string, error) { return "", ErrNoSocket }

	_, err := adapter.GetWorkspaces()
	if err == nil {
		t.Fatal("expected error from GetWorkspaces when sendCommand fails")
	}
}

// --- SwitchWorkspace test ---

func TestI3Adapter_SwitchWorkspace(t *testing.T) {
	conn := newMockI3Conn()
	adapter := newMockAdapter(conn)
	defer func() { _ = adapter.Close() }()
	go adapter.readerLoop()

	errCh := make(chan error, 1)
	go func() {
		errCh <- adapter.SwitchWorkspace("2")
	}()

	// Wait until the request has been written before delivering the reply.
	select {
	case <-conn.writeCh:
		conn.addRunCommandReply()
	case <-time.After(500 * time.Millisecond):
		t.Fatal("timeout waiting for request write")
	}

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("SwitchWorkspace() error: %v", err)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("timeout")
	}
}

// --- Subscribe tests ---

func TestI3Adapter_Subscribe(t *testing.T) {
	conn := newMockI3Conn()
	conn.addSubscribeReply()
	adapter := newMockAdapter(conn)
	defer func() { _ = adapter.Close() }()
	go adapter.readerLoop()

	ch := adapter.Subscribe()
	if ch == nil {
		t.Fatal("expected non-nil channel")
	}
}

func TestI3Adapter_SubscribeNoConn(t *testing.T) {
	adapter := newMockAdapter(nil)
	adapter.conn = nil
	ch := adapter.Subscribe()
	select {
	case _, ok := <-ch:
		if ok {
			t.Error("expected closed channel")
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("timeout")
	}
}

func TestI3Adapter_SubscribeSendCommandError(t *testing.T) {
	// Force sendCommand to fail by having nil writer.
	adapter := newMockAdapter(nil)
	adapter.conn = nil
	adapter.writer = nil
	adapter.socketFinder = func() (string, error) { return "", ErrNoSocket }

	ch := adapter.Subscribe()
	select {
	case _, ok := <-ch:
		if ok {
			t.Error("expected closed channel on error")
		}
	case <-time.After(200 * time.Millisecond):
		t.Error("timeout waiting for closed channel")
	}
}

// --- writeMessage tests ---

func TestI3Adapter_WriteMessage(t *testing.T) {
	conn := newMockI3Conn()
	adapter := newMockAdapter(conn)
	defer func() { _ = adapter.Close() }()

	err := adapter.writeMessage(42, []byte("hello"))
	if err != nil {
		t.Fatalf("writeMessage error: %v", err)
	}

	written := conn.WrittenBytes()
	if len(written) < 14+5 {
		t.Fatalf("expected at least 19 bytes, got %d: %v", len(written), written)
	}
	if string(written[0:6]) != i3Magic {
		t.Errorf("wrong magic: %q", written[0:6])
	}
	size := binary.LittleEndian.Uint32(written[6:10])
	if size != 5 {
		t.Errorf("size = %d, want 5", size)
	}
	msgType := binary.LittleEndian.Uint32(written[10:14])
	if msgType != 42 {
		t.Errorf("msgType = %d, want 42", msgType)
	}
	if string(written[14:]) != "hello" {
		t.Errorf("payload = %q", written[14:])
	}
}

func TestI3Adapter_WriteMessageNilWriter(t *testing.T) {
	adapter := newMockAdapter(nil)
	adapter.writer = nil

	err := adapter.writeMessage(1, []byte("test"))
	if !errors.Is(err, ErrNoConnection) {
		t.Errorf("expected ErrNoConnection, got %v", err)
	}
}

func TestI3Adapter_WriteMessageHeaderError(t *testing.T) {
	// Force header write to fail by using buffer smaller than header (14 bytes).
	conn := newMockI3Conn()
	conn.writeErr = errors.New("write failed")
	adapter := newMockAdapter(conn)
	defer func() { _ = adapter.Close() }()
	adapter.writer = bufio.NewWriterSize(conn, 10) // buffer=10 < header=14, forces direct write

	err := adapter.writeMessage(1, []byte("test"))
	if err == nil {
		t.Fatal("expected write error on header")
	}
}

func TestI3Adapter_WriteMessagePayloadError(t *testing.T) {
	// Force payload Write to fail: buffer=14 fits header. After header is flushed,
	// the payload (15 bytes > available 14) triggers a direct write which fails.
	conn := newMockI3Conn()
	cw := &countWriter{conn: conn, failOn: 2}
	adapter := newMockAdapter(conn)
	defer func() { _ = adapter.Close() }()
	adapter.writer = bufio.NewWriterSize(cw, 14)

	payload := make([]byte, 15) // > buffer size, forces direct write after header flush
	err := adapter.writeMessage(1, payload)
	if err == nil {
		t.Fatal("expected write error on payload")
	}
}

// --- readMessage tests ---

func TestI3Adapter_ReadMessage(t *testing.T) {
	conn := newMockI3Conn()
	conn.addReply(7, []byte("data"))
	adapter := newMockAdapter(conn)
	defer func() { _ = adapter.Close() }()

	msg, err := adapter.readMessage()
	if err != nil {
		t.Fatalf("readMessage error: %v", err)
	}
	if msg.Type != 7 {
		t.Errorf("Type = %d, want 7", msg.Type)
	}
	if string(msg.Payload) != "data" {
		t.Errorf("Payload = %q, want 'data'", msg.Payload)
	}
}

func TestI3Adapter_ReadMessageNoReader(t *testing.T) {
	adapter := newMockAdapter(nil)
	adapter.reader = nil
	_, err := adapter.readMessage()
	if !errors.Is(err, ErrNoConnection) {
		t.Errorf("expected ErrNoConnection, got %v", err)
	}
}

func TestI3Adapter_ReadMessageBadMagic(t *testing.T) {
	conn := newMockI3Conn()
	conn.mu.Lock()
	conn.readBuf.Write([]byte("badmagicdatahere123"))
	conn.mu.Unlock()
	adapter := newMockAdapter(conn)
	defer func() { _ = adapter.Close() }()

	_, err := adapter.readMessage()
	if err == nil {
		t.Fatal("expected error for bad magic")
	}
}

func TestI3Adapter_ReadMessagePartialSize(t *testing.T) {
	conn := newMockI3Conn()
	conn.mu.Lock()
	conn.readBuf.Write([]byte(i3Magic))
	conn.readCond.Broadcast()
	conn.mu.Unlock()
	_ = conn.Close() // force EOF for the remaining header bytes
	adapter := newMockAdapter(conn)
	defer func() { _ = adapter.Close() }()

	_, err := adapter.readMessage()
	if err == nil {
		t.Fatal("expected error for partial header")
	}
}

func TestI3Adapter_ReadMessagePartialType(t *testing.T) {
	// Write magic (6 bytes) + size=0 (4 bytes), then EOF. ReadFull for type will fail.
	conn := newMockI3Conn()
	conn.mu.Lock()
	conn.readBuf.Write([]byte(i3Magic))
	sz := make([]byte, 4)
	binary.LittleEndian.PutUint32(sz, 0)
	conn.readBuf.Write(sz)
	conn.readCond.Broadcast()
	conn.mu.Unlock()
	_ = conn.Close() // force EOF for the remaining header bytes
	adapter := newMockAdapter(conn)
	defer func() { _ = adapter.Close() }()

	_, err := adapter.readMessage()
	if err == nil {
		t.Fatal("expected error for partial type read")
	}
}

func TestI3Adapter_ReadMessagePartialPayload(t *testing.T) {
	// Write header claiming size=10 but only 5 bytes of payload.
	conn := newMockI3Conn()
	conn.addPartialPayload(10, 1, []byte("short"))
	_ = conn.Close() // force EOF for the remaining payload bytes
	adapter := newMockAdapter(conn)
	defer func() { _ = adapter.Close() }()

	_, err := adapter.readMessage()
	if err == nil {
		t.Fatal("expected error for partial payload")
	}
}

func TestI3Adapter_ReadMessageNullPayload(t *testing.T) {
	conn := newMockI3Conn()
	conn.addReply(5, []byte{})
	adapter := newMockAdapter(conn)
	defer func() { _ = adapter.Close() }()

	msg, err := adapter.readMessage()
	if err != nil {
		t.Fatalf("readMessage error: %v", err)
	}
	if msg.Type != 5 {
		t.Errorf("Type = %d, want 5", msg.Type)
	}
	if len(msg.Payload) != 0 {
		t.Errorf("expected empty payload, got %d bytes", len(msg.Payload))
	}
}

func TestI3Adapter_ReadMessageInvalidMagic(t *testing.T) {
	conn := newMockI3Conn()
	conn.mu.Lock()
	conn.readBuf.Write([]byte("badmagic"))
	conn.mu.Unlock()
	adapter := newMockAdapter(conn)
	defer func() { _ = adapter.Close() }()

	_, err := adapter.readMessage()
	if err == nil {
		t.Fatal("expected error for invalid magic")
	}
	if !strings.Contains(err.Error(), "invalid i3 ipc magic string") {
		t.Errorf("expected invalid magic error, got %v", err)
	}
}

// --- sendCommandOnce tests ---

func TestI3Adapter_SendCommandOnceSuccess(t *testing.T) {
	conn := newMockI3Conn()
	conn.addReply(1, []byte(`ok`))
	adapter := newMockAdapter(conn)
	defer func() { _ = adapter.Close() }()
	go adapter.readerLoop()

	reply, retry, err := adapter.sendCommandOnce(1, "test")
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if retry {
		t.Error("expected retry=false")
	}
	if string(reply.Payload) != "ok" {
		t.Errorf("payload = %q", reply.Payload)
	}
}

func TestI3Adapter_SendCommandOnceDone(t *testing.T) {
	conn := newMockI3Conn()
	adapter := newMockAdapter(conn)
	adapter.done = make(chan struct{})
	close(adapter.done)

	_, retry, err := adapter.sendCommandOnce(1, "test")
	if !errors.Is(err, ErrNoConnection) || retry {
		t.Errorf("expected ErrNoConnection and no retry, got err=%v retry=%v", err, retry)
	}
}

func TestI3Adapter_SendCommandOnceWriteErrorNonConn(t *testing.T) {
	// Force writeMessage to fail with a non-connection error.
	conn := newMockI3Conn()
	conn.writeErr = errors.New("disk full") // not a connection error
	adapter := newMockAdapter(conn)
	defer func() { _ = adapter.Close() }()

	_, retry, err := adapter.sendCommandOnce(1, "test")
	if err == nil {
		t.Fatal("expected error")
	}
	if retry {
		t.Error("non-connection error should not retry")
	}
}

func TestI3Adapter_SendCommandOnceWriteErrorConn(t *testing.T) {
	// Force writeMessage to fail with a connection error.
	conn := newMockI3Conn()
	conn.closed = true // causes "use of closed network connection" which is a connection error
	adapter := newMockAdapter(conn)
	// Need to recreate writer since conn is already closed
	adapter.writer = bufio.NewWriter(conn)

	_, retry, err := adapter.sendCommandOnce(1, "test")
	if err == nil {
		t.Fatal("expected error")
	}
	if !retry {
		t.Error("connection error should trigger retry")
	}
}

// result holds the outcome of a sendCommandOnce call.
type scOnceResult struct {
	reply *i3Reply
	retry bool
	err   error
}

func TestI3Adapter_SendCommandOnceErrorChanNonConn(t *testing.T) {
	// sendCommandOnce succeeds in writing, then a non-connection error is
	// delivered via the pending errChan. We start sendCommandOnce in a
	// goroutine, then inject the error into the pending entry it creates.
	conn := newMockI3Conn()
	adapter := newMockAdapter(conn)

	resultCh := make(chan scOnceResult, 1)
	go func() {
		r, retry, e := adapter.sendCommandOnce(42, "")
		resultCh <- scOnceResult{r, retry, e}
	}()

	// Wait for sendCommandOnce to register its pending entry.
	time.Sleep(50 * time.Millisecond)

	adapter.pendingMu.Lock()
	p, ok := adapter.pending[42]
	adapter.pendingMu.Unlock()
	if !ok {
		t.Fatal("expected pending entry for message type 42")
	}

	// Send a non-connection error on the pending errChan.
	p.errChan <- errors.New("some protocol error")

	result := <-resultCh
	if result.err == nil {
		t.Fatal("expected error")
	}
	if result.retry {
		t.Error("non-connection error should not retry")
	}
}

func TestI3Adapter_SendCommandOnceErrorChanConn(t *testing.T) {
	// sendCommandOnce succeeds in writing, then a connection error is
	// delivered via the pending errChan.
	conn := newMockI3Conn()
	adapter := newMockAdapter(conn)

	resultCh := make(chan scOnceResult, 1)
	go func() {
		r, retry, e := adapter.sendCommandOnce(43, "")
		resultCh <- scOnceResult{r, retry, e}
	}()

	time.Sleep(50 * time.Millisecond)

	adapter.pendingMu.Lock()
	p, ok := adapter.pending[43]
	adapter.pendingMu.Unlock()
	if !ok {
		t.Fatal("expected pending entry for message type 43")
	}

	// Send a connection error on the pending errChan.
	p.errChan <- errors.New("broken pipe")

	result := <-resultCh
	if result.err == nil {
		t.Fatal("expected error")
	}
	if !result.retry {
		t.Error("connection error should trigger retry")
	}
}

// --- sendCommand tests ---

func TestI3Adapter_SendCommandSuccess(t *testing.T) {
	conn := newMockI3Conn()
	conn.addReply(1, []byte(`ok`))
	adapter := newMockAdapter(conn)
	defer func() { _ = adapter.Close() }()
	go adapter.readerLoop()

	reply, err := adapter.sendCommand(1, "cmd")
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if reply == nil {
		t.Fatal("expected non-nil reply")
	}
}

func TestI3Adapter_SendCommandSocketNotFound(t *testing.T) {
	adapter := newMockAdapter(nil)
	adapter.conn = nil
	adapter.socketFinder = func() (string, error) { return "", ErrNoSocket }

	_, err := adapter.sendCommand(1, "test")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestI3Adapter_SendCommandEnsureConnectedError(t *testing.T) {
	// Make ensureConnected fail without "socket not found" in the message.
	// reconnect wraps socketFinder errors with "i3 socket not found", so
	// we make socketFinder succeed but dialer fail instead.
	adapter := newMockAdapter(nil)
	adapter.MaxRetries = 1
	adapter.conn = nil
	adapter.dialer = func(network, addr string) (net.Conn, error) {
		return nil, errors.New("dial refused")
	}

	_, err := adapter.sendCommand(1, "test")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "after") {
		t.Logf("error: %v", err)
	}
}

func TestI3Adapter_SendCommandRetryBranch(t *testing.T) {
	// Test that sendCommand enters the retry branch when sendCommandOnce
	// fails with retry=true (connection error). We use a closed conn so
	// writeMessage returns "use of closed network connection".

	conn := newMockI3Conn()
	conn.closed = true
	adapter := newMockAdapter(conn)
	adapter.MaxRetries = 1
	adapter.writer = bufio.NewWriter(conn)

	// Make ensureConnected fail after connection reset (so retry loop doesn't
	// block forever in second sendCommandOnce). Use dialer failure to avoid
	// "socket not found" quick-fail.
	adapter.dialer = func(network, addr string) (net.Conn, error) {
		return nil, errors.New("dial refused")
	}

	_, err := adapter.sendCommand(1, "test")
	if err == nil {
		t.Fatal("expected error after retries")
	}
}

func TestI3Adapter_SendCommandMaxRetries(t *testing.T) {
	adapter := newMockAdapter(nil)
	adapter.MaxRetries = 1
	adapter.conn = nil
	adapter.writer = nil
	// Always fail ensureConnected with a non-socket-not-found error
	// so it goes through the retry loop instead of returning immediately.
	adapter.socketFinder = func() (string, error) { return "", fmt.Errorf("connect timeout") }

	_, err := adapter.sendCommand(1, "test")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "after") {
		t.Logf("error: %v", err)
	}
}

// --- Close tests ---

func TestI3Adapter_Close(t *testing.T) {
	conn := newMockI3Conn()
	adapter := newMockAdapter(conn)
	go adapter.readerLoop()

	err := adapter.Close()
	if err != nil {
		t.Fatalf("Close() error: %v", err)
	}
	if !conn.closed {
		t.Error("expected conn to be closed")
	}
}

func TestI3Adapter_CloseTwice(t *testing.T) {
	conn := newMockI3Conn()
	adapter := newMockAdapter(conn)
	_ = adapter.Close()
	err := adapter.Close() // second close
	if err != nil {
		t.Fatalf("second Close() should not error: %v", err)
	}
}

// --- ensureConnected tests ---

func TestI3Adapter_EnsureConnectedHasConn(t *testing.T) {
	conn := newMockI3Conn()
	adapter := newMockAdapter(conn)
	defer func() { _ = adapter.Close() }()

	err := adapter.ensureConnected()
	if err != nil {
		t.Fatalf("ensureConnected error: %v", err)
	}
}

func TestI3Adapter_EnsureConnectedNoConn(t *testing.T) {
	adapter := newMockAdapter(nil)
	adapter.conn = nil
	adapter.socketFinder = func() (string, error) { return "", ErrNoSocket }

	err := adapter.ensureConnected()
	if err == nil {
		t.Fatal("expected error from ensureConnected when reconnect fails")
	}
}

// --- handleEvent tests ---

func TestI3Adapter_HandleEvent(t *testing.T) {
	conn := newMockI3Conn()
	adapter := newMockAdapter(conn)

	payload, err := json.Marshal(map[string]interface{}{
		"change": "workspace",
		"current": map[string]interface{}{
			"name": "test-ws",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	msg := &i3Reply{Type: 1 << 31, Payload: payload}
	adapter.handleEvent(msg)

	select {
	case ev := <-adapter.events:
		if ev.Type != EventWorkspaceChange {
			t.Errorf("expected workspace change, got %s", ev.Type)
		}
	default:
		t.Error("expected event in channel")
	}
}

func TestI3Adapter_HandleEventFocusChange(t *testing.T) {
	conn := newMockI3Conn()
	adapter := newMockAdapter(conn)

	payload, err := json.Marshal(map[string]interface{}{
		"change": "focus",
		"current": map[string]interface{}{
			"name": "focused-ws",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	msg := &i3Reply{Type: 1 << 31, Payload: payload}
	adapter.handleEvent(msg)

	select {
	case ev := <-adapter.events:
		if ev.Type != EventWorkspaceChange {
			t.Errorf("expected workspace change, got %s", ev.Type)
		}
	default:
		t.Error("expected event in channel")
	}
}

func TestI3Adapter_HandleEventBadJSON(t *testing.T) {
	conn := newMockI3Conn()
	adapter := newMockAdapter(conn)

	msg := &i3Reply{Type: 1 << 31, Payload: []byte(`bad json`)}
	adapter.handleEvent(msg) // should not panic or send event
}

func TestI3Adapter_HandleEventDefaultPath(t *testing.T) {
	// Test the default case in the select by making channel unbuffered
	// and sending when nobody is reading.
	adapter := newMockAdapter(newMockI3Conn())
	adapter.events = make(chan Event) // unbuffered

	payload, err := json.Marshal(map[string]interface{}{
		"change": "workspace",
		"current": map[string]interface{}{
			"name": "ws1",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	msg := &i3Reply{Type: 1 << 31, Payload: payload}
	// This should hit the default case (nobody reading from unbuffered channel)
	adapter.handleEvent(msg)
}

func TestI3Adapter_HandleEventUnknownChange(t *testing.T) {
	// Event with a change type that is neither "workspace" nor "focus"
	conn := newMockI3Conn()
	adapter := newMockAdapter(conn)

	payload, err := json.Marshal(map[string]interface{}{
		"change": "unknown_type",
		"current": map[string]interface{}{
			"name": "test",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	msg := &i3Reply{Type: 1 << 31, Payload: payload}
	adapter.handleEvent(msg) // should not panic; no event sent except zero Event

	// Unbuffered channel so we can check if zero-value was sent
	adapter.events = make(chan Event)
	// Drain the channel in a goroutine (the zero-value event gets sent)
	go func() {
		<-adapter.events
	}()
	adapter.handleEvent(msg)
}

// --- handleReply tests ---

func TestI3Adapter_HandleReply(t *testing.T) {
	conn := newMockI3Conn()
	adapter := newMockAdapter(conn)

	replyChan := make(chan *i3Reply, 1)
	adapter.pendingMu.Lock()
	adapter.pending[42] = &pendingReply{replyChan: replyChan, errChan: make(chan error, 1)}
	adapter.pendingMu.Unlock()

	msg := &i3Reply{Type: 42, Payload: []byte(`pong`)}
	adapter.handleReply(msg)

	select {
	case r := <-replyChan:
		if string(r.Payload) != "pong" {
			t.Errorf("payload = %q", r.Payload)
		}
	default:
		t.Error("expected reply in channel")
	}
}

func TestI3Adapter_HandleReplyNoPending(t *testing.T) {
	conn := newMockI3Conn()
	adapter := newMockAdapter(conn)

	msg := &i3Reply{Type: 99, Payload: []byte(`orphan`)}
	adapter.handleReply(msg) // should not panic
}

// --- closeEvents tests ---

func TestI3Adapter_CloseEvents(t *testing.T) {
	conn := newMockI3Conn()
	adapter := newMockAdapter(conn)
	adapter.closeEvents()

	// Second call should be a no-op
	adapter.closeEvents()

	// Channel should be closed
	select {
	case _, ok := <-adapter.events:
		if ok {
			t.Error("expected closed channel")
		}
	default:
	}
}

// --- closeConnLocked tests ---

func TestI3Adapter_CloseConnLocked(t *testing.T) {
	conn := newMockI3Conn()
	adapter := newMockAdapter(conn)
	adapter.closeConnLocked()
	if !conn.closed {
		t.Error("expected conn to be closed")
	}
	if adapter.conn != nil {
		t.Error("expected conn to be nil")
	}
}

func TestI3Adapter_CloseConnLockedNilConn(t *testing.T) {
	adapter := newMockAdapter(nil)
	adapter.conn = nil
	adapter.closeConnLocked() // should not panic
}

func TestI3Adapter_CloseConnLockedError(t *testing.T) {
	// Test the path where conn.Close() returns an error.
	conn := newMockI3Conn()
	conn.closeErr = errors.New("close error")
	adapter := newMockAdapter(conn)
	adapter.closeConnLocked()
	if adapter.conn != nil {
		t.Error("expected conn to be nil after closeConnLocked")
	}
	// conn should still be closed (flag set even if Close() errors)
	if !conn.closed {
		t.Error("expected conn.closed to be true")
	}
}

// --- resetConnection tests ---

func TestI3Adapter_ResetConnection(t *testing.T) {
	conn := newMockI3Conn()
	adapter := newMockAdapter(conn)
	adapter.resetConnection()
	if !conn.closed {
		t.Error("expected conn to be closed")
	}
}

// --- waitRetry test ---

func TestI3Adapter_WaitRetry(t *testing.T) {
	adapter := newMockAdapter(newMockI3Conn())
	adapter.waitRetry("test", 0, errors.New("err"))
	// Just ensures it doesn't panic
}

// --- readerLoop tests ---

func TestI3Adapter_ReaderLoopDone(t *testing.T) {
	conn := newMockI3Conn()
	adapter := newMockAdapter(conn)
	close(adapter.done)
	adapter.readerLoop() // should exit immediately
}

func TestI3Adapter_ReaderLoopReadErrorWithPending(t *testing.T) {
	// Test the path where readerLoop encounters a read error AND there are
	// pending requests, so it sends errors to pending channels.
	conn := newMockI3Conn()
	adapter := newMockAdapter(conn)

	// Add a pending entry before the read error
	errChan := make(chan error, 1)
	adapter.pendingMu.Lock()
	adapter.pending[99] = &pendingReply{replyChan: make(chan *i3Reply, 1), errChan: errChan}
	adapter.pendingMu.Unlock()

	// Force readMessage to fail by setting reader to nil
	adapter.reader = nil

	// Make reconnect always fail to trigger maxRetries exit
	adapter.socketFinder = func() (string, error) { return "", errors.New("gone") }

	done := make(chan struct{})
	adapter.done = done
	go adapter.readerLoop()

	// The pending should receive an error
	select {
	case e := <-errChan:
		if e == nil {
			t.Error("expected non-nil error")
		}
	case <-time.After(500 * time.Millisecond):
		t.Error("timeout waiting for pending error")
	}
	close(done)
}

func TestI3Adapter_ReaderLoopMaxRetries(t *testing.T) {
	// Test the path where retries >= maxRetries, causing readerLoop to exit.
	// We reduce MaxRetries for fast test execution.
	conn := newMockI3Conn()
	adapter := newMockAdapter(conn)
	adapter.MaxRetries = 1
	adapter.reader = nil // force read error

	// Make reconnect always fail to trigger retry loop
	adapter.socketFinder = func() (string, error) { return "", errors.New("gone") }

	done := make(chan struct{})
	adapter.done = done

	doneCh := make(chan struct{})
	go func() {
		adapter.readerLoop()
		close(doneCh)
	}()

	// Wait for readerLoop to exit (should exit quickly after 1 retry)
	select {
	case <-doneCh:
		// readerLoop exited
	case <-time.After(500 * time.Millisecond):
		t.Error("timeout waiting for readerLoop to exit after max retries")
	}
	close(done)
}

// --- reconnect tests ---

func TestI3Adapter_ReconnectSuccess(t *testing.T) {
	conn := newMockI3Conn()
	adapter := newMockAdapter(conn)
	defer func() { _ = adapter.Close() }()
	conn2 := newMockI3Conn()
	conn2.addSubscribeReply()
	adapter.dialer = func(network, addr string) (net.Conn, error) { return conn2, nil }
	go adapter.readerLoop()

	err := adapter.reconnect()
	if err != nil {
		t.Fatalf("reconnect error: %v", err)
	}
	if adapter.conn != conn2 {
		t.Error("expected conn to be updated")
	}
	if adapter.events == nil {
		t.Error("expected new events channel")
	}
}

func TestI3Adapter_ReconnectSocketNotFound(t *testing.T) {
	conn := newMockI3Conn()
	adapter := newMockAdapter(conn)
	adapter.socketFinder = func() (string, error) { return "", ErrNoSocket }

	err := adapter.reconnect()
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestI3Adapter_ReconnectDialError(t *testing.T) {
	conn := newMockI3Conn()
	adapter := newMockAdapter(conn)
	adapter.dialer = func(network, addr string) (net.Conn, error) { return nil, errors.New("dial fail") }

	err := adapter.reconnect()
	if err == nil {
		t.Fatal("expected error")
	}
}

// --- Event types from readerLoop ---

func TestI3Adapter_ReaderLoopProcessesEvent(t *testing.T) {
	conn := newMockI3Conn()
	conn.addEvent("workspace", "ws1")
	adapter := newMockAdapter(conn)
	done := make(chan struct{})
	adapter.done = done
	go adapter.readerLoop()

	select {
	case ev := <-adapter.events:
		if ev.Type != EventWorkspaceChange {
			t.Errorf("expected workspace change, got %s", ev.Type)
		}
	case <-time.After(500 * time.Millisecond):
		t.Error("timeout waiting for event")
	}
	close(done)
}

// --- isConnectionError nil test ---

func TestIsConnectionErrorNil(t *testing.T) {
	if isConnectionError(nil) {
		t.Error("expected false for nil")
	}
}

// --- Existing/structural tests ---

func TestWMEventStruct(t *testing.T) {
	event := Event{Type: EventWorkspaceChange, Data: Workspace{ID: "1", Name: "main"}}
	if event.Type != EventWorkspaceChange {
		t.Errorf("expected workspace change type")
	}
}

func TestWorkspaceStruct(t *testing.T) {
	ws := Workspace{ID: "1", Name: "main", Visible: true, Focused: true, Urgent: false}
	if ws.ID != "1" || ws.Name != "main" || !ws.Visible || ws.Urgent || !ws.Focused {
		t.Error("unexpected workspace values")
	}
}

func TestWindowManagerInterface(t *testing.T) {
	var _ WindowManager = (*GenericAdapter)(nil)
}

func TestWMEventTypes(t *testing.T) {
	for _, tt := range []struct {
		name string
		typ  EventType
	}{
		{"workspace_change", EventWorkspaceChange},
		{"window_focus", EventWindowFocus},
		{"window_move", EventWindowMove},
		{"mode_change", EventModeChange},
	} {
		if tt.typ == "" {
			t.Error("expected non-empty")
		}
	}
}

func TestIsConnectionError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"broken pipe", &testError{"broken pipe"}, true},
		{"connection reset", &testError{"connection reset by peer"}, true},
		{"use of closed", &testError{"use of closed network connection"}, true},
		{"connection refused", &testError{"connection refused"}, true},
		{"eof", io.EOF, true},
		{"other error", &testError{"some error"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if isConnectionError(tt.err) != tt.want {
				t.Errorf("isConnectionError() = %v, want %v", isConnectionError(tt.err), tt.want)
			}
		})
	}
}

type testError struct{ msg string }

func (e *testError) Error() string { return e.msg }

func TestWorkspaceSwitchCommand(t *testing.T) {
	tests := []struct {
		name   string
		target string
		want   string
		wantOk bool
	}{
		{"empty", "", "", false},
		{"number", "1", "workspace number 1", true},
		{"name", "main", "workspace \"main\"", true},
		{"name_with_quotes", "test\"quote", "workspace \"test\\\\\"quote\"", true},
		{"name_with_backslash", "test\\path", "workspace \"test\\\\path\"", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd, err := workspaceSwitchCommand(tt.target)
			if (err == nil) != tt.wantOk {
				t.Errorf("error = %v, wantOk %v", err, tt.wantOk)
				return
			}
			if cmd != tt.want {
				t.Errorf("got %v, want %v", cmd, tt.want)
			}
		})
	}
}

func TestRetryBackoff(t *testing.T) {
	tests := []struct {
		attempt int
		wantMin time.Duration
	}{
		{0, 100 * time.Millisecond},
		{1, 200 * time.Millisecond},
		{2, 400 * time.Millisecond},
		{10, 10 * time.Second},
	}
	adapter := newMockAdapter(nil)
	adapter.MaxBackoff = 10 * time.Second
	for _, tt := range tests {
		got := adapter.retryBackoff(tt.attempt)
		if got < tt.wantMin {
			t.Errorf("retryBackoff(%d) = %v, want >= %v", tt.attempt, got, tt.wantMin)
		}
	}
}

func TestGenericAdapter(t *testing.T) {
	a := NewGenericAdapter()
	if a.Name() != "generic" {
		t.Errorf("Name = %q", a.Name())
	}
	wss, err := a.GetWorkspaces()
	if err != nil || len(wss) != 0 {
		t.Error("GetWorkspaces should return empty")
	}
	if !errors.Is(a.SwitchWorkspace("1"), ErrNotSupported) {
		t.Error("SwitchWorkspace should return ErrNotSupported")
	}
	if a.Close() != nil {
		t.Error("Close should return nil")
	}
}

func TestGenericAdapterSubscribe(t *testing.T) {
	a := NewGenericAdapter()
	ch := a.Subscribe()
	select {
	case _, ok := <-ch:
		if ok {
			t.Error("expected closed")
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("timeout")
	}
}

func TestNewWindowManager(t *testing.T) {
	_, err := NewWindowManager(WMTypeGeneric)
	if err != nil {
		t.Errorf("generic error: %v", err)
	}
	_, err = NewWindowManager("unknown")
	if err == nil {
		t.Error("expected error")
	}
}

func TestWMTypeConstants(t *testing.T) {
	if WMTypeAuto != "auto" || WMTypeI3 != "i3" || WMTypeGeneric != "generic" {
		t.Error("unexpected Type constants")
	}
}

// --- DetectWindowManager tests ---

func TestDetectWindowManagerWithI3SockSuccess(t *testing.T) {
	// Swap the i3 adapter constructor so NewI3Adapter succeeds
	origFn := newI3AdapterFn
	defer func() { newI3AdapterFn = origFn }()

	conn := newMockI3Conn()
	newI3AdapterFn = func() (*I3Adapter, error) {
		return newMockAdapter(conn), nil
	}

	if err := os.Setenv("I3SOCK", "/fake/socket"); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Unsetenv("I3SOCK") }()

	wm := DetectWindowManager()
	if wm == nil {
		t.Fatal("expected non-nil window manager")
	}
	_ = wm.Close()
}

func TestDetectWindowManagerWithI3SockEnvVar(t *testing.T) {
	if err := os.Setenv("I3SOCK", "/fake/i3socket"); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Unsetenv("I3SOCK") }()

	wm := DetectWindowManager()
	if wm == nil {
		t.Error("expected non-nil window manager")
	}
	_ = wm.Name()
}

func TestDetectWindowManagerEmptyI3Sock(t *testing.T) {
	if err := os.Setenv("I3SOCK", ""); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Unsetenv("I3SOCK") }()

	wm := DetectWindowManager()
	if wm == nil {
		t.Error("expected non-nil window manager")
	}
}

func TestDetectWindowManagerGlobMatch(t *testing.T) {
	wm := DetectWindowManager()
	if wm == nil {
		t.Error("expected non-nil window manager")
	}
}

func TestDetectWindowManagerGlobSuccess(t *testing.T) {
	// Swap the i3 adapter constructor so the glob match path returns i3 adapter
	origFn := newI3AdapterFn
	defer func() { newI3AdapterFn = origFn }()

	conn := newMockI3Conn()
	newI3AdapterFn = func() (*I3Adapter, error) {
		return newMockAdapter(conn), nil
	}

	// Override filepathGlob to return matches
	origGlob := filepathGlob
	defer func() { filepathGlob = origGlob }()
	filepathGlob = func(pattern string) ([]string, error) {
		return []string{"/fake/i3-socket.sock"}, nil
	}

	wm := DetectWindowManager()
	if wm == nil {
		t.Fatal("expected non-nil window manager from glob match")
	}
	_ = wm.Close()
}

func TestNewWindowManagerAuto(t *testing.T) {
	wm, err := NewWindowManager(WMTypeAuto)
	if err != nil {
		t.Fatalf("NewWindowManager(auto) error: %v", err)
	}
	if wm == nil {
		t.Error("expected non-nil window manager")
	}
}

func TestNewWindowManagerI3(t *testing.T) {
	// Swap to avoid real i3 connection
	origFn := newI3AdapterFn
	defer func() { newI3AdapterFn = origFn }()
	conn := newMockI3Conn()
	newI3AdapterFn = func() (*I3Adapter, error) {
		return newMockAdapter(conn), nil
	}

	wm, err := NewWindowManager(WMTypeI3)
	if err != nil {
		t.Fatalf("NewWindowManager(i3) error: %v", err)
	}
	if wm != nil {
		_ = wm.Close()
	}
}

// --- findI3Socket tests ---

func TestFindI3SocketWithEnvVar(t *testing.T) {
	if err := os.Setenv("I3SOCK", "/test/socket"); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Unsetenv("I3SOCK") }()

	socketPath, err := findI3Socket()
	if err != nil {
		t.Fatalf("findI3Socket error: %v", err)
	}
	if socketPath != "/test/socket" {
		t.Errorf("expected /test/socket, got %q", socketPath)
	}
}

func TestFindI3SocketWithXDGAndGlob(t *testing.T) {
	if err := os.Setenv("XDG_RUNTIME_DIR", "/tmp/test-runtime"); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Unsetenv("XDG_RUNTIME_DIR") }()

	_, err := findI3Socket()
	_ = err
}

func TestFindI3SocketGlobError(t *testing.T) {
	// Override filepathGlob to return an error
	origGlob := filepathGlob
	defer func() { filepathGlob = origGlob }()
	filepathGlob = func(pattern string) ([]string, error) {
		return nil, errors.New("glob error")
	}

	socketPath, err := findI3Socket()
	if err == nil {
		t.Fatal("expected error")
	}
	if socketPath != "" {
		t.Errorf("expected empty socketPath, got %q", socketPath)
	}
}

func TestNewI3AdapterWithRealDeps(t *testing.T) {
	_, err := NewI3Adapter()
	if err != nil {
		t.Logf("expected: i3 not running (%v)", err)
	} else {
		t.Log("unexpected: i3 adapter created successfully")
	}
}

func TestI3Adapter_SwitchWorkspaceInvalid(t *testing.T) {
	adapter := newMockAdapter(newMockI3Conn())
	err := adapter.SwitchWorkspace("")
	if err == nil {
		t.Error("expected error for empty workspace id")
	}
}

// --- Remaining uncovered paths ---

func TestI3Adapter_ReconnectSubscribeWriteError(t *testing.T) {
	// reconnect succeeds but the subscribe writeMessage fails.
	conn := newMockI3Conn()
	adapter := newMockAdapter(conn)
	defer func() { _ = adapter.Close() }()

	// Return a conn that fails on write (after reconnect sets it up)
	conn2 := newMockI3Conn()
	conn2.writeErr = errors.New("write failed")
	adapter.dialer = func(network, addr string) (net.Conn, error) { return conn2, nil }

	err := adapter.reconnect()
	if err != nil {
		t.Fatalf("reconnect should succeed even if subscribe write fails: %v", err)
	}
}

func TestI3Adapter_SubscribeSendCommandFail(t *testing.T) {
	// Subscribe with conn != nil but sendCommand fails (not nil-conn early return).
	conn := newMockI3Conn()
	adapter := newMockAdapter(conn)
	defer func() { _ = adapter.Close() }()
	// Make sendCommand fail by making writer nil so writeMessage fails.
	// But ensureConnected needs conn set, so we set conn but nil writer.
	adapter.writer = nil

	ch := adapter.Subscribe()
	select {
	case _, ok := <-ch:
		if ok {
			t.Error("expected closed channel on error")
		}
	case <-time.After(200 * time.Millisecond):
		t.Error("timeout")
	}
}

func TestI3Adapter_ReaderLoopReconnectSuccess(t *testing.T) {
	// readerLoop encounters read error, reconnect succeeds, then continues
	// and processes events from the new connection.
	conn := newMockI3Conn()
	adapter := newMockAdapter(conn)

	// New conn that reconnect will switch to, with an event pre-loaded
	conn2 := newMockI3Conn()
	conn2.addSubscribeReply() // reply for the subscribe reconnect sends
	conn2.addEvent("workspace", "recovered-ws")
	adapter.dialer = func(network, addr string) (net.Conn, error) { return conn2, nil }

	done := make(chan struct{})
	adapter.done = done

	// Close the initial conn so readerLoop gets EOF on first read
	conn.Close()

	go adapter.readerLoop()

	// Poll for events from the adapter. After reconnect, adapter.events is
	// replaced with a new channel. We poll with re-reads of the pointer.
	var ev Event
pollLoop:
	for i := 0; i < 50; i++ {
		adapter.mu.RLock()
		ch := adapter.events
		adapter.mu.RUnlock()
		select {
		case e, ok := <-ch:
			if ok && e.Type != "" {
				ev = e
				break pollLoop
			}
		default:
		}
		time.Sleep(10 * time.Millisecond)
	}
	close(done)

	if ev.Type != EventWorkspaceChange {
		t.Errorf("expected workspace change, got %q", ev.Type)
	}
}

func TestI3Adapter_SendCommandNonRetryError(t *testing.T) {
	// sendCommandOnce returns retry=false (non-connection error),
	// so sendCommand returns nil, err directly without retrying.
	conn := newMockI3Conn()
	conn.writeErr = errors.New("disk full")
	adapter := newMockAdapter(conn)

	_, err := adapter.sendCommand(1, "test")
	if err == nil {
		t.Fatal("expected error")
	}
}

// countWriter wraps mockI3Conn and fails on the N-th Write call.
type countWriter struct {
	conn       *mockI3Conn
	failOn     int
	writeCount int
}

func (w *countWriter) Write(b []byte) (int, error) {
	w.writeCount++
	if w.writeCount == w.failOn {
		return 0, errors.New("targeted write failure")
	}
	return w.conn.Write(b)
}

func TestI3Adapter_WriteMessagePayloadWriteError(t *testing.T) {
	// Make the second direct Write (payload) fail. Use buffer=14 so:
	// Write(header, 14) → direct write (fits buffer exactly, count=1, ok)
	// Write(payload, 14) → direct write (count=2, failOn=2 → fails)
	conn := newMockI3Conn()
	cw := &countWriter{conn: conn, failOn: 2}
	adapter := newMockAdapter(conn)
	adapter.writer = bufio.NewWriterSize(cw, 14)

	payload := make([]byte, 14) // same size as header
	err := adapter.writeMessage(1, payload)
	if err == nil {
		t.Fatal("expected write error on payload")
	}
}

func TestI3Adapter_WriteMessageFlushError(t *testing.T) {
	// Test Flush error: both header and payload are buffered, Flush fails.
	// Use countWriter that fails on first actual Write (the Flush).
	conn := newMockI3Conn()
	cw := &countWriter{conn: conn, failOn: 1}
	adapter := newMockAdapter(conn)
	adapter.writer = bufio.NewWriter(cw) // default 4096 buffer, everything buffered

	err := adapter.writeMessage(1, []byte("small"))
	if err == nil {
		t.Fatal("expected flush error")
	}
}

func TestI3Adapter_ReaderLoopBackoffCap(t *testing.T) {
	// Test that backoff is capped at MaxBackoff when reconnect keeps failing.

	conn := newMockI3Conn()
	adapter := newMockAdapter(conn)
	adapter.reader = nil // force read error
	adapter.socketFinder = func() (string, error) { return "", errors.New("gone") }
	adapter.MaxRetries = 3
	adapter.MaxBackoff = 150 * time.Millisecond

	done := make(chan struct{})
	adapter.done = done

	doneCh := make(chan struct{})
	go func() {
		adapter.readerLoop()
		close(doneCh)
	}()

	select {
	case <-doneCh:
	case <-time.After(2 * time.Second):
		t.Error("timeout")
	}
	close(done)
}

func TestI3Adapter_ReaderLoopDoneAfterReconnect(t *testing.T) {
	// Test that readerLoop exits when done is signaled after a successful
	// reconnect (case <-i.done: after reconnect).
	conn := newMockI3Conn()
	adapter := newMockAdapter(conn)

	// Reconnect returns a new conn with data so readerLoop can continue
	conn2 := newMockI3Conn()
	conn2.addSubscribeReply()
	adapter.dialer = func(network, addr string) (net.Conn, error) { return conn2, nil }

	done := make(chan struct{})
	adapter.done = done

	// Close initial conn to trigger read error → reconnect cycle
	_ = conn.Close()

	go adapter.readerLoop()

	// Wait for reconnect to happen, then signal done
	time.Sleep(200 * time.Millisecond)
	close(done)

	// readerLoop should exit (either via done-during-backoff or done-after-reconnect)
	time.Sleep(50 * time.Millisecond)
}
