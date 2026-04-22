package shared

import (
	"strconv"
	"strings"

	module "my_bar/internal/bar/components"
)

func ColorFromHex(raw string) (module.Color, bool) {
	value := strings.TrimSpace(raw)
	value = strings.TrimPrefix(value, "#")
	if len(value) != 6 && len(value) != 8 {
		return module.Color{}, false
	}

	r, ok := parseHexByte(value[0:2])
	if !ok {
		return module.Color{}, false
	}
	g, ok := parseHexByte(value[2:4])
	if !ok {
		return module.Color{}, false
	}
	b, ok := parseHexByte(value[4:6])
	if !ok {
		return module.Color{}, false
	}
	a := uint8(0xff)
	if len(value) == 8 {
		a, ok = parseHexByte(value[6:8])
		if !ok {
			return module.Color{}, false
		}
	}

	return module.Color{R: r, G: g, B: b, A: a}, true
}

func MustColorFromHex(raw string) module.Color {
	color, ok := ColorFromHex(raw)
	if !ok {
		panic("invalid hex color: " + raw)
	}
	return color
}

func MustColorPtrFromHex(raw string) *module.Color {
	color := MustColorFromHex(raw)
	return &color
}

func MustColorConfigFromHex(raw string) *ColorConfig {
	color := MustColorFromHex(raw)
	return &ColorConfig{R: color.R, G: color.G, B: color.B, A: color.A}
}

func parseHexByte(value string) (uint8, bool) {
	parsed, err := strconv.ParseUint(value, 16, 8)
	if err != nil {
		return 0, false
	}
	return uint8(parsed), true
}
