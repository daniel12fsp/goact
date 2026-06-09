package image

import (
	"bytes"
	"image"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"

	"toolkit/core"
	"toolkit/ferror"
)

// ErrSVGNotCached is returned by SVGProvider.Load when the requested SVG path
// has not been warmed in the cache.
var ErrSVGNotCached = ferror.Sentinel("image", "GetSVG", "not_cached")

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
func (p *SVGProvider) Warm(path string) error {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return err
	}
	return p.warmBytes(path, data)
}

func (p *SVGProvider) warmBytes(name string, data []byte) error {
	icon, err := oksvg.ReadIconStream(bytes.NewReader(normalizeSVGCurrentColor(data)), oksvg.IgnoreErrorMode)
	if err != nil {
		return err
	}

	w, h := iconSize(icon)
	if w <= 0 || h <= 0 {
		return ferror.Errorf("image", "RenderSVG", "invalid_viewBox", nil)
	}

	rgba := rasterize(icon, w, h)
	if rgba == nil {
		return ferror.Errorf("image", "RenderSVG", "nil_raster", nil)
	}

	p.mu.Lock()
	p.cache[name] = &cachedSVG{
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
	return p.warmBytes(name, data)
}

func normalizeSVGCurrentColor(data []byte) []byte {
	data = bytes.ReplaceAll(data, []byte("currentColor"), []byte("#ffffff"))
	data = bytes.ReplaceAll(data, []byte("currentcolor"), []byte("#ffffff"))
	return normalizeSVGPathDataAttributes(data)
}

func normalizeSVGPathDataAttributes(data []byte) []byte {
	out := make([]byte, 0, len(data))
	for i := 0; i < len(data); {
		valueStart, valueEnd, ok := svgPathDataAttribute(data, i)
		if !ok {
			out = append(out, data[i])
			i++
			continue
		}

		out = append(out, data[i:valueStart]...)
		out = append(out, normalizeSVGPathData(data[valueStart:valueEnd])...)
		i = valueEnd
	}
	return out
}

func svgPathDataAttribute(data []byte, i int) (valueStart, valueEnd int, ok bool) {
	if i >= len(data) || (data[i] != 'd' && data[i] != 'D') {
		return 0, 0, false
	}
	if i > 0 && !isSVGAttributeBoundary(data[i-1]) {
		return 0, 0, false
	}

	j := i + 1
	for j < len(data) && isSVGWhitespace(data[j]) {
		j++
	}
	if j >= len(data) || data[j] != '=' {
		return 0, 0, false
	}
	j++
	for j < len(data) && isSVGWhitespace(data[j]) {
		j++
	}
	if j >= len(data) || (data[j] != '"' && data[j] != '\'') {
		return 0, 0, false
	}

	quote := data[j]
	valueStart = j + 1
	valueEnd = valueStart
	for valueEnd < len(data) && data[valueEnd] != quote {
		valueEnd++
	}
	if valueEnd >= len(data) {
		return 0, 0, false
	}
	return valueStart, valueEnd, true
}

func normalizeSVGPathData(path []byte) []byte {
	out := make([]byte, 0, len(path)+len(path)/8)
	state := svgPathNumberState{}
	for _, b := range path {
		normalizeSVGPathByte(&out, &state, b)
	}
	return expandImplicitSVGPathCommands(out)
}

type svgPathNumberState struct {
	inNumber       bool
	seenDot        bool
	seenExp        bool
	numberHadDigit bool
}

func (s *svgPathNumberState) reset() {
	s.inNumber = false
	s.seenDot = false
	s.seenExp = false
	s.numberHadDigit = false
}

func normalizeSVGPathByte(out *[]byte, state *svgPathNumberState, b byte) {
	switch {
	case isSVGPathCommand(b):
		normalizeSVGPathCommand(out, state, b)
	case isSVGPathSeparator(b):
		appendSVGPathSeparator(out)
		state.reset()
	case b == '+' || b == '-':
		normalizeSVGPathSign(out, state, b)
	case b >= '0' && b <= '9':
		normalizeSVGPathDigit(out, state, b)
	case b == '.':
		normalizeSVGPathDot(out, state)
	case (b == 'e' || b == 'E') && state.inNumber && !state.seenExp:
		*out = append(*out, b)
		state.seenExp = true
	default:
		*out = append(*out, b)
		state.reset()
	}
}

func normalizeSVGPathCommand(out *[]byte, state *svgPathNumberState, b byte) {
	appendSVGPathSeparator(out)
	*out = append(*out, b, ' ')
	state.reset()
}

func normalizeSVGPathSign(out *[]byte, state *svgPathNumberState, b byte) {
	if state.inNumber && state.seenExp && len(*out) > 0 && ((*out)[len(*out)-1] == 'e' || (*out)[len(*out)-1] == 'E') {
		*out = append(*out, b)
		return
	}
	appendSVGPathSeparator(out)
	*out = append(*out, b)
	state.inNumber = true
	state.seenDot = false
	state.seenExp = false
	state.numberHadDigit = false
}

func normalizeSVGPathDigit(out *[]byte, state *svgPathNumberState, b byte) {
	*out = append(*out, b)
	if !state.inNumber {
		state.inNumber = true
		state.seenDot = false
		state.seenExp = false
	}
	state.numberHadDigit = true
}

func normalizeSVGPathDot(out *[]byte, state *svgPathNumberState) {
	if state.inNumber && state.seenDot {
		appendSVGPathSeparator(out)
		*out = append(*out, '0', '.')
		state.seenExp = false
		state.numberHadDigit = false
		return
	}
	if !state.inNumber {
		appendSVGPathSeparator(out)
		state.inNumber = true
		state.seenExp = false
	}
	if !state.numberHadDigit {
		*out = append(*out, '0')
	}
	*out = append(*out, '.')
	state.seenDot = true
}

func expandImplicitSVGPathCommands(path []byte) []byte {
	tokens := strings.Fields(string(path))
	if len(tokens) == 0 {
		return path
	}

	out := make([]string, 0, len(tokens)+len(tokens)/4)
	currentCmd := byte(0)
	argsSeen := 0
	argCount := 0
	for _, token := range tokens {
		if len(token) == 1 && isSVGPathCommand(token[0]) {
			currentCmd = token[0]
			argsSeen = 0
			argCount = svgPathCommandArgCount(currentCmd)
			out = append(out, token)
			continue
		}

		if currentCmd != 0 && argCount > 0 && argsSeen == argCount {
			repeatedCmd := repeatedSVGPathCommand(currentCmd)
			out = append(out, string(repeatedCmd))
			currentCmd = repeatedCmd
			argsSeen = 0
			argCount = svgPathCommandArgCount(currentCmd)
		}
		out = append(out, token)
		if currentCmd != 0 && argCount > 0 {
			argsSeen++
		}
	}

	return []byte(strings.Join(out, " ") + " ")
}

func repeatedSVGPathCommand(cmd byte) byte {
	switch cmd {
	case 'M':
		return 'L'
	case 'm':
		return 'l'
	default:
		return cmd
	}
}

func svgPathCommandArgCount(cmd byte) int {
	switch cmd {
	case 'Z', 'z':
		return 0
	case 'H', 'h', 'V', 'v':
		return 1
	case 'M', 'm', 'L', 'l', 'T', 't':
		return 2
	case 'S', 's', 'Q', 'q':
		return 4
	case 'C', 'c':
		return 6
	case 'A', 'a':
		return 7
	default:
		return 0
	}
}

func appendSVGPathSeparator(out *[]byte) {
	if len(*out) == 0 || isSVGPathSeparator((*out)[len(*out)-1]) || isSVGPathCommand((*out)[len(*out)-1]) {
		return
	}
	*out = append(*out, ' ')
}

func isSVGAttributeBoundary(b byte) bool {
	return isSVGWhitespace(b) || b == '<' || b == '/'
}

func isSVGWhitespace(b byte) bool {
	return b == ' ' || b == '\n' || b == '\r' || b == '\t'
}

func isSVGPathSeparator(b byte) bool {
	return isSVGWhitespace(b) || b == ','
}

func isSVGPathCommand(b byte) bool {
	switch b {
	case 'M', 'm', 'Z', 'z', 'L', 'l', 'H', 'h', 'V', 'v', 'C', 'c', 'S', 's', 'Q', 'q', 'T', 't', 'A', 'a':
		return true
	default:
		return false
	}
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
