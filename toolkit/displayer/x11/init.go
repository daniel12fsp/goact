package x11

import (
	display "toolkit/displayer"
	"toolkit/displayer/registry"
)

func init() {
	registry.RegisterBackend(display.DisplayX11, func() (display.Backend, error) {
		return newBackend(), nil
	})
}
