package components

import (
	"context"
	"sync"
)

type FocusManager struct {
	mu           sync.RWMutex
	focused      WindowID
	stateHubFunc func() string
}

func NewFocusManager() *FocusManager {
	return &FocusManager{}
}

func (f *FocusManager) SetStateHubCallback(cb func() string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stateHubFunc = cb
}

func (f *FocusManager) SetFocused(id WindowID) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.focused = id
}

func (f *FocusManager) Focused() WindowID {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.focused
}

func (f *FocusManager) Clear() {
	f.SetFocused(0)
}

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
