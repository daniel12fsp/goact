// Package services defines service interfaces for the bar application.
package services

import "toolkit/core"

// CPUService provides CPU utilisation readings.
type CPUService interface {
	CPU() (float64, error)
}

// VolumeService provides audio volume readings, mute state, and control.
type VolumeService interface {
	Volume() (level float64, muted bool, err error)
	ToggleMute()
	AdjustVolume(delta float64)
	LaunchMixer()
}

// ClockService provides the current time as a formatted string.
type ClockService interface {
	Now() string
}

// RAMService provides memory usage readings.
type RAMService interface {
	RAM() (usedGB, totalGB float64, pct int, err error)
}

// DiskService provides disk usage readings for a given mount point.
type DiskService interface {
	Disk(mountPoint string) (usedGB, totalGB float64, pct int, err error)
}

// BatteryService provides battery state readings.
// status is one of: "", "Charging", "Discharging", "Full".
type BatteryService interface {
	Battery() (capacity int, status string, err error)
}

// MicService provides microphone volume readings, mute state, and control.
type MicService interface {
	Mic() (level float64, muted bool, err error)
	ToggleMic()
	AdjustMic(delta float64)
	LaunchMixer()
}

// WorkspaceInfo describes a single workspace as reported by a WM.
type WorkspaceInfo struct {
	ID      string
	Name    string
	Focused bool
	Urgent  bool
	Output  string
}

// TrayService provides access to system tray icon state.
type TrayService interface {
	State() core.TrayState
	Icons() []core.TrayIcon
}

// WMService provides workspace management via the window manager.
// Detect returns true when a supported WM is reachable.
// GetWorkspaces returns an error wrapping a transient sentinel when the WM
// is running but temporarily unreachable (e.g. socket reconnection).
type WMService interface {
	Detect() bool
	GetWorkspaces() ([]WorkspaceInfo, error)
	SwitchWorkspace(id string) error
}
