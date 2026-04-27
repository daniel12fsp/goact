package display

import (
	"context"
	"errors"
	"image"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"

	"ui_toolkit/render"
)

const (
	DisplayAuto = "auto"
	DisplayX11  = "x11"
	DisplayPNG  = "png"
)

type WindowRole string

const (
	WindowRoleBar     WindowRole = "bar"
	WindowRoleNormal  WindowRole = "normal"
	WindowRoleDialog  WindowRole = "dialog"
	WindowRoleUtility WindowRole = "utility"
)

var (
	ErrNoDisplay       = errors.New("no display server detected")
	ErrBackendNotInit  = errors.New("backend not initialized")
	ErrAlreadyInit     = errors.New("backend already initialized")
	ErrCreateBar       = errors.New("failed to create bar")
	ErrInvalidPosition = errors.New("invalid bar position")
	ErrInvalidHeight   = errors.New("invalid bar height")
	ErrUnimplemented   = errors.New("method not implemented")
	ErrUnknownBackend  = errors.New("unknown display backend")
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
	MonitorX     int
	MonitorY     int
	Background   uint32
	TrayWidth    int
	TrayPosition string

	WindowRole   WindowRole
	WindowName   string
	WindowClass  string
	InstanceName string
}

type DisplayConfig struct {
	Type     string
	Position Position
	Height   int
}

type MonitorInfo struct {
	ID      string
	Name    string
	X       int
	Y       int
	Width   int
	Height  int
	Primary bool
	Scale   float64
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
	SetKeyHandler(handler func(uint32) error)
}

type ClickPoint struct {
	X      int
	Y      int
	Button int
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

var (
	ErrNoX11Connection = errors.New("no X11 display available")
	ErrSelectionFailed = errors.New("failed to acquire system tray selection")
	ErrAlreadyOwned    = errors.New("system tray selection already owned")
)

const DefaultIconSize = 24
const DefaultSpacing = 4

type IconState int

const (
	IconStateDocking IconState = iota
	IconStateEmbedded
	IconStateRemoved
)

type TrayIcon struct {
	Window   xproto.Window
	Name     string
	Width    int
	Height   int
	State    IconState
	Priority int
}

func NewTrayIcon(window xproto.Window) *TrayIcon {
	return &TrayIcon{
		Window:   window,
		Name:     "",
		Width:    DefaultIconSize,
		Height:   DefaultIconSize,
		State:    IconStateDocking,
		Priority: int(window),
	}
}

func (i *TrayIcon) SetEmbedded() {
	i.State = IconStateEmbedded
}

func (i *TrayIcon) SetRemoved() {
	i.State = IconStateRemoved
}

func (i *TrayIcon) IsEmbedded() bool {
	return i.State == IconStateEmbedded
}

func (i *TrayIcon) IsVisible() bool {
	return i.State == IconStateEmbedded || i.State == IconStateDocking
}

type IconList []*TrayIcon

func (il IconList) Len() int {
	return len(il)
}

func (il IconList) Less(i, j int) bool {
	return il[i].Priority < il[j].Priority
}

func (il IconList) Swap(i, j int) {
	il[i], il[j] = il[j], il[i]
}

type TrayConfig struct {
	Conn      *xgb.Conn
	Screen    int
	BarWindow xproto.Window
	IconSize  int
	Spacing   int
	BarHeight int
	ForceTake bool
}

type TrayBackend interface {
	Connect(cfg TrayConfig) error
	Start(barWindow xproto.Window) error
	SetIcons(icons []TrayIcon)
	GetIcons() []TrayIcon
	Close() error
}
