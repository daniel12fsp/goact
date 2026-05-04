// Package displayfactory provides display backend creation with auto-detection.
package displayfactory

import (
	"errors"

	display "ui_toolkit/displayer"
	"ui_toolkit/displayer/png"
	"ui_toolkit/displayer/x11"
)

// NewDisplayBackend creates a display backend for the given target (e.g., "x11", "png", "auto").
func NewDisplayBackend(target string) (display.DisplayBackend, error) {
	switch target {
	case display.DisplayAuto:
		detected, err := display.DetectDisplay()
		if err != nil {
			return nil, errors.New("auto detect failed: no display detected")
		}
		return NewDisplayBackend(detected)
	case display.DisplayX11:
		return x11.NewX11Backend(), nil
	case display.DisplayPNG:
		return png.NewPNGBackend(), nil
	default:
		return nil, errors.New("unknown display backend: " + target)
	}
}
