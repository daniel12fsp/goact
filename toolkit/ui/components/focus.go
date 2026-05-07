package components

import (
	"context"
	"sync"
)

// FocusManager tracks and routes focus to components by window ID.
type FocusManager struct {
	mu      sync.RWMutex
	focused WindowID
}

// NewFocusManager creates a new FocusManager.
func NewFocusManager() *FocusManager {
	return &FocusManager{}
}

// SetFocused sets the focused window.
func (f *FocusManager) SetFocused(id WindowID) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.focused = id
}

// Focused returns the currently focused window.
func (f *FocusManager) Focused() WindowID {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.focused
}

// Clear resets focus to zero.
func (f *FocusManager) Clear() {
	f.SetFocused(0)
}

// RouteKey dispatches a key event to the focused window.
func (f *FocusManager) RouteKey(ev Event, d *Dispatcher) bool {
	if d == nil {
		return false
	}
	target := f.Focused()
	if target == 0 {
		return false
	}
	ev.Target = target
	return d.Dispatch(context.Background(), ev)
}
