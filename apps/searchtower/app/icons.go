package app

import (
	"toolkit/flex"
	"toolkit/ui"
)

const commandKeycapIconSize = 12

func commandKeycapIcon() *ui.Node {
	return &ui.Node{
		Kind: ui.KindImage,
		Props: &ui.ImageProps{
			Source:    "searchtower:command-keycap-icon",
			Pixels:    commandKeycapIconPixels(),
			ImgWidth:  commandKeycapIconSize,
			ImgHeight: commandKeycapIconSize,
			Alt:       "command",
		},
		Item: &flex.Item{Width: commandKeycapIconSize, Height: commandKeycapIconSize},
	}
}

func commandKeycapIconPixels() []byte {
	pixels := make([]byte, commandKeycapIconSize*commandKeycapIconSize*4)
	r, g, b, a := textSecondary.RGBA()
	set := func(x, y int) {
		if x < 0 || y < 0 || x >= commandKeycapIconSize || y >= commandKeycapIconSize {
			return
		}
		i := (y*commandKeycapIconSize + x) * 4
		pixels[i] = r
		pixels[i+1] = g
		pixels[i+2] = b
		pixels[i+3] = a
	}

	// Four loop corners.
	for _, p := range [][2]int{{2, 2}, {7, 2}, {2, 7}, {7, 7}} {
		x0, y0 := p[0], p[1]
		for x := x0; x <= x0+3; x++ {
			set(x, y0)
			set(x, y0+3)
		}
		for y := y0; y <= y0+3; y++ {
			set(x0, y)
			set(x0+3, y)
		}
	}
	// Cross links.
	for x := 4; x <= 8; x++ {
		set(x, 5)
		set(x, 6)
	}
	for y := 4; y <= 8; y++ {
		set(5, y)
		set(6, y)
	}
	return pixels
}
