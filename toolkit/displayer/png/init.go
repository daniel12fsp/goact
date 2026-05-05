package png

import display "toolkit/displayer"

func init() {
	display.RegisterBackend(display.DisplayPNG, func() (display.DisplayBackend, error) {
		return NewPNGBackend(), nil
	})
}
