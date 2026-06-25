package internal

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

const dialTimeout = 2 * time.Second

// Client communicates with the notification daemon over a Unix socket.
type Client struct {
	SocketPath string
}

// NewClient creates a client for the given socket path.
func NewClient(socketPath string) *Client {
	if socketPath == "" {
		socketPath = DefaultSocketPath
	}
	return &Client{SocketPath: socketPath}
}

// List returns all notifications from the daemon.
func (c *Client) List() ([]Notification, error) {
	conn, err := c.dial()
	if err != nil {
		return nil, err
	}
	//nolint:errcheck // best-effort close on return
	defer conn.Close()

	if _, err := fmt.Fprintf(conn, CmdList+"\n"); err != nil {
		return nil, fmt.Errorf("list send: %w", err)
	}

	var notifications []Notification
	if err := json.NewDecoder(conn).Decode(&notifications); err != nil {
		return nil, fmt.Errorf("list decode: %w", err)
	}
	return notifications, nil
}

// Count returns the total and critical notification counts.
func (c *Client) Count() (total, critical int, err error) {
	conn, err := c.dial()
	if err != nil {
		return 0, 0, err
	}
	//nolint:errcheck // best-effort close on return
	defer conn.Close()

	if _, err := fmt.Fprintf(conn, CmdNum+"\n"); err != nil {
		return 0, 0, fmt.Errorf("count send: %w", err)
	}

	scanner := bufio.NewScanner(conn)
	if !scanner.Scan() {
		return 0, 0, fmt.Errorf("count read: %w", scanner.Err())
	}
	line := scanner.Text()
	parts := strings.SplitN(line, ",", 2)
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("count parse: expected 'total,critical', got %q", line)
	}
	total, err = strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, fmt.Errorf("count parse total: %w", err)
	}
	critical, err = strconv.Atoi(parts[1])
	if err != nil {
		return 0, 0, fmt.Errorf("count parse critical: %w", err)
	}
	return total, critical, nil
}

// Delete removes a single notification by ID.
func (c *Client) Delete(id uint32) error {
	return c.send(CmdDel, fmt.Sprintf("%d", id))
}

// DeleteMulti removes multiple notifications by ID.
func (c *Client) DeleteMulti(ids []uint32) error {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strconv.FormatUint(uint64(id), 10)
	}
	return c.send(CmdDelM, strings.Join(parts, ","))
}

// DeleteAll removes all notifications for a given application.
func (c *Client) DeleteAll(app string) error {
	return c.send(CmdDelA, app)
}

// See marks a notification as seen (urgency → Normal) and activates default action.
func (c *Client) See(id uint32) error {
	return c.send(CmdSee, fmt.Sprintf("%d", id))
}

func (c *Client) dial() (net.Conn, error) {
	return net.DialTimeout("unix", c.SocketPath, dialTimeout)
}

func (c *Client) send(cmd, arg string) error {
	conn, err := c.dial()
	if err != nil {
		return err
	}
	//nolint:errcheck // best-effort close on return
	defer conn.Close()

	_, err = fmt.Fprintf(conn, "%s:%s\n", cmd, arg)
	if err != nil {
		return fmt.Errorf("%s send: %w", cmd, err)
	}
	return nil
}
