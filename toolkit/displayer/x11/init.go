package x11

import display "toolkit/displayer"

func init() {
	display.RegisterBackend(display.DisplayX11, func() (display.DisplayBackend, error) {
		return NewX11Backend(), nil
	})
}
