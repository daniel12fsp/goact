package render

import (
	"bytes"
	"embed"
	"image"
	"image/color"
	"io/fs"
	"sync"

	"fyne.io/fyne/v2"
	"github.com/fyne-io/oksvg"
	"github.com/srwiley/rasterx"
)

//go:embed icons/*.svg
var iconFS embed.FS

type IconProvider struct {
	cache  map[string]fyne.Resource
	images map[string]map[int]*image.RGBA
	mu     sync.RWMutex
}

func NewIconProvider() *IconProvider {
	return &IconProvider{
		cache:  make(map[string]fyne.Resource),
		images: make(map[string]map[int]*image.RGBA),
	}
}

func (p *IconProvider) Get(name string) fyne.Resource {
	p.mu.RLock()
	if res, ok := p.cache[name]; ok {
		p.mu.RUnlock()
		return res
	}
	p.mu.RUnlock()

	data, err := fs.ReadFile(iconFS, "icons/"+name+".svg")
	if err != nil {
		return nil
	}

	res := fyne.NewStaticResource(name+".svg", data)

	p.mu.Lock()
	p.cache[name] = res
	p.mu.Unlock()

	return res
}

func (p *IconProvider) Has(name string) bool {
	_, err := fs.ReadFile(iconFS, "icons/"+name+".svg")
	return err == nil
}

func (p *IconProvider) ListAvailable() []string {
	entries, err := fs.ReadDir(iconFS, "icons")
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name()[:len(e.Name())-4])
	}
	return names
}

func (p *IconProvider) GetImage(name string, size int) image.Image {
	if size <= 0 {
		size = 14
	}

	p.mu.RLock()
	if sizes, ok := p.images[name]; ok {
		if img, ok := sizes[size]; ok {
			p.mu.RUnlock()
			return img
		}
	}
	p.mu.RUnlock()

	data, err := fs.ReadFile(iconFS, "icons/"+name+".svg")
	if err != nil {
		return nil
	}

	img := renderSVG(data, size)
	if img == nil {
		return nil
	}

	p.mu.Lock()
	if p.images[name] == nil {
		p.images[name] = make(map[int]*image.RGBA)
	}
	p.images[name][size] = img
	p.mu.Unlock()

	return img
}

func renderSVG(svgData []byte, size int) *image.RGBA {
	icon, err := oksvg.ReadIconStream(bytes.NewReader(svgData))
	if err != nil {
		return createFallbackImage(size)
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

func createFallbackImage(size int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 255, G: 255, B: 255, A: 255})
		}
	}
	return img
}
