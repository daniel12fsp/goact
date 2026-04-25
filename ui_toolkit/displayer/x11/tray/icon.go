package x11

import (
	"sort"

	"github.com/jezek/xgb/xproto"

	displayer "ui_toolkit/displayer"
)

type IconState int

const (
	IconStateDocking IconState = iota
	IconStateEmbedded
	IconStateRemoved
)

const (
	trayIconSize = 24
	traySpacing  = 4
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
		Width:    trayIconSize,
		Height:   trayIconSize,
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

type IconList []*TrayIcon

func (il IconList) Len() int           { return len(il) }
func (il IconList) Less(i, j int) bool { return il[i].Priority < il[j].Priority }
func (il IconList) Swap(i, j int)      { il[i], il[j] = il[j], il[i] }

func ToDisplayIconList(il IconList) []displayer.TrayIcon {
	result := make([]displayer.TrayIcon, len(il))
	for i, icon := range il {
		result[i] = *icon.ToDisplay()
	}
	return result
}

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
