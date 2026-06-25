// Package client provides public access to the notification daemon socket API.
package client

import "toolkit/apps/notification/internal"

// DefaultSocketPath is the default Unix socket used by notification-daemon.
const DefaultSocketPath = internal.DefaultSocketPath

// Client communicates with notification-daemon.
type Client struct {
	inner *internal.Client
}

// New creates a daemon client for socketPath. Empty path uses DefaultSocketPath.
func New(socketPath string) *Client {
	return &Client{inner: internal.NewClient(socketPath)}
}

// Count returns total and critical notification counts.
func (c *Client) Count() (total, critical int, err error) {
	if c == nil || c.inner == nil {
		return 0, 0, nil
	}
	return c.inner.Count()
}
