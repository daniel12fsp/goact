package x11

import (
	display "toolkit/displayer"
	"toolkit/displayer/registry"
)

func init() {
	registry.RegisterBackend(display.DisplayX11, func() (display.DisplayBackend, error) {
		return NewX11Backend(), nil
	})
}
