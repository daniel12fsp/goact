package render

import (
	"fmt"
	"image"
	"image/color"

	"my_bar/internal/log"
	"my_bar/internal/module"

	"golang.org/x/image/font"
)

type Renderer struct {
	fonts           *FontManager
	defaultBg       color.Color
	defaultFg       color.Color
	defaultFontSize int
}

func NewRenderer(fonts *FontManager) (*Renderer, error) {
	return &Renderer{
		fonts:           fonts,
		defaultBg:       color.RGBA{R: 30, G: 30, B: 30, A: 255},
		defaultFg:       color.RGBA{R: 200, G: 200, B: 200, A: 255},
		defaultFontSize: 12,
	}, nil
}

func (r *Renderer) SetDefaultBackground(c color.Color) {
	r.defaultBg = c
}

func (r *Renderer) SetDefaultForeground(c color.Color) {
	r.defaultFg = c
}

func (r *Renderer) SetDefaultFontSize(size int) {
	if size > 0 {
		r.defaultFontSize = size
	}
}

func (r *Renderer) Render(trees []*module.RenderTree, width, height int) (*image.RGBA, []ClickRegion, error) {
	return r.RenderWithModules(trees, width, height, nil, nil)
}

func (r *Renderer) RenderWithModules(trees []*module.RenderTree, width, height int, moduleNames []string, units []module.LayoutUnit) (*image.RGBA, []ClickRegion, error) {
	canvas := NewCanvas(width, height, r.fonts)
	canvas.Clear(r.defaultBg)
	canvas.ClearClickRegions()

	if len(units) > 0 {
		for _, unit := range units {
			moduleWidths := make([]int, len(unit.ModuleIndices))
			totalModuleWidth := 0
			for i, idx := range unit.ModuleIndices {
				if idx >= len(trees) || trees[idx] == nil {
					continue
				}
				tree := trees[idx]
				if tree.Root == nil {
					continue
				}
				if err := ValidateRenderTree(tree); err != nil {
					continue
				}
				moduleWidth := r.MeasureTree(tree)
				moduleWidths[i] = moduleWidth
				totalModuleWidth += moduleWidth
			}

			startX := unit.XOffset
			availableWidth := unit.Width
			if unit.Width == 0 {
				availableWidth = totalModuleWidth
			}

			justify := unit.Justify
			if justify == "" {
				justify = "flex-start"
			}

			switch justify {
			case "center":
				if availableWidth > totalModuleWidth {
					startX += (availableWidth - totalModuleWidth) / 2
				}
			case "flex-end", "right":
				if availableWidth > totalModuleWidth {
					startX += availableWidth - totalModuleWidth
				}
			case "space-between":
				if len(moduleWidths) > 1 && availableWidth > totalModuleWidth {
					spacing := (availableWidth - totalModuleWidth) / (len(moduleWidths) - 1)
					currentX := startX
					for i, idx := range unit.ModuleIndices {
						if idx >= len(trees) || trees[idx] == nil || trees[idx].Root == nil {
							continue
						}
						if err := ValidateRenderTree(trees[idx]); err != nil {
							continue
						}
						moduleWidth := moduleWidths[i]
						if moduleWidth == 0 {
							continue
						}
						var moduleName string
						if idx < len(moduleNames) {
							moduleName = moduleNames[idx]
						}
						regions := r.renderNode(canvas, trees[idx].Root, currentX, 0, moduleWidth, height, moduleName)
						canvas.clickRegions = append(canvas.clickRegions, regions...)
						currentX += moduleWidth + spacing
					}
					continue
				}
			}

			x := startX
			for i, idx := range unit.ModuleIndices {
				if idx >= len(trees) || trees[idx] == nil {
					continue
				}

				tree := trees[idx]
				if tree.Root == nil {
					continue
				}

				if err := ValidateRenderTree(tree); err != nil {
					continue
				}

				moduleWidth := moduleWidths[i]
				if moduleWidth == 0 {
					continue
				}

				var moduleName string
				if idx < len(moduleNames) {
					moduleName = moduleNames[idx]
				}

				regions := r.renderNode(canvas, tree.Root, x, 0, moduleWidth, height, moduleName)
				canvas.clickRegions = append(canvas.clickRegions, regions...)
				x += moduleWidth
			}
		}
	} else {
		x := 0
		for i, tree := range trees {
			if tree == nil || tree.Root == nil {
				continue
			}

			if err := ValidateRenderTree(tree); err != nil {
				continue
			}

			w := r.MeasureTree(tree)
			var moduleName string
			if i < len(moduleNames) {
				moduleName = moduleNames[i]
			}
			regions := r.renderNode(canvas, tree.Root, x, 0, w, height, moduleName)
			canvas.clickRegions = append(canvas.clickRegions, regions...)
			x += w
		}
	}

	return canvas.Image(), canvas.GetClickRegions(), nil
}

func (r *Renderer) MeasureTree(tree *module.RenderTree) int {
	if tree == nil || tree.Root == nil {
		return 0
	}
	return r.measureNode(tree.Root)
}

func (r *Renderer) measureNode(node *module.Node) int {
	if node == nil {
		return 0
	}

	switch node.Type {
	case module.NodeContainer:
		total := 0
		for _, child := range node.Children {
			total += r.measureNode(child)
		}
		padding := node.Style.Padding[3] + node.Style.Padding[1] // left + right
		margin := node.Style.Margin[3] + node.Style.Margin[1]    // left + right
		return total + padding + margin

	case module.NodeText:
		fontSize := node.Style.FontSize
		if fontSize <= 0 {
			fontSize = r.defaultFontSize
		}

		width, _, err := r.fonts.MeasureText(node.Text, fontSize)
		if err != nil {
			width = len(node.Text) * fontSize / 2
		}

		padding := node.Style.Padding[3] + node.Style.Padding[1] // left + right
		margin := node.Style.Margin[3] + node.Style.Margin[1]
		return width + padding + margin

	case module.NodeIcon:
		fontSize := node.Style.FontSize
		if fontSize <= 0 {
			fontSize = r.defaultFontSize
		}
		width, _, err := r.fonts.MeasureText(node.Text, fontSize)
		if err != nil {
			width = fontSize
		}
		padding := node.Style.Padding[3] + node.Style.Padding[1] // left + right
		margin := node.Style.Margin[3] + node.Style.Margin[1]
		return width + padding + margin

	case module.NodeProgress:
		return 100 + node.Style.Margin[3] + node.Style.Margin[1]

	default:
		return 0
	}
}

func (r *Renderer) renderNode(canvas *Canvas, node *module.Node, x, y, width, height int, moduleName string) []ClickRegion {
	if node == nil {
		return nil
	}

	var regions []ClickRegion

	marginTop := node.Style.Margin[0]
	marginRight := node.Style.Margin[1]
	marginBottom := node.Style.Margin[2]
	marginLeft := node.Style.Margin[3]

	paddingTop := node.Style.Padding[0]
	paddingBottom := node.Style.Padding[2]
	paddingLeft := node.Style.Padding[3]

	drawX := x + marginLeft
	drawY := y + marginTop
	drawW := width - marginLeft - marginRight
	drawH := height - marginTop - marginBottom

	bgColor := r.defaultBg
	if node.Style.Background != nil {
		bgColor = color.RGBA{
			R: node.Style.Background.R,
			G: node.Style.Background.G,
			B: node.Style.Background.B,
			A: node.Style.Background.A,
		}
	}

	fgColor := r.defaultFg
	if node.Style.Color != nil {
		fgColor = color.RGBA{
			R: node.Style.Color.R,
			G: node.Style.Color.G,
			B: node.Style.Color.B,
			A: node.Style.Color.A,
		}
	}

	switch node.Type {
	case module.NodeContainer:
		childX := drawX
		for _, child := range node.Children {
			childW := r.measureNode(child)
			childH := drawH - paddingTop - paddingBottom
			childRegions := r.renderNode(canvas, child, childX, drawY+paddingTop, childW, childH, moduleName)
			regions = append(regions, childRegions...)
			childX += childW
		}

	case module.NodeText:
		fontSize := node.Style.FontSize
		if fontSize <= 0 {
			fontSize = r.defaultFontSize
		}

		if node.Style.Background != nil {
			canvas.DrawRect(drawX, drawY, drawW, drawH, bgColor)
		}

		face, err := r.fonts.GetFace(fontSize)
		if err != nil {
			log.Error("render: failed to get font face for text", "error", err, "text", node.Text, "size", fontSize)
		} else {
			metrics := face.Metrics()
			fontHeight := (metrics.Ascent + metrics.Descent).Ceil()
			yOffset := (drawH - fontHeight) / 2
			textX := drawX + paddingLeft
			textY := drawY + paddingTop + yOffset
			log.Debug("render: drawing text", "text", node.Text, "font_size", fontSize, "x", textX, "y", textY)
			canvas.DrawText(textX, textY, node.Text, face, fgColor.(color.RGBA))
		}

		if node.Action != nil {
			bounds := image.Rect(drawX, drawY, drawX+drawW, drawY+drawH)
			regions = append(regions, ClickRegion{
				Bounds:     bounds,
				Action:     node.Action,
				ModuleName: moduleName,
			})
		}

	case module.NodeIcon:
		fontSize := node.Style.FontSize
		if fontSize <= 0 {
			fontSize = r.defaultFontSize
		}

		face, err := r.fonts.GetFace(fontSize)
		if err != nil {
			log.Error("render: failed to get font face for icon", "error", err, "text", node.Text, "size", fontSize)
		} else if !r.fonts.HasGlyph(node.Text, fontSize) {
			log.Warn("render: font missing glyph for icon", "text", node.Text, "font_size", fontSize, "char_codes", fmt.Sprintf("%U", []rune(node.Text)))
		} else {
			metrics := face.Metrics()
			fontHeight := (metrics.Ascent + metrics.Descent).Ceil()
			yOffset := (drawH - fontHeight) / 2
			log.Debug("render: drawing icon", "text", node.Text, "font_size", fontSize, "x", drawX+paddingLeft, "y", drawY+paddingTop+yOffset)
			canvas.DrawText(drawX+paddingLeft, drawY+paddingTop+yOffset, node.Text, face, fgColor.(color.RGBA))
		}

	case module.NodeProgress:
		bg := bgColor
		fg := fgColor
		if node.Style.Background != nil {
			bg = color.RGBA{R: node.Style.Background.R, G: node.Style.Background.G, B: node.Style.Background.B, A: node.Style.Background.A}
		}
		if node.Style.Color != nil {
			fg = color.RGBA{R: node.Style.Color.R, G: node.Style.Color.G, B: node.Style.Color.B, A: node.Style.Color.A}
		}

		canvas.DrawRect(drawX, drawY, drawW, drawH, bg)

		progress := 0.5
		fgW := int(float64(drawW) * progress)
		canvas.DrawRect(drawX, drawY, fgW, drawH, fg)

		if node.Action != nil {
			bounds := image.Rect(drawX, drawY, drawX+drawW, drawY+drawH)
			regions = append(regions, ClickRegion{
				Bounds:     bounds,
				Action:     node.Action,
				ModuleName: moduleName,
			})
		}
	}

	return regions
}

func (r *Renderer) GetFont(size int) (font.Face, error) {
	return r.fonts.GetFace(size)
}

func (r *Renderer) Close() error {
	return r.fonts.Close()
}
