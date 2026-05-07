// Package png provides a PNG-based display backend for headless or test environments.
package png

import (
	display "toolkit/displayer"
	"toolkit/displayer/registry"
)

func init() {
	registry.RegisterBackend(display.DisplayPNG, func() (display.Backend, error) {
		return NewPNGBackend(), nil
	})
}
