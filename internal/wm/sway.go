//go:build !nowayland

package wm

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
)

const (
	swayMagic                    = "i3-ipc"
	swayMessageTypeRunCommand    = 0
	swayMessageTypeGetWorkspaces = 1
	swayMessageTypeSubscribe     = 2
)

var (
	ErrSwayNoConnection = errors.New("not connected to sway")
	ErrSwayNoSocket     = errors.New("no sway socket found")
)

type swayReply struct {
	Type    uint32
	Payload []byte
}

type swayPendingReply struct {
	replyChan chan *swayReply
	errChan   chan error
}

type SwayAdapter struct {
	socketPath string
	conn       net.Conn
	reader     *bufio.Reader
	writer     *bufio.Writer
	mu         sync.Mutex
	events     chan WMEvent
	done       chan struct{}
	readerDone chan struct{}
	pending    map[uint32]*swayPendingReply
	pendingMu  sync.Mutex
}

func NewSwayAdapter() (*SwayAdapter, error) {
	socketPath, err := findSwaySocket()
	if err != nil {
		return nil, fmt.Errorf("failed to find sway socket: %w", err)
	}

	conn, err := net.Dial("unix", socketPath)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to sway socket: %w", err)
	}

	adapter := &SwayAdapter{
		socketPath: socketPath,
		conn:       conn,
		reader:     bufio.NewReader(conn),
		writer:     bufio.NewWriter(conn),
		events:     make(chan WMEvent, 10),
		done:       make(chan struct{}),
		readerDone: make(chan struct{}),
		pending:    make(map[uint32]*swayPendingReply),
	}

	go adapter.readerLoop()

	return adapter, nil
}

func (s *SwayAdapter) Name() string {
	return "sway"
}

func (s *SwayAdapter) GetWorkspaces() ([]Workspace, error) {
	reply, err := s.sendCommand(swayMessageTypeGetWorkspaces, "")
	if err != nil {
		return nil, err
	}

	var workspaces []struct {
		Num     int    `json:"num"`
		Name    string `json:"name"`
		Visible bool   `json:"visible"`
		Focused bool   `json:"focused"`
		Urgent  bool   `json:"urgent"`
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
			Urgent:  ws.Urgent,
		}
	}

	return result, nil
}

func (s *SwayAdapter) SwitchWorkspace(id string) error {
	_, err := s.sendCommand(swayMessageTypeRunCommand, fmt.Sprintf("workspace number %s", id))
	return err
}

func (s *SwayAdapter) Subscribe() <-chan WMEvent {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.conn == nil {
		close(s.events)
		return s.events
	}

	_, err := s.sendCommand(swayMessageTypeSubscribe, `["workspace","window"]`)
	if err != nil {
		close(s.events)
		return s.events
	}

	return s.events
}

func (s *SwayAdapter) readerLoop() {
	defer close(s.readerDone)

	for {
		select {
		case <-s.done:
			return
		default:
		}

		msg, err := s.readMessage()
		if err != nil {
			s.pendingMu.Lock()
			for _, pending := range s.pending {
				pending.errChan <- err
			}
			s.pending = make(map[uint32]*swayPendingReply)
			s.pendingMu.Unlock()
			close(s.events)
			return
		}

		if msg.Type>>31 == 1 {
			s.handleEvent(msg)
		} else {
			s.handleReply(msg)
		}
	}
}

func (s *SwayAdapter) handleEvent(msg *swayReply) {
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

	var wmEvent WMEvent
	if event.Change == "workspace" || event.Change == "focus" {
		wmEvent = WMEvent{
			Type: EventWorkspaceChange,
			Data: Workspace{
				Name: event.Current.Name,
			},
		}
	}

	select {
	case s.events <- wmEvent:
	default:
	}
}

func (s *SwayAdapter) handleReply(msg *swayReply) {
	s.pendingMu.Lock()
	pending, ok := s.pending[msg.Type]
	delete(s.pending, msg.Type)
	s.pendingMu.Unlock()

	if ok {
		pending.replyChan <- msg
	}
}

func (s *SwayAdapter) sendCommand(msgType uint32, payload string) (*swayReply, error) {
	s.mu.Lock()
	if s.conn == nil {
		s.mu.Unlock()
		return nil, ErrSwayNoConnection
	}
	s.mu.Unlock()

	replyChan := make(chan *swayReply, 1)
	errChan := make(chan error, 1)

	s.pendingMu.Lock()
	s.pending[msgType] = &swayPendingReply{
		replyChan: replyChan,
		errChan:   errChan,
	}
	s.pendingMu.Unlock()

	s.mu.Lock()
	err := s.writeMessage(msgType, []byte(payload))
	s.mu.Unlock()

	if err != nil {
		s.pendingMu.Lock()
		delete(s.pending, msgType)
		s.pendingMu.Unlock()
		return nil, err
	}

	select {
	case reply := <-replyChan:
		return reply, nil
	case err := <-errChan:
		return nil, err
	case <-s.done:
		return nil, ErrSwayNoConnection
	}
}

func (s *SwayAdapter) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	close(s.done)

	if s.conn != nil {
		s.conn.Close()
	}

	<-s.readerDone

	return nil
}

func findSwaySocket() (string, error) {
	if socket := os.Getenv("SWAYSOCK"); socket != "" {
		return socket, nil
	}

	if socket := os.Getenv("I3SOCK"); socket != "" {
		return socket, nil
	}

	uid := os.Getuid()
	runtimeDir := os.Getenv("XDG_RUNTIME_DIR")
	if runtimeDir == "" {
		runtimeDir = fmt.Sprintf("/run/user/%d", uid)
	}

	patterns := []string{
		filepath.Join(runtimeDir, "sway", "ipc-socket.*"),
		filepath.Join(runtimeDir, "i3", "ipc-socket.*"),
	}

	for _, pattern := range patterns {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			continue
		}
		if len(matches) > 0 {
			return matches[0], nil
		}
	}

	return "", ErrSwayNoSocket
}

func (s *SwayAdapter) writeMessage(msgType uint32, payload []byte) error {
	size := uint32(len(payload))

	header := make([]byte, 14)
	copy(header[0:6], swayMagic)
	binary.LittleEndian.PutUint32(header[6:10], size)
	binary.LittleEndian.PutUint32(header[10:14], msgType)

	if _, err := s.writer.Write(header); err != nil {
		return err
	}

	if _, err := s.writer.Write(payload); err != nil {
		return err
	}

	return s.writer.Flush()
}

func (s *SwayAdapter) readMessage() (*swayReply, error) {
	s.mu.Lock()
	reader := s.reader
	s.mu.Unlock()

	if reader == nil {
		return nil, ErrSwayNoConnection
	}

	magic := make([]byte, 6)
	if _, err := io.ReadFull(reader, magic); err != nil {
		return nil, err
	}

	if string(magic) != swayMagic {
		return nil, fmt.Errorf("invalid sway ipc magic string: got %q, expected %q", magic, swayMagic)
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

	return &swayReply{
		Type:    msgType,
		Payload: payload,
	}, nil
}
