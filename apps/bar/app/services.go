package app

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
