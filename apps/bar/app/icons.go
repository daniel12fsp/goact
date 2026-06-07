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
	IconRAMSource          = iconPath("ram.svg")
	IconDiskSource         = iconPath("disk.svg")
	IconBatteryCharging    = iconPath("battery-charging.svg")
	IconBatteryDischarging = iconPath("battery-discharging.svg")
	IconBatteryFull        = iconPath("battery-full.svg")
	IconBatteryLow         = iconPath("battery-low.svg")
	IconMicMutedSource     = iconPath("microphone-muted.svg")
	IconMicActiveSource    = iconPath("microphone-active.svg")
	IconErrorSource        = iconPath("error.svg")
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
	IconCPUAlt                = "CPU usage"
	IconVolumeMutedAlt        = "Audio muted"
	IconVolumeLowAlt          = "Volume low"
	IconVolumeMediumAlt       = "Volume medium"
	IconVolumeHighAlt         = "Volume high"
	IconRAMAlt                = "Memory usage"
	IconDiskAlt               = "Disk usage"
	IconBatteryChargingAlt    = "Battery charging"
	IconBatteryDischargingAlt = "Battery discharging"
	IconBatteryFullAlt        = "Battery full"
	IconBatteryLowAlt         = "Battery low"
	IconMicMutedAlt           = "Microphone muted"
	IconMicActiveAlt          = "Microphone active"
	IconErrorAlt              = "Error"
)
