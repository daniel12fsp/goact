package ui

import (
	"context"
	"fmt"
	"image"
	"image/color"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"

	"my_bar/internal/ui_toolkit/render"
	"my_bar/internal/ui_toolkit/ui/components"

	"my_bar/internal/ui_toolkit/dsl"
	"my_bar/internal/ui_toolkit/flex"
)

type WindowInfo struct {
	Element dsl.Element
	Window  xproto.Window
	Rect    flex.Rect
}

type Renderer struct {
	canvasRenderer *render.CanvasRenderer
	fontManager    *render.FontManager
	conn           *xgb.Conn
	parent         xproto.Window
	screen         *xproto.ScreenInfo
	windows        []WindowInfo
	bgColor        uint32
	fgColor        uint32
}

func NewRenderer(conn *xgb.Conn, parent xproto.Window, screen *xproto.ScreenInfo, fm *render.FontManager, bg, fg uint32, images render.ImageProvider) (*Renderer, error) {
	canvasRenderer, err := render.NewCanvasRendererWithImages(fm, images)
	if err != nil {
		return nil, fmt.Errorf("create canvas renderer: %w", err)
	}
	return &Renderer{
		canvasRenderer: canvasRenderer,
		fontManager:    fm,
		conn:           conn,
		parent:         parent,
		screen:         screen,
		bgColor:        bg,
		fgColor:        fg,
	}, nil
}

func (r *Renderer) Render(root dsl.Element, parentW, parentH int, getModule func(string) components.RuntimeComponent) ([]WindowInfo, error) {
	layout, err := ComputeLayout(root, parentW, parentH, getModule)
	if err != nil {
		return nil, err
	}

	r.windows = nil

	if err := r.createWindowsRecursive(root, layout, 0, 0, parentW, parentH, getModule); err != nil {
		return nil, err
	}

	return r.windows, nil
}

func (r *Renderer) createWindowsRecursive(el dsl.Element, layout *LayoutResult, offsetX, offsetY, parentW, parentH int, getModule func(string) components.RuntimeComponent) error {
	if el.Type == elementTypeWindow {
		return r.createWindowChildren(el, layout, offsetX, offsetY, parentW, parentH, getModule)
	}

	if el.Type == elementTypeFlex {
		return r.createFlexChildren(el, parentW, parentH, offsetX, offsetY, getModule)
	}

	return nil
}

func (r *Renderer) createWindowChildren(el dsl.Element, layout *LayoutResult, offsetX, offsetY, parentW, parentH int, getModule func(string) components.RuntimeComponent) error {
	for i, child := range el.Children {
		childRect := selectChildRect(layout.Rects, i, flex.Rect{X: offsetX, Y: offsetY, W: parentW, H: parentH})
		childX, childY, childW, childH := childRect.X, childRect.Y, childRect.W, childRect.H
		if err := r.createWindowsRecursive(child, layout, childX, childY, childW, childH, getModule); err != nil {
			return err
		}
	}
	return nil
}

func selectChildRect(layoutRects []flex.Rect, index int, parent flex.Rect) flex.Rect {
	if index >= 0 && index < len(layoutRects) {
		return layoutRects[index]
	}
	return parent
}

func (r *Renderer) createFlexChildren(el dsl.Element, parentW, parentH, offsetX, offsetY int, getModule func(string) components.RuntimeComponent) error {
	container := propsToContainer(el.Props)
	items, elements := collectFlexItems(el, getModule)
	if len(items) == 0 {
		return nil
	}

	rects := flex.Compute(container, parentW, parentH, items)
	for i, rect := range rects {
		if i >= len(elements) {
			continue
		}
		childRect := flex.Rect{X: rect.X + offsetX, Y: rect.Y + offsetY, W: rect.W, H: rect.H}
		if err := r.createWindowForElement(elements[i], childRect); err != nil {
			return err
		}
	}

	return nil
}

func (r *Renderer) createWindowForElement(el dsl.Element, rect flex.Rect) error {
	windowID, err := xproto.NewWindowId(r.conn)
	if err != nil {
		return err
	}

	err = xproto.CreateWindowChecked(r.conn, r.screen.RootDepth, windowID, r.parent,
		int16(rect.X), int16(rect.Y), uint16(rect.W), uint16(rect.H), 0,
		xproto.WindowClassInputOutput, r.screen.RootVisual,
		xproto.CwBackPixel|xproto.CwOverrideRedirect,
		[]uint32{r.bgColor, 1}).Check()
	if err != nil {
		return err
	}

	r.windows = append(r.windows, WindowInfo{
		Element: el,
		Window:  windowID,
		Rect:    rect,
	})

	return nil
}

func (r *Renderer) RenderContent(getModule func(string) components.RuntimeComponent) (*image.RGBA, error) {
	width, height := r.renderBounds()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	bgColor := color.RGBA{
		R: uint8((r.bgColor >> 16) & 0xff),
		G: uint8((r.bgColor >> 8) & 0xff),
		B: uint8(r.bgColor & 0xff),
		A: 255,
	}

	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			img.Set(x, y, bgColor)
		}
	}
	//TODO unnecessary
	var trees []*components.RenderTree
	for _, win := range r.windows {
		switch win.Element.Type {
		case "module":
			name, _ := win.Element.Props["name"].(string)
			if mod := getModule(name); mod != nil {
				tree, err := mod.Render(context.Background())
				if err == nil && tree != nil {
					trees = append(trees, tree)
				}
			}
		case "text":
			tree := &components.RenderTree{
				Root: &components.RenderNode{
					Type: components.RenderNodeText,
					Text: win.Element.Text,
				},
			}
			trees = append(trees, tree)
		case "button":
			tree := &components.RenderTree{
				Root: &components.RenderNode{
					Type: components.RenderNodeText,
					Text: win.Element.Text,
				},
			}
			trees = append(trees, tree)
		}
	}

	if len(trees) > 0 {
		bg := &components.RenderColor{
			R: uint8((r.bgColor >> 16) & 0xff),
			G: uint8((r.bgColor >> 8) & 0xff),
			B: uint8(r.bgColor & 0xff),
			A: 255,
		}
		fg := &components.RenderColor{
			R: uint8((r.fgColor >> 16) & 0xff),
			G: uint8((r.fgColor >> 8) & 0xff),
			B: uint8(r.fgColor & 0xff),
			A: 255,
		}
		rendered, _, err := r.canvasRenderer.Image(trees, width, height, bg, fg, nil)
		if err == nil && rendered != nil {
			img = rendered
		}
	}

	return img, nil
}

func (r *Renderer) renderBounds() (int, int) {
	width := 800
	height := 30
	if r.screen != nil {
		if r.screen.WidthInPixels > 0 {
			width = int(r.screen.WidthInPixels)
		}
		if r.screen.HeightInPixels > 0 && height > int(r.screen.HeightInPixels) {
			height = int(r.screen.HeightInPixels)
		}
	}
	for _, win := range r.windows {
		if right := win.Rect.X + win.Rect.W; right > width {
			width = right
		}
		if bottom := win.Rect.Y + win.Rect.H; bottom > height {
			height = bottom
		}
	}
	if width <= 0 {
		width = 800
	}
	if height <= 0 {
		height = 30
	}
	return width, height
}

func (r *Renderer) GetWindowAt(x, y int) *dsl.Element {
	for i := len(r.windows) - 1; i >= 0; i-- {
		win := r.windows[i]
		if x >= win.Rect.X && x < win.Rect.X+win.Rect.W &&
			y >= win.Rect.Y && y < win.Rect.Y+win.Rect.H {
			return &win.Element
		}
	}
	return nil
}

func (r *Renderer) Windows() []WindowInfo {
	return r.windows
}
