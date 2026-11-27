package pebble

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

func bluezSnapshot() objects {
	return objects{
		"/org/bluez/hci0": {"org.bluez.Adapter1": {"Powered": dbus.MakeVariant(true)}},
		"/org/bluez/hci0/dev_AA": {
			deviceInterface:      {"Address": dbus.MakeVariant("AA"), "Name": dbus.MakeVariant("M350"), "Connected": dbus.MakeVariant(true)},
			"org.bluez.Battery1": {"Percentage": dbus.MakeVariant(byte(70))},
		},
	}
}

func TestDecodeDevices(t *testing.T) {
	snapshot := bluezSnapshot()
	devices, err := decodeDevices(snapshot)
	if err != nil || len(devices) != 1 || devices[0].Battery != 70 || !devices[0].Connected {
		t.Fatalf("%+v %v", devices, err)
	}
	props := snapshot["/org/bluez/hci0/dev_AA"][deviceInterface]
	delete(props, "Name")
	props["Alias"] = dbus.MakeVariant("renamed")
	delete(props, "Connected")
	snapshot["/org/bluez/hci0/dev_AA"]["org.bluez.Battery1"]["Percentage"] = dbus.MakeVariant(byte(200))
	devices, err = decodeDevices(snapshot)
	if err != nil || devices[0].Name != "renamed" || devices[0].Battery != -1 || devices[0].Connected {
		t.Fatalf("%+v %v", devices, err)
	}
}

func TestDecodeUnavailable(t *testing.T) {
	snapshot := bluezSnapshot()
	snapshot["/org/bluez/hci0"]["org.bluez.Adapter1"]["Powered"] = dbus.MakeVariant(false)
	if _, err := decodeDevices(snapshot); err == nil {
		t.Fatal("powered off reported available")
	}
	if _, err := decodeDevices(nil); err == nil {
		t.Fatal("missing adapter reported available")
	}
}

type fakeConnection struct {
	signals  chan *dbus.Signal
	read     func(context.Context) (objects, error)
	closed   chan struct{}
	closeErr error
}

func (c *fakeConnection) Read(ctx context.Context) (objects, error) { return c.read(ctx) }
func (c *fakeConnection) Changes() <-chan *dbus.Signal              { return c.signals }
func (c *fakeConnection) Close() error                              { close(c.closed); return c.closeErr }

func TestWatchSignalsReconcileAndRestart(t *testing.T) {
	for _, mode := range []string{"signal", "reconcile", "closed", "read error", "close error"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			calls := 0
			conn := &fakeConnection{signals: make(chan *dbus.Signal, 1), closed: make(chan struct{})}
			conn.read = func(context.Context) (objects, error) {
				calls++
				if mode == "read error" {
					return nil, fmt.Errorf("BlueZ restarting")
				}
				snapshot := bluezSnapshot()
				snapshot["/org/bluez/hci0/dev_AA"][deviceInterface]["Connected"] = dbus.MakeVariant(calls == 1)
				return snapshot, nil
			}
			if mode == "closed" || mode == "close error" {
				close(conn.signals)
			}
			if mode == "close error" {
				conn.closeErr = fmt.Errorf("close failed")
			}
			dialCalls := 0
			source := &bluezSource{retry: time.Millisecond, reconcile: time.Millisecond, dial: func() (connection, error) {
				dialCalls++
				if dialCalls == 1 {
					return conn, nil
				}
				cancel()
				return nil, fmt.Errorf("retry")
			}}
			if mode == "signal" {
				source.reconcile = time.Hour
			}
			publications := 0
			source.Watch(ctx, func(devices []Device, err error) {
				publications++
				checkPublication(t, mode, publications, conn, cancel, devices, err)
			})
			if publications < 1 {
				t.Fatal("no publication")
			}
			assertConnectionClosed(t, conn)
		})
	}
}

func assertConnectionClosed(t *testing.T, conn *fakeConnection) {
	t.Helper()
	select {
	case <-conn.closed:
	default:
		t.Fatal("connection leaked")
	}
}

func checkPublication(t *testing.T, mode string, count int, conn *fakeConnection, cancel context.CancelFunc, devices []Device, err error) {
	t.Helper()
	if mode != "signal" && mode != "reconcile" {
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	if count == 1 {
		if !devices[0].Connected {
			t.Fatal("initial snapshot missing")
		}
		if mode == "signal" {
			conn.signals <- &dbus.Signal{}
		}
		return
	}
	if devices[0].Connected {
		t.Fatal("stale snapshot")
	}
	cancel()
}

func TestWatchDialFailureAndCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	source := &bluezSource{retry: time.Hour, reconcile: time.Hour, dial: func() (connection, error) { return nil, fmt.Errorf("no bus") }}
	source.Watch(ctx, func(_ []Device, err error) {
		if err == nil || !strings.Contains(err.Error(), "connect system bus") {
			t.Fatal(err)
		}
		cancel()
	})
	called := false
	source.Watch(ctx, func([]Device, error) { called = true })
	if called {
		t.Fatal("cancelled watcher ran")
	}
}

func TestWatchRecoversAfterServiceRestart(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	failed := &fakeConnection{signals: make(chan *dbus.Signal), closed: make(chan struct{}), read: func(context.Context) (objects, error) { return nil, fmt.Errorf("service unavailable") }}
	recovered := &fakeConnection{signals: make(chan *dbus.Signal), closed: make(chan struct{}), read: func(context.Context) (objects, error) { return bluezSnapshot(), nil }}
	attempts := 0
	source := &bluezSource{retry: time.Millisecond, reconcile: time.Hour, dial: func() (connection, error) {
		attempts++
		if attempts == 1 {
			return failed, nil
		}
		return recovered, nil
	}}
	sawFailure := false
	source.Watch(ctx, func(devices []Device, err error) {
		if err != nil {
			sawFailure = true
			return
		}
		if !sawFailure || len(devices) != 1 || !devices[0].Connected {
			t.Fatal("recovery snapshot missing")
		}
		cancel()
	})
	for _, conn := range []*fakeConnection{failed, recovered} {
		select {
		case <-conn.closed:
		default:
			t.Fatal("connection leaked after recovery")
		}
	}
}

func TestWatchReadCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	conn := &fakeConnection{signals: make(chan *dbus.Signal), closed: make(chan struct{}), read: func(context.Context) (objects, error) { cancel(); return nil, context.Canceled }}
	source := &bluezSource{reconcile: time.Hour}
	source.watchConnection(ctx, conn, func([]Device, error) { t.Fatal("cancelled read published") })
}
