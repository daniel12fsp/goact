package components

import "sync"

var (
	stateChangeDispatchMu sync.RWMutex
	stateChangeDispatchFn func(id string, patch ComponentStatePatch) bool
)

// SetStateChangeDispatcher registers a global dispatcher for component state changes.
func SetStateChangeDispatcher(fn func(id string, patch ComponentStatePatch) bool) {
	stateChangeDispatchMu.Lock()
	defer stateChangeDispatchMu.Unlock()
	stateChangeDispatchFn = fn
}

// DispatchStateChange invokes the registered state change dispatcher for the given
// component id and patch. Returns false if no dispatcher is registered or the id
// is empty.
func DispatchStateChange(id string, patch ComponentStatePatch) bool {
	if id == "" {
		return false
	}
	stateChangeDispatchMu.RLock()
	fn := stateChangeDispatchFn
	stateChangeDispatchMu.RUnlock()
	if fn == nil {
		return false
	}
	return fn(id, patch)
}
