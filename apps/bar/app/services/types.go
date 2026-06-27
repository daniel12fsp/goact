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

// DatePickerService launches the datepicker popup positioned near the datetime
// component. monitorX/Y/W/H identify the display where the bar was clicked.
type DatePickerService interface {
	LaunchDatePicker(monitorX, monitorY, monitorW, monitorH int) error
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

// NotificationService provides notification counts and launches the notification viewer.
type NotificationService interface {
	Count() (total, critical int, err error)
	LaunchViewer() error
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
	Count() int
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

// MonitorInfo describes a connected display output.
type MonitorInfo struct {
	// ID is the stable output identifier (e.g. RandR output name: "eDP-1").
	ID string
	// Name is the human-readable monitor name.
	Name string
	// X, Y are the offset of this monitor within the virtual screen.
	X, Y int
	// W, H are the pixel dimensions of this monitor.
	W, H int
	// Primary is true when this monitor is the primary output.
	Primary bool
}

// MonitorService provides connected display information and change notification.
// OnChange returns a channel that receives when monitors are connected or disconnected.
// The channel never closes; the caller should stop reading after Unmount.
type MonitorService interface {
	Monitors() ([]MonitorInfo, error)
	OnChange() <-chan struct{}
}
