package bar

import (
	"my_bar/internal/flex"
	"my_bar/internal/module"
)

func convertContainer(justify string, align string) flex.Container {
	fc := flex.Container{
		Direction: flex.Row,
	}

	switch justify {
	case "flex-start", "start", "left":
		fc.JustifyContent = flex.JustifyFlexStart
	case "center":
		fc.JustifyContent = flex.JustifyCenter
	case "flex-end", "end", "right":
		fc.JustifyContent = flex.JustifyFlexEnd
	case "space-between":
		fc.JustifyContent = flex.JustifySpaceBetween
	case "space-around":
		fc.JustifyContent = flex.JustifySpaceAround
	case "space-evenly":
		fc.JustifyContent = flex.JustifySpaceEvenly
	default:
		fc.JustifyContent = flex.JustifyFlexStart
	}

	switch align {
	case "stretch":
		fc.AlignItems = flex.AlignStretch
	case "flex-start", "start":
		fc.AlignItems = flex.AlignFlexStart
	case "center":
		fc.AlignItems = flex.AlignCenter
	case "flex-end", "end":
		fc.AlignItems = flex.AlignFlexEnd
	case "baseline":
		fc.AlignItems = flex.AlignBaseline
	default:
		fc.AlignItems = flex.AlignStretch
	}

	return fc
}

func unitsToFlexItems(units []module.LayoutUnit, widths []int) []flex.Item {
	if len(units) != len(widths) {
		minLen := len(units)
		if len(widths) < minLen {
			minLen = len(widths)
		}
		if minLen == 0 {
			return nil
		}
	}

	items := make([]flex.Item, len(units))
	for i, unit := range units {
		item := flex.Item{
			FlexGrow:   float64(unit.Flex),
			FlexShrink: 1,
		}

		if i < len(widths) {
			if widths[i] > 0 {
				item.FlexBasis = widths[i]
			} else if widths[i] == 0 && unit.Flex == 0 {
				item.FlexBasis = 0
				item.IntrinsicW = 50
			}
		}

		items[i] = item
	}

	return items
}

func applyFlexRects(units []module.LayoutUnit, rects []flex.Rect) []module.LayoutUnit {
	if len(units) != len(rects) {
		return units
	}

	for i, rect := range rects {
		units[i].XOffset = rect.X
		units[i].Width = rect.W
	}

	return units
}

func computeFlexLayout(units []module.LayoutUnit, widths []int, barWidth int, justify string) []module.LayoutUnit {
	if len(units) == 0 || len(widths) == 0 {
		return units
	}

	items := unitsToFlexItems(units, widths)
	if len(items) == 0 {
		return units
	}

	container := convertContainer(justify, "stretch")

	rects := flex.Compute(container, barWidth, 30, items)

	units = applyFlexRects(units, rects)

	return units
}
