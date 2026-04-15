package bar

import (
	"image"
	"sync"

	"my_bar/internal/log"
	"my_bar/internal/module"
	"my_bar/internal/render"
)

type ClickHandler struct {
	mu            sync.RWMutex
	regions       []render.ClickRegion
	moduleActions map[string]func(action *module.Action) error
}

func NewClickHandler() *ClickHandler {
	return &ClickHandler{
		regions:       make([]render.ClickRegion, 0),
		moduleActions: make(map[string]func(action *module.Action) error),
	}
}

func (h *ClickHandler) RegisterModule(name string, handler func(action *module.Action) error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.moduleActions[name] = handler
}

func (h *ClickHandler) Clear() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.regions = h.regions[:0]
}

func (h *ClickHandler) SetRegions(regions []render.ClickRegion) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.regions = regions
}

func (h *ClickHandler) HandleClick(x, y int) error {
	h.mu.RLock()
	defer h.mu.RUnlock()

	point := image.Pt(x, y)
	log.Debug("bar: HandleClick", "x", x, "y", y, "region_count", len(h.regions))
	for _, region := range h.regions {
		if point.In(region.Bounds) {
			action, ok := region.Action.(*module.Action)
			if !ok {
				continue
			}

			log.Debug("bar: HandleClick region found", "payload", action.Payload, "moduleName", region.ModuleName)

			if region.ModuleName != "" {
				handler, exists := h.moduleActions[region.ModuleName]
				log.Debug("bar: module handler lookup", "moduleName", region.ModuleName, "found", exists)
				if exists && handler != nil {
					return handler(action)
				}
			}

			handler, exists := h.moduleActions[action.Payload]
			log.Debug("bar: payload handler lookup", "payload", action.Payload, "found", exists)
			if exists && handler != nil {
				return handler(action)
			}

			return nil
		}
	}
	log.Debug("bar: no region matched in HandleClick", "x", x, "y", y)
	return nil
}

func (h *ClickHandler) GetRegions() []render.ClickRegion {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.regions
}

func (h *ClickHandler) GetHandler(key string) func(action *module.Action) error {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.moduleActions[key]
}
