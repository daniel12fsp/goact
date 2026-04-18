package bar

import (
	"image"
	"sync"

	"my_bar/internal/bar_components"
	"my_bar/internal/log"
	"my_bar/internal/render"
	"my_bar/internal/ui"
)

type ClickHandler struct {
	mu            sync.RWMutex
	regions       []render.ClickRegion
	moduleActions map[string]func(ev module.UIEvent) bool
}

func NewClickHandler() *ClickHandler {
	return &ClickHandler{
		regions:       make([]render.ClickRegion, 0),
		moduleActions: make(map[string]func(ev module.UIEvent) bool),
	}
}

func (h *ClickHandler) RegisterModule(name string, handler func(ev module.UIEvent) bool) {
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
	for i := len(h.regions) - 1; i >= 0; i-- {
		region := h.regions[i]
		if point.In(region.Bounds) {
			log.Debug("bar: HandleClick region found", "moduleName", region.ModuleName)
			ev := module.UIEvent{Type: module.UIEventButtonPress, X: x, Y: y, Payload: region.EventPayload}

			if region.ModuleName != "" {
				handler, exists := h.moduleActions[region.ModuleName]
				log.Debug("bar: module handler lookup", "moduleName", region.ModuleName, "found", exists)
				if exists && handler != nil {
					if handler(ev) {
						return nil
					}
				}
			}

			if region.EventPayload != "" {
				ui.InvokeClickHandler(region.EventPayload)
				return nil
			}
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

func (h *ClickHandler) GetHandler(key string) func(ev module.UIEvent) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.moduleActions[key]
}
