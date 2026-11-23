package bar

import (
	"testing"
	"toolkit/ui/components"
)

func matchesRedForeground(r, g, b, a uint32) bool {
	return r == a && g == a/3 && b == a/3
}

func TestModuleSymbolsFollowForeground(t *testing.T) {
	provider := NewImageProvider()
	foreground := components.RenderColor{R: 255, G: 85, B: 85, A: 255}
	for _, src := range provider.ListAvailable() {
		t.Run(src, func(t *testing.T) {
			drawable, err := provider.GetColoredImage(src, 24, foreground)
			if err != nil {
				t.Fatal(err)
			}
			img := drawable.Image()
			visible := false
			for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
				for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
					r, g, b, a := img.At(x, y).RGBA()
					if a == 0 {
						continue
					}
					visible = true
					if !matchesRedForeground(r, g, b, a) {
						t.Fatalf("symbol pixel does not match text: %d %d %d %d", r, g, b, a)
					}
				}
			}
			if !visible {
				t.Fatal("symbol is invisible")
			}
		})
	}
	if _, err := provider.GetColoredImage("missing.svg", 24, foreground); err == nil {
		t.Fatal("expected missing image error")
	}
}
