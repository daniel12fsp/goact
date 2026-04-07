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
	i3Magic                    = "i3-ipc"
	i3MessageTypeRunCommand    = 0
	i3MessageTypeGetWorkspaces = 1
	i3MessageTypeSubscribe     = 2
)

var (
	ErrNoConnection = errors.New("not connected to i3")
	ErrNoSocket     = errors.New("no i3 socket found")
)

type i3Reply struct {
	Type    uint32
	Payload []byte
}

type I3Adapter struct {
	socketPath string
	conn       net.Conn
	reader     *bufio.Reader
	writer     *bufio.Writer
	mu         sync.Mutex
	events     chan WMEvent
	done       chan struct{}
}

func NewI3Adapter() (*I3Adapter, error) {
	socketPath, err := findI3Socket()
	if err != nil {
		return nil, fmt.Errorf("failed to find i3 socket: %w", err)
	}

	conn, err := net.Dial("unix", socketPath)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to i3 socket: %w", err)
	}

	adapter := &I3Adapter{
		socketPath: socketPath,
		conn:       conn,
		reader:     bufio.NewReader(conn),
		writer:     bufio.NewWriter(conn),
		events:     make(chan WMEvent, 10),
		done:       make(chan struct{}),
	}

	return adapter, nil
}

func (i *I3Adapter) Name() string {
	return "i3"
}

func (i *I3Adapter) GetWorkspaces() ([]Workspace, error) {
	i.mu.Lock()
	defer i.mu.Unlock()

	if i.conn == nil {
		return nil, ErrNoConnection
	}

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

func (i *I3Adapter) SwitchWorkspace(id string) error {
	i.mu.Lock()
	defer i.mu.Unlock()

	if i.conn == nil {
		return ErrNoConnection
	}

	_, err := i.sendCommand(i3MessageTypeRunCommand, fmt.Sprintf("workspace number %s", id))
	return err
}

func (i *I3Adapter) Subscribe() <-chan WMEvent {
	go i.subscribeLoop()
	return i.events
}

func (i *I3Adapter) subscribeLoop() {
	i.mu.Lock()
	if i.conn == nil {
		i.mu.Unlock()
		close(i.events)
		return
	}

	_, err := i.sendCommand(i3MessageTypeSubscribe, `["workspace","window"]`)
	if err != nil {
		i.mu.Unlock()
		close(i.events)
		return
	}
	i.mu.Unlock()

	for {
		select {
		case <-i.done:
			close(i.events)
			return
		default:
			i.mu.Lock()
			msg, err := i.readReply()
			i.mu.Unlock()

			if err != nil {
				close(i.events)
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
			case i.events <- wmEvent:
			default:
			}
		}
	}
}

func (i *I3Adapter) Close() error {
	i.mu.Lock()
	defer i.mu.Unlock()

	close(i.done)
	if i.conn != nil {
		return i.conn.Close()
	}
	return nil
}

func findI3Socket() (string, error) {
	if socket := os.Getenv("I3SOCK"); socket != "" {
		return socket, nil
	}

	uid := os.Getuid()

	matches, err := filepath.Glob("/run/user/" + fmt.Sprintf("%d", uid) + "/i3/ipc-socket*")
	if err != nil {
		return "", err
	}

	if len(matches) > 0 {
		return matches[0], nil
	}

	home := os.Getenv("HOME")
	if home == "" {
		return "", ErrNoSocket
	}

	socketPath := filepath.Join(home, ".i3", "ipc-socket*")
	matches, err = filepath.Glob(socketPath)
	if err != nil {
		return "", err
	}

	if len(matches) > 0 {
		return matches[0], nil
	}

	return "", ErrNoSocket
}

func (i *I3Adapter) sendCommand(msgType uint32, payload string) (*i3Reply, error) {
	if err := i.writeMessage(msgType, []byte(payload)); err != nil {
		return nil, err
	}

	reply, err := i.readReply()
	if err != nil {
		return nil, err
	}

	return reply, nil
}

func (i *I3Adapter) writeMessage(msgType uint32, payload []byte) error {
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

func (i *I3Adapter) readReply() (*i3Reply, error) {
	magic := make([]byte, 6)
	if _, err := io.ReadFull(i.reader, magic); err != nil {
		return nil, err
	}

	if string(magic) != i3Magic {
		return nil, errors.New("invalid i3 ipc magic string")
	}

	sizeBuf := make([]byte, 4)
	if _, err := io.ReadFull(i.reader, sizeBuf); err != nil {
		return nil, err
	}
	size := binary.LittleEndian.Uint32(sizeBuf)

	typeBuf := make([]byte, 4)
	if _, err := io.ReadFull(i.reader, typeBuf); err != nil {
		return nil, err
	}
	msgType := binary.LittleEndian.Uint32(typeBuf)

	payload := make([]byte, size)
	if _, err := io.ReadFull(i.reader, payload); err != nil {
		return nil, err
	}

	return &i3Reply{
		Type:    msgType,
		Payload: payload,
	}, nil
}
