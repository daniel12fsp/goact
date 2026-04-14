package ui

type ClickHandler func(Element) error
type HoverHandler func(Element) (string, bool)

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
	for i := len(d.windows) - 1; i >= 0; i-- {
		win := d.windows[i]
		if x >= win.Rect.X && x < win.Rect.X+win.Rect.W &&
			y >= win.Rect.Y && y < win.Rect.Y+win.Rect.H {
			if cb, ok := win.Element.Props["onClick"]; ok {
				if handler, ok := cb.(func()); ok {
					handler()
				} else if handlerFn, ok := cb.(func(Element)); ok {
					handlerFn(win.Element)
				}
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

func (d *EventDispatcher) GetElementAt(x, y int) *Element {
	for i := len(d.windows) - 1; i >= 0; i-- {
		win := d.windows[i]
		if x >= win.Rect.X && x < win.Rect.X+win.Rect.W &&
			y >= win.Rect.Y && y < win.Rect.Y+win.Rect.H {
			return &win.Element
		}
	}
	return nil
}
