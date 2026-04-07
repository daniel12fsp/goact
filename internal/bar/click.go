package bar

import (
	"image"
	"sync"

	"my_bar/internal/module"
	"my_bar/internal/render"
)

type ClickHandler struct {
	mu      sync.RWMutex
	regions []render.ClickRegion
	actions map[string]func(payload string) error
}

func NewClickHandler() *ClickHandler {
	return &ClickHandler{
		regions: make([]render.ClickRegion, 0),
		actions: make(map[string]func(payload string) error),
	}
}

func (h *ClickHandler) Register(bounds image.Rectangle, action *module.Action, handler func(payload string) error) {
	if action == nil {
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	h.regions = append(h.regions, render.ClickRegion{
		Bounds: bounds,
		Action: action,
	})
	h.actions[action.Payload] = handler
}

func (h *ClickHandler) RegisterRegion(region render.ClickRegion, handler func(payload string) error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.regions = append(h.regions, region)
	if action, ok := region.Action.(*module.Action); ok {
		h.actions[action.Payload] = handler
	}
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
	for _, region := range h.regions {
		if point.In(region.Bounds) {
			action, ok := region.Action.(*module.Action)
			if !ok {
				continue
			}

			handler, exists := h.actions[action.Payload]
			if exists && handler != nil {
				return handler(action.Payload)
			}

			return nil
		}
	}
	return nil
}

func (h *ClickHandler) GetRegions() []render.ClickRegion {
	h.mu.RLock()
	defer h.mu.RUnlock()

	regions := make([]render.ClickRegion, len(h.regions))
	copy(regions, h.regions)
	return regions
}
