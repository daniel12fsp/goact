// Package flex implements a CSS Flexbox-like layout algorithm.
package flex

// Direction specifies the main axis direction of a flex container.
type Direction int

const (
	// Row places flex items along the horizontal axis.
	Row Direction = iota
	// Column places flex items along the vertical axis.
	Column
)

// WrapDirection specifies how flex items wrap when overflowing.
type WrapDirection int

const (
	// WrapNormal wraps items in the default direction.
	WrapNormal WrapDirection = iota
	// WrapReverse wraps items in the reverse direction.
	WrapReverse
)

// JustifyContent specifies how items are spaced along the main axis.
type JustifyContent int

const (
	// JustifyFlexStart packs items at the start of the main axis.
	JustifyFlexStart JustifyContent = iota
	// JustifyCenter centers items along the main axis.
	JustifyCenter
	// JustifyFlexEnd packs items at the end of the main axis.
	JustifyFlexEnd
	// JustifySpaceBetween evenly spaces items with no outer gaps.
	JustifySpaceBetween
	// JustifySpaceAround evenly spaces items with half outer gaps.
	JustifySpaceAround
	// JustifySpaceEvenly evenly spaces items with equal outer gaps.
	JustifySpaceEvenly
)

// AlignItems specifies how items are aligned along the cross axis.
type AlignItems int

const (
	// AlignStretch stretches items to fill the cross axis.
	AlignStretch AlignItems = iota
	// AlignFlexStart aligns items at the start of the cross axis.
	AlignFlexStart
	// AlignCenter centers items along the cross axis.
	AlignCenter
	// AlignFlexEnd aligns items at the end of the cross axis.
	AlignFlexEnd
	// AlignBaseline aligns items by their text baseline.
	AlignBaseline
)

// AlignContent specifies how lines are spaced along the cross axis.
type AlignContent int

const (
	// AlignContentNormal uses the default content alignment.
	AlignContentNormal AlignContent = iota
	// AlignContentFlexStart packs lines at the start of the cross axis.
	AlignContentFlexStart
	// AlignContentFlexEnd packs lines at the end of the cross axis.
	AlignContentFlexEnd
	// AlignContentCenter centers lines along the cross axis.
	AlignContentCenter
	// AlignContentSpaceBetween evenly spaces lines with no outer gaps.
	AlignContentSpaceBetween
	// AlignContentSpaceAround evenly spaces lines with half outer gaps.
	AlignContentSpaceAround
)

// Container holds the layout properties for a flex container.
type Container struct {
	Direction      Direction
	Wrap           bool
	WrapDirection  WrapDirection
	JustifyContent JustifyContent
	AlignItems     AlignItems
	AlignContent   AlignContent
	Gap            int
	RowGap         int
	ColumnGap      int
}

// Item holds the layout properties for a single flex item.
type Item struct {
	FlexGrow   float64
	FlexShrink float64
	FlexBasis  int
	MinW       int
	MinH       int
	MaxW       int
	MaxH       int
	IntrinsicW int
	IntrinsicH int
	AlignSelf  AlignItems
	Margin     [4]int
	Padding    [4]int
}

// Rect describes the position and size of a laid-out element.
type Rect struct {
	X, Y, W, H int
}

// Compute calculates the flex layout for the given items within the parent bounds.
func Compute(container Container, parentW, parentH int, items []Item) []Rect {
	if len(items) == 0 {
		return nil
	}

	gap := effectiveGap(container)

	var lines [][]int
	var lineHeights []int

	if container.Direction == Row {
		lines, lineHeights = computeRowLines(container, parentW, parentH, items, gap)
	} else {
		lines, lineHeights = computeColumnLines(container, parentW, parentH, items, gap)
	}

	result := placeItemsOnLines(container, parentW, parentH, items, lines, lineHeights, gap)

	applyJustifyContent(container, parentW, parentH, result, lines, items, gap)
	applyWrapDirection(container, parentW, parentH, result, lines, items, gap)

	return result
}

func effectiveGap(container Container) int {
	gap := container.Gap
	if container.RowGap > 0 && container.Direction == Row {
		gap = container.RowGap
	}
	if container.ColumnGap > 0 && container.Direction == Column {
		gap = container.ColumnGap
	}
	return gap
}

func placeItemsOnLines(container Container, parentW, parentH int, items []Item, lines [][]int, lineHeights []int, gap int) []Rect {
	result := make([]Rect, len(items))
	globalY := 0
	globalX := 0

	for lineIdx, lineItems := range lines {
		lineSize := lineHeights[lineIdx]
		mainPos := 0

		for _, itemIdx := range lineItems {
			item := items[itemIdx]
			w, h := computeItemSize(item, container, parentW, parentH, items, lineItems, gap)

			w = clampInt(w, item.MinW, item.MaxW, 1)
			h = clampInt(h, item.MinH, item.MaxH, 1)

			x, y := itemPosition(container, item, w, h, parentW, parentH, mainPos, globalY, globalX)
			result[itemIdx] = Rect{X: x, Y: y, W: w, H: h}

			if container.Direction == Row {
				mainPos += w + gap
			} else {
				mainPos += h + gap
			}
		}

		if container.Direction == Row {
			globalY += lineSize + gap
		} else {
			globalX += lineSize + gap
		}
	}
	return result
}

func clampInt(val, min, max, fallback int) int {
	if min > 0 && val < min {
		val = min
	}
	if max > 0 && val > max {
		val = max
	}
	if val < fallback {
		val = fallback
	}
	return val
}

func itemPosition(container Container, item Item, w, h, parentW, parentH, mainPos, globalY, globalX int) (int, int) {
	if container.Direction == Row {
		marginTop := item.Margin[0]
		alignY := computeAlignY(item, container, h, parentH)
		return mainPos, globalY + marginTop + alignY
	}
	alignX := computeAlignX(item, container, w, parentW)
	return globalX + alignX, mainPos
}

func computeRowLines(container Container, parentW, parentH int, items []Item, gap int) ([][]int, []int) {
	return computeLines(container, parentW, parentH, items, gap, true)
}

func computeColumnLines(container Container, parentW, parentH int, items []Item, gap int) ([][]int, []int) {
	return computeLines(container, parentW, parentH, items, gap, false)
}

func computeLines(container Container, parentW, parentH int, items []Item, gap int, isRow bool) ([][]int, []int) {
	if !container.Wrap {
		indices := make([]int, len(items))
		for i := range indices {
			indices[i] = i
		}
		if isRow {
			return [][]int{indices}, []int{computeMaxIntrinsicH(items)}
		}
		return [][]int{indices}, []int{computeMaxIntrinsicW(items)}
	}

	return wrapLines(items, gap, parentSize(container, parentW, parentH, isRow), isRow)
}

func parentSize(_ Container, parentW, parentH int, isRow bool) int {
	if isRow {
		return parentW
	}
	return parentH
}

func wrapLines(items []Item, gap, parentSize int, isRow bool) ([][]int, []int) {
	getIntrinsic := intrinsicGetter(isRow)
	getCrossSize := crossSizeGetter(isRow)

	var lines [][]int
	currentLine := make([]int, 0, len(items))
	var currentSize int

	for i, item := range items {
		itemSize := getIntrinsic(item)

		if currentSize+itemSize > parentSize && len(currentLine) > 0 {
			lines = append(lines, currentLine)
			currentLine = []int{}
			currentSize = 0
		}

		currentLine = append(currentLine, i)
		currentSize += itemSize + gap
	}

	if len(currentLine) > 0 {
		lines = append(lines, currentLine)
	}

	lineSizes := lineCrossSizes(lines, items, getCrossSize)
	return lines, lineSizes
}

func intrinsicGetter(isRow bool) func(Item) int {
	if isRow {
		return func(item Item) int {
			if item.FlexBasis != 0 {
				return item.FlexBasis
			}
			return item.IntrinsicW
		}
	}
	return func(item Item) int {
		if item.FlexBasis != 0 {
			return item.FlexBasis
		}
		return item.IntrinsicH
	}
}

func crossSizeGetter(isRow bool) func(Item) int {
	if isRow {
		return func(item Item) int { return item.IntrinsicH }
	}
	return func(item Item) int { return item.IntrinsicW }
}

func lineCrossSizes(lines [][]int, items []Item, getCrossSize func(Item) int) []int {
	lineSizes := make([]int, len(lines))
	for i, line := range lines {
		maxCross := 0
		for _, itemIdx := range line {
			if sz := getCrossSize(items[itemIdx]); sz > maxCross {
				maxCross = sz
			}
		}
		lineSizes[i] = maxCross
	}
	return lineSizes
}

func computeMaxIntrinsicH(items []Item) int {
	maxH := 0
	for _, item := range items {
		if item.IntrinsicH > maxH {
			maxH = item.IntrinsicH
		}
	}
	if maxH == 0 {
		maxH = 30
	}
	return maxH
}

func computeMaxIntrinsicW(items []Item) int {
	maxW := 0
	for _, item := range items {
		if item.IntrinsicW > maxW {
			maxW = item.IntrinsicW
		}
	}
	if maxW == 0 {
		maxW = 50
	}
	return maxW
}

func computeItemSize(item Item, container Container, parentW, parentH int, items []Item, lineItems []int, gap int) (int, int) {
	if container.Direction == Row {
		return computeRowItemSize(item, items, lineItems, parentW, parentH, container.AlignItems, gap)
	}
	// For Column direction, the main axis is vertical (parentH) and cross axis is horizontal (parentW).
	return computeColumnItemSize(item, items, lineItems, parentH, parentW, container.AlignItems, gap)
}

func computeRowItemSize(item Item, items []Item, lineItems []int, mainSize, crossSize int, containerAlign AlignItems, gap int) (int, int) {
	flexBasis := item.FlexBasis
	if flexBasis == 0 {
		flexBasis = item.IntrinsicW
	}

	totalBasis := totalLineBasis(items, lineItems, true)
	flexBasis = applyFlexGrowShrink(flexBasis, item.FlexGrow, item.FlexShrink, totalBasis, mainSize, lineItems, items, gap)

	w := flexBasis
	h := crossDimension(crossSize, item.AlignSelf, containerAlign, item.IntrinsicH)
	return w, h
}

func computeColumnItemSize(item Item, items []Item, lineItems []int, mainSize, crossSize int, containerAlign AlignItems, gap int) (int, int) {
	flexBasis := item.FlexBasis
	if flexBasis == 0 {
		flexBasis = item.IntrinsicH
	}

	totalBasis := totalLineBasis(items, lineItems, false)
	flexBasis = applyFlexGrowShrink(flexBasis, item.FlexGrow, item.FlexShrink, totalBasis, mainSize, lineItems, items, gap)

	h := flexBasis
	w := crossDimension(crossSize, item.AlignSelf, containerAlign, item.IntrinsicW)
	return w, h
}

func totalLineBasis(items []Item, lineItems []int, isRow bool) int {
	total := 0
	for _, idx := range lineItems {
		b := items[idx].FlexBasis
		if b == 0 {
			if isRow {
				b = items[idx].IntrinsicW
			} else {
				b = items[idx].IntrinsicH
			}
		}
		total += b
	}
	return total
}

func applyFlexGrowShrink(basis int, grow, shrink float64, totalBasis, mainSize int, lineItems []int, items []Item, gap int) int {
	available := mainSize - gap*(len(lineItems)-1)

	if totalBasis < available && grow > 0 {
		totalGrow := 0.0
		for _, idx := range lineItems {
			totalGrow += items[idx].FlexGrow
		}
		if totalGrow > 0 {
			extra := available - totalBasis
			basis = basis + int(float64(extra)*(grow/totalGrow))
		}
	} else if totalBasis > available && shrink > 0 {
		shrinkRatio := float64(shrink) * float64(basis)
		totalShrink := 0.0
		for _, idx := range lineItems {
			b := items[idx].FlexBasis
			if b == 0 {
				b = items[idx].IntrinsicW
			}
			totalShrink += items[idx].FlexShrink * float64(b)
		}
		if totalShrink > 0 {
			overflow := totalBasis - available
			basis = basis - int(float64(overflow)*(shrinkRatio/totalShrink))
		}
	}
	return basis
}

func crossDimension(crossSize int, selfAlign, containerAlign AlignItems, intrinsic int) int {
	align := selfAlign
	if align == 0 {
		align = containerAlign
	}

	if align == AlignStretch {
		return crossSize
	}
	if intrinsic == 0 {
		return crossSize
	}
	return intrinsic
}

func computeAlignY(item Item, container Container, itemH, parentH int) int {
	alignItems := item.AlignSelf
	if alignItems == 0 {
		alignItems = container.AlignItems
	}
	return alignOffset(alignItems, itemH, parentH)
}

func computeAlignX(item Item, container Container, itemW, parentW int) int {
	alignItems := item.AlignSelf
	if alignItems == 0 {
		alignItems = container.AlignItems
	}
	return alignOffset(alignItems, itemW, parentW)
}

func alignOffset(align AlignItems, itemSize, parentSize int) int {
	switch align {
	case AlignStretch, AlignFlexStart, AlignBaseline:
		return 0
	case AlignFlexEnd:
		return parentSize - itemSize
	case AlignCenter:
		return (parentSize - itemSize) / 2
	default:
		return 0
	}
}

func applyJustifyContent(container Container, parentW, parentH int, result []Rect, lines [][]int, _ []Item, gap int) {
	justify := container.JustifyContent
	if justify == 0 {
		justify = JustifyFlexStart
	}

	for _, lineItems := range lines {
		if len(lineItems) == 0 {
			continue
		}

		lineSize, parentSize := measureLine(container, result, lineItems, gap, parentW, parentH)
		remaining := parentSize - lineSize
		if remaining <= 0 {
			continue
		}

		applyJustifyMode(justify, container.Direction, result, lineItems, remaining, gap)
	}
}

func measureLine(container Container, result []Rect, lineItems []int, gap, parentW, parentH int) (int, int) {
	if container.Direction == Row {
		lineSize := 0
		for _, itemIdx := range lineItems {
			lineSize += result[itemIdx].W
		}
		return lineSize + gap*(len(lineItems)-1), parentW
	}
	lineSize := 0
	for _, itemIdx := range lineItems {
		lineSize += result[itemIdx].H
	}
	return lineSize + gap*(len(lineItems)-1), parentH
}

func applyJustifyMode(justify JustifyContent, dir Direction, result []Rect, lineItems []int, remaining int, gap int) {
	switch justify {
	case JustifyCenter:
		offset := remaining / 2
		for _, itemIdx := range lineItems {
			shiftItem(result, itemIdx, dir, offset)
		}
	case JustifyFlexEnd:
		for _, itemIdx := range lineItems {
			shiftItem(result, itemIdx, dir, remaining)
		}
	case JustifySpaceBetween:
		if len(lineItems) > 1 {
			space := remaining / (len(lineItems) - 1)
			for i, itemIdx := range lineItems {
				shiftItem(result, itemIdx, dir, i*space)
			}
		}
	case JustifySpaceAround:
		justifySpaceAround(dir, result, lineItems, remaining, gap)
	case JustifySpaceEvenly:
		justifySpaceEvenly(dir, result, lineItems, remaining)
	}
}

func shiftItem(result []Rect, idx int, dir Direction, offset int) {
	if dir == Row {
		result[idx].X += offset
	} else {
		result[idx].Y += offset
	}
}

func justifySpaceAround(dir Direction, result []Rect, lineItems []int, remaining int, gap int) {
	if len(lineItems) == 0 {
		return
	}
	spacePerItem := remaining / len(lineItems)
	for i, itemIdx := range lineItems {
		if i == 0 {
			shiftItem(result, itemIdx, dir, spacePerItem/2)
		} else {
			prevItem := result[lineItems[i-1]]
			if dir == Row {
				result[itemIdx].X = prevItem.X + prevItem.W + gap + spacePerItem
			} else {
				result[itemIdx].Y = prevItem.Y + prevItem.H + gap + spacePerItem
			}
		}
	}
}

func justifySpaceEvenly(dir Direction, result []Rect, lineItems []int, remaining int) {
	gapCount := len(lineItems) - 1
	spacePerGap := float64(remaining) / float64(gapCount+1)
	for i, itemIdx := range lineItems {
		offset := int(float64(i)*spacePerGap) + int(spacePerGap/2)
		shiftItem(result, itemIdx, dir, offset)
	}
}

func applyWrapDirection(container Container, _ int, _ int, result []Rect, _ [][]int, _ []Item, _ int) {
	if container.WrapDirection != WrapReverse {
		return
	}

	if container.Direction == Row {
		// Reverse cross-axis (Y) positions so the last line is at the top.
		minY, maxY := findExtent(result, func(r Rect) int { return r.Y }, func(r Rect) int { return r.Y + r.H })
		for i := range result {
			result[i].Y = maxY - result[i].Y - result[i].H + minY
		}
	} else {
		// Column direction: reverse cross-axis (X) positions.
		minX, maxX := findExtent(result, func(r Rect) int { return r.X }, func(r Rect) int { return r.X + r.W })
		for i := range result {
			result[i].X = maxX - result[i].X - result[i].W + minX
		}
	}
}

// findExtent returns the minimum start and maximum end of the given dimension across all rects.
func findExtent(result []Rect, start func(Rect) int, end func(Rect) int) (int, int) {
	minStart := start(result[0])
	maxEnd := end(result[0])
	for i := range result {
		if s := start(result[i]); s < minStart {
			minStart = s
		}
		if e := end(result[i]); e > maxEnd {
			maxEnd = e
		}
	}
	return minStart, maxEnd
}
