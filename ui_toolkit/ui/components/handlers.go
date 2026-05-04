package components

import "sync"

type ClickHandler struct {
	mu       sync.RWMutex
	handlers map[string]func()
}

func NewClickHandler() *ClickHandler {
	return &ClickHandler{handlers: make(map[string]func())}
}

func (h *ClickHandler) Register(payload string, fn func()) {
	if h == nil || payload == "" || fn == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.handlers[payload] = fn
}

func (h *ClickHandler) Invoke(payload string) {
	if h == nil || payload == "" {
		return
	}
	h.mu.RLock()
	fn := h.handlers[payload]
	h.mu.RUnlock()
	if fn != nil {
		go fn()
	}
}

func (h *ClickHandler) Has(payload string) bool {
	if h == nil || payload == "" {
		return false
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	_, ok := h.handlers[payload]
	return ok
}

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

func RegisterClickHandler(payload string, fn func()) {
	getDefaultHandler().Register(payload, fn)
}

func InvokeClickHandler(payload string) {
	getDefaultHandler().Invoke(payload)
}

func HasClickHandler(payload string) bool {
	return getDefaultHandler().Has(payload)
}

func ResetClickHandlers() {
	getDefaultHandler().Reset()
}
