package display

import (
	"errors"
	"image"

	"fyne.io/fyne/v2"
	"my_bar/internal/render"
)

const (
	DisplayAuto    = "auto"
	DisplayX11     = "x11"
	DisplayWayland = "wayland"
	DisplayFyne    = "fyne"
)

var (
	ErrNoDisplay       = errors.New("no display server detected")
	ErrBackendNotInit  = errors.New("backend not initialized")
	ErrAlreadyInit     = errors.New("backend already initialized")
	ErrCreateBar       = errors.New("failed to create bar")
	ErrInvalidPosition = errors.New("invalid bar position")
	ErrInvalidHeight   = errors.New("invalid bar height")
	ErrUnimplemented   = errors.New("method not implemented")
)

type Position int

const (
	PositionTop Position = iota
	PositionBottom
	PositionLeft
	PositionRight
)

type BarOptions struct {
	Position  Position
	Height    int
	Width     int
	MonitorID string
}

type DisplayConfig struct {
	Type     string
	Position Position
	Height   int
}

func DefaultDisplayConfig() *DisplayConfig {
	return &DisplayConfig{
		Type:     DisplayAuto,
		Position: PositionTop,
		Height:   30,
	}
}

type DisplayBackend interface {
	Init(cfg *DisplayConfig) error
	CreateBar(opts BarOptions) (BarSurface, error)
	ProcessEvents() error
	Close() error
	Name() string
}

type BarSurface interface {
	SetSize(width, height int) error
	SetPosition(x, y int) error
	Show() error
	Hide() error
	Invalidate() error
	Close() error
	Update(img *image.RGBA, regions []render.ClickRegion, clickHandler func(x, y int) error, hoverHandler func(x, y int, tooltip string)) error
	UpdateCanvas(objects []fyne.CanvasObject, regions []render.ClickRegion, clickHandler func(x, y int) error, hoverHandler func(x, y int, tooltip string)) error
	GetX11Connection() interface{}
}
