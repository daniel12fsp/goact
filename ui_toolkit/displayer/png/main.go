package png

import (
	"context"
	"errors"
	"image"
	"image/png"
	"os"

	"ui_toolkit/automation"
	display "ui_toolkit/displayer"
	"ui_toolkit/render"
)

type pngBackend struct {
	config       *display.DisplayConfig
	surface      *pngBarSurface
	filePath     string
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
	backend *pngBackend
}

func NewPNGBackend() *pngBackend {
	return &pngBackend{}
}

func (b *pngBackend) Name() string {
	return "png"
}

func (b *pngBackend) Init(cfg *display.DisplayConfig) error {
	b.config = cfg
	return nil
}

func (b *pngBackend) CreateBar(opts display.BarOptions) (display.BarSurface, error) {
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

func (b *pngBackend) CreateTrayWindow(opts display.BarOptions) (display.BarSurface, error) {
	return nil, errors.New("tray window not supported in PNG backend")
}

func (b *pngBackend) ProcessEvents(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

func (b *pngBackend) ProcessTrayEvents() error {
	return nil
}

func (b *pngBackend) Close() error {
	if b.closed {
		return nil
	}
	b.closed = true
	return nil
}

func (b *pngBackend) SetClickHandler(handler func(interface{}) error) {
	b.clickHandler = handler
}

func (b *pngBackend) SetKeyHandler(handler func(uint32) error) {
	b.keyHandler = handler
}

func (b *pngBackend) SetRuntime(rt interface {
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

func (b *pngBackend) InjectAction(action automation.Action) error {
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

func (b *pngBackend) GetState(id string) (automation.ComponentState, bool) {
	if b.runtime == nil {
		return automation.ComponentState{}, false
	}
	return b.runtime.GetState(id)
}

func (b *pngBackend) GetAllState() map[string]automation.ComponentState {
	if b.runtime == nil {
		return nil
	}
	return b.runtime.GetAllState()
}

func (b *pngBackend) GetFocused() string {
	if b.runtime == nil {
		return ""
	}
	return b.runtime.GetFocused()
}

func (b *pngBackend) Reset() error {
	if b.runtime == nil {
		return nil
	}
	return b.runtime.Reset()
}

func (b *pngBackend) Render() error {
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

	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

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
