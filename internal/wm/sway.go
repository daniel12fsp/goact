//go:build !nox11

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
	"sync"
)

const (
	swayMagic                    = "i3-ipc"
	swayMessageTypeRunCommand    = 0
	swayMessageTypeGetWorkspaces = 1
	swayMessageTypeSubscribe     = 2
)

var (
	ErrNoSwayConnection = errors.New("not connected to sway")
	ErrNoSwaySocket     = errors.New("no sway socket found")
)

type swayReply struct {
	Type    uint32
	Payload []byte
}

type SwayAdapter struct {
	socketPath string
	conn       net.Conn
	reader     *bufio.Reader
	writer     *bufio.Writer
	mu         sync.Mutex
	events     chan WMEvent
	done       chan struct{}
}

func NewSwayAdapter() (*SwayAdapter, error) {
	socketPath := os.Getenv("SWAYSOCK")
	if socketPath == "" {
		return nil, ErrNoSwaySocket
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
	}

	return adapter, nil
}

func (s *SwayAdapter) Name() string {
	return "sway"
}

func (s *SwayAdapter) GetWorkspaces() ([]Workspace, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.conn == nil {
		return nil, ErrNoSwayConnection
	}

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
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.conn == nil {
		return ErrNoSwayConnection
	}

	_, err := s.sendCommand(swayMessageTypeRunCommand, fmt.Sprintf("workspace number %s", id))
	return err
}

func (s *SwayAdapter) Subscribe() <-chan WMEvent {
	go s.subscribeLoop()
	return s.events
}

func (s *SwayAdapter) subscribeLoop() {
	s.mu.Lock()
	if s.conn == nil {
		s.mu.Unlock()
		close(s.events)
		return
	}

	_, err := s.sendCommand(swayMessageTypeSubscribe, `["workspace","window"]`)
	if err != nil {
		s.mu.Unlock()
		close(s.events)
		return
	}
	s.mu.Unlock()

	for {
		select {
		case <-s.done:
			close(s.events)
			return
		default:
			s.mu.Lock()
			msg, err := s.readReply()
			s.mu.Unlock()

			if err != nil {
				close(s.events)
				return
			}

			var event struct {
				Change  string `json:"change"`
				Current struct {
					Name string `json:"name"`
					ID   int    `json:"id"`
				} `json:"current"`
			}

			if err := json.Unmarshal(msg.Payload, &event); err != nil {
				continue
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
	}
}

func (s *SwayAdapter) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	close(s.done)
	if s.conn != nil {
		return s.conn.Close()
	}
	return nil
}

func (s *SwayAdapter) sendCommand(msgType uint32, payload string) (*swayReply, error) {
	if err := s.writeMessage(msgType, []byte(payload)); err != nil {
		return nil, err
	}

	reply, err := s.readReply()
	if err != nil {
		return nil, err
	}

	return reply, nil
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

func (s *SwayAdapter) readReply() (*swayReply, error) {
	magic := make([]byte, 6)
	if _, err := io.ReadFull(s.reader, magic); err != nil {
		return nil, err
	}

	if string(magic) != swayMagic {
		return nil, errors.New("invalid sway ipc magic string")
	}

	sizeBuf := make([]byte, 4)
	if _, err := io.ReadFull(s.reader, sizeBuf); err != nil {
		return nil, err
	}
	size := binary.LittleEndian.Uint32(sizeBuf)

	typeBuf := make([]byte, 4)
	if _, err := io.ReadFull(s.reader, typeBuf); err != nil {
		return nil, err
	}
	msgType := binary.LittleEndian.Uint32(typeBuf)

	payload := make([]byte, size)
	if _, err := io.ReadFull(s.reader, payload); err != nil {
		return nil, err
	}

	return &swayReply{
		Type:    msgType,
		Payload: payload,
	}, nil
}
