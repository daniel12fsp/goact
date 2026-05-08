package components

import "sync"

// ClickHandler manages registered click payloads with thread-safe dispatch.
type ClickHandler struct {
	mu       sync.RWMutex
	handlers map[string]func()
}

// NewClickHandler returns a new ClickHandler.
func NewClickHandler() *ClickHandler {
	return &ClickHandler{handlers: make(map[string]func())}
}

// Register associates a function with a payload string.
func (h *ClickHandler) Register(payload string, fn func()) {
	if h == nil || payload == "" || fn == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.handlers[payload] = fn
}

// Invoke calls the function registered for the given payload synchronously.
//
// Click handling is part of the user input pipeline (click -> focus -> typing). Running
// handlers asynchronously can reorder focus updates relative to subsequent key events.
func (h *ClickHandler) Invoke(payload string) {
	if h == nil || payload == "" {
		return
	}
	h.mu.RLock()
	fn := h.handlers[payload]
	h.mu.RUnlock()
	if fn != nil {
		fn()
	}
}

// Has reports whether a handler is registered for the given payload.
func (h *ClickHandler) Has(payload string) bool {
	if h == nil || payload == "" {
		return false
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	_, ok := h.handlers[payload]
	return ok
}

// Reset clears all registered handlers.
func (h *ClickHandler) Reset() {
	if h == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.handlers = make(map[string]func())
}

var (
	defaultHandlerOnce sync.Once
	defaultHandler     *ClickHandler
)

func getDefaultHandler() *ClickHandler {
	defaultHandlerOnce.Do(func() {
		defaultHandler = NewClickHandler()
	})
	return defaultHandler
}

// RegisterClickHandler registers a function on the default global handler.
func RegisterClickHandler(payload string, fn func()) {
	getDefaultHandler().Register(payload, fn)
}

// InvokeClickHandler invokes the default global handler for the given payload.
func InvokeClickHandler(payload string) {
	getDefaultHandler().Invoke(payload)
}

// HasClickHandler reports whether the default global handler has a payload.
func HasClickHandler(payload string) bool {
	return getDefaultHandler().Has(payload)
}

// ResetClickHandlers resets the default global click handler.
func ResetClickHandlers() {
	getDefaultHandler().Reset()
}
