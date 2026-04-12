package display

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

type FyneBackend struct {
	config *DisplayConfig
	app    fyne.App
	window fyne.Window
}

func NewFyneBackend() *FyneBackend {
	return &FyneBackend{}
}

func (b *FyneBackend) Name() string {
	return "fyne"
}

func (b *FyneBackend) Init(cfg *DisplayConfig) error {
	b.config = cfg
	b.app = app.New()
	b.window = b.app.NewWindow("my_bar")

	b.window.SetFixedSize(true)

	return nil
}

func (b *FyneBackend) CreateBar(opts BarOptions) (BarSurface, error) {
	height := opts.Height
	if height <= 0 {
		height = b.config.Height
	}

	width := opts.Width
	if width <= 0 {
		width = 1920
	}

	b.window.Resize(fyne.NewSize(float32(width), float32(height)))

	surface := &FyneBarSurface{
		window: b.window,
		app:    b.app,
		width:  width,
		height: height,
	}
	return surface, nil
}

func (b *FyneBackend) ProcessEvents() error {
	if b.app != nil {
		b.app.Run()
	}
	return nil
}

func (b *FyneBackend) Close() error {
	if b.window != nil {
		b.window.Close()
	}
	if b.app != nil {
		b.app.Quit()
	}
	return nil
}
