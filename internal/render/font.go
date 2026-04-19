package render

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"

	"my_bar/internal/log"
)

var (
	ErrNoFonts      = errors.New("no fonts found")
	ErrFontNotFound = errors.New("font not found")
)

type FontManager struct {
	mu            sync.RWMutex
	fonts         map[string]string
	defaultFont   string
	faces         map[fontKey]font.Face
	preferredFont string
}

type fontKey struct {
	path string
	size int
}

var preferredFonts = []string{
	"DejaVuSansMono",
	"DejaVu Sans Mono",
	"LiberationMono",
	"Liberation Mono",
	"UbuntuMono",
	"Ubuntu Mono",
	"Courier New",
	"Courier",
	"Monospace",
}

var fontDirs = []string{
	"/usr/share/fonts",
	"/usr/local/share/fonts",
}

func NewFontManager(preferredFont string) (*FontManager, error) {
	fm := &FontManager{
		fonts:         make(map[string]string),
		faces:         make(map[fontKey]font.Face),
		preferredFont: preferredFont,
	}

	if err := fm.scanFontDirs(); err != nil {
		return nil, fmt.Errorf("failed to scan font directories: %w", err)
	}

	if len(fm.fonts) == 0 {
		return nil, ErrNoFonts
	}

	log.Info("font: found fonts", "count", len(fm.fonts))
	for name := range fm.fonts {
		log.Debug("font: available", "name", name)
	}

	fm.selectDefaultFont()
	log.Info("font: selected default font", "path", fm.defaultFont)

	if !fm.hasNerdFont() {
		log.Warn("font: no Nerd Font found - icons may not display correctly")
	} else {
		log.Info("font: Nerd Font detected")
	}

	return fm, nil
}

func (fm *FontManager) scanFontDirs() error {
	homeDir, err := os.UserHomeDir()
	if err == nil {
		fontDirs = append(fontDirs, filepath.Join(homeDir, ".fonts"))
		fontDirs = append(fontDirs, filepath.Join(homeDir, ".local/share/fonts"))
	}

	for _, dir := range fontDirs {
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			continue
		}
		if err := fm.scanDir(dir); err != nil {
			continue
		}
	}

	return nil
}

func (fm *FontManager) scanDir(dir string) error {
	return filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		if ext != ".ttf" && ext != ".otf" {
			return nil
		}

		fontName := strings.TrimSuffix(info.Name(), filepath.Ext(info.Name()))
		fontName = strings.ToLower(fontName)

		fm.mu.Lock()
		fm.fonts[fontName] = path
		fm.mu.Unlock()

		return nil
	})
}

func (fm *FontManager) selectDefaultFont() {
	fm.mu.Lock()
	defer fm.mu.Unlock()

	if fm.preferredFont != "" {
		lowerPreferred := strings.ToLower(strings.ReplaceAll(fm.preferredFont, " ", ""))
		for name, path := range fm.fonts {
			if strings.Contains(strings.ToLower(name), lowerPreferred) {
				fm.defaultFont = path
				log.Info("font: using configured font", "font", fm.preferredFont)
				return
			}
		}
		log.Warn("font: configured font not found", "font", fm.preferredFont)
	}

	for _, preferred := range preferredFonts {
		for name, path := range fm.fonts {
			if strings.Contains(strings.ToLower(name), strings.ToLower(strings.ReplaceAll(preferred, " ", ""))) {
				fm.defaultFont = path
				return
			}
		}
	}

	for _, path := range fm.fonts {
		fm.defaultFont = path
		return
	}
}

// TODO remove hasNerdFont
func (fm *FontManager) hasNerdFont() bool {
	fm.mu.RLock()
	defer fm.mu.RUnlock()

	nerdPatterns := []string{"nerd", "nfd", "nf", "hack", "firacode", "jetbrainsmono", "cascadiacode", "meslo", "symbols"}
	for name := range fm.fonts {
		lowerName := strings.ToLower(name)
		for _, pattern := range nerdPatterns {
			if strings.Contains(lowerName, pattern) {
				return true
			}
		}
	}
	return false
}

func (fm *FontManager) GetFace(size int) (font.Face, error) {
	fm.mu.RLock()
	defaultFont := fm.defaultFont
	fm.mu.RUnlock()

	return fm.GetNamedFace(defaultFont, size)
}

func (fm *FontManager) GetNamedFace(name string, size int) (font.Face, error) {
	if size <= 0 {
		size = 12
	}

	fm.mu.RLock()
	fontPath, exists := fm.fonts[strings.ToLower(name)]
	if !exists && name != "" {
		for fontName, path := range fm.fonts {
			if strings.Contains(strings.ToLower(fontName), strings.ToLower(strings.ReplaceAll(name, " ", ""))) {
				fontPath = path
				exists = true
				break
			}
		}
	}
	if !exists {
		fontPath = fm.defaultFont
	}
	fm.mu.RUnlock()

	if fontPath == "" {
		return nil, ErrFontNotFound
	}

	key := fontKey{path: fontPath, size: size}

	fm.mu.RLock()
	face, exists := fm.faces[key]
	fm.mu.RUnlock()

	if exists {
		return face, nil
	}

	return fm.loadFont(fontPath, size)
}

func (fm *FontManager) loadFont(path string, size int) (font.Face, error) {
	fontBytes, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read font file: %w", err)
	}

	parsedFont, err := opentype.Parse(fontBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse font: %w", err)
	}

	face, err := opentype.NewFace(parsedFont, &opentype.FaceOptions{
		Size:    float64(size),
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create font face: %w", err)
	}

	key := fontKey{path: path, size: size}
	fm.mu.Lock()
	fm.faces[key] = face
	fm.mu.Unlock()

	return face, nil
}

func (fm *FontManager) MeasureText(text string, size int) (width, height int, err error) {
	face, err := fm.GetFace(size)
	if err != nil {
		return 0, 0, err
	}

	metrics := face.Metrics()
	height = (metrics.Ascent + metrics.Descent).Ceil()

	drawer := &font.Drawer{
		Face: face,
	}
	width = drawer.MeasureString(text).Ceil()

	return width, height, nil
}

// TODO remove hasNerdFont
func (fm *FontManager) HasGlyph(text string, size int) bool {
	face, err := fm.GetFace(size)
	if err != nil {
		return false
	}

	for _, r := range text {
		_, ok := face.GlyphAdvance(r)
		if ok {
			return true
		}
	}
	return false
}

func (fm *FontManager) ListFonts() []string {
	fm.mu.RLock()
	defer fm.mu.RUnlock()

	fonts := make([]string, 0, len(fm.fonts))
	for name := range fm.fonts {
		fonts = append(fonts, name)
	}
	sort.Strings(fonts)
	return fonts
}

func (fm *FontManager) Close() error {
	fm.mu.Lock()
	defer fm.mu.Unlock()

	var firstErr error
	for key, face := range fm.faces {
		if err := face.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
		delete(fm.faces, key)
	}

	return firstErr
}
