package ui

import (
	"my_bar/internal/log"

	dsl "my_bar/internal/ui_toolkit/dsl"
)

type ClickHandler func(dsl.Element) error
type HoverHandler func(dsl.Element) (string, bool)

type EventDispatcher struct {
	windows []WindowInfo
	onClick ClickHandler
	onHover HoverHandler
}

func NewEventDispatcher(onClick ClickHandler, onHover HoverHandler) *EventDispatcher {
	return &EventDispatcher{
		onClick: onClick,
		onHover: onHover,
	}
}

func (d *EventDispatcher) SetWindows(windows []WindowInfo) {
	d.windows = windows
}

func (d *EventDispatcher) HandleButtonPress(x, y int) error {
	log.Debug("ui: HandleButtonPress", "x", x, "y", y, "window_count", len(d.windows))
	for i := len(d.windows) - 1; i >= 0; i-- {
		win := d.windows[i]
		if x >= win.Rect.X && x < win.Rect.X+win.Rect.W &&
			y >= win.Rect.Y && y < win.Rect.Y+win.Rect.H {
			log.Debug("ui: window matched", "rect", win.Rect)
			if cb, ok := win.Element.Props["onClick"]; ok {
				log.Debug("ui: onClick prop found")
				if handler, ok := cb.(func()); ok {
					log.Debug("ui: calling onClick handler (func())")
					handler()
				} else if handlerFn, ok := cb.(func(dsl.Element)); ok {
					log.Debug("ui: calling onClick handler (func(Element))")
					handlerFn(win.Element)
				}
			} else {
				log.Debug("ui: no onClick prop on element")
			}
			return nil
		}
	}
	return nil
}

func (d *EventDispatcher) HandleMotionNotify(x, y int) (string, bool) {
	for i := len(d.windows) - 1; i >= 0; i-- {
		win := d.windows[i]
		if x >= win.Rect.X && x < win.Rect.X+win.Rect.W &&
			y >= win.Rect.Y && y < win.Rect.Y+win.Rect.H {
			if d.onHover != nil {
				return d.onHover(win.Element)
			}
			if tooltip, ok := win.Element.Props["tooltip"].(string); ok && tooltip != "" {
				return tooltip, true
			}
		}
	}
	return "", false
}

func (d *EventDispatcher) GetElementAt(x, y int) *dsl.Element {
	for i := len(d.windows) - 1; i >= 0; i-- {
		win := d.windows[i]
		if x >= win.Rect.X && x < win.Rect.X+win.Rect.W &&
			y >= win.Rect.Y && y < win.Rect.Y+win.Rect.H {
			return &win.Element
		}
	}
	return nil
}
