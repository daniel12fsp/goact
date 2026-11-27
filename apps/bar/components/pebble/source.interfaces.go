// Package pebble displays Bluetooth connection status for Logitech Pebble devices.
package pebble

import "context"

// Device is an immutable Bluetooth device snapshot. Battery is -1 when unavailable.
type Device struct {
	Address   string
	Name      string
	Icon      string
	Connected bool
	Battery   int
}

// Source watches Bluetooth state until ctx is cancelled. Errors must be published
// too, so stale connection state is never displayed as current.
type Source interface {
	Watch(ctx context.Context, publish func([]Device, error))
}

// Config optionally pins devices by Bluetooth address. Empty addresses enable
// automatic discovery of Pebble/M350 mice and Pebble/K380 keyboards.
type Config struct {
	MouseAddress    string
	KeyboardAddress string
}
