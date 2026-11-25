package ui

import (
	"image"

	display "toolkit/displayer"
	"toolkit/flux"
	"toolkit/log"
	renderpkg "toolkit/render"
	"toolkit/ui/components"
)

type popupState struct {
	Key     string
	Text    string
	Content func(int) *components.RenderNode
	Offset  int
	X, Y    int
	Regions []renderpkg.ClickRegion
}

// popupState and presentation are serialized by renderMu. State is held in a
// per-runtime Flux store, so opening a calendar on one output cannot affect another.
func (rt *FrameworkRuntime) currentPopup() popupState {
	if rt.popupStore == nil {
		return popupState{}
	}
	state, ok := rt.popupStore.GetState().LastAction.Payload.(popupState)
	if !ok {
		return popupState{}
	}
	return state
}

func (rt *FrameworkRuntime) popupText() string { return rt.currentPopup().Text }

// clickPopup handles only primary clicks. An outside bar click dismisses the
// popup and continues to its ordinary handler; clicking its anchor toggles it.
func (rt *FrameworkRuntime) clickPopup(x, y, button int, regions []renderpkg.ClickRegion) bool {
	if button != 0 && button != 1 {
		return false
	}
	surface, ok := rt.surface.(display.PopupSurface)
	if !ok {
		return false
	}
	rt.renderMu.Lock()
	defer rt.renderMu.Unlock()
	next, x, hit := popupAt(x, y, regions)
	if next.Key == rt.currentPopup().Key {
		next = popupState{}
	}
	if !hit && rt.popupText() == "" {
		return false
	}
	if rt.popupStore == nil {
		rt.popupStore = flux.NewStore(flux.State{}, nil)
	}
	next.X, next.Y = x, y
	if input, ok := rt.surface.(display.InteractivePopupSurface); ok {
		input.SetPopupHandler(rt.popupClick)
	}
	rt.showPopup(next, surface)
	return hit
}

func (rt *FrameworkRuntime) popupClick(x, y, button int) {
	if button != 0 && button != 1 {
		return
	}
	rt.renderMu.Lock()
	defer rt.renderMu.Unlock()
	surface, ok := rt.surface.(display.PopupSurface)
	if !ok {
		return
	}
	state := rt.currentPopup()
	if state.Key == "" {
		return
	}
	if x < 0 || y < 0 {
		rt.showPopup(popupState{}, surface)
		return
	}
	rt.navigatePopup(state, surface, x, y)
}

func (rt *FrameworkRuntime) navigatePopup(state popupState, surface display.PopupSurface, x, y int) {
	for _, region := range state.Regions {
		if !image.Pt(x, y).In(region.Bounds) {
			continue
		}
		switch region.EventPayload {
		case "previous":
			state.Offset--
		case "next":
			state.Offset++
		case "today":
			state.Offset = 0
		case "clear":
			rt.showPopup(popupState{}, surface)
			return
		default:
			continue
		}
		rt.showPopup(state, surface)
		return
	}
}

func (rt *FrameworkRuntime) showPopup(state popupState, surface display.PopupSurface) {
	if state.Content == nil {
		rt.popupStore.Dispatch(flux.Action{Type: "ui/popup", Payload: state})
		rt.presentTransient(state.X, state.Y, state.Text, surface.ShowPopup)
		return
	}
	node := state.Content(state.Offset)
	width, height := rt.canvasRenderer.MeasureNodeDimensions(node)
	// Content owns its panel fill; keep the canvas transparent for rounded
	// corners and compositor-backed translucency.
	bg := &components.RenderColor{}
	fg := &components.RenderColor{R: 241, G: 245, B: 249, A: 255}
	img, regions, err := rt.canvasRenderer.Image([]*components.RenderTree{{Root: node}}, max(1, width), max(1, height), bg, fg, nil)
	if err != nil {
		log.Error("toolkit/ui: render popup", "error", err)
		return
	}
	state.Regions = regions
	rt.popupStore.Dispatch(flux.Action{Type: "ui/popup", Payload: state})
	if err := surface.ShowPopup(img, state.X, state.Y); err != nil {
		log.Error("toolkit/ui: present popup", "error", err)
	}
}

func popupAt(x, y int, regions []renderpkg.ClickRegion) (popupState, int, bool) {
	for i := len(regions) - 1; i >= 0; i-- {
		region := regions[i]
		if region.Popup != "" && image.Pt(x, y).In(region.Bounds) {
			state := popupState{Key: region.ModuleName + ":" + region.EventPayload, Text: region.Popup, Content: region.PopupContent}
			return state, region.Bounds.Min.X + region.Bounds.Dx()/2, true
		}
	}
	return popupState{}, x, false
}
