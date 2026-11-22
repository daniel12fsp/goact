package searchtower

import "image"

// IconResolver resolves desktop icon names independently of the display backend.
type IconResolver interface {
	Resolve(name, themePath string, size int) image.Image
}
