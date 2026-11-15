//go:build wayland && !x11

package apputil

import (
	"fmt"

	display "toolkit/displayer"
	"toolkit/displayer/png"
	"toolkit/displayer/wayland"
	"toolkit/log"
)

func (defaultDepsBuilder) BuildBackend(target string) (display.Backend, error) {
	switch target {
	case "", display.DisplayAuto, "wayland":
		return wayland.NewBackend(), nil
	case display.DisplayPNG:
		return png.NewPNGBackend(), nil
	default:
		err := fmt.Errorf("toolkit/apputil: display backend %q unavailable in wayland build (supported: auto, wayland, png; x11 requires a build without wayland)", target)
		log.Error("toolkit/apputil: backend creation failed", "error", err)
		return nil, err
	}
}
