//go:build wayland && !x11

package wayland

import "image"

// These interfaces isolate cgo ownership from the backend and permit socket-free tests.
type connection interface {
	ready() bool
	step() error
	events() []inputEvent
	create(id, width, height int, bar, bottom bool, monitor string) (nativeSurface, error)
	close()
}

// popupHost creates an output-local input overlay for click-controlled content.
type popupHost interface {
	createPopup(id int) (nativeSurface, bool, error)
}

type nativeSurface interface {
	configured() bool
	size() (int, int)
	closed() bool
	resize(int, int)
	hide()
	remap()
	present([]byte, int, int) (bool, error)
	inputRegion([]image.Rectangle) error
	destroy()
}

// tooltipHost creates a visual-only overlay tied to its parent output.
type tooltipHost interface {
	createTooltip(id, width, height, x int) (nativeSurface, error)
}

type tooltipPositioner interface {
	positionTooltip(x int)
}

type inputEvent struct {
	kind, id, x, y, button int
	key                    uint32
}
