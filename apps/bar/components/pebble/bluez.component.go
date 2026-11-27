package pebble

import (
	"context"
	"fmt"
	"time"

	"github.com/godbus/dbus/v5"
)

const deviceInterface = "org.bluez.Device1"

type objects map[dbus.ObjectPath]map[string]map[string]dbus.Variant

type connection interface {
	Read(context.Context) (objects, error)
	Changes() <-chan *dbus.Signal
	Close() error
}

type bluezSource struct {
	dial      func() (connection, error)
	retry     time.Duration
	reconcile time.Duration
}

// NewBlueZSource creates an independently owned system-bus watcher. It reconnects
// after bus failures and periodically reconciles BlueZ restarts/missed signals.
func NewBlueZSource() Source {
	return &bluezSource{dial: dialBlueZ, retry: 5 * time.Second, reconcile: 30 * time.Second}
}

func (s *bluezSource) Watch(ctx context.Context, publish func([]Device, error)) {
	for ctx.Err() == nil {
		conn, err := s.dial()
		if err == nil {
			s.watchConnection(ctx, conn, publish)
			if closeErr := conn.Close(); closeErr != nil && ctx.Err() == nil {
				publish(nil, fmt.Errorf("bar/pebble: close system bus: %w", closeErr))
			}
		} else {
			publish(nil, fmt.Errorf("bar/pebble: connect system bus: %w", err))
		}
		timer := time.NewTimer(s.retry)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func (s *bluezSource) watchConnection(ctx context.Context, conn connection, publish func([]Device, error)) {
	ticker := time.NewTicker(s.reconcile)
	defer ticker.Stop()
	for {
		readCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		snapshot, err := conn.Read(readCtx)
		cancel()
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			publish(nil, fmt.Errorf("bar/pebble: read BlueZ devices: %w", err))
			return
		}
		devices, err := decodeDevices(snapshot)
		publish(devices, err)
		select {
		case <-ctx.Done():
			return
		case _, ok := <-conn.Changes():
			if !ok {
				publish(nil, fmt.Errorf("bar/pebble: system bus disconnected"))
				return
			}
		case <-ticker.C:
		}
	}
}

type systemConnection struct {
	conn    *dbus.Conn
	signals chan *dbus.Signal
}

func dialBlueZ() (connection, error) {
	conn, err := dbus.ConnectSystemBus()
	if err != nil {
		return nil, fmt.Errorf("bar/pebble: dial: %w", err)
	}
	signals := make(chan *dbus.Signal, 64)
	conn.Signal(signals)
	if err := conn.AddMatchSignal(dbus.WithMatchSender("org.bluez")); err != nil {
		conn.RemoveSignal(signals)
		if closeErr := conn.Close(); closeErr != nil {
			return nil, fmt.Errorf("bar/pebble: subscribe: %w; close: %w", err, closeErr)
		}
		return nil, fmt.Errorf("bar/pebble: subscribe: %w", err)
	}
	return &systemConnection{conn: conn, signals: signals}, nil
}

func (c *systemConnection) Read(ctx context.Context) (objects, error) {
	var snapshot objects
	err := c.conn.Object("org.bluez", "/").CallWithContext(ctx, "org.freedesktop.DBus.ObjectManager.GetManagedObjects", 0).Store(&snapshot)
	if err != nil {
		return nil, fmt.Errorf("bar/pebble: GetManagedObjects: %w", err)
	}
	return snapshot, nil
}
func (c *systemConnection) Changes() <-chan *dbus.Signal { return c.signals }
func (c *systemConnection) Close() error {
	c.conn.RemoveSignal(c.signals)
	if err := c.conn.Close(); err != nil {
		return fmt.Errorf("bar/pebble: close: %w", err)
	}
	return nil
}

func variantValue[T any](props map[string]dbus.Variant, key string) T {
	if value, ok := props[key].Value().(T); ok {
		return value
	}
	var zero T
	return zero
}

func decodeDevices(snapshot objects) ([]Device, error) {
	powered := false
	devices := make([]Device, 0, len(snapshot))
	for _, interfaces := range snapshot {
		if variantValue[bool](interfaces["org.bluez.Adapter1"], "Powered") {
			powered = true
		}
		props, ok := interfaces[deviceInterface]
		if !ok {
			continue
		}
		address := variantValue[string](props, "Address")
		name := variantValue[string](props, "Name")
		if name == "" {
			name = variantValue[string](props, "Alias")
		}
		icon := variantValue[string](props, "Icon")
		connected := variantValue[bool](props, "Connected")
		battery := -1
		if percentage, ok := interfaces["org.bluez.Battery1"]["Percentage"].Value().(byte); ok && percentage <= 100 {
			battery = int(percentage)
		}
		devices = append(devices, Device{Address: address, Name: name, Icon: icon, Connected: connected, Battery: battery})
	}
	if !powered {
		return nil, fmt.Errorf("bar/pebble: Bluetooth is off or no adapter is available")
	}
	return devices, nil
}
