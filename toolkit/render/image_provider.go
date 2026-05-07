package render

import (
	"fmt"
	"image"
)

// StaticImage wraps a fixed image.Image as a DrawableImage.
type StaticImage struct {
	img image.Image
}

// NewStaticImage creates a DrawableImage from the given image. Returns nil when img is nil.
func NewStaticImage(img image.Image) DrawableImage {
	if img == nil {
		return nil
	}
	return &StaticImage{img: img}
}

// Image returns the wrapped image or nil if the receiver is nil.
func (s *StaticImage) Image() image.Image {
	if s == nil {
		return nil
	}
	return s.img
}

// NoopImageProvider always returns an error when asked for an image. It is the
// default provider when no image loading is configured.
type NoopImageProvider struct{}

// GetImage returns an error indicating the image was not found.
func (NoopImageProvider) GetImage(src string, size int) (DrawableImage, error) {
	_ = size
	return nil, fmt.Errorf("image not found: %s", src)
}
