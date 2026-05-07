// Package png provides a PNG-based display backend for headless or test environments.
package png

import (
	"context"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"toolkit/automation"
	display "toolkit/displayer"
	"toolkit/render"
)

// Backend renders bar surfaces to PNG files for headless or CI environments.
type Backend struct {
	config       *display.Config
	surface      *pngBarSurface
	closed       bool
	clickHandler func(interface{}) error
	keyHandler   func(uint32) error
	runtime      interface {
		Click(id string) error
		Type(id string, text string) error
		Focus(id string) error
		Blur() error
		SetState(id string, patch automation.ComponentStatePatch) error
		GetState(id string) (automation.ComponentState, bool)
		GetAllState() map[string]automation.ComponentState
		GetFocused() string
		Reset() error
		RenderFrame(context.Context) error
	}
}

type pngBarSurface struct {
	width   int
	height  int
	x       int
	y       int
	backend *Backend
}

// NewPNGBackend creates a new PNG display backend.
func NewPNGBackend() *Backend {
	return &Backend{}
}

// Name returns the backend identifier string.
func (b *Backend) Name() string {
	return "png"
}

// Init initializes the backend with the given configuration.
func (b *Backend) Init(cfg *display.Config) error {
	b.config = cfg
	return nil
}

// CreateBar creates a new bar surface with the given options.
func (b *Backend) CreateBar(opts display.BarOptions) (display.BarSurface, error) {
	width := opts.Width
	if width <= 0 {
		width = 1920
	}
	height := opts.Height
	if height <= 0 {
		height = 30
	}

	surface := &pngBarSurface{
		width:   width,
		height:  height,
		x:       0,
		y:       0,
		backend: b,
	}
	b.surface = surface
	return surface, nil
}

// CreateTrayWindow always returns an error; tray windows are not supported in PNG mode.
func (b *Backend) CreateTrayWindow(opts display.BarOptions) (display.BarSurface, error) {
	return nil, errors.New("tray window not supported in PNG backend")
}

// ProcessEvents blocks until the context is cancelled.
func (b *Backend) ProcessEvents(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

// ProcessTrayEvents is a no-op in the PNG backend.
func (b *Backend) ProcessTrayEvents() error {
	return nil
}

// Close marks the backend as closed.
func (b *Backend) Close() error {
	if b.closed {
		return nil
	}
	b.closed = true
	return nil
}

// SetClickHandler registers a handler for click events.
func (b *Backend) SetClickHandler(handler func(interface{}) error) {
	b.clickHandler = handler
}

// SetKeyHandler registers a handler for keyboard events.
func (b *Backend) SetKeyHandler(handler func(uint32) error) {
	b.keyHandler = handler
}

// SetRuntime sets the automation runtime that handles injected actions.
func (b *Backend) SetRuntime(rt interface {
	Click(id string) error
	Type(id string, text string) error
	Focus(id string) error
	Blur() error
	SetState(id string, patch automation.ComponentStatePatch) error
	GetState(id string) (automation.ComponentState, bool)
	GetAllState() map[string]automation.ComponentState
	GetFocused() string
	Reset() error
	RenderFrame(context.Context) error
}) {
	b.runtime = rt
}

// InjectAction dispatches an automation action to the runtime.
func (b *Backend) InjectAction(action automation.Action) error {
	if b.runtime == nil {
		return errors.New("no runtime configured")
	}
	switch action.Type {
	case automation.ActionClick:
		return b.runtime.Click(action.ComponentID)
	case automation.ActionTypeText:
		if text, ok := action.Payload.(string); ok {
			return b.runtime.Type(action.ComponentID, text)
		}
		return b.runtime.Type(action.ComponentID, "")
	case automation.ActionFocus:
		return b.runtime.Focus(action.ComponentID)
	case automation.ActionBlur:
		return b.runtime.Blur()
	case automation.ActionSetState:
		if patch, ok := action.Payload.(automation.ComponentStatePatch); ok {
			return b.runtime.SetState(action.ComponentID, patch)
		}
	}
	return nil
}

// GetState returns the automation state for a component.
func (b *Backend) GetState(id string) (automation.ComponentState, bool) {
	if b.runtime == nil {
		return automation.ComponentState{}, false
	}
	return b.runtime.GetState(id)
}

// GetAllState returns all component states from the runtime.
func (b *Backend) GetAllState() map[string]automation.ComponentState {
	if b.runtime == nil {
		return nil
	}
	return b.runtime.GetAllState()
}

// GetFocused returns the ID of the currently focused component.
func (b *Backend) GetFocused() string {
	if b.runtime == nil {
		return ""
	}
	return b.runtime.GetFocused()
}

// Reset resets the automation runtime state.
func (b *Backend) Reset() error {
	if b.runtime == nil {
		return nil
	}
	return b.runtime.Reset()
}

// Render triggers a single frame render on the runtime.
func (b *Backend) Render() error {
	if b.runtime == nil {
		return nil
	}
	return b.runtime.RenderFrame(context.Background())
}

func (s *pngBarSurface) SetSize(width, height int) error {
	s.width = width
	s.height = height
	return nil
}

func (s *pngBarSurface) SetPosition(x, y int) error {
	s.x = x
	s.y = y
	return nil
}

func (s *pngBarSurface) Show() error {
	return nil
}

func (s *pngBarSurface) Hide() error {
	return nil
}

func (s *pngBarSurface) Invalidate() error {
	return nil
}

func (s *pngBarSurface) Close() error {
	return nil
}

func (s *pngBarSurface) Update(img image.Image, regions []render.ClickRegion, clickHandler func(x, y int) error, hoverHandler func(x, y int, tooltip string)) error {
	if img == nil {
		return nil
	}

	const envKey = "UI_TOOLKIT_PNG_OUTPUT"
	const envKeyLegacy = "MY_BAR_PNG_OUTPUT"

	filePath := os.Getenv(envKey)
	if filePath == "" {
		filePath = os.Getenv(envKeyLegacy)
	}
	if filePath == "" {
		filePath = "output.png"
	}

	file, err := os.Create(filepath.Clean(filePath))
	if err != nil {
		return err
	}
	defer func() {
		if cerr := file.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()

	return png.Encode(file, img)
}

func (s *pngBarSurface) GetWidth() int {
	return s.width
}

func (s *pngBarSurface) GetHeight() int {
	return s.height
}

func (s *pngBarSurface) GetWindow() any {
	return nil
}
