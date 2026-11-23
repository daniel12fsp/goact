package battery

import (
	"context"
	"testing"
	"time"
)

func isLowBatteryRed(r, g, b, a uint8) bool {
	return r == 255 && g == b && g < 150 && a == 255
}

func TestLowBatteryInclusiveRedBlink(t *testing.T) {
	m := setupBatteryModule()
	m.hasInfo = true
	m.capacity = 15
	m.status = "Discharging"
	var previous uint8
	for i := range 2 {
		m.lastBlink = time.Now().Add(-time.Second)
		tree, err := m.Render(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		icon, text := tree.Root.Children[0], tree.Root.Children[1]
		color := text.Style.Color
		if icon.ImageSrc != "battery-low.svg" || text.Text != "15%" {
			t.Fatal("expected low icon and 15% text")
		}
		if color == nil || *icon.Style.Color != *color {
			t.Fatal("icon and text colors differ")
		}
		if !isLowBatteryRed(color.R, color.G, color.B, color.A) {
			t.Fatalf("expected matching red low-battery symbol and text: %+v", tree.Root)
		}
		if i > 0 && previous == color.G {
			t.Fatal("low battery did not blink")
		}
		previous = color.G
	}
}
