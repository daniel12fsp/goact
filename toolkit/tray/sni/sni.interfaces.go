// Package sni implements the freedesktop StatusNotifierItem D-Bus protocol.
package sni

import (
	"image"

	"github.com/godbus/dbus/v5"
)

// Connection is the session-bus transport, injected for testing and ownership.
// The host closes this connection; do not pass a shared application connection.
type Connection interface {
	Object(string, dbus.ObjectPath) dbus.BusObject
	RequestName(string, dbus.RequestNameFlags) (dbus.RequestNameReply, error)
	Export(interface{}, dbus.ObjectPath, string) error
	Emit(dbus.ObjectPath, string, ...interface{}) error
	Signal(chan<- *dbus.Signal)
	RemoveSignal(chan<- *dbus.Signal)
	AddMatchSignal(...dbus.MatchOption) error
	Names() []string
	Close() error
}

// IconResolver resolves a themed icon name at the requested pixel size.
type IconResolver interface {
	Resolve(name, themePath string, size int) image.Image
}
