package render

import (
	"image"
	"image/color"
	"strings"

	"golang.org/x/image/draw"
	"golang.org/x/image/font"

	flex "toolkit/flex"
	"toolkit/log"
	"toolkit/ui/components"
)

const (
	justifyCenter  = "center"
	justifyFlexEnd = "flex-end"
	dirColumn      = "column"
)

type canvasRenderer struct {
	fonts       FontManager
	images      ImageProvider
	theme       ThemeConfig
	debugRender bool
}

// ThemeConfig controls the visual styling applied by a CanvasRenderer.
type ThemeConfig struct {
	Background     string
	Foreground     string
	ErrorColor     string
	ModuleGap      int
	GroupSpacing   int
	IconFontSize   int
	TextFontSize   int
	IconSpacing    int
	SeparatorWidth int
	BorderRadius   int
}

// NewCanvasRenderer creates a CanvasRenderer with the default theme and no image
// provider.
func NewCanvasRenderer(fonts FontManager) (CanvasRenderer, error) {
	return &canvasRenderer{fonts: fonts, images: NoopImageProvider{}, theme: DefaultThemeConfig()}, nil
}

// NewCanvasRendererWithImages creates a CanvasRenderer with an optional
// ImageProvider for rendering image nodes.
func NewCanvasRendererWithImages(fonts FontManager, images ImageProvider) (CanvasRenderer, error) {
	if images == nil {
		images = NoopImageProvider{}
	}
	return &canvasRenderer{fonts: fonts, images: images, theme: DefaultThemeConfig()}, nil
}

func (r *canvasRenderer) SetTheme(theme ThemeConfig) {
	r.theme = theme
}

func (r *canvasRenderer) Theme() ThemeConfig {
	return r.theme
}

// DefaultThemeConfig returns a ThemeConfig populated with sensible dark-theme defaults.
func DefaultThemeConfig() ThemeConfig {
	return ThemeConfig{
		Background:     "#1e1e1e",
		Foreground:     "#c8c8c8",
		ErrorColor:     "#ff6464",
		ModuleGap:      0,
		GroupSpacing:   20,
		IconFontSize:   14,
		TextFontSize:   12,
		IconSpacing:    0,
		SeparatorWidth: 0,
		BorderRadius:   0,
	}
}

func (r *canvasRenderer) SetDebugRender(enabled bool) {
	r.debugRender = enabled
}

// Output bundles rendered image objects with their associated click regions.
type Output struct {
	Objects []image.Image
	Regions []ClickRegion
	Width   int
	Height  int
}

func (r *canvasRenderer) Image(trees []*components.RenderTree, width, height int, bg, fg *components.RenderColor, units []components.LayoutUnit) (*image.RGBA, []ClickRegion, error) {
	log.Debug("canvas: Image called", "tree_count", len(trees), "width", width, "height", height)

	canvas := NewCanvas(width, height, r.fonts)
	canvas.ClearClickRegions()
	if bg != nil {
		bgColor := color.RGBA{R: bg.R, G: bg.G, B: bg.B, A: bg.A}
		canvas.Clear(bgColor)
	} else {
		canvas.Clear(mustRGBAFromHex("#000000ff"))
	}

	if len(units) > 0 {
		r.renderLayoutUnits(canvas, trees, units, height)
	} else {
		r.renderTreesInline(canvas, trees, height)
	}

	log.Debug("canvas: Image complete", "regions", len(canvas.GetClickRegions()))
	return canvas.Image(), canvas.GetClickRegions(), nil
}

type modulePlacement struct {
	idx    int
	tree   *components.RenderTree
	x      int
	y      int
	w      int
	h      int
	seg    components.SegmentStyle
	segFg  color.RGBA
	hasSeg bool
}

func (r *canvasRenderer) renderLayoutUnits(canvas *Canvas, trees []*components.RenderTree, units []components.LayoutUnit, height int) {
	separatorWidth := r.theme.SeparatorWidth

	for _, unit := range units {
		placements := r.computeModulePlacements(trees, unit, height, separatorWidth)
		for _, p := range placements {
			r.renderPlacedModule(canvas, p, height, separatorWidth, len(unit.ModuleIndices))
		}
	}
}

func (r *canvasRenderer) computeModulePlacements(trees []*components.RenderTree, unit components.LayoutUnit, height, sepW int) []modulePlacement {
	moduleWidths, measuredWidths := r.measureUnitModules(trees, unit.ModuleIndices, sepW, unit.Segment)

	justify := unit.Justify
	if justify == "" {
		justify = "flex-start"
	}
	offsets := calculateModuleOffsetsWithGap(moduleWidths, unit.Width, justify, r.theme.ModuleGap)

	contentY, contentH := clampUnitContentBounds(unit.YOffset, unit.ContentHeight, height)
	if contentH <= 0 {
		return nil
	}

	placements := make([]modulePlacement, 0, len(unit.ModuleIndices))
	seg := unit.Segment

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
		w := measuredWidths[i]

		hasSeg := seg.Background != nil || seg.BorderRadius > 0
		var segFg color.RGBA
		if hasSeg {
			segFg = ColorFromModuleColor(seg.Foreground)
		}
		placements = append(placements, modulePlacement{
			idx:    idx,
			tree:   tree,
			x:      xOffset,
			y:      contentY,
			w:      w,
			h:      contentH,
			seg:    seg,
			segFg:  segFg,
			hasSeg: hasSeg,
		})
	}
	return placements
}

// measureUnitModules returns the measured widths (with and without separator) for
// each module index in the layout unit.
func (r *canvasRenderer) measureUnitModules(trees []*components.RenderTree, indices []int, sepW int, seg components.SegmentStyle) (moduleWidths, measuredWidths []int) {
	moduleWidths = make([]int, 0, len(indices))
	measuredWidths = make([]int, 0, len(indices))
	for _, idx := range indices {
		if idx >= len(trees) {
			continue
		}
		tree := trees[idx]
		if tree == nil || tree.Root == nil {
			continue
		}
		w := r.measureNode(tree.Root)
		measuredWidths = append(measuredWidths, w)
		segW := w
		if segW > 0 && sepW > 0 && seg.Background != nil {
			segW += sepW
		}
		moduleWidths = append(moduleWidths, segW)
	}
	return
}

// clampUnitContentBounds clips the Y offset and content height to the canvas height.
func clampUnitContentBounds(yOffset, contentH, height int) (int, int) {
	if yOffset < 0 {
		yOffset = 0
	}
	if contentH <= 0 {
		contentH = height
	}
	if yOffset >= height {
		return yOffset, 0
	}
	if yOffset+contentH > height {
		contentH = height - yOffset
	}
	return yOffset, contentH
}

func (r *canvasRenderer) renderPlacedModule(canvas *Canvas, p modulePlacement, height, sepW, totalInUnit int) {
	if p.hasSeg {
		segBg := ColorFromModuleColor(p.seg.Background)
		segRadius := p.seg.BorderRadius
		if segRadius == 0 {
			segRadius = r.theme.BorderRadius
		}
		canvas.DrawRoundedRect(p.x, 0, p.w, height, segRadius, segBg)

		if p.idx < totalInUnit-1 && sepW > 0 && p.seg.SeparatorBg != nil {
			sepColor := ColorFromModuleColor(p.seg.SeparatorBg)
			DrawPowerlineSeparator(canvas, p.x+p.w, height, sepW, sepColor, p.segFg, PowerlineRight)
		}
		r.renderNodeToImageWithFg(p.tree.Root, canvas, p.x, p.y, p.w, p.h, &p.segFg)
	} else {
		r.renderNodeToImage(p.tree.Root, canvas, p.x, p.y, p.w, p.h)
	}
}

func (r *canvasRenderer) renderTreesInline(canvas *Canvas, trees []*components.RenderTree, height int) {
	currentX := 0
	for i, tree := range trees {
		if tree == nil || tree.Root == nil {
			log.Debug("canvas: skipping nil tree", "index", i)
			continue
		}

		log.Debug("canvas: rendering tree", "index", i, "root_type", tree.Root.Type)
		nodeWidth := r.measureNode(tree.Root)
		r.renderNodeToImage(tree.Root, canvas, currentX, 0, nodeWidth, height)
		currentX += nodeWidth + r.theme.ModuleGap
	}
}

func (r *canvasRenderer) computeContainerChildLayout(node *components.RenderNode, parentW, parentH int) []flex.Rect {
	if node == nil || len(node.Children) == 0 {
		return nil
	}

	direction := convertRenderDirection(node.Style.Direction)
	justify := convertRenderJustify(node.Style.Justify)
	align := convertRenderAlign(node.Style.Align)
	gap := r.resolveContainerGap(node)

	items := r.buildFlexItems(node, parentH)

	container := flex.Container{
		Direction:      direction,
		JustifyContent: justify,
		AlignItems:     align,
		Gap:            gap,
	}
	return flex.Compute(container, parentW, parentH, items)
}

func (r *canvasRenderer) resolveContainerGap(node *components.RenderNode) int {
	gap := node.Style.Gap
	if gap <= 0 {
		gap = r.theme.IconSpacing
		if node.ModuleName == "" && node.Style.Background == nil && len(node.Children) > 1 {
			for _, child := range node.Children {
				if child != nil && child.ModuleName != "" {
					gap = r.theme.ModuleGap
					break
				}
			}
		}
	}
	if gap < 0 {
		gap = 0
	}
	return gap
}

func (r *canvasRenderer) buildFlexItems(node *components.RenderNode, parentH int) []flex.Item {
	items := make([]flex.Item, 0, len(node.Children))
	for _, child := range node.Children {
		if child == nil {
			items = append(items, flex.Item{})
			continue
		}
		childW, childH := r.measureNodeDimensions(child)
		if childW <= 0 {
			childW = r.measureNode(child)
		}
		if childH <= 0 {
			childH = parentH
		}
		// Only stretch module containers (identified by ModuleName) with backgrounds
		// to the full available height. This avoids unintended full-height stretching
		// for regular UI containers like inputs with selection highlighting.
		if node.ModuleName == "" && child.Type == components.RenderNodeContainer && child.Style.Background != nil && child.ModuleName != "" {
			childH = parentH
		}
		items = append(items, flex.Item{
			IntrinsicW: childW,
			IntrinsicH: childH,
			FlexGrow:   float64(child.Style.Flex),
			FlexShrink: float64(child.Style.FlexShrink),
			FlexBasis:  child.Style.FlexBasis,
		})
	}
	return items
}

func convertRenderDirection(raw string) flex.Direction {
	switch raw {
	case dirColumn:
		return flex.Column
	default:
		return flex.Row
	}
}

func convertRenderJustify(raw string) flex.JustifyContent {
	switch raw {
	case justifyCenter:
		return flex.JustifyCenter
	case justifyFlexEnd, "end", "right":
		return flex.JustifyFlexEnd
	case "space-between":
		return flex.JustifySpaceBetween
	case "space-around":
		return flex.JustifySpaceAround
	case "space-evenly":
		return flex.JustifySpaceEvenly
	default:
		return flex.JustifyFlexStart
	}
}

func convertRenderAlign(raw string) flex.AlignItems {
	switch raw {
	case "stretch":
		return flex.AlignStretch
	case "flex-start", "start":
		return flex.AlignFlexStart
	case justifyCenter:
		return flex.AlignCenter
	case justifyFlexEnd, "end":
		return flex.AlignFlexEnd
	case "baseline":
		return flex.AlignBaseline
	default:
		return flex.AlignCenter
	}
}

func calculateModuleOffsetsWithGap(widths []int, groupWidth int, justify string, gap int) []int {
	offsets := make([]int, len(widths))
	if len(widths) == 0 {
		return offsets
	}

	totalWidth := totalWithGap(widths, gap)
	if groupWidth <= totalWidth {
		return sequentialOffsets(widths, gap, 0)
	}

	return justifyOffsets(widths, gap, groupWidth, totalWidth, justify)
}

func totalWithGap(widths []int, gap int) int {
	total := 0
	for _, w := range widths {
		total += w + gap
	}
	if total > 0 {
		total -= gap
	}
	return total
}

func sequentialOffsets(widths []int, gap, start int) []int {
	offsets := make([]int, len(widths))
	x := start
	for i := range widths {
		offsets[i] = x
		x += widths[i] + gap
	}
	return offsets
}

func justifyOffsets(widths []int, gap, groupWidth, totalWidth int, justify string) []int {
	remaining := groupWidth - totalWidth
	switch justify {
	case justifyCenter:
		return sequentialOffsets(widths, gap, remaining/2)
	case justifyFlexEnd, "right":
		return sequentialOffsets(widths, gap, remaining)
	case "space-between":
		return spaceBetweenOffsets(widths, gap, 0, remaining)
	case "space-around":
		return spaceAroundOffsets(widths, gap, remaining)
	case "space-evenly":
		return spaceEvenlyOffsets(widths, gap, remaining)
	default:
		return sequentialOffsets(widths, gap, 0)
	}
}

func spaceBetweenOffsets(widths []int, gap, start, remaining int) []int {
	offsets := make([]int, len(widths))
	if len(widths) <= 1 {
		offsets[0] = start
		return offsets
	}
	spacing := remaining / (len(widths) - 1)
	x := start
	for i := range widths {
		offsets[i] = x
		x += widths[i] + gap + spacing
	}
	return offsets
}

func spaceAroundOffsets(widths []int, gap, remaining int) []int {
	offsets := make([]int, len(widths))
	spacing := remaining / len(widths)
	x := spacing / 2
	for i := range widths {
		offsets[i] = x
		x += widths[i] + gap + spacing
	}
	return offsets
}

func spaceEvenlyOffsets(widths []int, gap, remaining int) []int {
	offsets := make([]int, len(widths))
	spacing := remaining / (len(widths) + 1)
	x := spacing
	for i := range widths {
		offsets[i] = x
		x += widths[i] + gap + spacing
	}
	return offsets
}

func (r *canvasRenderer) measureNode(node *components.RenderNode) int {
	if node == nil {
		return 0
	}

	fontSize := effectiveFontSize(node.Style.FontSize, r.theme.TextFontSize, 12)
	paddingW := node.Style.Padding[1] + node.Style.Padding[3]
	marginW := node.Style.Margin[1] + node.Style.Margin[3]
	borderW := node.Style.BorderWidth * 2

	return nodeMeasuredWidth(node, fontSize, paddingW, marginW, borderW, r)
}

func effectiveFontSize(nodeFontSize, themeFontSize, fallback int) int {
	if nodeFontSize > 0 {
		return nodeFontSize
	}
	if themeFontSize > 0 {
		return themeFontSize
	}
	return fallback
}

func nodeMeasuredWidth(node *components.RenderNode, fontSize, padW, marginW, borderW int, r *canvasRenderer) int {
	switch node.Type {
	case components.RenderNodeText:
		w := node.Style.Width
		if w <= 0 {
			w, _ = r.measureText(node.Text, fontSize)
		}
		return w + padW + marginW + borderW
	case components.RenderNodeImage:
		w := fontSize
		if node.Style.Width > 0 {
			w = node.Style.Width
		}
		return w + padW + marginW + borderW
	case components.RenderNodeProgress:
		return 100
	case components.RenderNodeContainer:
		return containerMeasuredWidth(node, padW, marginW, borderW, r)
	}
	return 0
}

func containerMeasuredWidth(node *components.RenderNode, padW, marginW, borderW int, r *canvasRenderer) int {
	if node.Style.Width > 0 {
		return node.Style.Width + padW + marginW + borderW
	}
	return containerSizedWidth(node, padW, marginW, borderW, r, r.measureNode)
}

func containerSizedWidth(node *components.RenderNode, padW, marginW, borderW int, r *canvasRenderer, measure func(*components.RenderNode) int) int {
	iconSpacing := r.resolveContainerGap(node)
	var total int
	var maxW int
	for i, child := range node.Children {
		cw := measure(child)
		if cw > maxW {
			maxW = cw
		}
		total += cw
		if i < len(node.Children)-1 {
			total += iconSpacing
		}
	}
	if node.Style.Direction == dirColumn {
		return maxW + padW + marginW + borderW
	}
	return total + padW + marginW + borderW
}

func (r *canvasRenderer) MeasureNode(node *components.RenderNode) int {
	return r.measureNode(node)
}

func (r *canvasRenderer) measureNodeDimensions(node *components.RenderNode) (width, height int) {
	if node == nil {
		return 0, 0
	}

	fontSize := effectiveFontSize(node.Style.FontSize, r.theme.TextFontSize, 12)
	paddingW := node.Style.Padding[1] + node.Style.Padding[3]
	paddingH := node.Style.Padding[0] + node.Style.Padding[2]
	marginW := node.Style.Margin[1] + node.Style.Margin[3]
	marginH := node.Style.Margin[0] + node.Style.Margin[2]
	borderW := node.Style.BorderWidth * 2

	w, h := dimsForNodeType(node, fontSize, paddingW, paddingH, marginW, marginH, borderW, r)
	if node.Style.Height > 0 {
		h = node.Style.Height + paddingH + marginH + borderW
	}
	return w, h
}

func dimsForNodeType(node *components.RenderNode, fontSize, padW, padH, marginW, marginH, borderW int, r *canvasRenderer) (int, int) {
	switch node.Type {
	case components.RenderNodeText:
		textWidth, textHeight := r.measureText(node.Text, fontSize)
		w := textWidth
		if node.Style.Width > 0 {
			w = node.Style.Width
		}
		return w + padW + marginW + borderW, textHeight + padH + marginH + borderW
	case components.RenderNodeImage:
		w := fontSize
		if node.Style.Width > 0 {
			w = node.Style.Width
		}
		imageHeight := fontSize
		if node.Image != nil {
			// Inline images are drawn as squares at the configured width, not at
			// the text font size. Flex needs the same height to center without clipping.
			imageHeight = w
		}
		return w + padW + marginW + borderW, imageHeight + padH + marginH + borderW
	case components.RenderNodeProgress:
		return 100 + padW + marginW + borderW, fontSize + padH + marginH + borderW
	case components.RenderNodeContainer:
		return containerDims(node, padW, padH, marginW, marginH, borderW, r)
	}
	return 50 + padW + marginW + borderW, 20 + padH + marginH + borderW
}

func containerDims(node *components.RenderNode, padW, padH, marginW, marginH, borderW int, r *canvasRenderer) (int, int) {
	iconSpacing := r.resolveContainerGap(node)
	var totalW, totalH int
	var maxW int
	var maxH int
	for i, child := range node.Children {
		cw, ch := r.measureNodeDimensions(child)
		if cw > maxW {
			maxW = cw
		}
		if ch > maxH {
			maxH = ch
		}
		totalW += cw
		totalH += ch
		if i < len(node.Children)-1 {
			totalW += iconSpacing
			totalH += iconSpacing
		}
	}
	var w int
	if node.Style.Width > 0 {
		w = node.Style.Width + padW + marginW + borderW
	} else if node.Style.Direction == dirColumn {
		w = maxW + padW + marginW + borderW
	} else {
		w = totalW + padW + marginW + borderW
	}
	if node.Style.Direction == dirColumn {
		maxH = totalH
	}
	return w, maxH + padH + marginH + borderW
}

func (r *canvasRenderer) MeasureNodeDimensions(node *components.RenderNode) (int, int) {
	return r.measureNodeDimensions(node)
}

func (r *canvasRenderer) measureText(text string, fontSize int) (int, int) {
	if r.fonts != nil {
		w, h, err := r.fonts.MeasureText(text, fontSize)
		if err == nil {
			return w, h
		}
	}
	return len(text) * fontSize / 2, fontSize
}

func (r *canvasRenderer) renderNodeToImage(node *components.RenderNode, c *Canvas, x, y, width, height int) {
	r.renderNodeToImageWithFg(node, c, x, y, width, height, nil)
}

func (r *canvasRenderer) renderNodeToImageWithFg(node *components.RenderNode, c *Canvas, x, y, width, height int, defaultFg *color.RGBA) {
	if node == nil {
		return
	}

	nodeX, nodeY, nodeW, nodeH := marginAdjustedRect(node.Style, x, y, width, height)
	if nodeW <= 0 || nodeH <= 0 {
		return
	}

	r.renderBackground(node, c, nodeX, nodeY, nodeW, nodeH)

	if nodeW > 0 && nodeH > 0 {
		r.setClickRegion(node, c, nodeX, nodeY, nodeW, nodeH)
	}

	switch node.Type {
	case components.RenderNodeText:
		r.renderTextWithFg(node, c, nodeX, nodeY, nodeW, nodeH, defaultFg)
	case components.RenderNodeImage:
		r.renderImageWithFallback(node, c, nodeX, nodeY, nodeW, nodeH)
	case components.RenderNodeContainer:
		r.renderContainerChildren(node, c, nodeX, nodeY, nodeW, nodeH, defaultFg)
	case components.RenderNodeProgress:
		r.renderProgressToImage(node, c, nodeX, nodeY, nodeW, nodeH)
	}
}

func (r *canvasRenderer) setClickRegion(node *components.RenderNode, c *Canvas, nodeX, nodeY, nodeW, nodeH int) {
	bounds := image.Rect(nodeX, nodeY, nodeX+nodeW, nodeY+nodeH)
	c.SetClickRegion(bounds, node.ModuleName, node.EventPayload, node.Interactive)
	c.clickRegions[len(c.clickRegions)-1].Tooltip = node.Tooltip
	c.clickRegions[len(c.clickRegions)-1].Popup = node.Popup
	c.clickRegions[len(c.clickRegions)-1].PopupContent = node.PopupContent
	if r.debugRender && node.Interactive {
		c.DrawBorderedRect(nodeX, nodeY, nodeW, nodeH, mustRGBAFromHex("#00000000"), mustRGBAFromHex("#ff0000ff"), 1)
	}
}

func (r *canvasRenderer) renderContainerChildren(node *components.RenderNode, c *Canvas, nodeX, nodeY, nodeW, nodeH int, defaultFg *color.RGBA) {
	paddingLeft := node.Style.Padding[3]
	paddingRight := node.Style.Padding[1]
	paddingTop := node.Style.Padding[0]
	paddingBottom := node.Style.Padding[2]
	border := node.Style.BorderWidth
	innerX := nodeX + paddingLeft + border
	innerY := nodeY + paddingTop + border
	innerW := nodeW - paddingLeft - paddingRight - border*2
	innerH := nodeH - paddingTop - paddingBottom - border*2
	if innerW < 0 {
		innerW = 0
	}
	if innerH < 0 {
		innerH = 0
	}
	layout := r.computeContainerChildLayout(node, innerW, innerH)
	for i, child := range node.Children {
		if child == nil || i >= len(layout) {
			continue
		}
		rect := layout[i]
		r.renderNodeToImageWithFg(child, c, innerX+rect.X, innerY+rect.Y, rect.W, rect.H, defaultFg)
	}
}

func (r *canvasRenderer) renderBackground(node *components.RenderNode, c *Canvas, x, y, width, height int) {
	if node.Style.Background == nil && node.Style.BorderWidth == 0 {
		return
	}

	bgX, bgY := x, y
	bgW, bgH := width, height
	if bgW < 0 {
		bgW = 0
	}
	if bgH < 0 {
		bgH = 0
	}

	borderRadius := node.Style.BorderRadius
	hasBorder := node.Style.BorderWidth > 0 && node.Style.BorderColor != nil

	if node.Style.Background != nil {
		bgColor := nodeStyleColor(node.Style.Background)
		if hasBorder {
			borderColor := nodeStyleColor(node.Style.BorderColor)
			drawFilledBorderRect(c, bgX, bgY, bgW, bgH, borderRadius, bgColor, borderColor, node.Style.BorderWidth)
			return
		}
		drawFilledRect(c, bgX, bgY, bgW, bgH, borderRadius, bgColor)
		return
	}

	if hasBorder {
		borderColor := nodeStyleColor(node.Style.BorderColor)
		drawBorderedRect(c, bgX, bgY, bgW, bgH, borderRadius, borderColor, node.Style.BorderWidth)
	}
}

func nodeStyleColor(rc *components.RenderColor) color.RGBA {
	return color.RGBA{R: rc.R, G: rc.G, B: rc.B, A: rc.A}
}

func drawFilledBorderRect(c *Canvas, x, y, w, h, radius int, fill, border color.Color, borderWidth int) {
	if radius > 0 {
		c.DrawBorderedRoundedRect(x, y, w, h, radius, fill, border, borderWidth)
	} else {
		c.DrawBorderedRect(x, y, w, h, fill, border, borderWidth)
	}
}

func drawFilledRect(c *Canvas, x, y, w, h, radius int, fill color.Color) {
	if radius > 0 {
		c.DrawRoundedRect(x, y, w, h, radius, fill)
	} else {
		c.DrawFilledRect(x, y, w, h, fill)
	}
}

func drawBorderedRect(c *Canvas, x, y, w, h, radius int, border color.Color, borderWidth int) {
	if radius > 0 {
		c.DrawBorderedRoundedRect(x, y, w, h, radius, mustRGBAFromHex("#00000000"), border, borderWidth)
	} else {
		c.DrawBorderedRect(x, y, w, h, mustRGBAFromHex("#00000000"), border, borderWidth)
	}
}

func (r *canvasRenderer) renderTextWithFg(node *components.RenderNode, c *Canvas, x, y, width, height int, defaultFg *color.RGBA) {
	fontSize := effectiveFontSize(node.Style.FontSize, r.theme.TextFontSize, 12)

	textColor := resolveTextColor(node, defaultFg)

	face, err := r.fonts.GetFace(fontSize)
	if err != nil {
		return
	}

	paddingLeft := node.Style.Padding[3]
	paddingRight := node.Style.Padding[1]
	paddingTop := node.Style.Padding[0]
	paddingBottom := node.Style.Padding[2]
	borderOffset := node.Style.BorderWidth

	availableWidth := width - paddingLeft - paddingRight - borderOffset*2
	if availableWidth <= 0 {
		return
	}

	text, node := r.visibleTextNode(node, availableWidth, fontSize)
	if text == "" && node.CaretIndex == nil {
		return
	}

	textX := x + paddingLeft + borderOffset
	textY := y + paddingTop + borderOffset
	_, textHeight := r.measureText(text, fontSize)
	contentHeight := height - paddingTop - paddingBottom - borderOffset*2
	if contentHeight < 0 {
		contentHeight = 0
	}
	verticalOffset := (contentHeight - textHeight) / 2
	if verticalOffset < 0 {
		verticalOffset = 0
	}
	textY += verticalOffset
	if node.Style.Align == justifyCenter && text != "" {
		bounds, _ := font.BoundString(face, text)
		inkTop := bounds.Min.Y.Floor()
		inkHeight := bounds.Max.Y.Ceil() - inkTop
		textY = y + paddingTop + borderOffset + (contentHeight-inkHeight)/2 - inkTop - face.Metrics().Ascent.Ceil()
	}

	if err := c.DrawText(textX, textY, text, face, textColor); err != nil {
		log.Error("canvas: DrawText failed", "err", err)
	}

	r.drawTextCaret(node, c, textX, textY, text, fontSize, textHeight, textColor)
}

// visibleTextNode keeps the caret aligned with tail-clipped input without
// mutating the render tree (which may be reused by another backend/frame).
func (r *canvasRenderer) visibleTextNode(node *components.RenderNode, width, fontSize int) (string, *components.RenderNode) {
	text := node.Text
	tailClip := strings.HasPrefix(node.EventPayload, "input:")
	if node.CaretIndex == nil || tailClip {
		text = r.clipTextToWidth(text, width, fontSize, tailClip)
	}
	if tailClip && node.CaretIndex != nil {
		visible := *node
		caret := *node.CaretIndex - (len([]rune(node.Text)) - len([]rune(text)))
		visible.CaretIndex = &caret
		return text, &visible
	}
	return text, node
}

func resolveTextColor(node *components.RenderNode, defaultFg *color.RGBA) color.RGBA {
	if node.Style.Color != nil {
		return nodeStyleColor(node.Style.Color)
	}
	if defaultFg != nil {
		return *defaultFg
	}
	return mustRGBAFromHex("#c8c8c8ff")
}

// drawTextCaret renders a text caret indicator when the node has a CaretIndex set.
func (r *canvasRenderer) drawTextCaret(node *components.RenderNode, c *Canvas, textX, textY int, text string, fontSize, textHeight int, textColor color.RGBA) {
	if node.CaretIndex == nil {
		return
	}
	runes := []rune(text)
	idx := *node.CaretIndex
	if idx < 0 {
		idx = 0
	}
	if idx > len(runes) {
		idx = len(runes)
	}
	prefix := string(runes[:idx])
	prefixW, _ := r.measureText(prefix, fontSize)

	caretW := node.CaretWidth
	if caretW <= 0 {
		caretW = 1
	}
	caretColor := textColor
	if node.CaretColor != nil {
		caretColor = nodeStyleColor(node.CaretColor)
	}
	c.DrawRect(textX+prefixW, textY, caretW, textHeight, caretColor)
}

func (r *canvasRenderer) clipTextToWidth(text string, width, fontSize int, tail bool) string {
	if text == "" || width <= 0 {
		return ""
	}
	if w, _ := r.measureText(text, fontSize); w <= width {
		return text
	}

	runes := []rune(text)

	if tail {
		return clipTail(runes, width, fontSize, r)
	}
	return clipHead(runes, width, fontSize, r)
}

func clipTail(runes []rune, width, fontSize int, r *canvasRenderer) string {
	for len(runes) > 0 {
		candidate := string(runes)
		w, _ := r.measureText(candidate, fontSize)
		if w <= width {
			return candidate
		}
		runes = runes[1:]
	}
	return ""
}

func clipHead(runes []rune, width, fontSize int, r *canvasRenderer) string {
	for len(runes) > 0 {
		candidate := string(runes)
		w, _ := r.measureText(candidate, fontSize)
		if w <= width {
			return candidate
		}
		runes = runes[:len(runes)-1]
	}
	return ""
}

func marginAdjustedRect(style components.RenderStyle, x, y, width, height int) (int, int, int, int) {
	nodeX := x + style.Margin[3]
	nodeY := y + style.Margin[0]
	nodeW := width - style.Margin[3] - style.Margin[1]
	nodeH := height - style.Margin[0] - style.Margin[2]
	if nodeW < 0 {
		nodeW = 0
	}
	if nodeH < 0 {
		nodeH = 0
	}
	return nodeX, nodeY, nodeW, nodeH
}

func (r *canvasRenderer) renderImageWithFallback(node *components.RenderNode, c *Canvas, x, y, width, height int) {
	if node.Image != nil {
		r.composeContainedImage(c, node.Image, node.Style.Width, node.Style.Height, x, y, width, height)
		return
	}
	fontSize := effectiveFontSize(node.Style.FontSize, r.theme.IconFontSize, 14)

	imgSize := fontSize
	if node.Style.Width > 0 {
		imgSize = node.Style.Width
	}

	if r.canRenderImage(node, imgSize) {
		drawable, err := r.resolveImage(node, imgSize)
		if err != nil {
			log.Error("canvas: GetImage failed", "src", node.ImageSrc, "err", err)
		}
		if drawable != nil && drawable.Image() != nil {
			r.composeResolvedImage(node, c, drawable.Image(), imgSize, x, y, width, height)
			return
		}
	}

	alt := node.ImageAlt
	if alt == "" {
		alt = "No image"
	}
	r.drawImagePlaceholder(c, x, y, width, height, alt)
}

func (r *canvasRenderer) resolveImage(node *components.RenderNode, size int) (DrawableImage, error) {
	if provider, ok := r.images.(ColoredImageProvider); ok && node.Style.Color != nil {
		return provider.GetColoredImage(node.ImageSrc, size, *node.Style.Color)
	}
	return r.images.GetImage(node.ImageSrc, size)
}

func (r *canvasRenderer) composeResolvedImage(node *components.RenderNode, c *Canvas, img image.Image, size, x, y, width, height int) {
	if node.ImageFit == "contain" {
		r.composeContainedImage(c, img, size, node.Style.Height, x, y, width, height)
		return
	}
	// Preserve the existing provider-sized behavior unless contain is requested.
	r.composeImage(c, img, x, y, width, height)
}

func (r *canvasRenderer) composeContainedImage(c *Canvas, img image.Image, preferredWidth, preferredHeight, x, y, width, height int) {
	fitted := fittedImage(img, imageDimensionLimit(preferredWidth, width), imageDimensionLimit(preferredHeight, height))
	x += max(0, (width-fitted.Bounds().Dx())/2)
	r.composeImage(c, fitted, x, y, width, height)
}

func imageDimensionLimit(configured, available int) int {
	if configured > 0 {
		return min(configured, available)
	}
	return available
}

// fittedImage contains the source in the destination without stretching or
// cropping. Both inline and provider-backed icons follow the same sizing rule.
func fittedImage(img image.Image, width, height int) image.Image {
	bounds := img.Bounds()
	sw, sh := bounds.Dx(), bounds.Dy()
	if width <= 0 || height <= 0 || sw <= 0 || sh <= 0 {
		return img
	}
	w, h := width, max(1, sh*width/sw)
	if h > height {
		w, h = max(1, sw*height/sh), height
	}
	if sw == w && sh == h {
		return img
	}
	scaled := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.ApproxBiLinear.Scale(scaled, scaled.Bounds(), img, bounds, draw.Src, nil)
	return scaled
}

func (r *canvasRenderer) canRenderImage(node *components.RenderNode, imgSize int) bool {
	return r.images != nil && node.ImageSrc != "" && imgSize > 0
}

func (r *canvasRenderer) composeImage(c *Canvas, srcImg image.Image, x, y, width, height int) {
	bounds := srcImg.Bounds()
	dst := c.Image()
	verticalOffset := (height - bounds.Dy()) / 2
	if verticalOffset < 0 {
		verticalOffset = 0
	}

	// Pre-clip iteration bounds to avoid per-pixel checks.
	clipW, clipH := clampedCopySize(bounds.Dx(), bounds.Dy(), width, height)
	dstBounds := dst.Bounds()
	startY := y + verticalOffset

	for dy := 0; dy < clipH; dy++ {
		dstY := startY + dy
		if dstY < 0 || dstY >= dstBounds.Dy() {
			continue
		}
		copySingleRow(dst, srcImg, bounds, x, dstY, dy, clipW, dstBounds)
	}
}

// clampedCopySize returns the source dimensions clipped to fit within dstW/dstH.
func clampedCopySize(srcW, srcH, maxW, maxH int) (int, int) {
	if srcW > maxW {
		srcW = maxW
	}
	if srcH > maxH {
		srcH = maxH
	}
	return srcW, srcH
}

// copySingleRow blits one row from srcImg into dst at the given positions.
func copySingleRow(dst *image.RGBA, srcImg image.Image, bounds image.Rectangle, dstStartX, dstY, srcY, count int, dstBounds image.Rectangle) {
	for dx := 0; dx < count; dx++ {
		dstX := dstStartX + dx
		if dstX < 0 || dstX >= dstBounds.Dx() {
			continue
		}
		src, ok := color.RGBAModel.Convert(srcImg.At(bounds.Min.X+dx, bounds.Min.Y+srcY)).(color.RGBA)
		if !ok {
			continue
		}
		current := dst.RGBAAt(dstX, dstY)
		dst.SetRGBA(dstX, dstY, blendRGBAOver(current, src))
	}
}

func (r *canvasRenderer) drawImagePlaceholder(c *Canvas, x, y, width, height int, text string) {
	if width <= 0 || height <= 0 {
		return
	}
	placeholderBg := mustRGBAFromHex("#3c3c3cff")
	placeholderFg := mustRGBAFromHex("#dcdcdcff")
	c.DrawBorderedRect(x, y, width, height, placeholderBg, placeholderFg, 1)

	fontSize := r.theme.TextFontSize
	if fontSize <= 0 {
		fontSize = 12
	}
	r.drawPlaceholderLabel(c, x, y, width, height, text, fontSize, placeholderFg)
}

// drawPlaceholderLabel renders truncated label text centered inside the placeholder.
func (r *canvasRenderer) drawPlaceholderLabel(c *Canvas, x, y, width, height int, text string, fontSize int, fg color.RGBA) {
	if text == "" || r.fonts == nil {
		return
	}
	face, err := r.fonts.GetFace(fontSize)
	if err != nil {
		return
	}
	text = clipTextForPlaceholder(text, width, fontSize)
	if text == "" {
		return
	}
	if err := c.DrawText(x+2, y+(height-fontSize)/2, text, face, fg); err != nil {
		log.Error("canvas: DrawText failed", "err", err)
	}
}

// clipTextForPlaceholder truncates text with ellipsis to fit a given pixel width.
func clipTextForPlaceholder(text string, width, fontSize int) string {
	maxChars := width / (fontSize / 2)
	if maxChars <= 0 {
		return ""
	}
	if len(text) > maxChars {
		if maxChars > 3 {
			text = text[:maxChars-3] + "..."
		} else {
			text = text[:maxChars]
		}
	}
	return text
}

func blendRGBAOver(dst, src color.RGBA) color.RGBA {
	if src.A == 255 {
		return src
	}
	if src.A == 0 {
		return dst
	}

	sa := float64(src.A) / 255.0
	da := float64(dst.A) / 255.0
	outA := sa + da*(1.0-sa)

	r := (float64(src.R)*sa + float64(dst.R)*da*(1.0-sa)) / outA
	g := (float64(src.G)*sa + float64(dst.G)*da*(1.0-sa)) / outA
	b := (float64(src.B)*sa + float64(dst.B)*da*(1.0-sa)) / outA

	return color.RGBA{R: uint8(r + 0.5), G: uint8(g + 0.5), B: uint8(b + 0.5), A: uint8(outA*255.0 + 0.5)}
}

func (r *canvasRenderer) renderProgressToImage(node *components.RenderNode, c *Canvas, x, y, w, h int) {
	bgColor := mustRGBAFromHex("#3c3c3cff")
	if node.Style.Background != nil {
		bgColor = nodeStyleColor(node.Style.Background)
	}

	padding := 2
	borderRadius := node.Style.BorderRadius
	if borderRadius > 0 {
		c.DrawRoundedRect(x+padding, y+padding, w-2*padding, h-2*padding, borderRadius, bgColor)
	} else {
		c.DrawFilledRect(x+padding, y+padding, w-2*padding, h-2*padding, bgColor)
	}
}
