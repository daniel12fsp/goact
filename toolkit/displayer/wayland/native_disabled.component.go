//go:build wayland && !x11 && !cgo

package wayland

import "fmt"

func openConnection() (connection, error) {
	return nil, fmt.Errorf("toolkit/displayer/wayland: native backend requires cgo, libwayland-client and xkbcommon")
}
