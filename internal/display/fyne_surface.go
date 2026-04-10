package display

import (
	"image"

	"my_bar/internal/render"
)

type FyneBarSurface struct {
	width int
	height int
}

func (s *FyneBarSurface) SetSize(width, height int) error {
	return ErrUnimplemented
}

func (s *FyneBarSurface) SetPosition(x, y int) error {
	return ErrUnimplemented
}

func (s *FyneBarSurface) Show() error {
	return ErrUnimplemented
}

func (s *FyneBarSurface) Hide() error {
	return ErrUnimplemented
}

func (s *FyneBarSurface) Invalidate() error {
	return ErrUnimplemented
}

func (s *FyneBarSurface) Close() error {
	return ErrUnimplemented
}

func (s *FyneBarSurface) Update(img *image.RGBA, regions []render.ClickRegion, clickHandler func(x, y int) error) error {
	return ErrUnimplemented
}

func (s *FyneBarSurface) GetX11Connection() interface{} {
	return nil
}
