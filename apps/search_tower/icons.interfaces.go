package searchtower

import (
	"context"
	"image"
)

// IconResolver resolves desktop icon names independently of the display backend.
type IconResolver interface {
	Resolve(name, themePath string, size int) image.Image
}

// ContextIconResolver supports cancelling theme traversal during shutdown.
type ContextIconResolver interface {
	ResolveContext(context.Context, string, string, int) image.Image
}
