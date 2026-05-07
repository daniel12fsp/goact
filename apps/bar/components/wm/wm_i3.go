package wm

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"toolkit/log"
)

const (
	initialBackoff    = 100 * time.Millisecond
	backoffMultiplier = 2.0
)

const (
	defaultMaxRetries = 10
	defaultMaxBackoff = 10 * time.Second
)

const (
	i3Magic                    = "i3-ipc"
	i3MessageTypeRunCommand    = 0
	i3MessageTypeGetWorkspaces = 1
	i3MessageTypeSubscribe     = 2
)

func isConnectionError(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	return strings.Contains(errStr, "broken pipe") ||
		strings.Contains(errStr, "connection reset") ||
		strings.Contains(errStr, "use of closed") ||
		strings.Contains(errStr, "connection refused") ||
		errors.Is(err, io.EOF)
}

var (
	// ErrNoConnection indicates the i3 adapter is not connected.
	ErrNoConnection = errors.New("not connected to i3")
	// ErrNoSocket indicates no i3 IPC socket was found.
	ErrNoSocket = errors.New("no i3 socket found")

	// filepathGlob is swappable for testing.
	filepathGlob = filepath.Glob
)

type i3Reply struct {
	Type    uint32
	Payload []byte
}

type pendingReply struct {
	replyChan chan *i3Reply
	errChan   chan error
}

// I3AdapterConfig holds optional dependency injections for testing.
type I3AdapterConfig struct {
	SocketFinder func() (string, error)
	Dialer       func(network, address string) (net.Conn, error)
}

// I3Adapter implements the WindowManager interface for i3/Sway via IPC.
type I3Adapter struct {
	socketPath   string
	conn         net.Conn
	reader       *bufio.Reader
	writer       *bufio.Writer
	mu           sync.RWMutex
	closed       bool
	events       chan Event
	eventsClosed bool
	done         chan struct{}
	readerDone   chan struct{}
	pending      map[uint32]*pendingReply
	pendingMu    sync.Mutex
	socketFinder func() (string, error)
	dialer       func(string, string) (net.Conn, error)

	// MaxRetries and MaxBackoff are configurable per-instance for testing.
	MaxRetries int
	MaxBackoff time.Duration
}

// NewI3Adapter creates an adapter with real os/net dependencies.
func NewI3Adapter() (*I3Adapter, error) {
	return newI3Adapter(I3AdapterConfig{})
}

// newI3Adapter is the injectable constructor.
func newI3Adapter(cfg I3AdapterConfig) (*I3Adapter, error) {
	sf := cfg.SocketFinder
	if sf == nil {
		sf = findI3Socket
	}
	d := cfg.Dialer
	if d == nil {
		d = net.Dial
	}

	socketPath, err := sf()
	if err != nil {
		return nil, fmt.Errorf("failed to find i3 socket: %w", err)
	}

	conn, err := d("unix", socketPath)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to i3 socket: %w", err)
	}

	adapter := &I3Adapter{
		socketPath: socketPath,
		conn:       conn,
		reader:     bufio.NewReader(conn),
		writer:     bufio.NewWriter(conn),
		events:     make(chan Event, 10),
		done:       make(chan struct{}),

		pending:      make(map[uint32]*pendingReply),
		socketFinder: sf,
		dialer:       d,
		MaxRetries:   defaultMaxRetries,
		MaxBackoff:   defaultMaxBackoff,
	}

	go adapter.readerLoop()

	return adapter, nil
}

func (i *I3Adapter) reconnect() error {
	i.mu.Lock()
	i.closeConnLocked()
	i.reader = nil
	i.writer = nil
	i.mu.Unlock()

	socketPath, err := i.socketFinder()
	if err != nil {
		return fmt.Errorf("i3 socket not found (i3 not running?): %w", err)
	}

	conn, err := i.dialer("unix", socketPath)
	if err != nil {
		return fmt.Errorf("failed to connect to i3 socket: %w", err)
	}

	i.mu.Lock()
	i.socketPath = socketPath
	i.conn = conn
	i.reader = bufio.NewReader(conn)
	i.writer = bufio.NewWriter(conn)
	i.events = make(chan Event, 10)
	i.eventsClosed = false
	i.mu.Unlock()

	// Write subscribe directly without waiting for a reply to avoid
	// deadlock when reconnect is called from readerLoop (which is the
	// goroutine that would need to read the reply).
	if err := i.writeMessage(i3MessageTypeSubscribe, []byte(`["workspace","window"]`)); err != nil {
		log.Warn("i3: failed to write subscribe after reconnect", "error", err)
	}

	return nil
}

// Name returns the window manager name.
func (i *I3Adapter) Name() string {
	return "i3"
}

// GetWorkspaces returns the current workspace list from i3.
func (i *I3Adapter) GetWorkspaces() ([]Workspace, error) {
	reply, err := i.sendCommand(i3MessageTypeGetWorkspaces, "")
	if err != nil {
		return nil, err
	}

	var workspaces []struct {
		Num     int    `json:"num"`
		Name    string `json:"name"`
		Visible bool   `json:"visible"`
		Focused bool   `json:"focused"`
		Urgent  bool   `json:"urgent"`
		Output  string `json:"output"`
	}

	if err := json.Unmarshal(reply.Payload, &workspaces); err != nil {
		return nil, fmt.Errorf("failed to parse workspaces: %w", err)
	}

	result := make([]Workspace, len(workspaces))
	for idx, ws := range workspaces {
		result[idx] = Workspace{
			ID:      fmt.Sprintf("%d", ws.Num),
			Name:    ws.Name,
			Visible: ws.Visible,
			Focused: ws.Focused,
			Urgent:  ws.Urgent,
			Output:  ws.Output,
		}
	}

	return result, nil
}

// SwitchWorkspace switches to the workspace with the given ID.
func (i *I3Adapter) SwitchWorkspace(id string) error {
	command, err := workspaceSwitchCommand(id)
	if err != nil {
		return err
	}

	_, err = i.sendCommand(i3MessageTypeRunCommand, command)
	return err
}

func workspaceSwitchCommand(target string) (string, error) {
	target = strings.TrimSpace(target)
	if target == "" {
		return "", fmt.Errorf("workspace id is empty")
	}

	if _, err := strconv.Atoi(target); err == nil {
		return fmt.Sprintf("workspace number %s", target), nil
	}

	escaped := strings.ReplaceAll(target, "\\", "\\\\")
	escaped = strings.ReplaceAll(escaped, `"`, `\\"`)
	return fmt.Sprintf("workspace \"%s\"", escaped), nil
}

// Subscribe returns a channel of window manager events.
func (i *I3Adapter) Subscribe() <-chan Event {
	i.mu.Lock()
	conn := i.conn
	events := i.events
	i.mu.Unlock()

	if conn == nil {
		i.closeEvents()
		return events
	}

	_, err := i.sendCommand(i3MessageTypeSubscribe, `["workspace","window"]`)
	if err != nil {
		i.closeEvents()
		return events
	}

	return events
}

func (i *I3Adapter) readerLoop() {
	i.mu.Lock()
	i.readerDone = make(chan struct{})
	i.mu.Unlock()
	defer close(i.readerDone)

	backoff := initialBackoff
	retries := 0

	for {
		select {
		case <-i.done:
			log.Debug("i3: readerLoop done")
			return
		default:
		}

		msg, err := i.readMessage()
		if err != nil {
			var ok bool
			backoff, retries, ok = i.handleReaderError(err, backoff, retries)
			if !ok {
				return
			}
			continue
		}

		if msg.Type>>31 == 1 {
			log.Debug("i3: received event", "type", msg.Type&0x7FFFFFFF)
			i.handleEvent(msg)
		} else {
			log.Debug("i3: received reply", "type", msg.Type)
			i.handleReply(msg)
		}
	}
}

func (i *I3Adapter) handleReaderError(err error, backoff time.Duration, retries int) (time.Duration, int, bool) {
	log.Warn("i3: readerLoop error", "error", err)
	i.pendingMu.Lock()
	for _, pending := range i.pending {
		pending.errChan <- err
	}
	i.pending = make(map[uint32]*pendingReply)
	i.pendingMu.Unlock()
	i.closeEvents()

	if retries >= i.MaxRetries {
		log.Error("i3: max retries exceeded, giving up")
		return 0, 0, false
	}

	log.Info("i3: attempting reconnect", "retry", retries+1, "backoff", backoff)
	time.Sleep(backoff)

	select {
	case <-i.done:
		log.Debug("i3: readerLoop done during backoff")
		return 0, 0, false
	default:
	}

	if err := i.reconnect(); err != nil {
		log.Warn("i3: reconnect failed", "error", err)
		backoff = time.Duration(float64(backoff) * backoffMultiplier)
		if backoff > i.MaxBackoff {
			backoff = i.MaxBackoff
		}
		return backoff, retries + 1, true
	}

	select {
	case <-i.done:
		log.Debug("i3: readerLoop done after reconnect")
		return 0, 0, false
	default:
	}

	return initialBackoff, 0, true
}

func (i *I3Adapter) closeEvents() {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.eventsClosed {
		return
	}
	i.eventsClosed = true
	close(i.events)
}

func (i *I3Adapter) handleEvent(msg *i3Reply) {
	var event struct {
		Change  string `json:"change"`
		Current struct {
			Name string `json:"name"`
			ID   int    `json:"id"`
		} `json:"current"`
	}

	if err := json.Unmarshal(msg.Payload, &event); err != nil {
		return
	}

	var wmEvent Event
	if event.Change == "workspace" || event.Change == "focus" {
		wmEvent = Event{
			Type: EventWorkspaceChange,
			Data: Workspace{
				Name: event.Current.Name,
			},
		}
	}

	select {
	case i.events <- wmEvent:
	default:
	}
}

func (i *I3Adapter) handleReply(msg *i3Reply) {
	i.pendingMu.Lock()
	pending, ok := i.pending[msg.Type]
	delete(i.pending, msg.Type)
	i.pendingMu.Unlock()

	if ok {
		pending.replyChan <- msg
	}
}

func (i *I3Adapter) sendCommand(msgType uint32, payload string) (*i3Reply, error) {
	var lastErr error

	for attempt := 0; attempt <= i.MaxRetries; attempt++ {
		if err := i.ensureConnected(); err != nil {
			lastErr = err
			if strings.Contains(err.Error(), "socket not found") {
				log.Error("i3: window manager not running, giving up", "attempts", attempt+1, "error", err)
				return nil, err
			}
			i.waitRetry("i3: reconnection failed, backing off", attempt, err)
			continue
		}

		reply, retry, err := i.sendCommandOnce(msgType, payload)
		if err == nil {
			return reply, nil
		}

		lastErr = err
		if retry {
			i.waitRetry("i3: connection lost, retrying", attempt, err)
			continue
		}

		return nil, err
	}

	log.Error("i3: reconnection failed after max retries",
		"maxRetries", i.MaxRetries, "lastError", lastErr)
	return nil, fmt.Errorf("i3 connection failed after %d retries: %w", i.MaxRetries, lastErr)
}

// Close closes the IPC connection.
func (i *I3Adapter) Close() error {
	i.mu.Lock()
	if i.closed {
		i.mu.Unlock()
		return nil
	}
	i.closed = true
	done := i.done
	readerDone := i.readerDone

	i.closeConnLocked()
	i.mu.Unlock()

	if done != nil {
		close(done)
	}

	if readerDone != nil {
		<-readerDone
	}

	return nil
}

func (i *I3Adapter) ensureConnected() error {
	i.mu.RLock()
	hasConn := i.conn != nil
	i.mu.RUnlock()
	if hasConn {
		return nil
	}
	return i.reconnect()
}

func (i *I3Adapter) sendCommandOnce(msgType uint32, payload string) (*i3Reply, bool, error) {
	replyChan := make(chan *i3Reply, 1)
	errChan := make(chan error, 1)

	i.pendingMu.Lock()
	i.pending[msgType] = &pendingReply{replyChan: replyChan, errChan: errChan}
	i.pendingMu.Unlock()

	i.mu.Lock()
	err := i.writeMessage(msgType, []byte(payload))
	i.mu.Unlock()
	if err != nil {
		i.pendingMu.Lock()
		delete(i.pending, msgType)
		i.pendingMu.Unlock()

		log.Warn("i3: writeMessage error", "error", err, "isConnectionError", isConnectionError(err))
		if !isConnectionError(err) {
			return nil, false, err
		}
		i.resetConnection()
		return nil, true, err
	}

	select {
	case reply := <-replyChan:
		return reply, false, nil
	case err := <-errChan:
		if !isConnectionError(err) {
			return nil, false, err
		}
		i.resetConnection()
		return nil, true, err
	case <-i.done:
		return nil, false, ErrNoConnection
	}
}

func (i *I3Adapter) waitRetry(message string, attempt int, err error) {
	backoff := i.retryBackoff(attempt)
	log.Warn(message,
		"attempt", attempt+1, "maxRetries", i.MaxRetries,
		"backoff", backoff, "error", err)
	time.Sleep(backoff)
}

func (i *I3Adapter) retryBackoff(attempt int) time.Duration {
	backoff := time.Duration(float64(initialBackoff) * math.Pow(backoffMultiplier, float64(attempt)))
	if backoff > i.MaxBackoff {
		return i.MaxBackoff
	}
	return backoff
}

func (i *I3Adapter) resetConnection() {
	i.mu.Lock()
	i.closeConnLocked()
	i.mu.Unlock()
}

func (i *I3Adapter) closeConnLocked() {
	if i.conn != nil {
		if err := i.conn.Close(); err != nil {
			log.Debug("i3: error closing connection", "error", err)
		}
		i.conn = nil
	}
}

func findI3Socket() (string, error) {
	if socket := os.Getenv("I3SOCK"); socket != "" {
		return socket, nil
	}

	uid := os.Getuid()
	runtimeDir := os.Getenv("XDG_RUNTIME_DIR")
	if runtimeDir == "" {
		runtimeDir = fmt.Sprintf("/run/user/%d", uid)
	}

	patterns := []string{
		filepath.Join(runtimeDir, "i3", "ipc-socket.*"),
	}

	for _, pattern := range patterns {
		matches, err := filepathGlob(pattern)
		if err != nil {
			continue
		}
		if len(matches) > 0 {
			return matches[0], nil
		}
	}

	return "", ErrNoSocket
}

func (i *I3Adapter) writeMessage(msgType uint32, payload []byte) error {
	if i.writer == nil {
		return ErrNoConnection
	}
	if len(payload) > math.MaxUint32 {
		return fmt.Errorf("payload size %d exceeds uint32", len(payload))
	}
	// #nosec G115 -- bounds check above ensures payload length fits in uint32
	size := uint32(len(payload))

	header := make([]byte, 14)
	copy(header[0:6], i3Magic)
	binary.LittleEndian.PutUint32(header[6:10], size)
	binary.LittleEndian.PutUint32(header[10:14], msgType)

	if _, err := i.writer.Write(header); err != nil {
		return err
	}

	if _, err := i.writer.Write(payload); err != nil {
		return err
	}

	return i.writer.Flush()
}

func (i *I3Adapter) readMessage() (*i3Reply, error) {
	i.mu.Lock()
	reader := i.reader
	i.mu.Unlock()

	if reader == nil {
		return nil, ErrNoConnection
	}

	magic := make([]byte, 6)
	if _, err := io.ReadFull(reader, magic); err != nil {
		return nil, err
	}

	if string(magic) != i3Magic {
		return nil, fmt.Errorf("invalid i3 ipc magic string: got %q, expected %q", magic, i3Magic)
	}

	sizeBuf := make([]byte, 4)
	if _, err := io.ReadFull(reader, sizeBuf); err != nil {
		return nil, err
	}
	size := binary.LittleEndian.Uint32(sizeBuf)

	typeBuf := make([]byte, 4)
	if _, err := io.ReadFull(reader, typeBuf); err != nil {
		return nil, err
	}
	msgType := binary.LittleEndian.Uint32(typeBuf)

	payload := make([]byte, size)
	if _, err := io.ReadFull(reader, payload); err != nil {
		return nil, err
	}

	return &i3Reply{
		Type:    msgType,
		Payload: payload,
	}, nil
}
