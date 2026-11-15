//go:build wayland && x11

package apputil

import display "toolkit/displayer"

func (defaultDepsBuilder) BuildBackend(string) (display.Backend, error) {
	// Deliberately fail compilation rather than silently select a backend.
	return nil, wayland_and_x11_build_tags_are_mutually_exclusive
}
