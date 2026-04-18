package display

import (
	"context"
	"errors"
	"image"

	"my_bar/internal/render"
)

const (
	DisplayAuto = "auto"
	DisplayX11  = "x11"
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
	Position     Position
	Height       int
	Width        int
	MonitorID    string
	Background   uint32
	TrayWidth    int
	TrayPosition string
}

type DisplayConfig struct {
	Type     string
	Position Position
	Height   int
}

func DefaultDisplayConfig() *DisplayConfig {
	return &DisplayConfig{
		Type:     DisplayX11,
		Position: PositionTop,
		Height:   30,
	}
}

type DisplayBackend interface {
	Init(cfg *DisplayConfig) error
	CreateBar(opts BarOptions) (BarSurface, error)
	CreateTrayWindow(opts BarOptions) (BarSurface, error)
	ProcessEvents(ctx context.Context) error
	ProcessTrayEvents() error
	Close() error
	Name() string
	SetClickHandler(handler func(interface{}) error)
}

type ClickPoint struct {
	X int
	Y int
}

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
