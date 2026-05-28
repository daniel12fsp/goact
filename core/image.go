package core

// ImageFormat describes the pixel memory layout.
type ImageFormat int

const (
	// ImageRGBA8 is 4 bytes per pixel: R, G, B, A.
	ImageRGBA8 ImageFormat = iota
)

// ImageRef is a handle to a platform-created image.
// The underlying pixel data lives on the GPU or in platform memory.
type ImageRef interface {
	// Size returns the image dimensions in pixels.
	Size() (width, height int)

	// Release frees the underlying GPU or platform resources.
	Release()
}

// ImageData carries raw pixel data for creating an ImageRef.
type ImageData struct {
	Width  int
	Height int
	Format ImageFormat
	Pixels []byte
}

// Valid checks image data consistency.
// For RGBA8, len(Pixels) must equal Width * Height * 4.
func (d ImageData) Valid() bool {
	if d.Width <= 0 || d.Height <= 0 {
		return false
	}
	switch d.Format {
	case ImageRGBA8:
		return len(d.Pixels) == d.Width*d.Height*4
	default:
		return false
	}
}

// PixelImageProvider provides raw pixel access to a decoded image.
// This is a core contract — platform implementations provide access
// to pixel data without requiring a GPU or platform surface.
type PixelImageProvider interface {
	// Size returns the image dimensions in pixels.
	Size() (width, height int)

	// Pixels returns the RGBA pixel data as a flat []byte.
	// Each pixel is 4 bytes: R, G, B, A.
	Pixels() []byte
}

// RasterTarget provides access to the pixel buffer of the most recently
// presented frame. Platform adapters (e.g. headless) implement this to
// expose the rasterised output for test assertions and snapshot capture.
type RasterTarget interface {
	// Image returns the width, height, and RGBA pixel data of the
	// most recently presented frame. The pixel slice is owned by the
	// caller and must not be retained after mutation.
	Image() (width, height int, pixels []byte)
}
