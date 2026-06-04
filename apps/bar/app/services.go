package app

import "time"

// CPUService provides CPU utilisation readings.
type CPUService interface {
	CPU() (float64, error)
}

// VolumeService provides audio volume readings and mute state.
type VolumeService interface {
	Volume() (level float64, muted bool, err error)
}

// ClockService provides the current time as a formatted string.
type ClockService interface {
	Now() string
}

// Default poll intervals for service goroutines.
const (
	DefaultCPUPollInterval    = 2 * time.Second
	DefaultVolumePollInterval = 500 * time.Millisecond
	DefaultClockTickInterval  = 1 * time.Second
)
