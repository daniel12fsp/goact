package display

import (
	"errors"
	"image"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver"
	"image/color"
	"my_bar/internal/render"
)

type FyneBarSurface struct {
	mu               sync.RWMutex
	width            int
	height           int
	window           fyne.Window
	app              fyne.App
	content          *fyne.Container
	regions          []render.ClickRegion
	clickHandler     func(x, y int) error
	hoverHandler     func(x, y int, tooltip string)
	hoverTimer       *time.Timer
	currentRegion    *render.ClickRegion
	tooltipContainer *fyne.Container
	tooltipLabel     *canvas.Text
	tooltipBg        *canvas.Rectangle
}

func (s *FyneBarSurface) runOnUIThread(f func()) {
	if s.app != nil {
		fyne.DoAndWait(f)
	} else {
		f()
	}
}

func (s *FyneBarSurface) SetSize(width, height int) error {
	s.mu.Lock()
	s.width = width
	s.height = height
	window := s.window
	s.mu.Unlock()

	if window != nil {
		s.runOnUIThread(func() {
			window.Resize(fyne.NewSize(float32(width), float32(height)))
		})
	}

	return nil
}

func (s *FyneBarSurface) SetPosition(x, y int) error {
	return nil
}

func (s *FyneBarSurface) Show() error {
	s.mu.RLock()
	window := s.window
	s.mu.RUnlock()

	if window != nil {
		SafeShow(window)
	}

	return nil
}

func SafeShow(w fyne.Window) {
	w.Show()
}

func (s *FyneBarSurface) Hide() error {
	s.mu.RLock()
	window := s.window
	s.mu.RUnlock()

	if window != nil {
		s.runOnUIThread(func() {
			window.Hide()
		})
	}

	return nil
}

func (s *FyneBarSurface) Invalidate() error {
	s.mu.RLock()
	content := s.content
	window := s.window
	s.mu.RUnlock()

	if content != nil && window != nil {
		s.runOnUIThread(func() {
			canvas.Refresh(content)
		})
	}

	return nil
}

func (s *FyneBarSurface) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.hoverTimer != nil {
		s.hoverTimer.Stop()
	}

	return nil
}

func (s *FyneBarSurface) UpdateCanvas(objects []fyne.CanvasObject, regions []render.ClickRegion, clickHandler func(x, y int) error, hoverHandler func(x, y int, tooltip string)) error {
	s.mu.Lock()
	s.regions = regions
	s.clickHandler = clickHandler
	s.hoverHandler = hoverHandler
	width := s.width
	height := s.height
	s.mu.Unlock()

	s.runOnUIThread(func() {
		s.mu.Lock()
		s.content = container.NewWithoutLayout(objects...)
		s.content.Resize(fyne.NewSize(float32(width), float32(height)))
		window := s.window
		s.mu.Unlock()

		if window != nil {
			window.SetContent(s.content)
		}
	})

	return nil
}

func (s *FyneBarSurface) GetWindow() any {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.window == nil {
		return nil
	}

	nativeWin, ok := s.window.(driver.NativeWindow)
	if !ok {
		return nil
	}

	var windowID uintptr
	nativeWin.RunNative(func(ctx any) {
		if x11Ctx, ok := ctx.(driver.X11WindowContext); ok {
			windowID = x11Ctx.WindowHandle
		}
	})

	if windowID == 0 {
		return nil
	}

	return windowID
}

func (s *FyneBarSurface) GetWidth() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.width
}

func (s *FyneBarSurface) GetHeight() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.height
}

func (s *FyneBarSurface) Update(img image.Image, regions []render.ClickRegion, clickHandler func(x, y int) error, hoverHandler func(x, y int, tooltip string)) error {
	return errors.New("Update not supported by Fyne backend, use UpdateCanvas")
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

func (s *FyneBarSurface) onMouseMoved(mouseX, mouseY float32) {
	s.mu.Lock()

	x := int(mouseX)
	y := int(mouseY)

	var hoveredRegion *render.ClickRegion
	for i := range s.regions {
		region := &s.regions[i]
		if x >= region.X && x < region.X+region.Width &&
			y >= region.Y && y < region.Y+region.Height {
			hoveredRegion = region
			break
		}
	}

	if hoveredRegion != s.currentRegion {
		if s.hoverTimer != nil {
			s.hoverTimer.Stop()
			s.hoverTimer = nil
		}

		s.hideTooltipLocked()
		s.currentRegion = hoveredRegion

		if hoveredRegion != nil && hoveredRegion.Tooltip != "" {
			tooltipText := hoveredRegion.Tooltip
			timerX, timerY := mouseX, mouseY
			s.hoverTimer = time.AfterFunc(100*time.Millisecond, func() {
				s.showTooltipFromGoroutine(tooltipText, timerX, timerY)
			})
		}
	}
	s.mu.Unlock()
}

func (s *FyneBarSurface) showTooltipFromGoroutine(text string, x, y float32) {
	if text == "" {
		return
	}

	s.runOnUIThread(func() {
		s.mu.Lock()
		if s.tooltipContainer == nil {
			s.tooltipLabel = canvas.NewText(text, color.Black)
			s.tooltipLabel.TextSize = 10
			s.tooltipBg = canvas.NewRectangle(color.White)
			s.tooltipBg.Resize(fyne.NewSize(s.tooltipLabel.MinSize().Width+10, s.tooltipLabel.MinSize().Height+10))
			s.tooltipContainer = container.NewStack(s.tooltipBg, s.tooltipLabel)
		} else {
			s.tooltipLabel.Text = text
			s.tooltipLabel.Refresh()
		}
		s.mu.Unlock()

		tooltipX := x
		tooltipY := y - s.tooltipContainer.MinSize().Height - 5
		s.tooltipContainer.Move(fyne.NewPos(tooltipX, tooltipY))
		s.tooltipContainer.Show()
	})
}

func (s *FyneBarSurface) showTooltip(text string, x, y float32) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.showTooltipLocked(text, x, y)
}

func (s *FyneBarSurface) showTooltipLocked(text string, x, y float32) {
	if text == "" {
		return
	}

	if s.tooltipContainer == nil {
		s.tooltipLabel = canvas.NewText(text, color.Black)
		s.tooltipLabel.TextSize = 10

		s.tooltipBg = canvas.NewRectangle(color.White)
		s.tooltipBg.Resize(fyne.NewSize(s.tooltipLabel.MinSize().Width+10, s.tooltipLabel.MinSize().Height+10))

		s.tooltipContainer = container.NewStack(s.tooltipBg, s.tooltipLabel)
	} else {
		s.tooltipLabel.Text = text
		s.tooltipLabel.Refresh()
	}

	tooltipX := x
	tooltipY := y - s.tooltipContainer.MinSize().Height - 5

	s.tooltipContainer.Move(fyne.NewPos(tooltipX, tooltipY))
	s.tooltipContainer.Show()
}

func (s *FyneBarSurface) hideTooltip() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hideTooltipLocked()
}

func (s *FyneBarSurface) hideTooltipLocked() {
	if s.tooltipContainer != nil {
		s.tooltipContainer.Hide()
	}
}

func (s *FyneBarSurface) onMouseOut() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.hoverTimer != nil {
		s.hoverTimer.Stop()
		s.hoverTimer = nil
	}

	s.hideTooltipLocked()
	s.currentRegion = nil
}
