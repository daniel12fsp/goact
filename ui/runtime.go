package ui

import (
	"context"
)

// MountedComponent is an optional interface for components that need
// lifecycle management (e.g. background goroutines, resource acquisition).
// Runtime conversion discovers MountedComponent instances from the render tree,
// mounts each component once per MountScope, and unmounts on shutdown.
type MountedComponent interface {
	Mount(ctx context.Context) error
	Unmount() error
}
