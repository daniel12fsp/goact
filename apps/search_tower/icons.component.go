package searchtower

import (
	"image"
	"image/color"
	"image/draw"
	"sync"

	"toolkit/render"
)

type iconKey struct {
	name string
	size int
}

// IconProvider caches themed desktop icons, including a deterministic fallback.
// The resolver and its search roots are injected by the application entry point.
type IconProvider struct {
	resolver IconResolver
	mu       sync.Mutex
	cache    map[iconKey]render.DrawableImage
}

// NewIconProvider constructs a backend-independent desktop icon provider.
func NewIconProvider(resolver IconResolver) *IconProvider {
	return &IconProvider{resolver: resolver, cache: make(map[iconKey]render.DrawableImage)}
}

// GetImage resolves a desktop icon once per requested size. A missing icon is an
// expected condition, not a rendering error; use the same fallback on all backends.
func (p *IconProvider) GetImage(name string, size int) (render.DrawableImage, error) {
	if size <= 0 {
		size = 20
	}
	key := iconKey{name: name, size: size}
	p.mu.Lock()
	defer p.mu.Unlock()
	if cached, ok := p.cache[key]; ok {
		return cached, nil
	}
	var img image.Image
	if p.resolver != nil {
		img = p.resolver.Resolve(name, "", size)
	}
	if img == nil {
		img = fallbackIcon(size)
	}
	drawable := render.NewStaticImage(img)
	p.cache[key] = drawable
	return drawable, nil
}

func fallbackIcon(size int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{R: 69, G: 151, B: 218, A: 255}), image.Point{}, draw.Src)
	inset := max(1, size/5)
	window := image.Rect(inset, inset, size-inset, size-inset)
	draw.Draw(img, window, image.NewUniform(color.RGBA{R: 213, G: 232, B: 246, A: 255}), image.Point{}, draw.Src)
	return img
}
