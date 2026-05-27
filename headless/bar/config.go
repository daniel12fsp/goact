// Package bar provides headless service contracts and fakes for a status bar.
//
// Contracts live in headless/bar per project convention: headless packages
// define reusable logic, platform implementations are injected via adapters,
// and fakes enable deterministic tests.
package bar

import "time"

// Default values for bar configuration.
const (
	DefaultCPUPollInterval    = 2 * time.Second
	DefaultVolumePollInterval = 500 * time.Millisecond
	DefaultClockTickInterval  = 1 * time.Second
	DefaultPadding            = 1
)

// Config controls bar polling intervals and layout padding.
type Config struct {
	// CPUPollInterval is how often the CPU service is polled.
	CPUPollInterval time.Duration

	// VolumePollInterval is how often the volume service is polled.
	VolumePollInterval time.Duration

	// ClockTickInterval is how often the clock is refreshed.
	ClockTickInterval time.Duration

	// Padding is the number of cells between bar elements.
	Padding int
}

// DefaultConfig returns a Config populated with sane defaults.
func DefaultConfig() Config {
	return Config{
		CPUPollInterval:    DefaultCPUPollInterval,
		VolumePollInterval: DefaultVolumePollInterval,
		ClockTickInterval:  DefaultClockTickInterval,
		Padding:            DefaultPadding,
	}
}
