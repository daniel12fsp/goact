// Package bar provides bar icons via an embedded SVG/PNG image provider.
package bar

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/color"
	"image/png"

	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"toolkit/ui/components"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"

	"toolkit/render"
)

var (
	//go:embed *.svg
	iconFS embed.FS

	// newStaticImage wraps render.NewStaticImage. Exported as a var so tests can inject mocks.
	newStaticImage = render.NewStaticImage

	// readDir wraps fs.ReadDir. Exported as a var so tests can inject mocks.
	readDir = fs.ReadDir
)

// ImageProvider loads and caches SVG and PNG icons for the bar.
type ImageProvider struct {
	images map[string]map[int]render.DrawableImage
	mu     sync.RWMutex
}

// NewImageProvider creates a new ImageProvider.
func NewImageProvider() *ImageProvider {
	return &ImageProvider{
		images: make(map[string]map[int]render.DrawableImage),
	}
}

// Has reports whether the given image source is available.
func (p *ImageProvider) Has(src string) bool {
	_, err := p.readAsset(src)
	return err == nil
}

// ListAvailable returns the names of all embedded icons.
func (p *ImageProvider) ListAvailable() []string {
	entries, err := readDir(iconFS, ".")
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

// GetImage returns a drawable image for the given source and size.
func (p *ImageProvider) GetImage(src string, size int) (render.DrawableImage, error) {
	if size <= 0 {
		size = 14
	}

	p.mu.RLock()
	if sizes, ok := p.images[src]; ok {
		if img, ok := sizes[size]; ok {
			p.mu.RUnlock()
			return img, nil
		}
	}
	p.mu.RUnlock()

	data, err := p.readAsset(src)
	if err != nil {
		return nil, err
	}

	img, err := decodeImage(data, strings.ToLower(filepath.Ext(src)), size)
	if err != nil {
		return nil, err
	}
	drawable := newStaticImage(img)
	if drawable == nil {
		return nil, fmt.Errorf("failed to decode image: %s", src)
	}

	p.mu.Lock()
	if p.images[src] == nil {
		p.images[src] = make(map[int]render.DrawableImage)
	}
	p.images[src][size] = drawable
	p.mu.Unlock()

	return drawable, nil
}

// GetColoredImage tints embedded module symbols without recoloring external app icons.
func (p *ImageProvider) GetColoredImage(src string, size int, foreground components.RenderColor) (render.DrawableImage, error) {
	drawable, err := p.GetImage(src, size)
	if err != nil {
		return nil, fmt.Errorf("bar/icons: colored image: %w", err)
	}
	if _, err := fs.Stat(iconFS, src); err != nil {
		return drawable, nil
	}
	source := drawable.Image()
	tinted := image.NewNRGBA(source.Bounds())
	for y := source.Bounds().Min.Y; y < source.Bounds().Max.Y; y++ {
		for x := source.Bounds().Min.X; x < source.Bounds().Max.X; x++ {
			_, _, _, alpha := source.At(x, y).RGBA()
			tinted.SetNRGBA(x, y, color.NRGBA{R: foreground.R, G: foreground.G, B: foreground.B, A: uint8(alpha * uint32(foreground.A) / 65535)})
		}
	}
	return render.NewStaticImage(tinted), nil
}

func (p *ImageProvider) readAsset(src string) ([]byte, error) {
	trimmed := strings.TrimSpace(src)
	if trimmed == "" {
		return nil, fmt.Errorf("empty image source")
	}

	embedCandidate := filepath.Base(trimmed)
	if data, err := fs.ReadFile(iconFS, embedCandidate); err == nil {
		return data, nil
	}

	data, err := os.ReadFile(filepath.Clean(trimmed))
	if err != nil {
		return nil, fmt.Errorf("read image %q: %w", src, err)
	}
	return data, nil
}

func decodeImage(data []byte, ext string, size int) (image.Image, error) {
	switch ext {
	case ".svg":
		img := renderSVG(data, size)
		if img == nil {
			return nil, fmt.Errorf("decode svg")
		}
		return img, nil
	case ".png":
		srcImg, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("decode png: %w", err)
		}
		return resizeNearest(srcImg, size, size), nil
	default:
		return nil, fmt.Errorf("unsupported image format %q", ext)
	}
}

func resizeNearest(src image.Image, targetW, targetH int) *image.RGBA {
	if targetW <= 0 || targetH <= 0 {
		targetW = src.Bounds().Dx()
		targetH = src.Bounds().Dy()
	}
	dst := image.NewRGBA(image.Rect(0, 0, targetW, targetH))
	sb := src.Bounds()
	if sb.Dx() == 0 || sb.Dy() == 0 {
		return dst
	}
	for y := 0; y < targetH; y++ {
		sy := sb.Min.Y + (y*sb.Dy())/targetH
		for x := 0; x < targetW; x++ {
			sx := sb.Min.X + (x*sb.Dx())/targetW
			dst.Set(x, y, src.At(sx, sy))
		}
	}
	return dst
}

func renderSVG(svgData []byte, size int) *image.RGBA {
	icon, err := oksvg.ReadIconStream(bytes.NewReader(svgData))
	if err != nil {
		return nil
	}

	w := float64(size)
	h := float64(size)
	icon.SetTarget(0, 0, w, h)

	img := image.NewRGBA(image.Rect(0, 0, size, size))
	scanner := rasterx.NewScannerGV(size, size, img, img.Bounds())
	raster := rasterx.NewDasher(size, size, scanner)

	icon.Draw(raster, 1.0)

	return img
}
