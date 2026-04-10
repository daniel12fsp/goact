package display

import (
	"errors"
	"image"

	"fyne.io/fyne/v2"
	"my_bar/internal/render"
)

type FyneBarSurface struct {
	width  int
	height int
}

func (s *FyneBarSurface) SetSize(width, height int) error {
	s.width = width
	s.height = height
	return nil
}

func (s *FyneBarSurface) SetPosition(x, y int) error {
	return nil
}

func (s *FyneBarSurface) Show() error {
	return nil
}

func (s *FyneBarSurface) Hide() error {
	return nil
}

func (s *FyneBarSurface) Invalidate() error {
	return nil
}

func (s *FyneBarSurface) Close() error {
	return nil
}

func (s *FyneBarSurface) Update(img *image.RGBA, regions []render.ClickRegion, clickHandler func(x, y int) error) error {
	return errors.New("Update not supported by Fyne backend, use UpdateCanvas")
}

func (s *FyneBarSurface) UpdateCanvas(objects []fyne.CanvasObject, regions []render.ClickRegion, clickHandler func(x, y int) error) error {
	return nil
}

func (s *FyneBarSurface) GetX11Connection() interface{} {
	return nil
}
