// Package system provides a font.Provider that discovers and loads
// TrueType/OpenType fonts from standard system directories.
//
// Font discovery scans well-known paths on Linux, macOS, and Windows.
// Glyphs are rasterized via golang.org/x/image/font/opentype and returned
// as 8-bit alpha masks compatible with the toolkit's font.Glyph type.
package system

import (
	"image"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"toolkit/ferror"

	gofont "golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"

	tkfont "toolkit/font"
)

// fontDirs returns the standard font directories for the current OS.
func fontDirs() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = ""
	}

	switch runtime.GOOS {
	case "darwin":
		return []string{
			filepath.Join(home, "Library", "Fonts"),
			"/Library/Fonts",
			"/System/Library/Fonts",
		}
	case "windows":
		windir := os.Getenv("WINDIR")
		if windir == "" {
			windir = `C:\Windows`
		}
		return []string{
			filepath.Join(windir, "Fonts"),
			filepath.Join(home, "AppData", "Local", "Microsoft", "Windows", "Fonts"),
		}
	default: // Linux and others
		return []string{
			filepath.Join(home, ".fonts"),
			filepath.Join(home, ".local", "share", "fonts"),
			"/usr/local/share/fonts",
			"/usr/share/fonts",
		}
	}
}

// Provider implements tkfont.Provider by scanning system font directories
// and loading TTF/OTF files on demand.
type Provider struct {
	mu    sync.Mutex
	files map[string][]string // family name (lowercased) -> list of file paths
}

// NewProvider creates a system font provider and immediately scans
// standard font directories for available fonts. The scan is best-effort;
// missing directories are silently skipped.
func NewProvider() *Provider {
	p := &Provider{
		files: make(map[string][]string),
	}
	p.scan()
	return p
}

func (p *Provider) scan() {
	for _, dir := range fontDirs() {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			ext := strings.ToLower(filepath.Ext(e.Name()))
			if ext != ".ttf" && ext != ".otf" {
				continue
			}
			fullPath := filepath.Join(dir, e.Name())
			family := p.readFamilyName(fullPath)
			if family == "" {
				continue
			}
			key := strings.ToLower(family)
			p.files[key] = append(p.files[key], fullPath)
		}
	}
}

// readFamilyName opens a font file and extracts its family name.
// The path always comes from the system font directory scan.
func (p *Provider) readFamilyName(path string) string {
	/* #nosec G304 — path from scanned font directory */
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	f, err := sfnt.Parse(data)
	if err != nil {
		return ""
	}
	name, err := f.Name(nil, sfnt.NameIDFamily)
	if err != nil {
		return ""
	}
	return name
}

// Available returns the list of font family names discovered.
func (p *Provider) Available() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	names := make([]string, 0, len(p.files))
	for k := range p.files {
		names = append(names, k)
	}
	sort.Strings(names)
	return names
}

// Face loads a font face by family name at the given pixel size.
// It returns an error if no font with that family name is available.
func (p *Provider) Face(name string, size float64) (tkfont.Face, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	key := strings.ToLower(name)
	paths, ok := p.files[key]
	if !ok || len(paths) == 0 {
		return nil, ferror.ErrorfWith("font", "OpenFace", nil, "name=%q", name)
	}

	// Try each file for this family until we find one that parses.
	// Paths come from the system font directory scan.
	for _, path := range paths {
		/* #nosec G304 — path from font directory scan */
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		sf, err := sfnt.Parse(data)
		if err != nil {
			continue
		}
		return newFace(data, sf, name, size)
	}
	return nil, ferror.ErrorfWith("font", "OpenFace", nil, "load_failed name=%q", name)
}

// face implements tkfont.Face by wrapping an golang.org/x/image/font.Face.
type face struct {
	raw  []byte      // kept alive for sfnt.Font
	sf   *sfnt.Font  // low-level font data
	gof  gofont.Face // high-level rasterizing face
	name string
	size float64
	buf  *truetypeGlyphBuf
}

type truetypeGlyphBuf struct {
	// GlyphBounds and GlyphAdvance info for the face.
	metrics tkfont.Metrics
}

func newFace(raw []byte, sf *sfnt.Font, name string, size float64) (*face, error) {
	gof, err := opentype.NewFace(sf, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: gofont.HintingNone,
	})
	if err != nil {
		return nil, ferror.Errorf("font", "OpenFace", "NewFace", err)
	}

	m := gof.Metrics()
	buf := &truetypeGlyphBuf{
		metrics: tkfont.Metrics{
			Height:     fixedIntCeil(m.Height),
			Ascent:     fixedIntCeil(m.Ascent),
			Descent:    fixedIntCeil(m.Descent),
			LineHeight: fixedIntCeil(m.Height), // X-height and CapHeight not directly available from golang.org/x/image/font.Metrics; use 0.
		},
	}

	return &face{
		raw:  raw,
		sf:   sf,
		gof:  gof,
		name: name,
		size: size,
		buf:  buf,
	}, nil
}

func (f *face) Name() string            { return f.name }
func (f *face) Size() float64           { return f.size }
func (f *face) Metrics() tkfont.Metrics { return f.buf.metrics }

func (f *face) Kerning(prev, next rune) int {
	k := f.gof.Kern(prev, next)
	return fixedIntCeil(k)
}

func (f *face) Glyph(r rune) *tkfont.Glyph {
	// Get glyph bounds and advance.
	bounds, advance, ok := f.gof.GlyphBounds(r)
	if !ok {
		return nil
	}

	adv := fixedIntCeil(advance)
	if adv < 1 {
		adv = 1
	}

	// Bounding box: compute width/height from bounds.
	minX := bounds.Min.X.Floor()
	minY := bounds.Min.Y.Floor()
	maxX := bounds.Max.X.Ceil()
	maxY := bounds.Max.Y.Ceil()

	w := maxX - minX
	h := maxY - minY

	if w <= 0 || h <= 0 {
		// Zero-area glyph (e.g., space): return glyph with no pixels.
		return &tkfont.Glyph{
			ID:       tkfont.GlyphID(r),
			Width:    w,
			Height:   h,
			Advance:  adv,
			BearingX: minX,
			BearingY: maxY,
		}
	}

	// Get rasterized mask.
	// We request glyph at (0,0) and adjust for bearing in the returned glyph.
	dr, mask, _, _, ok := f.gof.Glyph(fixed.Point26_6{}, r)
	if !ok {
		return nil
	}

	if mask == nil {
		return &tkfont.Glyph{
			ID:       tkfont.GlyphID(r),
			Width:    w,
			Height:   h,
			BearingX: minX,
			BearingY: maxY,
			Advance:  adv,
		}
	}

	// Extract alpha data from the mask image.
	// Note: mask.Bounds() gives the actual pixel region; dr gives the
	// destination rectangle. The mask may be larger or smaller than dr.
	pixels := extractAlphaMask(mask)

	maskW := mask.Bounds().Dx()
	maskH := mask.Bounds().Dy()

	glyph := &tkfont.Glyph{
		ID:       tkfont.GlyphID(r),
		Width:    maskW,
		Height:   maskH,
		BearingX: dr.Min.X,
		BearingY: -dr.Min.Y, // glyph coordinate system: bearingY is distance from baseline to top
		Advance:  adv,
		Pixels:   pixels,
	}

	return glyph
}

// extractAlphaMask extracts 8-bit alpha values from an image.Image mask.
// Iterates over the mask's own Bounds rectangle.
func extractAlphaMask(mask image.Image) []byte {
	b := mask.Bounds()
	w := b.Dx()
	h := b.Dy()
	if w <= 0 || h <= 0 {
		return nil
	}
	pixels := make([]byte, w*h)

	switch m := mask.(type) {
	case *image.Alpha:
		for row := 0; row < h; row++ {
			for col := 0; col < w; col++ {
				pixels[row*w+col] = m.AlphaAt(b.Min.X+col, b.Min.Y+row).A
			}
		}
	case *image.RGBA:
		for row := 0; row < h; row++ {
			for col := 0; col < w; col++ {
				_, _, _, a := m.At(b.Min.X+col, b.Min.Y+row).RGBA()
				pixels[row*w+col] = uint8(a >> 8)
			}
		}
	default:
		for row := 0; row < h; row++ {
			for col := 0; col < w; col++ {
				_, _, _, a := m.At(b.Min.X+col, b.Min.Y+row).RGBA()
				pixels[row*w+col] = uint8(a >> 8)
			}
		}
	}
	return pixels
}

func fixedIntCeil(v fixed.Int26_6) int {
	return int(math.Ceil(float64(v) / 64))
}
