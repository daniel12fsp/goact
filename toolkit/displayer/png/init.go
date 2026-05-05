package png

import (
	display "toolkit/displayer"
	"toolkit/displayer/registry"
)

func init() {
	registry.RegisterBackend(display.DisplayPNG, func() (display.DisplayBackend, error) {
		return NewPNGBackend(), nil
	})
}
