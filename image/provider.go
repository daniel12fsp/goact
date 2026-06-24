package image

import (
	stdlibimage "image"
	_ "image/jpeg" // register JPEG decoder
	_ "image/png"  // register PNG decoder
	"os"
	"path/filepath"
	"sync"

	"toolkit/core"
	"toolkit/ferror"
)

// ErrNotCached is returned by Provider.Load when the requested image path
// has not been warmed in the cache.
var ErrNotCached = ferror.Sentinel("image", "GetImage", "not_cached")

// Handle is an opaque reference to a cached image.
// The underlying path is unexported — callers interact only through Provider.
type Handle struct {
	path string
}

// String returns the path associated with this handle.
func (h Handle) String() string { return h.path }

// Provider decodes PNG and JPEG images from disk and caches them.
// Images must be explicitly warmed before use; a cache miss returns
// ErrNotCached. This two-phase design supports deterministic pre-loading
// in performance-sensitive paths.
type Provider struct {
	mu    sync.Mutex
	cache map[string]*cachedImage
}

type cachedImage struct {
	img    stdlibimage.Image
	pixels []byte // premultiplied RGBA
}

// NewProvider returns an empty Provider ready for use.
func NewProvider() *Provider {
	return &Provider{
		cache: make(map[string]*cachedImage),
	}
}

// Warm decodes a PNG or JPEG image from path and caches it.
// Returns immediately if the image is already cached.
// Returns nil on success or a diagnostic error on decode failure.
func (p *Provider) Warm(path string) (err error) {
	p.mu.Lock()
	_, ok := p.cache[path]
	p.mu.Unlock()
	if ok {
		return nil
	}
	f, err := os.Open(filepath.Clean(path))
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()

	img, _, err := stdlibimage.Decode(f)
	if err != nil {
		return err
	}

	bounds := img.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()

	// Convert to RGBA pixel data.
	rgba := make([]byte, w*h*4)
	offset := 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			// RGBA() returns premultiplied 16-bit values; convert to 8-bit.
			rgba[offset+0] = byte(r >> 8)
			rgba[offset+1] = byte(g >> 8)
			rgba[offset+2] = byte(b >> 8)
			rgba[offset+3] = byte(a >> 8)
			offset += 4
		}
	}

	p.mu.Lock()
	p.cache[path] = &cachedImage{
		img:    img,
		pixels: rgba,
	}
	p.mu.Unlock()
	return nil
}

// Load returns a Handle for a previously warmed image.
// Returns ErrNotCached if the image has not been warmed.
func (p *Provider) Load(path string) (Handle, error) {
	p.mu.Lock()
	_, ok := p.cache[path]
	p.mu.Unlock()

	if !ok {
		return Handle{}, ErrNotCached
	}
	return Handle{path: path}, nil
}

// Get returns a PixelImageProvider for pixel-level access to a cached image.
// Returns an error if the handle does not correspond to a cached image.
func (p *Provider) Get(h Handle) (core.PixelImageProvider, error) {
	p.mu.Lock()
	cached, ok := p.cache[h.path]
	p.mu.Unlock()

	if !ok {
		return nil, ErrNotCached
	}

	bounds := cached.img.Bounds()
	return &imagePixels{
		pixels: cached.pixels,
		width:  bounds.Dx(),
		height: bounds.Dy(),
	}, nil
}

// imagePixels implements core.PixelImageProvider.
type imagePixels struct {
	pixels []byte
	width  int
	height int
}

func (ip *imagePixels) Size() (int, int) { return ip.width, ip.height }

func (ip *imagePixels) Pixels() []byte { return ip.pixels }
