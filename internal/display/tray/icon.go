package tray

import (
	"github.com/jezek/xgb/xproto"
)

type IconState int

const (
	IconStateDocking  IconState = iota
	IconStateEmbedded IconState = iota
	IconStateRemoved  IconState = iota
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
