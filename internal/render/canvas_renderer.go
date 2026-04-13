package render

import (
	"image"
	"image/color"

	"my_bar/internal/log"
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
	Objects []image.Image
	Regions []ClickRegion
	Width   int
	Height  int
}

func (r *CanvasRenderer) Image(trees []*module.RenderTree, width, height int, bg, fg *module.Color, units []module.LayoutUnit) (*image.RGBA, []ClickRegion, error) {
	log.Debug("canvas: Image called", "tree_count", len(trees), "width", width, "height", height)

	canvas := NewCanvas(width, height, r.fonts)
	if bg != nil {
		bgColor := color.RGBA{R: bg.R, G: bg.G, B: bg.B, A: bg.A}
		canvas.Clear(bgColor)
	} else {
		canvas.Clear(color.RGBA{0, 0, 0, 255})
	}

	if len(units) > 0 {
		const modulePadding = 10
		const moduleGap = 5
		for _, unit := range units {
			moduleWidths := make([]int, 0, len(unit.ModuleIndices))
			for _, idx := range unit.ModuleIndices {
				if idx >= len(trees) {
					continue
				}
				tree := trees[idx]
				if tree == nil || tree.Root == nil {
					continue
				}
				w := r.measureNode(tree.Root)
				if w >= modulePadding {
					moduleWidths = append(moduleWidths, w-modulePadding)
				} else {
					moduleWidths = append(moduleWidths, w)
				}
			}

			justify := unit.Justify
			if justify == "" {
				justify = "flex-start"
			}

			offsets := calculateModuleOffsetsWithGap(moduleWidths, unit.Width, justify, moduleGap)

			for i, idx := range unit.ModuleIndices {
				if idx >= len(trees) {
					continue
				}
				tree := trees[idx]
				if tree == nil || tree.Root == nil {
					continue
				}
				xOffset := unit.XOffset
				if i < len(offsets) {
					xOffset = unit.XOffset + offsets[i]
				}
				w := r.measureNode(tree.Root)
				r.renderNodeToImage(tree.Root, canvas, xOffset, 0, w, height)
			}
		}
	} else {
		const moduleGap = 5
		currentX := 0
		for i, tree := range trees {
			if tree == nil || tree.Root == nil {
				log.Debug("canvas: skipping nil tree", "index", i)
				continue
			}

			log.Debug("canvas: rendering tree", "index", i, "root_type", tree.Root.Type)
			nodeWidth := r.measureNode(tree.Root)
			r.renderNodeToImage(tree.Root, canvas, currentX, 0, nodeWidth, height)
			currentX += nodeWidth + moduleGap
		}
	}

	log.Debug("canvas: Image complete", "regions", len(canvas.GetClickRegions()))
	return canvas.Image(), canvas.GetClickRegions(), nil
}

func calculateModuleOffsets(widths []int, groupWidth int, justify string) []int {
	offsets := make([]int, len(widths))
	if len(widths) == 0 {
		return offsets
	}

	totalWidth := 0
	for _, w := range widths {
		totalWidth += w
	}

	if groupWidth <= totalWidth {
		x := 0
		for i := range widths {
			offsets[i] = x
			x += widths[i]
		}
		return offsets
	}

	switch justify {
	case "center":
		x := (groupWidth - totalWidth) / 2
		for i := range widths {
			offsets[i] = x
			x += widths[i]
		}
	case "flex-end", "right":
		x := groupWidth - totalWidth
		for i := range widths {
			offsets[i] = x
			x += widths[i]
		}
	case "space-between":
		if len(widths) > 1 {
			spacing := (groupWidth - totalWidth) / (len(widths) - 1)
			x := 0
			for i := range widths {
				offsets[i] = x
				x += widths[i] + spacing
			}
		} else {
			offsets[0] = 0
		}
	case "space-around":
		spacing := (groupWidth - totalWidth) / len(widths)
		x := spacing / 2
		for i := range widths {
			offsets[i] = x
			x += widths[i] + spacing
		}
	case "space-evenly":
		spacing := (groupWidth - totalWidth) / (len(widths) + 1)
		x := spacing
		for i := range widths {
			offsets[i] = x
			x += widths[i] + spacing
		}
	default:
		x := 0
		for i := range widths {
			offsets[i] = x
			x += widths[i]
		}
	}

	return offsets
}

func calculateModuleOffsetsWithGap(widths []int, groupWidth int, justify string, gap int) []int {
	offsets := make([]int, len(widths))
	if len(widths) == 0 {
		return offsets
	}

	totalWidth := 0
	for _, w := range widths {
		totalWidth += w + gap
	}
	totalWidth -= gap

	if groupWidth <= totalWidth {
		x := 0
		for i := range widths {
			offsets[i] = x
			x += widths[i] + gap
		}
		return offsets
	}

	switch justify {
	case "center":
		x := (groupWidth - totalWidth) / 2
		for i := range widths {
			offsets[i] = x
			x += widths[i] + gap
		}
	case "flex-end", "right":
		x := groupWidth - totalWidth
		for i := range widths {
			offsets[i] = x
			x += widths[i] + gap
		}
	case "space-between":
		if len(widths) > 1 {
			spacing := (groupWidth - totalWidth) / (len(widths) - 1)
			x := 0
			for i := range widths {
				offsets[i] = x
				x += widths[i] + gap + spacing
			}
		} else {
			offsets[0] = 0
		}
	case "space-around":
		spacing := (groupWidth - totalWidth) / len(widths)
		x := spacing / 2
		for i := range widths {
			offsets[i] = x
			x += widths[i] + gap + spacing
		}
	case "space-evenly":
		spacing := (groupWidth - totalWidth) / (len(widths) + 1)
		x := spacing
		for i := range widths {
			offsets[i] = x
			x += widths[i] + gap + spacing
		}
	default:
		x := 0
		for i := range widths {
			offsets[i] = x
			x += widths[i] + gap
		}
	}

	return offsets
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

func (r *CanvasRenderer) MeasureNode(node *module.Node) int {
	return r.measureNode(node)
}

func (r *CanvasRenderer) renderNodeToImage(node *module.Node, c *Canvas, x, y, width, height int) {
	if node == nil {
		return
	}

	switch node.Type {
	case module.NodeText:
		r.renderTextToImage(node, c, x, y, width, height)
	case module.NodeIcon:
		r.renderIconToImage(node, c, x, y, width, height)
	case module.NodeContainer:
		currentX := x
		for i, child := range node.Children {
			childWidth := r.measureNode(child)
			r.renderNodeToImage(child, c, currentX, y, childWidth, height)
			if i < len(node.Children)-1 {
				currentX += childWidth + 5
			} else {
				currentX += childWidth
			}
		}
	case module.NodeProgress:
		r.renderProgressToImage(node, c, x, y, width, height)
	}
}

func (r *CanvasRenderer) renderTextToImage(node *module.Node, c *Canvas, x, y, width, height int) {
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

	verticalOffset := (height - fontSize) / 2
	if verticalOffset < 0 {
		verticalOffset = 0
	}
	c.DrawText(x, y+verticalOffset, node.Text, face, textColor)
}

func (r *CanvasRenderer) renderIconToImage(node *module.Node, c *Canvas, x, y, width, height int) {
	fontSize := node.Style.FontSize
	if fontSize <= 0 {
		fontSize = 12
	}

	imgSize := fontSize
	if node.Style.Width > 0 {
		imgSize = node.Style.Width
	}

	if r.icons != nil && node.IconSrc != "" {
		srcImg := r.icons.GetImage(node.IconSrc, imgSize)
		if srcImg != nil {
			bounds := srcImg.Bounds()
			img := c.Image()

			verticalOffset := (height - bounds.Dy()) / 2
			if verticalOffset < 0 {
				verticalOffset = 0
			}

			for dy := 0; dy < bounds.Dy() && dy < height; dy++ {
				for dx := 0; dx < bounds.Dx() && dx < width; dx++ {
					img.Set(x+dx, y+verticalOffset+dy, srcImg.At(dx, dy))
				}
			}
			return
		}
	}

	r.renderTextToImage(node, c, x, y, width, height)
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
