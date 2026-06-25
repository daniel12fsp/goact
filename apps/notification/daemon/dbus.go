package daemon

import (
	"fmt"
	"log/slog"
	"os"
	"syscall"
	"time"

	"toolkit/apps/notification/internal"

	"github.com/godbus/dbus/v5"
)

const (
	dbusName      = "org.freedesktop.Notifications"
	dbusPath      = "/org/freedesktop/Notifications"
	dbusInterface = "org.freedesktop.Notifications"

	serverName    = "regolith-notification"
	serverVendor  = "regolith-linux"
	serverVersion = "2.0.0"
	specVersion   = "1.2"
)

// DBusService implements org.freedesktop.Notifications on the session bus.
type DBusService struct {
	conn  *dbus.Conn
	queue *NotificationQueue
}

// NewDBusService creates and registers the D-Bus notification service.
// If replace is true and another daemon holds the name, it kills the existing
// owner before claiming the name. Otherwise it returns an error.
func NewDBusService(queue *NotificationQueue, replace bool) (*DBusService, error) {
	conn, err := dbus.SessionBus()
	if err != nil {
		return nil, fmt.Errorf("connect to session bus: %w", err)
	}

	svc := &DBusService{
		conn:  conn,
		queue: queue,
	}

	// Register methods.
	if err := conn.Export(svc, dbusPath, dbusInterface); err != nil {
		return nil, fmt.Errorf("export interface: %w", err)
	}

	// Acquire name.
	if err := svc.acquireName(replace); err != nil {
		return nil, err
	}

	// Wire callbacks for D-Bus signals.
	queue.OnSeen = svc.onSeen
	queue.OnClosed = svc.onClosed

	slog.Info("D-Bus service registered", "name", dbusName)
	return svc, nil
}

func (s *DBusService) acquireName(replace bool) error {
	reply, err := s.conn.RequestName(dbusName, dbus.NameFlagReplaceExisting)
	if err != nil {
		return fmt.Errorf("request name: %w", err)
	}
	if reply == dbus.RequestNameReplyPrimaryOwner || reply == dbus.RequestNameReplyAlreadyOwner {
		return nil
	}
	// reply == RequestNameReplyExists — name held by another owner.

	pid, cmd, lookupErr := lookupBusOwnerPid(s.conn, dbusName)
	if lookupErr != nil {
		return fmt.Errorf("name %s held by another process (could not identify owner: %w); use --replace to force", dbusName, lookupErr)
	}

	if !replace {
		return fmt.Errorf("name %s held by PID %d (%s); use --replace to take over", dbusName, pid, cmd)
	}

	slog.Info("Replacing existing bus name owner", "pid", pid, "cmd", cmd)
	if err := syscall.Kill(pid, syscall.SIGTERM); err != nil {
		return fmt.Errorf("failed to kill PID %d (%s): %w", pid, cmd, err)
	}

	// Give the old owner a moment to release the name.
	time.Sleep(200 * time.Millisecond)

	reply, err = s.conn.RequestName(dbusName, dbus.NameFlagReplaceExisting)
	if err != nil {
		return fmt.Errorf("request name after replace: %w", err)
	}
	if reply != dbus.RequestNameReplyPrimaryOwner && reply != dbus.RequestNameReplyAlreadyOwner {
		return fmt.Errorf("name %s still held after killing PID %d (reply=%d)", dbusName, pid, reply)
	}
	return nil
}

// lookupBusOwnerPid returns the PID and command name of the process holding
// the given D-Bus name on the session bus.
func lookupBusOwnerPid(conn *dbus.Conn, name string) (int, string, error) {
	bus := conn.Object("org.freedesktop.DBus", "/org/freedesktop/DBus")
	var pid uint32
	err := bus.Call("org.freedesktop.DBus.GetConnectionUnixProcessID", 0, name).Store(&pid)
	if err != nil {
		return 0, "", fmt.Errorf("GetConnectionUnixProcessID: %w", err)
	}
	cmdline, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
	cmd := ""
	if err == nil {
		cmd = string(cmdline)
	}
	// cmdline is null-separated; replace nulls with spaces for readability.
	for i := 0; i < len(cmd); i++ {
		if cmd[i] == 0 {
			cmd = cmd[:i] + " " + cmd[i+1:]
		}
	}
	return int(pid), cmd, nil
}

// Run blocks until the D-Bus connection closes.
func (s *DBusService) Run() {
	select {}
}

// Close releases the D-Bus connection.
func (s *DBusService) Close() error {
	if s.conn != nil {
		return s.conn.Close()
	}
	return nil
}

// GetServerInformation returns the notification server identity.
func (s *DBusService) GetServerInformation() (string, string, string, string, *dbus.Error) {
	return serverName, serverVendor, serverVersion, specVersion, nil
}

// GetCapabilities returns supported optional capabilities.
func (s *DBusService) GetCapabilities() ([]string, *dbus.Error) {
	return []string{"actions", "body"}, nil
}

// Notify creates a new notification from D-Bus parameters.
func (s *DBusService) Notify(
	appName string,
	replacesID uint32,
	appIcon string,
	summary string,
	body string,
	actions []string,
	hints map[string]dbus.Variant,
	expireTimeout int32,
) (uint32, *dbus.Error) {
	n := &internal.Notification{
		Application: appName,
		Summary:     summary,
		Body:        body,
		Icon:        appIcon,
		Actions:     actions,
		Timestamp:   float64(time.Now().Unix()),
	}

	if replacesID != 0 {
		n.ID = replacesID
	}

	// Parse hints.
	if urgencyVar, ok := hints["urgency"]; ok {
		if urgency, err := dbusVariantToByte(urgencyVar); err == nil {
			n.Urgency = internal.Urgency(urgency)
		}
	}

	// Parse hints into string map.
	n.Hints = make(map[string]string, len(hints))
	for k, v := range hints {
		n.Hints[k] = fmt.Sprintf("%v", v.Value())
	}

	// Set deadline from expire_timeout.
	if expireTimeout > 0 {
		deadline := time.Now().Add(time.Duration(expireTimeout) * time.Millisecond)
		n.Deadline = &deadline
	} else if expireTimeout == 0 {
		// -1 means never expire, anything else: use sensible default.
		deadline := time.Now().Add(5 * time.Second)
		n.Deadline = &deadline
	}

	s.queue.Put(n)
	return n.ID, nil
}

// CloseNotification removes a notification by ID.
func (s *DBusService) CloseNotification(id uint32) *dbus.Error {
	s.queue.Remove(id)
	return nil
}

func (s *DBusService) onSeen(n *internal.Notification) {
	// Emit ActionInvoked if "default" action exists.
	if containsAction(n.Actions, "default") {
		if err := s.conn.Emit(dbusPath, dbusInterface+".ActionInvoked", n.ID, "default"); err != nil {
			slog.Warn("Failed to emit ActionInvoked", "id", n.ID, "error", err)
		}
	}
}

func (s *DBusService) onClosed(n *internal.Notification, reason internal.CloseReason) {
	if err := s.conn.Emit(dbusPath, dbusInterface+".NotificationClosed", n.ID, uint32(reason)); err != nil {
		slog.Warn("Failed to emit NotificationClosed", "id", n.ID, "error", err)
	}
}

func dbusVariantToByte(v dbus.Variant) (byte, error) {
	val := v.Value()
	switch vv := val.(type) {
	case byte:
		return vv, nil
	case int32:
		return byte(vv), nil
	case float64:
		return byte(vv), nil
	default:
		return 0, fmt.Errorf("unexpected urgency type %T", val)
	}
}

func containsAction(actions []string, target string) bool {
	for i := 0; i < len(actions); i += 2 {
		if i+1 <= len(actions) && actions[i] == target {
			return true
		}
	}
	return false
}
