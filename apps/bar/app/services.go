package app

// CPUService provides CPU utilisation readings.
type CPUService interface {
	CPU() (float64, error)
}

// VolumeService provides audio volume readings, mute state, and control.
type VolumeService interface {
	Volume() (level float64, muted bool, err error)
	ToggleMute()
	AdjustVolume(delta float64)
}

// ClockService provides the current time as a formatted string.
type ClockService interface {
	Now() string
}
