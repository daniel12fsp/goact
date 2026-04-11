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
	return nil
}

func (b *FyneBackend) CreateBar(opts BarOptions) (BarSurface, error) {
	surface := &FyneBarSurface{
		window: b.window,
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
