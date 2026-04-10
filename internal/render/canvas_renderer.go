package render

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"my_bar/internal/module"
)

type CanvasRenderer struct {
	fonts *FontManager
}

func NewCanvasRenderer(fonts *FontManager) (*CanvasRenderer, error) {
	return &CanvasRenderer{fonts: fonts}, nil
}

func (r *CanvasRenderer) RenderNode(node *module.Node, x, y, width, height int) []fyne.CanvasObject {
	if node == nil {
		return nil
	}

	var objects []fyne.CanvasObject

	switch node.Type {
	case module.NodeText:
		obj := r.renderText(node, x, y, width, height)
		objects = append(objects, obj)

	case module.NodeContainer:
		objs := r.renderContainer(node, x, y, width, height)
		objects = append(objects, objs...)

	case module.NodeIcon:
		obj := r.renderIcon(node, x, y, width, height)
		objects = append(objects, obj)

	case module.NodeProgress:
		objs := r.renderProgress(node, x, y, width, height)
		objects = append(objects, objs...)
	}

	return objects
}

func (r *CanvasRenderer) renderText(node *module.Node, x, y, width, height int) fyne.CanvasObject {
	fontSize := node.Style.FontSize
	if fontSize <= 0 {
		fontSize = 12
	}

	textColor := color.RGBA{R: 200, G: 200, B: 200, A: 255}
	if node.Style.Color != nil {
		textColor = color.RGBA{
			R: node.Style.Color.R,
			G: node.Style.Color.G,
			B: node.Style.Color.B,
			A: node.Style.Color.A,
		}
	}

	text := canvas.NewText(node.Text, textColor)
	text.TextSize = float32(fontSize)
	text.Move(fyne.NewPos(float32(x), float32(y)))

	return text
}

func (r *CanvasRenderer) renderContainer(node *module.Node, x, y, width, height int) []fyne.CanvasObject {
	var objects []fyne.CanvasObject
	currentX := x

	for _, child := range node.Children {
		childWidth := r.measureNode(child)
		childObjects := r.RenderNode(child, currentX, y, childWidth, height)
		objects = append(objects, childObjects...)
		currentX += childWidth
	}

	return objects
}

func (r *CanvasRenderer) measureNode(node *module.Node) int {
	if node == nil {
		return 0
	}

	fontSize := node.Style.FontSize
	if fontSize <= 0 {
		fontSize = 12
	}

	switch node.Type {
	case module.NodeText:
		return len(node.Text) * fontSize / 2
	case module.NodeIcon:
		return fontSize
	case module.NodeProgress:
		return 100
	case module.NodeContainer:
		total := 0
		for _, child := range node.Children {
			total += r.measureNode(child)
		}
		return total
	}
	return 0
}

func (r *CanvasRenderer) renderIcon(node *module.Node, x, y, width, height int) fyne.CanvasObject {
	return r.renderText(node, x, y, width, height)
}

func (r *CanvasRenderer) renderProgress(node *module.Node, x, y, width, height int) []fyne.CanvasObject {
	bgColor := color.RGBA{R: 60, G: 60, B: 60, A: 255}
	fgColor := color.RGBA{R: 100, G: 200, B: 100, A: 255}

	if node.Style.Background != nil {
		bgColor = color.RGBA{
			R: node.Style.Background.R,
			G: node.Style.Background.G,
			B: node.Style.Background.B,
			A: node.Style.Background.A,
		}
	}

	background := canvas.NewRectangle(bgColor)
	background.Move(fyne.NewPos(float32(x), float32(y)))
	background.Resize(fyne.NewSize(float32(width), float32(height)))

	forewidth := int(float64(width) * 0.5)
	foreground := canvas.NewRectangle(fgColor)
	foreground.Move(fyne.NewPos(float32(x), float32(y)))
	foreground.Resize(fyne.NewSize(float32(forewidth), float32(height)))

	return []fyne.CanvasObject{background, foreground}
}
