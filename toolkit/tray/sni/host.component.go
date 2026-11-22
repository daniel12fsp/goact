package sni

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/godbus/dbus/v5"
	"toolkit/flux"
	"toolkit/log"
	"toolkit/tray"
)

const (
	watcherName         = "org.kde.StatusNotifierWatcher"
	watcherPath         = dbus.ObjectPath("/StatusNotifierWatcher")
	itemInterface       = "org.kde.StatusNotifierItem"
	propertiesInterface = "org.freedesktop.DBus.Properties"
	busName             = "org.freedesktop.DBus"
)

type entry struct {
	Item    tray.Item
	Service string
	Path    dbus.ObjectPath
	Owner   string
	Menu    bool
	Passive bool
}

// Host supports an existing watcher or provides one when none exists.
type Host struct {
	conn        Connection
	resolver    IconResolver
	size        int
	store       *flux.Store
	mu          sync.Mutex
	cancel      context.CancelFunc
	done        chan struct{}
	signals     chan *dbus.Signal
	ctx         context.Context
	ownsWatcher bool
	closed      bool
}

// New constructs an unstarted host with a dedicated connection.
func New(conn Connection, resolver IconResolver, size int) *Host {
	if size < 1 {
		size = 22
	}
	return &Host{conn: conn, resolver: resolver, size: size, store: flux.NewStore(flux.State{Data: map[string]any{"items": map[string]entry{}}}, reduce)}
}

func reduce(prev flux.State, action flux.Action) flux.State {
	items := make(map[string]entry)
	for id, value := range stateEntries(prev) {
		items[id] = value
	}
	switch value := action.Payload.(type) {
	case entry:
		items[value.Item.ID] = value
	case removeOwner:
		for id, item := range items {
			if item.Owner == string(value) || item.Service == string(value) {
				delete(items, id)
			}
		}
	case removeItem:
		delete(items, string(value))
	}
	return flux.State{Data: map[string]any{"items": items}}
}

// Start installs signal subscriptions before registering with the watcher.
func (h *Host) Start(ctx context.Context) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return fmt.Errorf("toolkit/tray/sni: host is closed")
	}
	if h.cancel != nil {
		return nil
	}
	h.ctx, h.cancel = context.WithCancel(ctx)
	h.signals = make(chan *dbus.Signal, 128)
	h.conn.Signal(h.signals)
	if err := h.subscribe(); err != nil {
		return err
	}
	if err := h.connectWatcher(); err != nil {
		return err
	}
	h.done = make(chan struct{})
	go h.loop()
	return nil
}

func (h *Host) subscribe() error {
	for _, iface := range []string{watcherName, itemInterface, propertiesInterface, busName} {
		if err := h.conn.AddMatchSignal(dbus.WithMatchInterface(iface)); err != nil {
			return failure("subscribe", err)
		}
	}
	return nil
}

func (h *Host) connectWatcher() error {
	reply, err := h.conn.RequestName(watcherName, dbus.NameFlagDoNotQueue)
	if err != nil {
		return failure("request watcher name", err)
	}
	h.ownsWatcher = reply == dbus.RequestNameReplyPrimaryOwner || reply == dbus.RequestNameReplyAlreadyOwner
	if err := h.exportWatcher(); err != nil {
		return err
	}
	names := h.conn.Names()
	if len(names) == 0 {
		return fmt.Errorf("toolkit/tray/sni: connection has no unique name")
	}
	hostName := "org.kde.StatusNotifierHost.goact_" + strings.NewReplacer(":", "", ".", "_").Replace(names[0])
	if _, err := h.conn.RequestName(hostName, dbus.NameFlagDoNotQueue); err != nil {
		return failure("request host name", err)
	}
	// Calling our own exported watcher is safe: godbus dispatches methods separately.
	if err := h.conn.Object(watcherName, watcherPath).CallWithContext(h.ctx, watcherName+".RegisterStatusNotifierHost", 0, hostName).Err; err != nil {
		return failure("register host", err)
	}
	var registered []string
	err = h.conn.Object(watcherName, watcherPath).CallWithContext(h.ctx, propertiesInterface+".Get", 0, watcherName, "RegisteredStatusNotifierItems").Store(&registered)
	// Properties.Get wraps its result in a variant; Store unwraps it.
	if err != nil {
		return failure("discover items", err)
	}
	for _, id := range registered {
		h.refresh(id, "")
	}
	return nil
}

func (h *Host) loop() {
	defer close(h.done)
	defer h.conn.RemoveSignal(h.signals)
	for {
		select {
		case <-h.ctx.Done():
			return
		case signal, ok := <-h.signals:
			if !ok {
				return
			}
			if signal != nil {
				h.handleSignal(signal)
			}
		}
	}
}

func (h *Host) handleSignal(signal *dbus.Signal) {
	switch signal.Name {
	case watcherName + ".StatusNotifierItemRegistered", watcherName + ".StatusNotifierItemUnregistered":
		h.registrationSignal(signal)
	case busName + ".NameOwnerChanged":
		h.ownerChanged(signal.Body)
	default:
		for _, value := range h.entries() {
			if value.Owner == signal.Sender && value.Path == signal.Path {
				h.refresh(value.Item.ID, "")
			}
		}
	}
}

func (h *Host) ownerChanged(body []interface{}) {
	if len(body) != 3 {
		return
	}
	name, ok1 := body[0].(string)
	old, ok2 := body[1].(string)
	next, ok3 := body[2].(string)
	if !ok1 || !ok2 || !ok3 {
		return
	}
	if old != "" {
		h.emitRemovedOwner(name)
		h.store.Dispatch(flux.Action{Type: "remove-owner", Payload: removeOwner(name)})
	}
	if name == watcherName && next == "" {
		if err := h.connectWatcher(); err != nil {
			log.Error("sni: reconnect watcher", "error", err)
		}
	}
}

func (h *Host) emitRemovedOwner(name string) {
	if !h.ownsWatcher {
		return
	}
	for id, value := range h.entries() {
		if value.Owner == name || value.Service == name {
			h.emit("StatusNotifierItemUnregistered", id)
		}
	}
}

type removeOwner string
type removeItem string

func stateEntries(state flux.State) map[string]entry {
	values, ok := state.Data["items"].(map[string]entry)
	if !ok {
		return nil
	}
	return values
}

func (h *Host) entries() map[string]entry { return stateEntries(h.store.GetState()) }

func (h *Host) removeID(id string) {
	h.store.Dispatch(flux.Action{Type: "remove-item", Payload: removeItem(id)})
}

func (h *Host) registrationSignal(signal *dbus.Signal) {
	if len(signal.Body) != 1 {
		return
	}
	id, ok := signal.Body[0].(string)
	if !ok {
		return
	}
	if signal.Name == watcherName+".StatusNotifierItemRegistered" {
		h.refresh(id, "")
	} else {
		h.removeID(id)
	}
}

func (h *Host) exportWatcher() error {
	if !h.ownsWatcher {
		return nil
	}
	if err := h.conn.Export(&watcher{host: h}, watcherPath, watcherName); err != nil {
		return failure("export watcher", err)
	}
	if err := h.conn.Export(&watcherProperties{host: h}, watcherPath, propertiesInterface); err != nil {
		return failure("export properties", err)
	}
	return nil
}

func address(id, sender string) (string, dbus.ObjectPath) {
	if strings.HasPrefix(id, "/") {
		return sender, dbus.ObjectPath(id)
	}
	if at := strings.IndexByte(id, '/'); at >= 0 {
		return id[:at], dbus.ObjectPath(id[at:])
	}
	return id, dbus.ObjectPath("/StatusNotifierItem")
}

func (h *Host) refresh(id, sender string) {
	service, path := address(id, sender)
	if service == "" || !path.IsValid() {
		log.Error("sni: invalid item address", "id", id)
		return
	}
	var owner string
	if err := h.conn.Object(busName, dbus.ObjectPath("/org/freedesktop/DBus")).CallWithContext(h.ctx, busName+".GetNameOwner", 0, service).Store(&owner); err != nil {
		log.Error("sni: resolve item owner", "error", err)
		return
	}
	var props map[string]dbus.Variant
	if err := h.conn.Object(service, path).CallWithContext(h.ctx, propertiesInterface+".GetAll", 0, itemInterface).Store(&props); err != nil {
		log.Error("sni: read item", "error", err)
		return
	}
	value := h.makeEntry(service, path, owner, props)
	h.store.Dispatch(flux.Action{Type: "put", Payload: value})
}

// Items returns visible items in deterministic registration-ID order.
func (h *Host) Items() []tray.Item {
	values := h.entries()
	ids := make([]string, 0, len(values))
	for id, value := range values {
		if !value.Passive {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	items := make([]tray.Item, 0, len(ids))
	for _, id := range ids {
		items = append(items, values[id].Item)
	}
	return items
}

// Activate invokes the item's primary action, or context menu for menu-only items.
func (h *Host) Activate(ctx context.Context, id string, x, y int) error {
	value, ok := h.entries()[id]
	if !ok {
		return fmt.Errorf("toolkit/tray/sni: unknown item %q", id)
	}
	method := "Activate"
	if value.Menu {
		method = "ContextMenu"
	}
	err := h.conn.Object(value.Service, value.Path).CallWithContext(ctx, itemInterface+"."+method, 0, int32(x), int32(y)).Err
	if err != nil {
		return failure("activate", err)
	}
	return nil
}

// Close cancels pending calls, releases bus names and waits for the signal loop.
func (h *Host) Close() error {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return nil
	}
	h.closed = true
	if h.cancel != nil {
		h.cancel()
	}
	done := h.done
	h.mu.Unlock()
	if done != nil {
		<-done
	}
	if err := h.conn.Close(); err != nil {
		return failure("close connection", err)
	}
	return nil
}

func failure(operation string, err error) error {
	wrapped := fmt.Errorf("toolkit/tray/sni: %s: %w", operation, err)
	log.Error("sni: operation failed", "error", wrapped)
	return wrapped
}
