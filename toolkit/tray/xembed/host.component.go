package xembed

import (
	"context"
	"fmt"
	"strconv"

	"toolkit/log"
	"toolkit/tray"
)

// Host exposes native XEmbed windows through the same lifecycle as SNI.
// The X server draws the icons and delivers pointer events to embedded clients.
type Host struct{ native NativeHost }

// New wraps an initialized native host without acquiring its selection yet.
func New(native NativeHost) *Host { return &Host{native: native} }

// Start acquires the tray selection after the caller has installed event routing.
func (h *Host) Start(_ context.Context) error {
	if err := h.native.AcquireSelection(); err != nil {
		return wrap("acquire selection", err)
	}
	return nil
}

// Items snapshots native windows; images are nil because X11 draws them.
func (h *Host) Items() []tray.Item {
	icons := h.native.GetIcons()
	items := make([]tray.Item, len(icons))
	for i, icon := range icons {
		items[i] = tray.Item{ID: strconv.FormatUint(uint64(icon.Window), 10), Title: icon.Name}
	}
	return items
}

// Activate is a no-op: the X server routes clicks directly to embedded windows.
func (*Host) Activate(context.Context, string, int, int) error { return nil }

// Close releases the selection and embedded native windows.
func (h *Host) Close() error {
	if err := h.native.Close(); err != nil {
		return wrap("close", err)
	}
	return nil
}

// SetXOffset positions embedded windows relative to their parent bar.
func (h *Host) SetXOffset(offset int) { h.native.SetXOffset(offset) }

// SetSpacing changes native icon placement.
func (h *Host) SetSpacing(spacing int) { h.native.SetSpacing(spacing) }

func wrap(operation string, err error) error {
	wrapped := fmt.Errorf("toolkit/tray/xembed: %s: %w", operation, err)
	log.Error("xembed: operation failed", "error", wrapped)
	return wrapped
}
