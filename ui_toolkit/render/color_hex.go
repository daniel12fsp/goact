package render

import (
	"image/color"
	"strconv"
	"strings"
)

func rgbaFromHex(raw string) (color.RGBA, bool) {
	value := strings.TrimSpace(raw)
	value = strings.TrimPrefix(value, "#")
	if len(value) != 6 && len(value) != 8 {
		return color.RGBA{}, false
	}

	r, ok := parseHexByte(value[0:2])
	if !ok {
		return color.RGBA{}, false
	}
	g, ok := parseHexByte(value[2:4])
	if !ok {
		return color.RGBA{}, false
	}
	b, ok := parseHexByte(value[4:6])
	if !ok {
		return color.RGBA{}, false
	}
	a := uint8(0xff)
	if len(value) == 8 {
		a, ok = parseHexByte(value[6:8])
		if !ok {
			return color.RGBA{}, false
		}
	}

	return color.RGBA{R: r, G: g, B: b, A: a}, true
}

func mustRGBAFromHex(raw string) color.RGBA {
	rgba, ok := rgbaFromHex(raw)
	if !ok {
		panic("invalid hex color: " + raw)
	}
	return rgba
}

func parseHexByte(value string) (uint8, bool) {
	parsed, err := strconv.ParseUint(value, 16, 8)
	if err != nil {
		return 0, false
	}
	return uint8(parsed), true
}
