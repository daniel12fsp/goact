package render

import (
	"image"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"my_bar/internal/module"
)

type CanvasRenderer struct {
	fonts *FontManager
	icons *IconProvider
}

func NewCanvasRenderer(fonts *FontManager) (*CanvasRenderer, error) {
	return &CanvasRenderer{fonts: fonts}, nil
}

func NewCanvasRendererWithIcons(fonts *FontManager, icons *IconProvider) (*CanvasRenderer, error) {
	return &CanvasRenderer{fonts: fonts, icons: icons}, nil
}

type RenderOutput struct {
	Objects []fyne.CanvasObject
	Regions []ClickRegion
	Width   int
	Height  int
}

func (r *CanvasRenderer) RenderWithBackground(trees []*module.RenderTree, width, height int, bg, fg *module.Color) (*RenderOutput, error) {
	output, err := r.Render(trees, width, height, bg, fg)
	if err != nil {
		return nil, err
	}

	if bg != nil {
		bgColor := color.RGBA{
			R: bg.R,
			G: bg.G,
			B: bg.B,
			A: bg.A,
		}
		background := canvas.NewRectangle(bgColor)
		background.Resize(fyne.NewSize(float32(width), float32(height)))

		output.Objects = append([]fyne.CanvasObject{background}, output.Objects...)
	}

	return output, nil
}

func (r *CanvasRenderer) Render(trees []*module.RenderTree, width, height int, bg, fg *module.Color) (*RenderOutput, error) {
	output := &RenderOutput{
		Objects: make([]fyne.CanvasObject, 0),
		Regions: make([]ClickRegion, 0),
		Width:   width,
		Height:  height,
	}

	currentX := 0
	for _, tree := range trees {
		if tree == nil || tree.Root == nil {
			continue
		}

		nodeWidth := r.measureNode(tree.Root)
		objects := r.RenderNode(tree.Root, currentX, 0, nodeWidth, height)
		output.Objects = append(output.Objects, objects...)

		r.extractClickRegions(tree.Root, currentX, 0, nodeWidth, height, output)

		currentX += nodeWidth
	}

	return output, nil
}

func (r *CanvasRenderer) Image(trees []*module.RenderTree, width, height int, bg, fg *module.Color) (*image.RGBA, []ClickRegion, error) {
	canvas := NewCanvas(width, height, r.fonts)
	if bg != nil {
		bgColor := color.RGBA{R: bg.R, G: bg.G, B: bg.B, A: bg.A}
		canvas.Clear(bgColor)
	} else {
		canvas.Clear(color.RGBA{0, 0, 0, 255})
	}

	currentX := 0
	for _, tree := range trees {
		if tree == nil || tree.Root == nil {
			continue
		}

		nodeWidth := r.measureNodeForImage(tree.Root)
		r.renderNodeToImage(tree.Root, canvas, currentX, 0, nodeWidth, height)
		currentX += nodeWidth
	}

	return canvas.Image(), canvas.GetClickRegions(), nil
}

func (r *CanvasRenderer) extractClickRegions(node *module.Node, x, y, width, height int, output *RenderOutput) {
	if node == nil {
		return
	}

	output.Regions = append(output.Regions, ClickRegion{
		Bounds:  image.Rect(x, y, x+width, y+height),
		Action:  node.Action,
		X:       x,
		Y:       y,
		Width:   width,
		Height:  height,
		Tooltip: node.Tooltip,
	})

	if node.Type == module.NodeContainer {
		currentX := x
		for _, child := range node.Children {
			childWidth := r.measureNode(child)
			r.extractClickRegions(child, currentX, y, childWidth, height, output)
			currentX += childWidth
		}
	}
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
		if node.Style.Width > 0 {
			return node.Style.Width
		}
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

func (r *CanvasRenderer) measureNodeForImage(node *module.Node) int {
	return r.measureNode(node)
}

func (r *CanvasRenderer) renderNodeToImage(node *module.Node, c *Canvas, x, y, width, height int) {
	if node == nil {
		return
	}

	switch node.Type {
	case module.NodeText:
		r.renderTextToImage(node, c, x, y, width)
	case module.NodeIcon:
		r.renderIconToImage(node, c, x, y, width, height)
	case module.NodeContainer:
		currentX := x
		for _, child := range node.Children {
			childWidth := r.measureNodeForImage(child)
			r.renderNodeToImage(child, c, currentX, y, childWidth, height)
			currentX += childWidth
		}
	case module.NodeProgress:
		r.renderProgressToImage(node, c, x, y, width, height)
	}
}

func (r *CanvasRenderer) renderTextToImage(node *module.Node, c *Canvas, x, y, width int) {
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

	face, err := r.fonts.GetFace(fontSize)
	if err != nil {
		return
	}

	c.DrawText(x, y+fontSize/4, node.Text, face, textColor)
}

func (r *CanvasRenderer) renderIconToImage(node *module.Node, c *Canvas, x, y, width, height int) {
	if r.icons != nil && node.IconSrc != "" {
		fontSize := node.Style.FontSize
		if fontSize <= 0 {
			fontSize = 12
		}
		imgSize := fontSize
		if node.Style.Width > 0 {
			imgSize = node.Style.Width
		}

		srcImg := r.icons.GetImage(node.IconSrc, imgSize)
		if srcImg != nil {
			bounds := srcImg.Bounds()
			img := c.Image()
			for dy := 0; dy < bounds.Dy() && dy < height; dy++ {
				for dx := 0; dx < bounds.Dx() && dx < width; dx++ {
					img.Set(x+dx, y+dy, srcImg.At(dx, dy))
				}
			}
			return
		}
	}

	r.renderTextToImage(node, c, x, y, width)
}

func (r *CanvasRenderer) renderProgressToImage(node *module.Node, c *Canvas, x, y, w, h int) {
	bgColor := color.RGBA{R: 60, G: 60, B: 60, A: 255}
	if node.Style.Background != nil {
		bgColor = color.RGBA{
			R: node.Style.Background.R,
			G: node.Style.Background.G,
			B: node.Style.Background.B,
			A: node.Style.Background.A,
		}
	}

	padding := 2
	c.DrawFilledRect(x+padding, y+padding, w-2*padding, h-2*padding, bgColor)
}

func (r *CanvasRenderer) renderIcon(node *module.Node, x, y, width, height int) fyne.CanvasObject {
	if r.icons != nil && node.IconSrc != "" {
		fontSize := node.Style.FontSize
		if fontSize <= 0 {
			fontSize = 12
		}
		imgSize := fontSize
		if node.Style.Width > 0 {
			imgSize = node.Style.Width
		}

		srcImg := r.icons.GetImage(node.IconSrc, imgSize)
		if srcImg != nil {
			iconImg := canvas.NewImageFromImage(srcImg)
			iconImg.FillMode = canvas.ImageFillContain
			iconImg.Resize(fyne.NewSize(float32(imgSize), float32(imgSize)))
			iconImg.Move(fyne.NewPos(float32(x), float32(y)))
			return iconImg
		}
	}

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
