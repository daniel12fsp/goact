package sni

import (
	"fmt"
	"sort"

	"github.com/godbus/dbus/v5"
	"toolkit/log"
)

type watcher struct{ host *Host }

// RegisterStatusNotifierItem accepts a service name or a sender-relative object path.
func (w *watcher) RegisterStatusNotifierItem(service string, sender dbus.Sender) *dbus.Error {
	bus, path := address(service, string(sender))
	if bus == "" || !path.IsValid() {
		return dbus.NewError("org.freedesktop.DBus.Error.InvalidArgs", []interface{}{"invalid item address"})
	}
	w.host.refresh(service, string(sender))
	id := bus + string(path)
	if _, ok := w.host.entries()[id]; !ok {
		return dbus.NewError("org.freedesktop.DBus.Error.Failed", []interface{}{"cannot read item"})
	}
	w.host.emit("StatusNotifierItemRegistered", id)
	return nil
}

// RegisterStatusNotifierHost announces that a host is available.
func (w *watcher) RegisterStatusNotifierHost(_ string) *dbus.Error {
	w.host.emit("StatusNotifierHostRegistered")
	return nil
}

type watcherProperties struct{ host *Host }

func (p *watcherProperties) values() map[string]dbus.Variant {
	items := p.host.entries()
	ids := make([]string, 0, len(items))
	for id := range items {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return map[string]dbus.Variant{
		"RegisteredStatusNotifierItems":  dbus.MakeVariant(ids),
		"IsStatusNotifierHostRegistered": dbus.MakeVariant(true),
		"ProtocolVersion":                dbus.MakeVariant(int32(0)),
	}
}

// Get implements org.freedesktop.DBus.Properties.Get.
func (p *watcherProperties) Get(iface, property string) (dbus.Variant, *dbus.Error) {
	values, err := p.GetAll(iface)
	if err != nil {
		return dbus.Variant{}, err
	}
	value, ok := values[property]
	if !ok {
		return dbus.Variant{}, dbus.NewError("org.freedesktop.DBus.Error.UnknownProperty", []interface{}{property})
	}
	return value, nil
}

// GetAll implements org.freedesktop.DBus.Properties.GetAll.
func (p *watcherProperties) GetAll(iface string) (map[string]dbus.Variant, *dbus.Error) {
	if iface != watcherName {
		return nil, dbus.NewError("org.freedesktop.DBus.Error.UnknownInterface", []interface{}{iface})
	}
	return p.values(), nil
}

// Set rejects writes to read-only watcher properties.
func (*watcherProperties) Set(_, property string, _ dbus.Variant) *dbus.Error {
	return dbus.NewError("org.freedesktop.DBus.Error.PropertyReadOnly", []interface{}{fmt.Sprintf("%s is read-only", property)})
}

func (h *Host) emit(member string, args ...interface{}) {
	if err := h.conn.Emit(watcherPath, watcherName+"."+member, args...); err != nil {
		log.Error("sni: emit watcher signal", "error", err)
	}
}
