package display

import (
	"errors"
	"image"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"my_bar/internal/render"
)

type FyneBarSurface struct {
	mu           sync.RWMutex
	width        int
	height       int
	content      *fyne.Container
	regions      []render.ClickRegion
	clickHandler func(x, y int) error
	hoverHandler func(x, y int, tooltip string)
	strutManager StrutManager
}

func (s *FyneBarSurface) SetSize(width, height int) error {
	s.width = width
	s.height = height
	return nil
}

func (s *FyneBarSurface) SetPosition(x, y int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.strutManager != nil && y == 0 {
		return s.strutManager.SetDockWindow(s.width, s.height, PositionTop)
	}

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

func (s *FyneBarSurface) Update(img *image.RGBA, regions []render.ClickRegion, clickHandler func(x, y int) error, hoverHandler func(x, y int, tooltip string)) error {
	return errors.New("Update not supported by Fyne backend, use UpdateCanvas")
}

func (s *FyneBarSurface) UpdateCanvas(objects []fyne.CanvasObject, regions []render.ClickRegion, clickHandler func(x, y int) error, hoverHandler func(x, y int, tooltip string)) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.content = container.NewWithoutLayout(objects...)
	s.regions = regions
	s.clickHandler = clickHandler
	s.hoverHandler = hoverHandler
	return nil
}

func (s *FyneBarSurface) GetX11Connection() interface{} {
	return nil
}

func (s *FyneBarSurface) simulateMouseClick(x, y int) error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, region := range s.regions {
		if x >= region.X && x < region.X+region.Width &&
			y >= region.Y && y < region.Y+region.Height {
			if s.clickHandler != nil {
				return s.clickHandler(x, y)
			}
		}
	}

	return nil
}
