package bar

import (
	"toolkit/apps/bar/app"

	hbar "toolkit/headless/bar"
)

// CPUSegment is a bar segment that displays CPU utilisation.
type CPUSegment = app.CPUSegment

// NewCPUSegment creates a CPUSegment backed by the given service.
func NewCPUSegment(svc hbar.CPUService) *CPUSegment {
	return app.NewCPUSegment(svc)
}
