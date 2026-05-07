package x11

import (
	"sort"

	"github.com/jezek/xgb/xproto"

	displayer "toolkit/displayer"
)

// IconState represents the lifecycle state of a system tray icon.
type IconState int

// Tray icon lifecycle states.
const (
	IconStateDocking IconState = iota
	IconStateEmbedded
	IconStateRemoved
)

const (
	trayIconSize = 24
	traySpacing  = 4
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
		Width:    trayIconSize,
		Height:   trayIconSize,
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

// ToDisplay converts the icon to the displayer package's TrayIcon type.
func (i *TrayIcon) ToDisplay() *displayer.TrayIcon {
	return &displayer.TrayIcon{
		Window:   i.Window,
		Name:     i.Name,
		Width:    i.Width,
		Height:   i.Height,
		State:    displayer.IconState(i.State),
		Priority: i.Priority,
	}
}

// IconList is a sortable list of tray icons ordered by priority.
type IconList []*TrayIcon

func (il IconList) Len() int           { return len(il) }
func (il IconList) Less(i, j int) bool { return il[i].Priority < il[j].Priority }
func (il IconList) Swap(i, j int)      { il[i], il[j] = il[j], il[i] }

// ToDisplayIconList converts an IconList to the displayer package's icon list format.
func ToDisplayIconList(il IconList) []displayer.TrayIcon {
	result := make([]displayer.TrayIcon, len(il))
	for i, icon := range il {
		result[i] = *icon.ToDisplay()
	}
	return result
}

// FromDisplay converts a displayer icon list to an IconList, sorted by priority.
func FromDisplay(il []displayer.TrayIcon) IconList {
	result := make(IconList, 0, len(il))
	for _, icon := range il {
		result = append(result, &TrayIcon{
			Window:   icon.Window,
			Name:     icon.Name,
			Width:    icon.Width,
			Height:   icon.Height,
			State:    IconState(icon.State),
			Priority: icon.Priority,
		})
	}
	sort.Sort(result)
	return result
}
