package display

import (
	"context"
	"image"

	"github.com/jezek/xgb/xproto"

	"ui_toolkit/render"
)

// DisplayBackend abstracts the display server connection.
type DisplayBackend interface {
	Init(cfg *DisplayConfig) error
	CreateBar(opts BarOptions) (BarSurface, error)
	CreateTrayWindow(opts BarOptions) (BarSurface, error)
	ProcessEvents(ctx context.Context) error
	ProcessTrayEvents() error
	Close() error
	Name() string
	SetClickHandler(handler func(interface{}) error)
	SetKeyHandler(handler func(uint32) error)
}

// BarSurface is a rendered surface managed by the display backend.
type BarSurface interface {
	SetSize(width, height int) error
	SetPosition(x, y int) error
	Show() error
	Hide() error
	Invalidate() error
	Close() error
	Update(img image.Image, regions []render.ClickRegion, clickHandler func(x, y int) error, hoverHandler func(x, y int, tooltip string)) error
	GetWidth() int
	GetHeight() int
	GetWindow() any
}

// TrayBackend manages the system tray.
type TrayBackend interface {
	Connect(cfg TrayConfig) error
	Start(barWindow xproto.Window) error
	SetIcons(icons []TrayIcon)
	GetIcons() []TrayIcon
	Close() error
}
