//go:build wayland && !x11

package monitor

import (
	"context"
	"os"
	display "toolkit/displayer"
)

// GetMonitors queries Sway exclusively in a Wayland-only build.
func GetMonitors() ([]display.MonitorInfo, error) {
	return NewDetector(NewSwayQuery(os.Getenv("SWAYSOCK"))).GetMonitors(context.Background())
}
