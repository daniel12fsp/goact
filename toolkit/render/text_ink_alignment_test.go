package render

import (
	"image/color"
	"testing"

	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"toolkit/ui/components"
)

func TestTextInkVerticallyCentered(t *testing.T) {
	for _, text := range []string{"42%", "Muted", "Disk", "gj"} {
		t.Run(text, func(t *testing.T) {
			parsed, err := opentype.Parse(goregular.TTF)
			if err != nil {
				t.Fatal(err)
			}
			face, err := opentype.NewFace(parsed, &opentype.FaceOptions{Size: 14, DPI: 72})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := face.Close(); err != nil {
					t.Error(err)
				}
			})
			fonts := &mockFontManager{face: face}
			r := &canvasRenderer{fonts: fonts, theme: DefaultThemeConfig()}
			c := NewCanvas(100, 32, fonts)
			node := &components.RenderNode{Type: components.RenderNodeText, Text: text, Style: components.RenderStyle{Align: "center", FontSize: 14, Padding: [4]int{2, 0, 2, 0}, BorderWidth: 1}}
			white := color.RGBA{255, 255, 255, 255}
			r.renderTextWithFg(node, c, 0, 0, 100, 32, &white)
			top, bottom := 32, -1
			for y := 0; y < 32; y++ {
				for x := 0; x < 100; x++ {
					if c.Image().RGBAAt(x, y).A != 0 {
						top = min(top, y)
						bottom = max(bottom, y)
					}
				}
			}
			if bottom < 0 || absInt(top-(31-bottom)) > 1 {
				t.Fatalf("ink not centered: top=%d bottom=%d", top, bottom)
			}
		})
	}
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
