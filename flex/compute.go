package flex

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
	type itemSize struct {
		main, cross float64
	}
	sizes := make([]itemSize, n)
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

	// Step 2: distribute items into lines.
	type lineInfo struct {
		indices  []int
		mainSum  float64
		crossMax float64
	}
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

	if len(lines) == 0 {
		return rects
	}

	// Step 3: per-line grow/shrink and main-axis positioning.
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

		// Remaining (or deficit) space.
		remaining := containerMain - baseMainSum - totalGap

		// Grow or shrink.
		if remaining > 0 {
			totalGrow := 0.0
			for _, idx := range lineItems {
				totalGrow += ordered[idx].Grow
			}
			if totalGrow > 0 {
				for _, idx := range lineItems {
					extra := remaining * ordered[idx].Grow / totalGrow
					sizes[idx].main += extra
				}
			}
		} else if remaining < 0 {
			deficit := -remaining
			totalShrink := 0.0
			for _, idx := range lineItems {
				totalShrink += ordered[idx].Shrink
			}
			if totalShrink > 0 {
				for _, idx := range lineItems {
					reduction := deficit * ordered[idx].Shrink / totalShrink
					sizes[idx].main -= reduction
					if sizes[idx].main < 0 {
						sizes[idx].main = 0
					}
				}
			}
		}

		// Re-clamp to min/max after grow/shrink.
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

		// Recalculate total main after grow/shrink.
		totalAfter := 0.0
		for _, idx := range lineItems {
			totalAfter += sizes[idx].main
		}
		freeMain := containerMain - totalAfter - totalGap

		// Main-axis positioning and gap calculation.
		itemGap := c.Gap
		startPos := 0.0

		switch c.JustifyContent {
		case JustifyFlexStart:
			startPos = 0
		case JustifyFlexEnd:
			startPos = freeMain
		case JustifyCenter:
			startPos = freeMain / 2
		case JustifySpaceBetween:
			if len(lineItems) > 1 {
				itemGap = c.Gap + freeMain/float64(len(lineItems)-1)
			} else {
				itemGap = 0
			}
			startPos = 0
		case JustifySpaceAround:
			if len(lineItems) > 0 {
				perItem := freeMain / float64(len(lineItems))
				itemGap = c.Gap + perItem
				startPos = perItem / 2
			}
		case JustifySpaceEvenly:
			if len(lineItems) > 0 {
				perSlot := freeMain / float64(len(lineItems)+1)
				itemGap = c.Gap + perSlot
				startPos = perSlot
			}
		}

		// Position items along main axis with gaps.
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
		// For multi-line, the line cross is the max of its items' cross sizes.
		noWrap := c.Wrap == WrapNoWrap || containerMain <= 0
		if noWrap && len(lines) == 1 {
			lineCross = containerCross
		}

		lineCrossSizes[li] = lineCross
		lines[li].crossMax = lineCross
	}

	// Step 4: position lines along cross axis (align-content + line start).
	totalCrossUsed := 0.0
	for li := range lines {
		totalCrossUsed += lineCrossSizes[li]
		if li > 0 {
			totalCrossUsed += c.CrossGap
		}
	}
	freeCross := containerCross - totalCrossUsed

	lineGap := c.CrossGap
	lineStart := 0.0

	switch c.AlignContent {
	case AlignContentFlexStart:
		lineStart = 0
	case AlignContentFlexEnd:
		lineStart = freeCross
	case AlignContentCenter:
		lineStart = freeCross / 2
	case AlignContentSpaceBetween:
		if len(lines) > 1 {
			lineGap = c.CrossGap + freeCross/float64(len(lines)-1)
		}
		lineStart = 0
	case AlignContentSpaceAround:
		if len(lines) > 0 {
			dist := freeCross / float64(len(lines))
			lineGap = c.CrossGap + dist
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

	// Position lines.
	crossPos := lineStart
	for li, line := range lines {
		lineCross := lineCrossSizes[li]

		// Position each item within the line on the cross axis.
		for _, idx := range line.indices {
			// Resolve align for this item.
			var itemAlign AlignItems
			if ordered[idx].AlignSelf != nil {
				as := *ordered[idx].AlignSelf
				switch as {
				case AlignSelfAuto:
					itemAlign = c.AlignItems
				case AlignSelfFlexStart:
					itemAlign = AlignItemsFlexStart
				case AlignSelfFlexEnd:
					itemAlign = AlignItemsFlexEnd
				case AlignSelfCenter:
					itemAlign = AlignItemsCenter
				case AlignSelfStretch:
					itemAlign = AlignItemsStretch
				case AlignSelfBaseline:
					itemAlign = AlignItemsBaseline
				}
			} else {
				itemAlign = c.AlignItems
			}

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
