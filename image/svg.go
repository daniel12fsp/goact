package image

import (
	"bytes"
	"errors"
	"image"
	"os"
	"path/filepath"
	"sync"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"

	"toolkit/core"
)

// ErrSVGNotCached is returned by SVGProvider.Load when the requested SVG path
// has not been warmed in the cache.
var ErrSVGNotCached = errors.New("svg not cached")

// SVGHandle is an opaque reference to a cached SVG rasterisation.
type SVGHandle struct {
	path string
}

// String returns the path associated with this handle.
func (h SVGHandle) String() string { return h.path }

// SVGProvider caches rasterized SVG icons. Callers warm SVG files and
// retrieve pixel data through the core.PixelImageProvider interface.
// This is an isolated extension to the image package — the standard
// Provider handles bitmap formats (PNG/JPEG) only.
type SVGProvider struct {
	mu    sync.Mutex
	cache map[string]*cachedSVG
}

type cachedSVG struct {
	img    image.Image
	pixels []byte // premultiplied RGBA
}

// NewSVGProvider returns an empty SVGProvider ready for use.
func NewSVGProvider() *SVGProvider {
	return &SVGProvider{
		cache: make(map[string]*cachedSVG),
	}
}

// Warm decodes and rasterizes an SVG file at the given path and caches the
// result. The output dimensions are determined by the SVG's intrinsic viewBox
// or width/height attributes. Returns nil on success or a diagnostic error.
func (p *SVGProvider) Warm(path string) (err error) {
	f, err := os.Open(filepath.Clean(path))
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()

	icon, err := oksvg.ReadIconStream(f, oksvg.IgnoreErrorMode)
	if err != nil {
		return err
	}

	w, h := iconSize(icon)
	if w <= 0 || h <= 0 {
		return errors.New("svg has invalid viewBox dimensions")
	}

	rgba := rasterize(icon, w, h)
	if rgba == nil {
		return errors.New("svg rasterization produced nil image")
	}

	p.mu.Lock()
	p.cache[path] = &cachedSVG{
		img:    rgba,
		pixels: rgba.Pix,
	}
	p.mu.Unlock()
	return nil
}

// Load returns a SVGHandle for a previously warmed SVG. Returns
// ErrSVGNotCached if the path has not been warmed.
func (p *SVGProvider) Load(path string) (SVGHandle, error) {
	p.mu.Lock()
	_, ok := p.cache[path]
	p.mu.Unlock()

	if !ok {
		return SVGHandle{}, ErrSVGNotCached
	}
	return SVGHandle{path: path}, nil
}

// Get returns a core.PixelImageProvider for pixel-level access to a cached
// SVG rasterisation. Returns an error if the handle does not correspond to a
// cached SVG.
func (p *SVGProvider) Get(h SVGHandle) (core.PixelImageProvider, error) {
	p.mu.Lock()
	cached, ok := p.cache[h.path]
	p.mu.Unlock()

	if !ok {
		return nil, ErrSVGNotCached
	}

	return &svgPixels{
		pixels: cached.pixels,
		width:  cached.img.Bounds().Dx(),
		height: cached.img.Bounds().Dy(),
	}, nil
}

// svgPixels implements core.PixelImageProvider for cached SVG rasterisations.
type svgPixels struct {
	pixels []byte
	width  int
	height int
}

func (sp *svgPixels) Size() (int, int) { return sp.width, sp.height }

func (sp *svgPixels) Pixels() []byte { return sp.pixels }

// WarmFromBytes decodes and rasterizes an SVG from raw bytes. This is useful
// for tests and embedded resources where the SVG content is available in
// memory rather than on disk. The name parameter is used as the cache key.
func (p *SVGProvider) WarmFromBytes(name string, data []byte) error {
	icon, err := oksvg.ReadIconStream(bytes.NewReader(data), oksvg.IgnoreErrorMode)
	if err != nil {
		return err
	}

	w, h := iconSize(icon)
	if w <= 0 || h <= 0 {
		return errors.New("svg has invalid viewBox dimensions")
	}

	rgba := rasterize(icon, w, h)
	if rgba == nil {
		return errors.New("svg rasterization produced nil image")
	}

	p.mu.Lock()
	p.cache[name] = &cachedSVG{
		img:    rgba,
		pixels: rgba.Pix,
	}
	p.mu.Unlock()
	return nil
}

// iconSize returns the rasterisation dimensions derived from the SVG viewBox.
func iconSize(icon *oksvg.SvgIcon) (int, int) {
	return int(icon.ViewBox.W), int(icon.ViewBox.H)
}

// rasterize renders an SVG icon into an RGBA image at the given dimensions.
func rasterize(icon *oksvg.SvgIcon, w, h int) *image.RGBA {
	icon.SetTarget(0, 0, float64(w), float64(h))
	rgba := image.NewRGBA(image.Rect(0, 0, w, h))
	scanner := rasterx.NewScannerGV(w, h, rgba, rgba.Bounds())
	dasher := rasterx.NewDasher(w, h, scanner)
	icon.Draw(dasher, 1.0)
	return rgba
}

// Compile-time check: svgPixels satisfies core.PixelImageProvider.
var _ core.PixelImageProvider = (*svgPixels)(nil)
