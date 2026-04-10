package display

import (
	"errors"
	"os"
)

func DetectDisplay() (string, error) {
	waylandDisplay := os.Getenv("WAYLAND_DISPLAY")
	if waylandDisplay != "" {
		return DisplayWayland, nil
	}

	x11Display := os.Getenv("DISPLAY")
	if x11Display != "" {
		return DisplayX11, nil
	}

	return "", ErrNoDisplay
}

func NewDisplayBackend(displayType string) (DisplayBackend, error) {
	var backend DisplayBackend

	switch displayType {
	case DisplayAuto:
		detected, err := DetectDisplay()
		if err != nil {
			return nil, err
		}
		return NewDisplayBackend(detected)
	case DisplayX11:
		backend = NewX11Backend()
		return backend, nil
	case DisplayWayland:
		backend = NewWaylandBackend()
		return backend, nil
	case DisplayFyne:
		backend = NewFyneBackend()
		return backend, nil
	default:
		return nil, errors.New("unknown display type: " + displayType)
	}
}
