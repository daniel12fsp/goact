// Package main provides a tray icon test utility.
package main

import (
	"encoding/binary"
	"fmt"
	"net"
	"os"

	"github.com/jezek/xgb/xproto"
)

// dialDockSocket dials the dock Unix socket.
// Exported as a var so tests can inject mock connections.
var dialDockSocket = func() (net.Conn, error) {
	return net.DialUnix("unix", nil, &net.UnixAddr{
		Name: dockSocketPathVar,
		Net:  "unix",
	})
}

// realDockSender implements DockSender via Unix socket.
type realDockSender struct{}

// compile-time interface check
var _ DockSender = (*realDockSender)(nil)

func newRealDockSender() *realDockSender {
	return &realDockSender{}
}

func (r *realDockSender) SendDock(iconWindow xproto.Window) error {
	conn, err := dialDockSocket()
	if err != nil {
		return fmt.Errorf("socket dial failed: %w", err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			fmt.Fprintf(os.Stderr, "dock: close error: %v\n", err)
		}
	}()

	var buf [4]byte
	binary.BigEndian.PutUint32(buf[:], uint32(iconWindow))

	_, err = conn.Write(buf[:])
	if err != nil {
		return fmt.Errorf("socket write failed: %w", err)
	}
	return nil
}
