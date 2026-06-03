package flex

// itemSize holds computed main and cross sizes for a flex item
// after min/max clamping.
type itemSize struct {
	main, cross float64
}

// lineInfo tracks items allocated to one flex line.
type lineInfo struct {
	indices  []int
	mainSum  float64
	crossMax float64
}

// Compute performs flexbox layout and returns positioned rectangles for each item.
// Items are sorted by CSS order (with source-order tiebreak) before layout,
// then results are remapped to source order. Returns nil when items is empty.
func Compute(c Container, items []Item) []Rect {
	if len(items) == 0 {
		return nil
	}

	n := len(items)

	// Build visual order: sort by (order, sourceIndex) via VisualOrder.
	orders := make([]int, n)
	for i := range items {
		orders[i] = items[i].Order
	}
	visual := VisualOrder(orders)

	// Reorder items into visual order for layout computation.
	ordered := make([]Item, n)
	for visPos, srcIdx := range visual {
		ordered[visPos] = items[srcIdx]
	}

	rects := make([]Rect, n)

	// Determine main and cross axis.
	mainW := c.Direction == DirectionRow || c.Direction == DirectionRowReverse
	reverseMain := c.Direction == DirectionRowReverse || c.Direction == DirectionColumnReverse

	containerMain := c.Width
	containerCross := c.Height
	if !mainW {
		containerMain = c.Height
		containerCross = c.Width
	}

	// Step 1: compute base sizes clamped to min/max.
	sizes := computeBaseSizes(ordered, mainW)

	// Step 2: distribute items into lines.
	lines := distributeLines(sizes, n, c, containerMain)
	if len(lines) == 0 {
		return rects
	}

	// Step 3: per-line grow/shrink and main-axis positioning.
	lineCrossSizes := layoutMainAxis(c, ordered, sizes, lines, mainW, containerMain, containerCross, rects)

	// Step 4: position lines along cross axis (align-content + line start).
	positionCrossAxis(c, lines, lineCrossSizes, ordered, sizes, mainW, containerCross, rects)

	// Step 5: apply direction reversals.
	if reverseMain {
		for i := range rects {
			if mainW {
				rects[i].X = containerMain - rects[i].X - rects[i].Width
			} else {
				rects[i].Y = containerMain - rects[i].Y - rects[i].Height
			}
		}
	}

	if c.Wrap == WrapReverse {
		for i := range rects {
			if mainW {
				rects[i].Y = containerCross - rects[i].Y - rects[i].Height
			} else {
				rects[i].X = containerCross - rects[i].X - rects[i].Width
			}
		}
	}

	// Remap from visual order back to source order.
	result := make([]Rect, n)
	for visPos, srcIdx := range visual {
		result[srcIdx] = rects[visPos]
	}
	return result
}

// computeBaseSizes computes main/cross sizes for each item, clamped to
// min/max constraints.
func computeBaseSizes(ordered []Item, mainW bool) []itemSize {
	sizes := make([]itemSize, len(ordered))
	for i := range ordered {
		it := &ordered[i]
		var prefMain, prefCross float64
		var mainMin, mainMax, crossMin, crossMax float64
		if mainW {
			prefMain = it.Width
			prefCross = it.Height
			mainMin = it.MinWidth
			mainMax = it.MaxWidth
			crossMin = it.MinHeight
			crossMax = it.MaxHeight
		} else {
			prefMain = it.Height
			prefCross = it.Width
			mainMin = it.MinHeight
			mainMax = it.MaxHeight
			crossMin = it.MinWidth
			crossMax = it.MaxWidth
		}
		if mainMax > 0 && prefMain > mainMax {
			prefMain = mainMax
		}
		if prefMain < mainMin {
			prefMain = mainMin
		}
		if crossMax > 0 && prefCross > crossMax {
			prefCross = crossMax
		}
		if prefCross < crossMin {
			prefCross = crossMin
		}
		sizes[i] = itemSize{main: prefMain, cross: prefCross}
	}
	return sizes
}

// distributeLines allocates items into flex lines respecting wrap and gaps.
func distributeLines(sizes []itemSize, n int, c Container, containerMain float64) []lineInfo {
	var lines []lineInfo
	if c.Wrap != WrapNoWrap && containerMain > 0 {
		cur := lineInfo{}
		for i := 0; i < n; i++ {
			sz := sizes[i].main
			addGap := 0.0
			if len(cur.indices) > 0 {
				addGap = c.Gap
			}
			if len(cur.indices) > 0 && cur.mainSum+addGap+sz > containerMain {
				lines = append(lines, cur)
				cur = lineInfo{}
			}
			gap := 0.0
			if len(cur.indices) > 0 {
				gap = c.Gap
			}
			cur.indices = append(cur.indices, i)
			cur.mainSum += gap + sz
		}
		if len(cur.indices) > 0 {
			lines = append(lines, cur)
		}
	} else {
		idx := make([]int, n)
		sum := 0.0
		for i := 0; i < n; i++ {
			idx[i] = i
			if i > 0 {
				sum += c.Gap
			}
			sum += sizes[i].main
		}
		if n > 0 {
			lines = append(lines, lineInfo{indices: idx, mainSum: sum})
		}
	}
	return lines
}

// layoutMainAxis applies grow/shrink, clamps, and positions items along
// the main axis for each line. Returns line cross sizes.
func layoutMainAxis(c Container, ordered []Item, sizes []itemSize, lines []lineInfo, mainW bool, containerMain, containerCross float64, rects []Rect) []float64 {
	lineCrossSizes := make([]float64, len(lines))
	for li := range lines {
		line := &lines[li]
		lineItems := line.indices

		// Total gap in this line.
		totalGap := 0.0
		if len(lineItems) > 1 {
			totalGap = c.Gap * float64(len(lineItems)-1)
		}

		// Sum of base main sizes after gap.
		baseMainSum := 0.0
		for _, idx := range lineItems {
			baseMainSum += sizes[idx].main
		}

		// Grow or shrink.
		remaining := containerMain - baseMainSum - totalGap
		if remaining > 0 {
			applyGrow(ordered, sizes, lineItems, remaining)
		} else if remaining < 0 {
			applyShrink(ordered, sizes, lineItems, -remaining)
		}

		// Re-clamp to min/max after grow/shrink.
		reclampSizes(ordered, sizes, lineItems, mainW)

		// Recalculate total main after grow/shrink.
		totalAfter := 0.0
		for _, idx := range lineItems {
			totalAfter += sizes[idx].main
		}
		freeMain := containerMain - totalAfter - totalGap

		// Position items along main axis.
		itemGap, startPos := justifyContent(c.Gap, freeMain, c.JustifyContent, lineItems)
		pos := startPos
		for i, idx := range lineItems {
			if mainW {
				rects[idx].X = pos
				rects[idx].Width = sizes[idx].main
			} else {
				rects[idx].Y = pos
				rects[idx].Height = sizes[idx].main
			}
			pos += sizes[idx].main
			if i < len(lineItems)-1 {
				pos += itemGap
			}
		}

		// Compute cross max for the line.
		lineCross := 0.0
		for _, idx := range lineItems {
			if sizes[idx].cross > lineCross {
				lineCross = sizes[idx].cross
			}
		}

		// For a single-line container (no wrapping), the line fills the container cross.
		noWrap := c.Wrap == WrapNoWrap || containerMain <= 0
		if noWrap && len(lines) == 1 {
			lineCross = containerCross
		}

		lineCrossSizes[li] = lineCross
		lines[li].crossMax = lineCross
	}
	return lineCrossSizes
}

// applyGrow distributes remaining space according to flex-grow factors.
func applyGrow(ordered []Item, sizes []itemSize, lineItems []int, remaining float64) {
	totalGrow := 0.0
	for _, idx := range lineItems {
		totalGrow += ordered[idx].Grow
	}
	if totalGrow <= 0 {
		return
	}
	for _, idx := range lineItems {
		extra := remaining * ordered[idx].Grow / totalGrow
		sizes[idx].main += extra
	}
}

// applyShrink reduces item sizes according to flex-shrink factors.
func applyShrink(ordered []Item, sizes []itemSize, lineItems []int, deficit float64) {
	totalShrink := 0.0
	for _, idx := range lineItems {
		totalShrink += ordered[idx].Shrink
	}
	if totalShrink <= 0 {
		return
	}
	for _, idx := range lineItems {
		reduction := deficit * ordered[idx].Shrink / totalShrink
		sizes[idx].main -= reduction
		if sizes[idx].main < 0 {
			sizes[idx].main = 0
		}
	}
}

// reclampSizes clamps item main sizes to min/max after grow/shrink.
func reclampSizes(ordered []Item, sizes []itemSize, lineItems []int, mainW bool) {
	for _, idx := range lineItems {
		it := &ordered[idx]
		var mainMin, mainMax float64
		if mainW {
			mainMin = it.MinWidth
			mainMax = it.MaxWidth
		} else {
			mainMin = it.MinHeight
			mainMax = it.MaxHeight
		}
		if mainMax > 0 && sizes[idx].main > mainMax {
			sizes[idx].main = mainMax
		}
		if sizes[idx].main < mainMin {
			sizes[idx].main = mainMin
		}
	}
}

// justifyContent computes the item gap and start position for main-axis
// alignment given free space and the justify-content value.
func justifyContent(baseGap, freeMain float64, jc Justify, lineItems []int) (itemGap, startPos float64) {
	itemGap = baseGap
	switch jc {
	case JustifyFlexStart:
		startPos = 0
	case JustifyFlexEnd:
		startPos = freeMain
	case JustifyCenter:
		startPos = freeMain / 2
	case JustifySpaceBetween:
		if len(lineItems) > 1 {
			itemGap = baseGap + freeMain/float64(len(lineItems)-1)
		} else {
			itemGap = 0
		}
		startPos = 0
	case JustifySpaceAround:
		if len(lineItems) > 0 {
			perItem := freeMain / float64(len(lineItems))
			itemGap = baseGap + perItem
			startPos = perItem / 2
		}
	case JustifySpaceEvenly:
		if len(lineItems) > 0 {
			perSlot := freeMain / float64(len(lineItems)+1)
			itemGap = baseGap + perSlot
			startPos = perSlot
		}
	}
	return
}

// positionCrossAxis positions lines and items along the cross axis
// according to align-content and align-items/align-self.
func positionCrossAxis(c Container, lines []lineInfo, lineCrossSizes []float64, ordered []Item, sizes []itemSize, mainW bool, containerCross float64, rects []Rect) {
	totalCrossUsed := 0.0
	for li := range lines {
		totalCrossUsed += lineCrossSizes[li]
		if li > 0 {
			totalCrossUsed += c.CrossGap
		}
	}
	freeCross := containerCross - totalCrossUsed

	lineGap, lineStart := alignContent(c.CrossGap, freeCross, c.AlignContent, lines, lineCrossSizes)

	// Position lines.
	crossPos := lineStart
	for li, line := range lines {
		lineCross := lineCrossSizes[li]

		// Position each item within the line on the cross axis.
		for _, idx := range line.indices {
			itemAlign := resolveItemAlign(ordered[idx].AlignSelf, c.AlignItems)

			crossSize := sizes[idx].cross
			crossOffset := 0.0
			switch itemAlign {
			case AlignItemsFlexStart:
				crossOffset = 0
			case AlignItemsFlexEnd:
				crossOffset = lineCross - crossSize
			case AlignItemsCenter:
				crossOffset = (lineCross - crossSize) / 2
			case AlignItemsStretch:
				if crossSize == 0 {
					crossSize = lineCross
				}
				crossOffset = 0
			case AlignItemsBaseline:
				crossOffset = 0
			}

			if mainW {
				rects[idx].Y = crossPos + crossOffset
				rects[idx].Height = crossSize
			} else {
				rects[idx].X = crossPos + crossOffset
				rects[idx].Width = crossSize
			}
		}

		crossPos += lineCross
		if li < len(lines)-1 {
			crossPos += lineGap
		}
	}
}

// alignContent computes the line gap and start position for cross-axis
// line alignment.
func alignContent(crossGap, freeCross float64, ac AlignContent, lines []lineInfo, lineCrossSizes []float64) (lineGap, lineStart float64) {
	lineGap = crossGap
	switch ac {
	case AlignContentFlexStart:
		lineStart = 0
	case AlignContentFlexEnd:
		lineStart = freeCross
	case AlignContentCenter:
		lineStart = freeCross / 2
	case AlignContentSpaceBetween:
		if len(lines) > 1 {
			lineGap = crossGap + freeCross/float64(len(lines)-1)
		}
		lineStart = 0
	case AlignContentSpaceAround:
		if len(lines) > 0 {
			dist := freeCross / float64(len(lines))
			lineGap = crossGap + dist
			lineStart = dist / 2
		}
	case AlignContentStretch:
		if len(lines) > 0 {
			extraPerLine := freeCross / float64(len(lines))
			for li := range lines {
				lineCrossSizes[li] += extraPerLine
				if lineCrossSizes[li] < 0 {
					lineCrossSizes[li] = 0
				}
			}
		}
		lineStart = 0
	}
	return
}

// resolveItemAlign maps an AlignSelf value plus the container's AlignItems
// to the effective AlignItems for an item.
func resolveItemAlign(self *AlignSelf, containerAlign AlignItems) AlignItems {
	if self == nil {
		return containerAlign
	}
	switch *self {
	case AlignSelfAuto:
		return containerAlign
	case AlignSelfFlexStart:
		return AlignItemsFlexStart
	case AlignSelfFlexEnd:
		return AlignItemsFlexEnd
	case AlignSelfCenter:
		return AlignItemsCenter
	case AlignSelfStretch:
		return AlignItemsStretch
	case AlignSelfBaseline:
		return AlignItemsBaseline
	default:
		return containerAlign
	}
}
