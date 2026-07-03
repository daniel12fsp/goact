package services

import (
	"fmt"

	"github.com/godbus/dbus/v5"
)

// D-Bus name/path of the FreeDesktop notification daemon (notification-daemon).
const (
	dbusNotifyName  = "org.freedesktop.Notifications"
	dbusNotifyPath  = "/org/freedesktop/Notifications"
	dbusNotifyIface = "org.freedesktop.Notifications"
	dbusNotifyApp   = "toolkit-bar"
)

// DBusNotifier pushes notifications over the session D-Bus. When the daemon is
// absent, Notify returns an error the caller treats as non-fatal (the in-bar
// blink/marquee still fires).
type DBusNotifier struct{}

// NewDBusNotifier creates a notifier backed by org.freedesktop.Notifications.
func NewDBusNotifier() *DBusNotifier { return &DBusNotifier{} }

// Notify sends a desktop notification. expireTimeoutMs of 0 uses the server
// default; -1 never expires. Here we let the server decide.
func (DBusNotifier) Notify(summary, body string) error {
	conn, err := dbus.SessionBus()
	if err != nil {
		return fmt.Errorf("connect session bus: %w", err)
	}
	obj := conn.Object(dbusNotifyName, dbusNotifyPath)
	var id uint32
	call := obj.Call(dbusNotifyIface+".Notify", 0,
		dbusNotifyApp, uint32(0), "", summary, body,
		[]string{}, map[string]dbus.Variant{}, int32(0))
	if err := call.Store(&id); err != nil {
		return fmt.Errorf("notify: %w", err)
	}
	return nil
}
