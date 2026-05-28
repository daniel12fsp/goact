package bar

import (
	"toolkit/apps/bar/app"

	hbar "toolkit/headless/bar"
)

// VolumeSegment is a bar segment that displays audio volume.
type VolumeSegment = app.VolumeSegment

// NewVolumeSegment creates a VolumeSegment backed by the given service.
func NewVolumeSegment(svc hbar.VolumeService) *VolumeSegment {
	return app.NewVolumeSegment(svc)
}
