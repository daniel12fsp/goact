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

	"toolkit/log"
)

var (
	// ErrNoFonts is returned when no font files could be located on the system.
	ErrNoFonts = errors.New("no fonts found")
	// ErrFontNotFound is returned when a named font face cannot be resolved.
	ErrFontNotFound = errors.New("font not found")
)

// fontFileSystem abstracts filesystem operations for testability.
type fontFileSystem interface {
	UserHomeDir() (string, error)
	Stat(name string) (os.FileInfo, error)
	Walk(root string, fn filepath.WalkFunc) error
	ReadFile(name string) ([]byte, error)
}

// realFontFS is the default filesystem implementation.
type realFontFS struct{}

func (realFontFS) UserHomeDir() (string, error)                 { return os.UserHomeDir() }
func (realFontFS) Stat(name string) (os.FileInfo, error)        { return os.Stat(name) }
func (realFontFS) Walk(root string, fn filepath.WalkFunc) error { return filepath.Walk(root, fn) }
func (realFontFS) ReadFile(name string) ([]byte, error)         { return os.ReadFile(filepath.Clean(name)) }

type fontManagerImpl struct {
	mu            sync.RWMutex
	fontMap       map[string]string
	defaultFont   string
	faces         map[fontKey]font.Face
	preferredFont string
	fs            fontFileSystem
}

type fontKey struct {
	path string
	size int
}

// PreferredFonts returns the preferred font family order.
// Exposed for FontManager initialization.
func PreferredFonts() []string {
	return []string{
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
}

// FontDirs returns default font search directories.
func FontDirs() []string {
	return []string{
		"/usr/share/fonts",
		"/usr/local/share/fonts",
	}
}

func buildFontSearchDirs(homeDir string) []string {
	dirs := make([]string, 0, len(FontDirs())+2)
	dirs = append(dirs, FontDirs()...)
	if homeDir != "" {
		dirs = append(dirs, filepath.Join(homeDir, ".fonts"))
		dirs = append(dirs, filepath.Join(homeDir, ".local/share/fonts"))
	}
	return dirs
}

// NewFontManager scans standard font directories and returns a FontManager
// resolved to the preferred font family (or the best available fallback).
func NewFontManager(preferredFont string) (FontManager, error) {
	return newFontManagerWithFS(realFontFS{}, preferredFont)
}

func newFontManagerWithFS(fs fontFileSystem, preferredFont string) (FontManager, error) {
	fm := &fontManagerImpl{
		fontMap:       make(map[string]string),
		faces:         make(map[fontKey]font.Face),
		preferredFont: preferredFont,
		fs:            fs,
	}

	fm.scanFontDirs()

	if len(fm.fontMap) == 0 {
		return nil, ErrNoFonts
	}

	log.Info("font: found fonts", "count", len(fm.fontMap))
	for name := range fm.fontMap {
		log.Debug("font: available", "name", name)
	}

	fm.selectDefaultFont()
	log.Info("font: selected default font", "path", fm.defaultFont)

	return fm, nil
}

func (fm *fontManagerImpl) scanFontDirs() {
	homeDir, err := fm.fs.UserHomeDir()
	if err != nil {
		homeDir = ""
	}

	for _, dir := range buildFontSearchDirs(homeDir) {
		if _, err := fm.fs.Stat(dir); os.IsNotExist(err) {
			continue
		}
		if err := fm.scanDir(dir); err != nil {
			log.Error("render: scanDir failed", "dir", dir, "err", err)
		}
	}
}

func (fm *fontManagerImpl) scanDir(dir string) error {
	return fm.fs.Walk(dir, func(path string, info os.FileInfo, err error) error {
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
		fm.fontMap[fontName] = path
		fm.mu.Unlock()

		return nil
	})
}

func (fm *fontManagerImpl) selectDefaultFont() {
	fm.mu.Lock()
	defer fm.mu.Unlock()

	if fm.preferredFont != "" {
		if found := fm.trySetDefaultFont(fm.preferredFont); found {
			log.Info("font: using configured font", "font", fm.preferredFont)
			return
		}
		log.Warn("font: configured font not found", "font", fm.preferredFont)
	}

	for _, preferred := range PreferredFonts() {
		if fm.trySetDefaultFont(preferred) {
			return
		}
	}

	// Fall back to any available font.
	all := make([]string, 0, len(fm.fontMap))
	for _, path := range fm.fontMap {
		all = append(all, path)
	}
	if best, ok := chooseBestFontPath(all); ok {
		fm.defaultFont = best
	}
}

// trySetDefaultFont attempts to select a font matching the preferred name.
// Returns true if a match was found and set as the default.
func (fm *fontManagerImpl) trySetDefaultFont(preferred string) bool {
	lowerPreferred := strings.ToLower(strings.ReplaceAll(preferred, " ", ""))
	matches := make([]string, 0)
	for name, path := range fm.fontMap {
		if strings.Contains(strings.ToLower(name), lowerPreferred) {
			matches = append(matches, path)
		}
	}
	if best, ok := chooseBestFontPath(matches); ok {
		fm.defaultFont = best
		return true
	}
	return false
}

// chooseBestFontPath selects the best font path from a list, preferring "Regular"
// faces for deterministic selection.
func chooseBestFontPath(paths []string) (string, bool) {
	if len(paths) == 0 {
		return "", false
	}
	sort.Strings(paths)
	for _, p := range paths {
		base := strings.ToLower(filepath.Base(p))
		if strings.Contains(base, "regular") && !strings.Contains(base, "bold") {
			return p, true
		}
	}
	// DejaVu and other families name their regular face without a suffix.
	// Prefer that face to the lexicographically earlier "-Bold" variant.
	for _, p := range paths {
		if !strings.Contains(filepath.Base(p), "-") {
			return p, true
		}
	}
	return paths[0], true
}

func (fm *fontManagerImpl) GetFace(size int) (font.Face, error) {
	fm.mu.RLock()
	defaultFont := fm.defaultFont
	fm.mu.RUnlock()

	return fm.GetNamedFace(defaultFont, size)
}

func (fm *fontManagerImpl) GetNamedFace(name string, size int) (font.Face, error) {
	if size <= 0 {
		size = 12
	}

	fm.mu.RLock()
	fontPath, exists := fm.fontMap[strings.ToLower(name)]
	if !exists && name != "" {
		for fontName, path := range fm.fontMap {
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

func (fm *fontManagerImpl) loadFont(path string, size int) (font.Face, error) {
	fontBytes, err := fm.fs.ReadFile(path)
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
		return nil, fmt.Errorf("render: failed to create font face: %w", err)
	}

	key := fontKey{path: path, size: size}
	fm.mu.Lock()
	fm.faces[key] = face
	fm.mu.Unlock()

	return face, nil
}

func (fm *fontManagerImpl) MeasureText(text string, size int) (width, height int, err error) {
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

func (fm *fontManagerImpl) ListFonts() []string {
	fm.mu.RLock()
	defer fm.mu.RUnlock()

	fonts := make([]string, 0, len(fm.fontMap))
	for name := range fm.fontMap {
		fonts = append(fonts, name)
	}
	sort.Strings(fonts)
	return fonts
}

func (fm *fontManagerImpl) Close() error {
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
