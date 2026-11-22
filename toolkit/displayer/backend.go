// Package display provides the display abstraction layer for UI toolkit backends.
package display

import (
	"errors"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

// Display backend type constants.
const (
	DisplayAuto = "auto"
	DisplayX11  = "x11"
	DisplayPNG  = "png"
)

// WindowRole specifies the semantic role of a window for WM hints.
type WindowRole string

// Window role constants used to set _NET_WM_WINDOW_TYPE.
const (
	WindowRoleBar     WindowRole = "bar"
	WindowRoleNormal  WindowRole = "normal"
	WindowRoleDialog  WindowRole = "dialog"
	WindowRoleUtility WindowRole = "utility"
)

// Sentinel errors returned by the display layer.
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

// Position specifies the bar's placement relative to the screen edge.
type Position int

// Bar position constants.
const (
	PositionTop Position = iota
	PositionBottom
	PositionLeft
	PositionRight
)

// BarOptions contains configuration for creating a bar surface.
type BarOptions struct {
	Position   Position
	Height     int
	Width      int
	MonitorID  string
	MonitorX   int
	MonitorY   int
	Background uint32
	// Transparent requests alpha presentation and alpha-derived visible/input shapes.
	Transparent  bool
	TrayWidth    int
	TrayPosition string

	WindowRole   WindowRole
	WindowName   string
	WindowClass  string
	InstanceName string
}

// Config holds backend initialization parameters.
type Config struct {
	Type     string
	Position Position
	Height   int
}

// MonitorInfo describes a physical monitor.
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

// ClickPoint represents a click event on the bar surface.
type ClickPoint struct {
	X      int
	Y      int
	Button int
}

// Tray-related sentinel errors.
var (
	ErrNoX11Connection = errors.New("no X11 display available")
	ErrSelectionFailed = errors.New("failed to acquire system tray selection")
	ErrAlreadyOwned    = errors.New("system tray selection already owned")
)

// DefaultIconSize is the default tray icon size in pixels.
const DefaultIconSize = 24

// DefaultSpacing is the default spacing between tray icons in pixels.
const DefaultSpacing = 4

// IconState represents the lifecycle state of a system tray icon.
type IconState int

// Tray icon lifecycle states.
const (
	IconStateDocking IconState = iota
	IconStateEmbedded
	IconStateRemoved
)

// TrayIcon represents a single icon in the system tray.
type TrayIcon struct {
	Window   xproto.Window
	Name     string
	Width    int
	Height   int
	State    IconState
	Priority int
}

// NewTrayIcon creates a new TrayIcon for the given window.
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

// SetEmbedded marks the icon as successfully embedded in the tray.
func (i *TrayIcon) SetEmbedded() {
	i.State = IconStateEmbedded
}

// SetRemoved marks the icon as removed from the tray.
func (i *TrayIcon) SetRemoved() {
	i.State = IconStateRemoved
}

// IsEmbedded returns true if the icon is in the embedded state.
func (i *TrayIcon) IsEmbedded() bool {
	return i.State == IconStateEmbedded
}

// IsVisible returns true if the icon should be displayed (docking or embedded).
func (i *TrayIcon) IsVisible() bool {
	return i.State == IconStateEmbedded || i.State == IconStateDocking
}

// IconList is a sortable list of tray icons ordered by priority.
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

// TrayConfig holds configuration for initializing a system tray host.
type TrayConfig struct {
	Conn      *xgb.Conn
	Screen    int
	BarWindow xproto.Window
	IconSize  int
	Spacing   int
	BarHeight int
	ForceTake bool
}
