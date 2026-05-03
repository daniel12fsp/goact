package components

import "sync"

var (
	stateChangeDispatchMu sync.RWMutex
	stateChangeDispatchFn func(id string, patch ComponentStatePatch) bool
)

func SetStateChangeDispatcher(fn func(id string, patch ComponentStatePatch) bool) {
	stateChangeDispatchMu.Lock()
	defer stateChangeDispatchMu.Unlock()
	stateChangeDispatchFn = fn
}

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
