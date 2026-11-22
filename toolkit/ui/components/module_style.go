package components

import (
	"strconv"
	"strings"
)

func applyModuleRootStyleOverrides(root *RenderNode, props map[string]any) {
	if root == nil || props == nil {
		return
	}

	raw, ok := props["style"]
	if !ok {
		return
	}

	styleMap, ok := raw.(map[string]any)
	if !ok || styleMap == nil {
		return
	}

	applySpacingOverrides(styleMap, &root.Style)
	applyNumberOverrides(styleMap, &root.Style)
	applyColorOverrides(styleMap, &root.Style)
}

func applySpacingOverrides(styleMap map[string]any, style *RenderStyle) {
	if all, ok := parseBoxSpacing(styleMap["padding"]); ok {
		style.Padding = all
	}
	if all, ok := parseBoxSpacing(styleMap["margin"]); ok {
		style.Margin = all
	}

	applyBoxSideOverride(styleMap, "paddingTop", &style.Padding[0])
	applyBoxSideOverride(styleMap, "padding-top", &style.Padding[0])
	applyBoxSideOverride(styleMap, "paddingRight", &style.Padding[1])
	applyBoxSideOverride(styleMap, "padding-right", &style.Padding[1])
	applyBoxSideOverride(styleMap, "paddingBottom", &style.Padding[2])
	applyBoxSideOverride(styleMap, "padding-bottom", &style.Padding[2])
	applyBoxSideOverride(styleMap, "paddingLeft", &style.Padding[3])
	applyBoxSideOverride(styleMap, "padding-left", &style.Padding[3])

	applyBoxSideOverride(styleMap, "marginTop", &style.Margin[0])
	applyBoxSideOverride(styleMap, "margin-top", &style.Margin[0])
	applyBoxSideOverride(styleMap, "marginRight", &style.Margin[1])
	applyBoxSideOverride(styleMap, "margin-right", &style.Margin[1])
	applyBoxSideOverride(styleMap, "marginBottom", &style.Margin[2])
	applyBoxSideOverride(styleMap, "margin-bottom", &style.Margin[2])
	applyBoxSideOverride(styleMap, "marginLeft", &style.Margin[3])
	applyBoxSideOverride(styleMap, "margin-left", &style.Margin[3])
}

func applyNumberOverrides(styleMap map[string]any, style *RenderStyle) {
	if n, ok := intValue(styleMap["borderRadius"]); ok {
		style.BorderRadius = n
	}
	if n, ok := intValue(styleMap["border-radius"]); ok {
		style.BorderRadius = n
	}
	if n, ok := intValue(styleMap["borderWidth"]); ok {
		style.BorderWidth = n
	}
	if n, ok := intValue(styleMap["border-width"]); ok {
		style.BorderWidth = n
	}
	applyDimensionOverrides(styleMap, style)
	if n, ok := intValue(styleMap["fontSize"]); ok {
		style.FontSize = n
	}
	if n, ok := intValue(styleMap["font-size"]); ok {
		style.FontSize = n
	}
	if n, ok := intValue(styleMap["fontWeight"]); ok {
		style.FontWeight = n
	}
	if n, ok := intValue(styleMap["font-weight"]); ok {
		style.FontWeight = n
	}
}

func applyDimensionOverrides(styleMap map[string]any, style *RenderStyle) {
	if width, ok := intValue(styleMap["width"]); ok {
		style.Width = width
	}
	if height, ok := intValue(styleMap["height"]); ok {
		style.Height = height
	}
}

func applyColorOverrides(styleMap map[string]any, style *RenderStyle) {
	if c, ok := colorValue(styleMap["background"]); ok {
		style.Background = c
	}
	if c, ok := colorValue(styleMap["color"]); ok {
		style.Color = c
	}
	if c, ok := colorValue(styleMap["borderColor"]); ok {
		style.BorderColor = c
	}
	if c, ok := colorValue(styleMap["border-color"]); ok {
		style.BorderColor = c
	}
	if c, ok := colorValue(styleMap["separatorBg"]); ok {
		style.SeparatorBg = c
	}
	if c, ok := colorValue(styleMap["separator-bg"]); ok {
		style.SeparatorBg = c
	}
}

func applyBoxSideOverride(styleMap map[string]any, key string, dst *int) {
	if n, ok := intValue(styleMap[key]); ok {
		*dst = n
	}
}

// parseBoxSpacingFromString parses a CSS-style box spacing string (e.g. "1 2 3 4").
func parseBoxSpacingFromString(s string) ([4]int, bool) {
	var out [4]int
	parts := strings.Fields(strings.TrimSpace(s))
	if len(parts) < 1 || len(parts) > 4 {
		return out, false
	}
	vals := make([]int, 0, len(parts))
	for _, p := range parts {
		n, ok := intValue(p)
		if !ok {
			return out, false
		}
		vals = append(vals, n)
	}
	switch len(vals) {
	case 1:
		return [4]int{vals[0], vals[0], vals[0], vals[0]}, true
	case 2:
		return [4]int{vals[0], vals[1], vals[0], vals[1]}, true
	case 3:
		return [4]int{vals[0], vals[1], vals[2], vals[1]}, true
	case 4:
		return [4]int{vals[0], vals[1], vals[2], vals[3]}, true
	}
	return out, false
}

func parseBoxSpacing(v any) ([4]int, bool) {
	var out [4]int

	if n, ok := intValue(v); ok {
		return [4]int{n, n, n, n}, true
	}

	if s, ok := v.(string); ok {
		return parseBoxSpacingFromString(s)
	}

	switch t := v.(type) {
	case [4]int:
		return t, true
	case []int:
		if len(t) == 4 {
			return [4]int{t[0], t[1], t[2], t[3]}, true
		}
	case []any:
		if len(t) == 4 {
			for i := 0; i < 4; i++ {
				n, ok := intValue(t[i])
				if !ok {
					return out, false
				}
				out[i] = n
			}
			return out, true
		}
	}

	return out, false
}

func intValue(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case int8:
		return int(n), true
	case int16:
		return int(n), true
	case int32:
		return int(n), true
	case int64:
		return int(n), true
	case float32:
		return int(n), true
	case float64:
		return int(n), true
	case string:
		clean := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(n), "px"))
		i, err := strconv.Atoi(clean)
		if err == nil {
			return i, true
		}
	}
	return 0, false
}

func colorValue(v any) (*RenderColor, bool) {
	switch c := v.(type) {
	case *RenderColor:
		if c == nil {
			return nil, false
		}
		copy := *c
		return &copy, true
	case RenderColor:
		copy := c
		return &copy, true
	case string:
		parsed, ok := parseHexColor(c)
		if !ok {
			return nil, false
		}
		return parsed, true
	default:
		return nil, false
	}
}

func parseHexColor(hex string) (*RenderColor, bool) {
	clean := strings.TrimSpace(strings.TrimPrefix(hex, "#"))
	if len(clean) == 6 {
		clean += "ff"
	}
	if len(clean) != 8 {
		return nil, false
	}

	v, err := strconv.ParseUint(clean, 16, 32)
	if err != nil {
		return nil, false
	}

	return &RenderColor{
		R: uint8((v >> 24) & 0xff),
		G: uint8((v >> 16) & 0xff),
		B: uint8((v >> 8) & 0xff),
		A: uint8(v & 0xff),
	}, true
}
