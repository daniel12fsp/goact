package bar

import (
	"strconv"

	"my_bar/internal/ui"
)

func parseUIOrder(el ui.Element, result []orderItem) []orderItem {
	switch el.Type {
	case "window":
		for _, child := range el.Children {
			result = parseUIOrder(child, result)
		}
	case "flex":
		for _, child := range el.Children {
			switch child.Type {
			case "module":
				if name, ok := child.Props["name"].(string); ok {
					result = append(result, orderItem{
						name:     name,
						flex:     parseElementFlex(child),
						position: parseElementPosition(child),
					})
				}
			case "flex":
				childItems := parseUIFlexChildren(child)
				if len(childItems) > 0 {
					result = append(result, orderItem{
						name:     "",
						flex:     parseElementFlex(child),
						position: parseElementPosition(child),
						isGroup:  true,
						children: childItems,
					})
				}
			case "text", "button":
				result = append(result, orderItem{
					name:     child.Type,
					flex:     parseElementFlex(child),
					position: parseElementPosition(child),
				})
			}
		}
	case "module":
		if name, ok := el.Props["name"].(string); ok {
			result = append(result, orderItem{
				name:     name,
				flex:     parseElementFlex(el),
				position: parseElementPosition(el),
			})
		}
	}

	return result
}

func parseUIFlexChildren(el ui.Element) []orderItem {
	var items []orderItem
	for _, child := range el.Children {
		switch child.Type {
		case "flex":
			childItems := parseUIFlexChildren(child)
			if len(childItems) > 0 {
				items = append(items, orderItem{
					name:     "",
					flex:     parseElementFlex(child),
					position: parseElementPosition(child),
					isGroup:  true,
					children: childItems,
				})
			}
		case "module":
			if name, ok := child.Props["name"].(string); ok {
				items = append(items, orderItem{
					name:     name,
					flex:     parseElementFlex(child),
					position: parseElementPosition(child),
				})
			}
		case "text", "button":
			items = append(items, orderItem{
				name:     child.Type,
				flex:     parseElementFlex(child),
				position: parseElementPosition(child),
			})
		}
	}
	return items
}

func parseElementFlex(el ui.Element) int {
	if el.Props == nil {
		return 0
	}

	if v, ok := el.Props["flex"]; ok {
		switch n := v.(type) {
		case int:
			if n > 0 {
				return n
			}
		case float64:
			if n > 0 {
				return int(n)
			}
		case string:
			if parsed, err := strconv.Atoi(n); err == nil && parsed > 0 {
				return parsed
			}
		}
	}

	if v, ok := el.Props["flexGrow"]; ok {
		switch n := v.(type) {
		case int:
			if n > 0 {
				return n
			}
		case float64:
			if n > 0 {
				return int(n)
			}
		case string:
			if parsed, err := strconv.Atoi(n); err == nil && parsed > 0 {
				return parsed
			}
		}
	}

	return 0
}

func parseElementPosition(el ui.Element) string {
	if el.Props == nil {
		return ""
	}
	if v, ok := el.Props["position"].(string); ok {
		if v == "left" || v == "center" || v == "right" {
			return v
		}
	}
	return ""
}
