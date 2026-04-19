package bar

import (
	module "my_bar/internal/bar/bar_components"
	flex "my_bar/internal/ui_toolkit/flex"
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

func computeUnitWidth(unit module.LayoutUnit, moduleWidths []int) int {
	width := 0
	for _, idx := range unit.ModuleIndices {
		if idx >= 0 && idx < len(moduleWidths) {
			width += moduleWidths[idx]
		}
	}
	return width
}

func unitsToFlexItems(units []module.LayoutUnit, moduleWidths []int) []flex.Item {
	if len(units) == 0 {
		return nil
	}

	items := make([]flex.Item, len(units))
	for i, unit := range units {
		unitWidth := computeUnitWidth(unit, moduleWidths)
		if unitWidth == 0 {
			unitWidth = 50
		}

		item := flex.Item{
			FlexGrow:   float64(unit.Flex),
			FlexShrink: 1,
			FlexBasis:  0,
			IntrinsicW: unitWidth,
			IntrinsicH: unit.ContentHeight,
			Margin:     unit.Margin,
			Padding:    unit.Padding,
		}

		if unit.Flex == 0 {
			item.FlexGrow = 0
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
		units[i].YOffset = rect.Y
		units[i].Width = rect.W
	}

	return units
}

func computeFlexLayout(units []module.LayoutUnit, moduleWidths []int, barWidth int, barHeight int, justify string, alignItems string) []module.LayoutUnit {
	if len(units) == 0 || len(moduleWidths) == 0 {
		return units
	}

	items := unitsToFlexItems(units, moduleWidths)
	if len(items) == 0 {
		return units
	}

	container := convertContainer(justify, alignItems)

	rects := flex.Compute(container, barWidth, barHeight, items)

	units = applyFlexRects(units, rects)

	return units
}
