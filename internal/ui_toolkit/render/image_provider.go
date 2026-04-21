package render

import (
	"fmt"
	"image"
)

type DrawableImage interface {
	Image() image.Image
}

type ImageProvider interface {
	GetImage(src string, size int) (DrawableImage, error)
}

type StaticImage struct {
	img image.Image
}

func NewStaticImage(img image.Image) DrawableImage {
	if img == nil {
		return nil
	}
	return &StaticImage{img: img}
}

func (s *StaticImage) Image() image.Image {
	if s == nil {
		return nil
	}
	return s.img
}

type NoopImageProvider struct{}

func (NoopImageProvider) GetImage(src string, size int) (DrawableImage, error) {
	_ = size
	return nil, fmt.Errorf("image not found: %s", src)
}
