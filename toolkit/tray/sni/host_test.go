package sni

import (
	"bufio"
	"context"
	"image/color"
	"os/exec"
	"sync"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"toolkit/flux"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func expect(t *testing.T, condition bool, message string) {
	t.Helper()
	if !condition {
		t.Fatal(message)
	}
}

func privateBus(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("dbus-daemon"); err != nil {
		t.Skip("dbus-daemon unavailable")
	}
	ctx, cancel := context.WithCancel(context.Background())
	command := exec.CommandContext(ctx, "dbus-daemon", "--session", "--nofork", "--print-address=1")
	pipe, err := command.StdoutPipe()
	must(t, err)
	must(t, command.Start())
	t.Cleanup(func() { cancel(); _ = command.Wait() })
	scanner := bufio.NewScanner(pipe)
	expect(t, scanner.Scan(), "dbus-daemon did not print its address")
	return scanner.Text()
}

func connect(t *testing.T, address string) *dbus.Conn {
	t.Helper()
	conn, err := dbus.Connect(address)
	must(t, err)
	t.Cleanup(func() { must(t, conn.Close()) })
	return conn
}

func eventually(t *testing.T, check func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if check() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("condition did not become true")
}

type testItem struct {
	mu      sync.Mutex
	status  string
	actions chan string
}

func (i *testItem) GetAll(_ string) (map[string]dbus.Variant, *dbus.Error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	return map[string]dbus.Variant{
		"Id": dbus.MakeVariant("test"), "Title": dbus.MakeVariant("Test icon"),
		"Status": dbus.MakeVariant(i.status), "ItemIsMenu": dbus.MakeVariant(false),
		"IconPixmap": dbus.MakeVariant([]pixmap{{Width: 1, Height: 1, Data: []byte{128, 255, 64, 32}}}),
	}, nil
}

func (i *testItem) Activate(_, _ int32) *dbus.Error    { i.actions <- "activate"; return nil }
func (i *testItem) ContextMenu(_, _ int32) *dbus.Error { i.actions <- "menu"; return nil }

func startHost(t *testing.T, ctx context.Context, address string) *Host {
	t.Helper()
	host := New(connect(t, address), nil, 2)
	must(t, host.Start(ctx))
	t.Cleanup(func() { must(t, host.Close()) })
	return host
}

func registerItems(t *testing.T, ctx context.Context, client *dbus.Conn) *testItem {
	t.Helper()
	icon := &testItem{status: "Active", actions: make(chan string, 4)}
	for _, path := range []dbus.ObjectPath{"/One", "/Two"} {
		must(t, client.Export(icon, path, itemInterface))
		must(t, client.Export(icon, path, propertiesInterface))
		must(t, client.Object(watcherName, watcherPath).CallWithContext(ctx, watcherName+".RegisterStatusNotifierItem", 0, string(path)).Err)
	}
	return icon
}

func changeStatus(t *testing.T, icon *testItem, client *dbus.Conn, status string) {
	t.Helper()
	icon.mu.Lock()
	icon.status = status
	icon.mu.Unlock()
	for _, path := range []dbus.ObjectPath{"/One", "/Two"} {
		must(t, client.Emit(path, itemInterface+".NewStatus", status))
	}
}

func TestPrivateBusLifecycle(t *testing.T) {
	address := privateBus(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	first := startHost(t, ctx, address)
	expect(t, first.ownsWatcher, "first host should own watcher")
	must(t, first.Start(ctx))
	client := connect(t, address)
	icon := registerItems(t, ctx, client)
	eventually(t, func() bool { return len(first.Items()) == 2 })
	items := first.Items()
	pixel := color.NRGBAModel.Convert(items[0].Image.At(0, 0))
	expect(t, pixel == (color.NRGBA{R: 255, G: 64, B: 32, A: 128}), "incorrect ARGB conversion")
	must(t, first.Activate(ctx, items[0].ID, 12, 34))
	select {
	case action := <-icon.actions:
		expect(t, action == "activate", "wrong action")
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	expect(t, first.Activate(ctx, "missing", 0, 0) != nil, "unknown item accepted")

	// A second host must discover items without stealing the existing watcher.
	second := startHost(t, ctx, address)
	expect(t, !second.ownsWatcher && len(second.Items()) == 2, "existing watcher discovery failed")
	changeStatus(t, icon, client, "Passive")
	eventually(t, func() bool { return len(first.Items()) == 0 && len(second.Items()) == 0 })
	changeStatus(t, icon, client, "NeedsAttention")
	eventually(t, func() bool { return len(first.Items()) == 2 && len(second.Items()) == 2 })

	// Unregistering one object must not remove other objects on the same connection.
	first.emit("StatusNotifierItemUnregistered", items[0].ID)
	eventually(t, func() bool { return len(first.Items()) == 1 && len(second.Items()) == 1 })
	must(t, client.Close())
	eventually(t, func() bool { return len(first.Items()) == 0 && len(second.Items()) == 0 })
	must(t, first.Close())
	// A surviving host takes over a disappeared watcher.
	eventually(t, func() bool {
		var owner string
		err := second.conn.Object(busName, dbus.ObjectPath("/org/freedesktop/DBus")).CallWithContext(ctx, busName+".GetNameOwner", 0, watcherName).Store(&owner)
		return err == nil && owner == second.conn.Names()[0]
	})
	expect(t, first.Start(ctx) != nil, "closed host restarted")
}

func TestPixmapValidation(t *testing.T) {
	for _, value := range []pixmap{{}, {Width: -1, Height: 1}, {Width: 4097, Height: 1}, {Width: 1, Height: 1, Data: []byte{1}}} {
		expect(t, decodePixmap([]pixmap{value}, 2) == nil, "invalid pixmap accepted")
	}
	best := decodePixmap([]pixmap{{Width: 1, Height: 1, Data: []byte{255, 1, 2, 3}}, {Width: 2, Height: 1, Data: []byte{255, 4, 5, 6, 255, 7, 8, 9}}}, 2)
	expect(t, best != nil && best.At(0, 0) == (color.NRGBA{R: 4, G: 5, B: 6, A: 255}), "wrong pixmap chosen")
}

func TestWatcherPropertiesAndInvalidSignals(t *testing.T) {
	host := New(nil, nil, 0)
	props := &watcherProperties{host: host}
	_, err := props.GetAll("bad")
	expect(t, err != nil, "invalid interface accepted")
	_, err = props.Get(watcherName, "bad")
	expect(t, err != nil, "invalid property accepted")
	_, err = props.Get("bad", "bad")
	expect(t, err != nil, "invalid interface accepted")
	expect(t, props.Set(watcherName, "ProtocolVersion", dbus.MakeVariant(1)) != nil, "write accepted")
	_, err = props.Get(watcherName, "ProtocolVersion")
	expect(t, err == nil, "missing protocol version")
	expect(t, stateEntries(reduce(host.store.GetState(), flux.Action{})) != nil, "invalid action broke state")
	host.handleSignal(&dbus.Signal{Name: watcherName + ".StatusNotifierItemRegistered", Body: []interface{}{1}})
	host.ownerChanged([]interface{}{1, 2, 3})
	host.ownerChanged(nil)
	service, path := address("service", "sender")
	expect(t, service == "service" && path == "/StatusNotifierItem", "wrong default address")
	value := host.makeEntry("service", "/Item", "owner", map[string]dbus.Variant{"Id": dbus.MakeVariant("fallback"), "ItemIsMenu": dbus.MakeVariant(true)})
	expect(t, value.Item.Title == "fallback" && value.Menu, "missing title fallback/menu flag")
}
