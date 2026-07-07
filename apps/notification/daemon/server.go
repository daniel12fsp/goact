package daemon

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"

	"toolkit/apps/notification/internal"
)

// Server listens on a Unix socket and dispatches commands to the queue.
type Server struct {
	listener   net.Listener
	queue      *NotificationQueue
	socketPath string
	queueFile  string
	wg         sync.WaitGroup
}

// NewServer creates a socket server bound to the given path.
func NewServer(queue *NotificationQueue, socketPath string) *Server {
	return NewServerWithQueueFile(queue, socketPath, "")
}

// NewServerWithQueueFile creates a socket server that persists clear commands.
func NewServerWithQueueFile(queue *NotificationQueue, socketPath, queueFile string) *Server {
	return &Server{
		queue:      queue,
		socketPath: socketPath,
		queueFile:  queueFile,
	}
}

// Start begins accepting connections in a background goroutine.
func (s *Server) Start() error {
	// Remove stale socket file.
	if err := os.Remove(s.socketPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove stale socket %s: %w", s.socketPath, err)
	}

	listener, err := net.Listen("unix", s.socketPath)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", s.socketPath, err)
	}
	s.listener = listener

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		s.acceptLoop()
	}()

	slog.Info("Unix socket server started", "path", s.socketPath)
	return nil
}

// Shutdown gracefully stops the server and removes the socket file.
func (s *Server) Shutdown() {
	if s.listener != nil {
		if err := s.listener.Close(); err != nil {
			slog.Warn("Failed to close listener", "error", err)
		}
	}
	s.wg.Wait()
	if err := os.Remove(s.socketPath); err != nil && !os.IsNotExist(err) {
		slog.Warn("Failed to remove socket file", "path", s.socketPath, "error", err)
	}
	slog.Info("Unix socket server stopped")
}

func (s *Server) acceptLoop() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			// Listener closed — normal shutdown.
			return
		}
		go s.handleConn(conn)
	}
}

func (s *Server) handleConn(conn net.Conn) {
	defer func() {
		if err := conn.Close(); err != nil {
			slog.Debug("Close handler connection", "error", err)
		}
	}()

	// Cleanup expired notifications before handling command (matches Python semantics).
	s.queue.Cleanup()

	scanner := bufio.NewScanner(conn)
	if !scanner.Scan() {
		return
	}
	line := scanner.Text()

	cmd, arg := parseCommand(line)
	switch cmd {
	case internal.CmdNum:
		s.handleCount(conn)
	case internal.CmdList:
		s.handleList(conn)
	case internal.CmdDel:
		id, err := strconv.ParseUint(arg, 10, 32)
		if err != nil {
			slog.Warn("Invalid del id", "arg", arg, "error", err)
			return
		}
		s.queue.Remove(uint32(id))
	case internal.CmdDelM:
		ids := parseIDs(arg)
		s.queue.RemoveAll(ids)
	case internal.CmdDelA:
		s.queue.RemoveByApp(arg)
	case internal.CmdClear:
		s.queue.Clear()
		s.saveQueueAfterClear()
	case internal.CmdSee:
		id, err := strconv.ParseUint(arg, 10, 32)
		if err != nil {
			slog.Warn("Invalid see id", "arg", arg, "error", err)
			return
		}
		s.queue.See(uint32(id))
	default:
		slog.Warn("Unknown command", "cmd", cmd)
	}
}

func (s *Server) saveQueueAfterClear() {
	if s.queueFile == "" {
		return
	}
	if err := s.queue.Save(s.queueFile); err != nil {
		slog.Error("Failed to persist cleared notification queue", "path", s.queueFile, "error", err)
	}
}

func (s *Server) handleCount(conn net.Conn) {
	total, critical := s.queue.Count()
	if _, err := fmt.Fprintf(conn, "%d,%d", total, critical); err != nil {
		slog.Debug("Write count response", "error", err)
	}
}

func (s *Server) handleList(conn net.Conn) {
	notifications := s.queue.List()

	// Serialize as plain list of values (not pointers) for JSON.
	// Use same shape as Python's json.dump(list(queue)).
	list := make([]internal.Notification, len(notifications))
	for i, n := range notifications {
		list[i] = *n
	}
	if err := json.NewEncoder(conn).Encode(list); err != nil {
		slog.Warn("Failed to encode list response", "error", err)
	}
}

func parseCommand(line string) (cmd, arg string) {
	line = strings.TrimSpace(line)
	parts := strings.SplitN(line, ":", 2)
	if len(parts) == 0 {
		return "", ""
	}
	cmd = parts[0]
	if len(parts) == 2 {
		arg = parts[1]
	}
	return
}

func parseIDs(s string) []uint32 {
	parts := strings.Split(s, ",")
	ids := make([]uint32, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		id, err := strconv.ParseUint(p, 10, 32)
		if err != nil {
			slog.Warn("Invalid id in delm", "id", p, "error", err)
			continue
		}
		ids = append(ids, uint32(id))
	}
	return ids
}
