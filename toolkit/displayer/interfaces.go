package display

import (
	"context"
	"image"

	"github.com/jezek/xgb/xproto"

	"toolkit/render"
)

// Backend abstracts the display server connection.
type Backend interface {
	Init(cfg *Config) error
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

// TooltipSurface presents a transient image outside the content surface.
// Coordinates are surface-local; a nil image dismisses the popup.
type TooltipSurface interface {
	ShowTooltip(img image.Image, x, y int) error
}

// InteractivePopupSurface reports popup-local clicks, including outside clicks.
type InteractivePopupSurface interface {
	SetPopupHandler(func(x, y, button int))
}

// PopupSurface presents a click-controlled popup; a nil image dismisses it.
type PopupSurface interface {
	ShowPopup(img image.Image, x, y int) error
}

// TrayBackend manages the system tray.
type TrayBackend interface {
	Connect(cfg TrayConfig) error
	Start(barWindow xproto.Window) error
	SetIcons(icons []TrayIcon)
	GetIcons() []TrayIcon
	Close() error
}
