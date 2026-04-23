package flex

type Direction int

const (
	Row Direction = iota
	Column
)

type WrapDirection int

const (
	WrapNormal WrapDirection = iota
	WrapReverse
)

type JustifyContent int

const (
	JustifyFlexStart JustifyContent = iota
	JustifyCenter
	JustifyFlexEnd
	JustifySpaceBetween
	JustifySpaceAround
	JustifySpaceEvenly
)

type AlignItems int

const (
	AlignStretch AlignItems = iota
	AlignFlexStart
	AlignCenter
	AlignFlexEnd
	AlignBaseline
)

type AlignContent int

const (
	AlignContentNormal AlignContent = iota
	AlignContentFlexStart
	AlignContentFlexEnd
	AlignContentCenter
	AlignContentSpaceBetween
	AlignContentSpaceAround
)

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

type Rect struct {
	X, Y, W, H int
}

//nolint:gocyclo // flex layout computes wrapping, sizing, alignment, and justification in one pass
func Compute(container Container, parentW, parentH int, items []Item) []Rect {
	if len(items) == 0 {
		return nil
	}

	gap := container.Gap
	if container.RowGap > 0 && container.Direction == Row {
		gap = container.RowGap
	}
	if container.ColumnGap > 0 && container.Direction == Column {
		gap = container.ColumnGap
	}

	var lines [][]int
	var lineHeights []int

	if container.Direction == Row {
		lines, lineHeights = computeRowLines(container, parentW, parentH, items, gap)
	} else {
		lines, lineHeights = computeColumnLines(container, parentW, parentH, items, gap)
	}

	result := make([]Rect, len(items))
	globalY := 0
	globalX := 0

	for lineIdx, lineItems := range lines {
		lineSize := lineHeights[lineIdx]
		mainPos := 0

		for _, itemIdx := range lineItems {
			item := items[itemIdx]
			w, h := computeItemSize(item, container, parentW, parentH, mainPos, lineItems, items, gap, lines, lineIdx)

			if item.MinW > 0 && w < item.MinW {
				w = item.MinW
			}
			if item.MaxW > 0 && w > item.MaxW {
				w = item.MaxW
			}
			if item.MinH > 0 && h < item.MinH {
				h = item.MinH
			}
			if item.MaxH > 0 && h > item.MaxH {
				h = item.MaxH
			}

			if w < 1 {
				w = 1
			}
			if h < 1 {
				h = 1
			}

			var x, y int
			if container.Direction == Row {
				marginTop := item.Margin[0]
				alignY := computeAlignY(item, container, h, parentH)
				x = mainPos
				y = globalY + marginTop + alignY
			} else {
				alignX := computeAlignX(item, container, w, parentW)
				x = globalX + alignX
				y = mainPos
			}

			result[itemIdx] = Rect{
				X: x,
				Y: y,
				W: w,
				H: h,
			}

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

	applyJustifyContent(container, parentW, parentH, result, lines, items, gap)
	applyWrapDirection(container, parentW, parentH, result, lines, items, gap)

	return result
}

func computeRowLines(container Container, parentW, parentH int, items []Item, gap int) ([][]int, []int) {
	return computeLines(container, parentW, parentH, items, gap, true)
}

func computeColumnLines(container Container, parentW, parentH int, items []Item, gap int) ([][]int, []int) {
	return computeLines(container, parentW, parentH, items, gap, false)
}

//nolint:gocyclo // line breaking handles row/column modes and wrapping constraints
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

	var lines [][]int
	var currentLine []int
	var currentSize int

	getIntrinsic := func(item Item) int {
		if isRow {
			sz := item.FlexBasis
			if sz == 0 {
				sz = item.IntrinsicW
			}
			return sz
		}
		sz := item.FlexBasis
		if sz == 0 {
			sz = item.IntrinsicH
		}
		return sz
	}

	getCrossSize := func(item Item) int {
		if isRow {
			return item.IntrinsicH
		}
		return item.IntrinsicW
	}

	parentSize := parentW
	if !isRow {
		parentSize = parentH
	}

	for i, item := range items {
		itemSize := getIntrinsic(item)

		needsWrap := currentSize+itemSize > parentSize && len(currentLine) > 0

		if needsWrap {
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

	lineSizes := make([]int, len(lines))
	for i, line := range lines {
		maxCross := 0
		for _, itemIdx := range line {
			if getCrossSize(items[itemIdx]) > maxCross {
				maxCross = getCrossSize(items[itemIdx])
			}
		}
		lineSizes[i] = maxCross
	}

	return lines, lineSizes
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

//nolint:gocyclo,nestif // sizing blends grow/shrink logic with axis-specific stretching rules
func computeItemSize(item Item, container Container, parentMainSize, parentCrossSize, itemPos int, lineItems []int, items []Item, gap int, lines [][]int, lineIdx int) (int, int) {

	flexGrow := item.FlexGrow
	flexShrink := item.FlexShrink

	if container.Direction == Row {
		flexBasis := item.FlexBasis
		if flexBasis == 0 {
			flexBasis = item.IntrinsicW
		}

		totalBasis := 0
		for _, idx := range lineItems {
			b := items[idx].FlexBasis
			if b == 0 {
				b = items[idx].IntrinsicW
			}
			totalBasis += b
		}

		mainSize := parentMainSize - gap*(len(lineItems)-1)

		if totalBasis < mainSize && flexGrow > 0 {
			totalGrow := 0.0
			for _, idx := range lineItems {
				totalGrow += items[idx].FlexGrow
			}
			if totalGrow > 0 {
				extra := mainSize - totalBasis
				flexBasis = flexBasis + int(float64(extra)*(flexGrow/totalGrow))
			}
		} else if totalBasis > mainSize && flexShrink > 0 {
			shrinkRatio := float64(flexShrink) * float64(flexBasis)
			totalShrink := 0.0
			for _, idx := range lineItems {
				b := items[idx].FlexBasis
				if b == 0 {
					b = items[idx].IntrinsicW
				}
				s := items[idx].FlexShrink * float64(b)
				totalShrink += s
			}
			if totalShrink > 0 {
				overflow := totalBasis - mainSize
				flexBasis = flexBasis - int(float64(overflow)*(shrinkRatio/totalShrink))
			}
		}

		w := flexBasis
		h := item.IntrinsicH

		alignItems := item.AlignSelf
		if alignItems == 0 {
			alignItems = container.AlignItems
		}

		if alignItems == AlignStretch {
			h = parentCrossSize
		} else if h == 0 {
			h = parentCrossSize
		}

		return w, h
	}

	flexBasis := item.FlexBasis
	if flexBasis == 0 {
		flexBasis = item.IntrinsicH
	}

	h := flexBasis
	w := item.IntrinsicW

	alignItems := item.AlignSelf
	if alignItems == 0 {
		alignItems = container.AlignItems
	}

	if alignItems == AlignStretch {
		w = parentCrossSize
	} else if w == 0 {
		w = 50
	}

	return w, h
}

func computeAlignY(item Item, container Container, itemH, parentH int) int {
	alignItems := item.AlignSelf
	if alignItems == 0 {
		alignItems = container.AlignItems
	}

	switch alignItems {
	case AlignStretch:
		return 0
	case AlignFlexStart:
		return 0
	case AlignFlexEnd:
		return parentH - itemH
	case AlignCenter:
		return (parentH - itemH) / 2
	case AlignBaseline:
		return 0
	default:
		return 0
	}
}

func computeAlignX(item Item, container Container, itemW, parentW int) int {
	alignItems := item.AlignSelf
	if alignItems == 0 {
		alignItems = container.AlignItems
	}

	switch alignItems {
	case AlignStretch:
		return 0
	case AlignFlexStart:
		return 0
	case AlignFlexEnd:
		return parentW - itemW
	case AlignCenter:
		return (parentW - itemW) / 2
	case AlignBaseline:
		return 0
	default:
		return 0
	}
}

//nolint:gocyclo,nestif // all justify-content modes are handled in one switch for both axes
func applyJustifyContent(container Container, parentW, parentH int, result []Rect, lines [][]int, items []Item, gap int) {
	for _, lineItems := range lines {
		if len(lineItems) == 0 {
			continue
		}

		var lineSize, parentSize int
		if container.Direction == Row {
			lineSize = 0
			for _, itemIdx := range lineItems {
				lineSize += result[itemIdx].W
			}
			lineSize += gap * (len(lineItems) - 1)
			parentSize = parentW
		} else {
			lineSize = 0
			for _, itemIdx := range lineItems {
				lineSize += result[itemIdx].H
			}
			lineSize += gap * (len(lineItems) - 1)
			parentSize = parentH
		}

		remaining := parentSize - lineSize
		if remaining <= 0 {
			continue
		}

		justify := container.JustifyContent
		if justify == 0 {
			justify = JustifyFlexStart
		}

		switch justify {
		case JustifyFlexStart:
		case JustifyCenter:
			offset := remaining / 2
			for _, itemIdx := range lineItems {
				if container.Direction == Row {
					result[itemIdx].X += offset
				} else {
					result[itemIdx].Y += offset
				}
			}
		case JustifyFlexEnd:
			for _, itemIdx := range lineItems {
				if container.Direction == Row {
					result[itemIdx].X += remaining
				} else {
					result[itemIdx].Y += remaining
				}
			}
		case JustifySpaceBetween:
			if len(lineItems) > 1 {
				space := remaining / (len(lineItems) - 1)
				for i, itemIdx := range lineItems {
					if container.Direction == Row {
						result[itemIdx].X += i * space
					} else {
						result[itemIdx].Y += i * space
					}
				}
			}
		case JustifySpaceAround:
			if len(lineItems) > 0 {
				spacePerItem := remaining / len(lineItems)
				for i, itemIdx := range lineItems {
					offset := spacePerItem / 2
					if i == 0 {
						if container.Direction == Row {
							result[itemIdx].X += offset
						} else {
							result[itemIdx].Y += offset
						}
					} else {
						prevItemIdx := lineItems[i-1]
						prevItem := result[prevItemIdx]
						if container.Direction == Row {
							result[itemIdx].X = prevItem.X + prevItem.W + gap + spacePerItem
						} else {
							result[itemIdx].Y = prevItem.Y + prevItem.H + gap + spacePerItem
						}
					}
				}
			}
		case JustifySpaceEvenly:
			gapCount := len(lineItems) - 1
			spacePerGap := float64(remaining) / float64(gapCount+1)
			for i, itemIdx := range lineItems {
				offset := int(float64(i)*spacePerGap) + int(spacePerGap/2)
				if container.Direction == Row {
					result[itemIdx].X += offset
				} else {
					result[itemIdx].Y += offset
				}
			}
		}
	}
}

func applyWrapDirection(container Container, parentW, parentH int, result []Rect, lines [][]int, items []Item, gap int) {
	if container.WrapDirection != WrapReverse {
		return
	}

	currentY := 0
	for _, lineItems := range lines {
		lineMaxH := 0
		for _, itemIdx := range lineItems {
			if result[itemIdx].H > lineMaxH {
				lineMaxH = result[itemIdx].H
			}
		}
		for _, itemIdx := range lineItems {
			result[itemIdx].Y = currentY + result[itemIdx].Y
		}
		currentY += lineMaxH + gap
	}
}
