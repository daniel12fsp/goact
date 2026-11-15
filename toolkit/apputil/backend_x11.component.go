//go:build !wayland

package apputil

import (
	"fmt"

	display "toolkit/displayer"
	_ "toolkit/displayer/png" // register PNG display backend
	_ "toolkit/displayer/x11" // register X11 display backend
	"toolkit/log"
)

func (defaultDepsBuilder) BuildBackend(target string) (display.Backend, error) {
	backend, err := display.NewBackend(target)
	if err != nil {
		err = fmt.Errorf("toolkit/apputil: create display backend %q: %w", target, err)
		log.Error("toolkit/apputil: backend creation failed", "error", err)
		return nil, err
	}
	return backend, nil
}
