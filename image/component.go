package image

import (
	"path/filepath"
	"strings"
	"sync"

	"toolkit/flex"
	"toolkit/ui"
)

// PixelProvider loads pixel data from a source.
// Implementations handle file I/O, decoding, and format specifics.
type PixelProvider interface {
	Load(src string) (pixels []byte, width, height int, err error)
}

// Kind classifies the image format for provider selection.
type Kind int

const (
	KindSVG Kind = iota
	KindPNG
	KindJPEG
)

// DetectKind returns the image kind based on the file extension.
// Returns KindPNG for unrecognized extensions.
func DetectKind(src string) Kind {
	switch {
	case strings.HasSuffix(strings.ToLower(src), ".svg"):
		return KindSVG
	case strings.HasSuffix(strings.ToLower(src), ".png"):
		return KindPNG
	case strings.HasSuffix(strings.ToLower(src), ".jpg"), strings.HasSuffix(strings.ToLower(src), ".jpeg"):
		return KindJPEG
	default:
		return KindPNG
	}
}

// Component is a stateful image component that loads pixels via a provider,
// caches them, and renders a *ui.Node with the pixel data embedded.
// It implements ui.Component.
type Component struct {
	mu       sync.Mutex
	src      string
	kind     Kind
	provider PixelProvider

	pixels []byte
	imgW   int
	imgH   int
	loaded bool

	width  float64 // 0 = auto (from image)
	height float64 // 0 = auto (from image)
}

// Option configures a Component.
type Option func(*Component)

// WithWidth sets the rendered width in pixels. 0 = auto.
func WithWidth(w float64) Option {
	return func(c *Component) { c.width = w }
}

// WithHeight sets the rendered height in pixels. 0 = auto.
func WithHeight(h float64) Option {
	return func(c *Component) { c.height = h }
}

// New creates a Component for the given source and format kind.
// The provider is selected automatically from the kind.
func New(src string, kind Kind, opts ...Option) *Component {
	c := &Component{
		src:  src,
		kind: kind,
	}
	for _, o := range opts {
		o(c)
	}
	c.provider = defaultProvider(kind)
	return c
}

// NewWithProvider creates a Component with an explicit provider.
// Use in tests to inject a fake provider.
func NewWithProvider(src string, provider PixelProvider, opts ...Option) *Component {
	c := &Component{
		src:      src,
		provider: provider,
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// SetProvider replaces the provider and invalidates the cache.
// Use in tests to swap in a fake provider on an already-constructed segment.
func (c *Component) SetProvider(p PixelProvider) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.provider = p
	c.loaded = false
	c.pixels = nil
}

// SetSource changes the image source and invalidates the cache.
// The next render will re-load from the new source.
func (c *Component) SetSource(src string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.src != src {
		c.src = src
		c.loaded = false
		c.pixels = nil
	}
}

// Source returns the current image source path.
func (c *Component) Source() string { return c.src }

// Render returns a *ui.Node for the image.
// Implements ui.Component. The props parameter is unused (Component interface requirement).
func (c *Component) Render(props ui.ComponentProps) *ui.Node {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.loaded && c.provider != nil {
		pixels, w, h, err := c.provider.Load(c.src)
		if err == nil {
			c.pixels = pixels
			c.imgW = w
			c.imgH = h
			c.loaded = true
		}
	}

	srcW, srcH := c.imgW, c.imgH
	displayW, displayH := srcW, srcH
	if c.width > 0 {
		displayW = int(c.width)
	}
	if c.height > 0 {
		displayH = int(c.height)
	}

	n := &ui.Node{Kind: ui.KindImage}
	if displayW > 0 || displayH > 0 {
		n.Item = &flex.Item{Width: float64(displayW), Height: float64(displayH)}
	}
	ip := &ui.ImageProps{
		Source:    c.src,
		Pixels:    c.pixels,
		ImgWidth:  srcW,
		ImgHeight: srcH,
	}
	n.Props = ip
	return n
}

// defaultProvider returns a real provider for the given kind.
func defaultProvider(k Kind) PixelProvider {
	switch k {
	case KindSVG:
		return &svgAdapter{svg: NewSVGProvider()}
	default:
		return &bitmapAdapter{p: NewProvider()}
	}
}

var (
	globalProvider   PixelProvider
	globalProviderMu sync.RWMutex
	assetBaseDir     string
	assetBaseDirMu   sync.RWMutex
)

// SetAssetBaseDir sets the base directory for relative image paths.
// When set, all relative src paths passed to DefaultProvider().Load
// are resolved against this directory. Absolute paths pass through
// unchanged. Call before rendering.
func SetAssetBaseDir(dir string) {
	assetBaseDirMu.Lock()
	defer assetBaseDirMu.Unlock()
	assetBaseDir = dir
}

// SetDefaultProvider sets the global image provider used by ui.Image.
// Call before rendering. Tests call this to inject fake providers.
func SetDefaultProvider(p PixelProvider) {
	globalProviderMu.Lock()
	defer globalProviderMu.Unlock()
	globalProvider = p
}

// compoundProvider loads images of any format, auto-detecting kind
// from the source extension and resolving relative paths against
// the asset base directory.
type compoundProvider struct {
	svg     PixelProvider
	bitmap  PixelProvider
	baseDir string
}

func (p *compoundProvider) Load(src string) ([]byte, int, int, error) {
	resolved := p.resolvePath(src)
	kind := DetectKind(resolved)
	switch kind {
	case KindSVG:
		return p.svg.Load(resolved)
	default:
		return p.bitmap.Load(resolved)
	}
}

func (p *compoundProvider) resolvePath(src string) string {
	if p.baseDir == "" || filepath.IsAbs(src) {
		return src
	}
	return filepath.Join(p.baseDir, src)
}

// DefaultProvider returns the global image provider, or creates a
// compound provider that handles all image formats and resolves
// relative paths against the asset base directory.
func DefaultProvider() PixelProvider {
	globalProviderMu.RLock()
	p := globalProvider
	globalProviderMu.RUnlock()
	if p != nil {
		return p
	}
	assetBaseDirMu.RLock()
	dir := assetBaseDir
	assetBaseDirMu.RUnlock()
	return &compoundProvider{
		svg:     &svgAdapter{svg: NewSVGProvider()},
		bitmap:  &bitmapAdapter{p: NewProvider()},
		baseDir: dir,
	}
}

// NewLoader returns an ImageLoader function for the given PixelProvider.
// The loader auto-detects the image format from the source extension.
func NewLoader(provider PixelProvider) func(src string) ([]byte, int, int, error) {
	if provider == nil {
		return nil
	}
	return func(src string) ([]byte, int, int, error) {
		return provider.Load(src)
	}
}

// svgAdapter wraps SVGProvider to implement PixelProvider.
type svgAdapter struct {
	svg *SVGProvider
}

// NewSVGAdapter creates a PixelProvider backed by an SVGProvider.
func NewSVGAdapter() PixelProvider { return &svgAdapter{svg: NewSVGProvider()} }

func (a *svgAdapter) Load(src string) ([]byte, int, int, error) {
	if err := a.svg.Warm(src); err != nil {
		return nil, 0, 0, err
	}
	h, err := a.svg.Load(src)
	if err != nil {
		return nil, 0, 0, err
	}
	pip, err := a.svg.Get(h)
	if err != nil {
		return nil, 0, 0, err
	}
	iw, ih := pip.Size()
	return pip.Pixels(), iw, ih, nil
}

// bitmapAdapter wraps Provider to implement PixelProvider.
type bitmapAdapter struct {
	p *Provider
}

func (a *bitmapAdapter) Load(src string) ([]byte, int, int, error) {
	if err := a.p.Warm(src); err != nil {
		return nil, 0, 0, err
	}
	h, err := a.p.Load(src)
	if err != nil {
		return nil, 0, 0, err
	}
	pip, err := a.p.Get(h)
	if err != nil {
		return nil, 0, 0, err
	}
	iw, ih := pip.Size()
	return pip.Pixels(), iw, ih, nil
}
