package app

import (
	"path/filepath"
	"runtime"
)

// Icon file path variables resolve to the app assets directory.
var (
	IconCPUSource          = iconPath("cpu.svg")
	IconVolumeMutedSource  = iconPath("volume-muted.svg")
	IconVolumeLowSource    = iconPath("volume-low.svg")
	IconVolumeMediumSource = iconPath("volume-medium.svg")
	IconVolumeHighSource   = iconPath("volume-high.svg")
)

func iconPath(name string) string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return filepath.Join("assets", "icons", name)
	}
	return filepath.Join(filepath.Dir(file), "..", "assets", "icons", name)
}

// Alt text constants for accessibility and fallback rendering.
const (
	IconCPUAlt          = "CPU usage"
	IconVolumeMutedAlt  = "Audio muted"
	IconVolumeLowAlt    = "Volume low"
	IconVolumeMediumAlt = "Volume medium"
	IconVolumeHighAlt   = "Volume high"
)
