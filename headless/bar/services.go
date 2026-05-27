package bar

import "time"

// CPUService provides CPU utilisation readings.
type CPUService interface {
	// CPU returns the current CPU utilisation as a percentage [0, 100].
	// An error is returned when the platform poll fails.
	CPU() (float64, error)
}

// VolumeService provides audio volume readings and mute state.
type VolumeService interface {
	// Volume returns the current volume level as a percentage [0, 100]
	// and whether the audio is muted.
	Volume() (level float64, muted bool, err error)
}

// ClockService provides the current time as a formatted string.
type ClockService interface {
	// Now returns the current time formatted according to the layout
	// provided at construction (defaults to time.Kitchen).
	Now() string
}

// CPUSnapshot is a deterministic record of a CPU poll.
type CPUSnapshot struct {
	Usage float64
	Error error
}

// VolumeSnapshot is a deterministic record of a volume poll.
type VolumeSnapshot struct {
	Level float64
	Muted bool
	Error error
}

// ClockSnapshot is a deterministic record of a clock tick.
type ClockSnapshot struct {
	Time string
	Now  time.Time
}
