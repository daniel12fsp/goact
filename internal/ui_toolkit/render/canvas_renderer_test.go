package render

import (
	"image"
	"image/color"
	"testing"

	module "my_bar/internal/bar/components"
	"my_bar/internal/config"
)

func TestCanvasRenderer_ThemeConfig(t *testing.T) {
	fonts, err := NewFontManager("testdata/test.ttf")
	if err != nil {
		t.Skip("test font not available, skipping")
	}
	defer fonts.Close()

	renderer, err := NewCanvasRenderer(fonts)
	if err != nil {
		t.Fatalf("failed to create canvas renderer: %v", err)
	}

	theme := config.ThemeConfig{
		Background:     &config.ColorConfig{R: 30, G: 30, B: 30, A: 255},
		Foreground:     &config.ColorConfig{R: 200, G: 200, B: 200, A: 255},
		SeparatorWidth: 12,
		BorderRadius:   5,
	}
	renderer.SetTheme(theme)

	got := renderer.Theme()
	if got.SeparatorWidth != 12 {
		t.Errorf("expected SeparatorWidth 12, got %d", got.SeparatorWidth)
	}
	if got.BorderRadius != 5 {
		t.Errorf("expected BorderRadius 5, got %d", got.BorderRadius)
	}
}

func TestCanvasRenderer_ImageWithSegments(t *testing.T) {
	fonts, err := NewFontManager("testdata/test.ttf")
	if err != nil {
		t.Skip("test font not available, skipping")
	}
	defer fonts.Close()

	renderer, err := NewCanvasRenderer(fonts)
	if err != nil {
		t.Fatalf("failed to create canvas renderer: %v", err)
	}

	renderer.SetTheme(config.ThemeConfig{
		Background:     &config.ColorConfig{R: 30, G: 30, B: 30, A: 255},
		Foreground:     &config.ColorConfig{R: 200, G: 200, B: 200, A: 255},
		SeparatorWidth: 12,
		BorderRadius:   5,
		ModuleGap:      5,
	})

	trees := []*module.RenderTree{
		{
			Root: &module.Node{
				Type: module.NodeText,
				Text: "CPU",
				Style: module.Style{
					FontSize: 12,
					Color:    &module.Color{R: 200, G: 200, B: 200, A: 255},
				},
			},
		},
		{
			Root: &module.Node{
				Type: module.NodeText,
				Text: "RAM",
				Style: module.Style{
					FontSize: 12,
					Color:    &module.Color{R: 200, G: 200, B: 200, A: 255},
				},
			},
		},
	}

	bg := &module.Color{R: 30, G: 30, B: 30, A: 255}
	fg := &module.Color{R: 200, G: 200, B: 200, A: 255}

	units := []module.LayoutUnit{
		{
			Name:          "left",
			ModuleIndices: []int{0, 1},
			Flex:          0,
			Justify:       "flex-start",
			Width:         200,
			XOffset:       0,
			Segment: module.SegmentStyle{
				Background:   &module.Color{R: 50, G: 50, B: 50, A: 255},
				BorderRadius: 5,
			},
		},
	}

	img, regions, err := renderer.Image(trees, 500, 30, bg, fg, units)
	if err != nil {
		t.Fatalf("Image failed: %v", err)
	}
	if img == nil {
		t.Fatal("Image returned nil image")
	}
	if img.Bounds().Dx() != 500 || img.Bounds().Dy() != 30 {
		t.Errorf("expected 500x30 image, got %dx%d", img.Bounds().Dx(), img.Bounds().Dy())
	}

	_ = regions
}

func TestCanvasRenderer_ImageWithPowerlineSeparator(t *testing.T) {
	fonts, err := NewFontManager("testdata/test.ttf")
	if err != nil {
		t.Skip("test font not available, skipping")
	}
	defer fonts.Close()

	renderer, err := NewCanvasRenderer(fonts)
	if err != nil {
		t.Fatalf("failed to create canvas renderer: %v", err)
	}

	renderer.SetTheme(config.ThemeConfig{
		Background:     &config.ColorConfig{R: 30, G: 30, B: 30, A: 255},
		Foreground:     &config.ColorConfig{R: 200, G: 200, B: 200, A: 255},
		SeparatorWidth: 12,
		BorderRadius:   5,
		ModuleGap:      5,
	})

	trees := []*module.RenderTree{
		{
			Root: &module.Node{
				Type: module.NodeText,
				Text: "A",
				Style: module.Style{
					FontSize: 12,
					Color:    &module.Color{R: 200, G: 200, B: 200, A: 255},
				},
			},
		},
		{
			Root: &module.Node{
				Type: module.NodeText,
				Text: "B",
				Style: module.Style{
					FontSize: 12,
					Color:    &module.Color{R: 200, G: 200, B: 200, A: 255},
				},
			},
		},
	}

	bg := &module.Color{R: 30, G: 30, B: 30, A: 255}
	fg := &module.Color{R: 200, G: 200, B: 200, A: 255}

	units := []module.LayoutUnit{
		{
			Name:          "group",
			ModuleIndices: []int{0, 1},
			Flex:          0,
			Justify:       "flex-start",
			Width:         150,
			XOffset:       10,
			Segment: module.SegmentStyle{
				Background:   &module.Color{R: 50, G: 50, B: 50, A: 255},
				SeparatorBg:  &module.Color{R: 90, G: 150, B: 255, A: 255},
				BorderRadius: 5,
			},
		},
	}

	img, _, err := renderer.Image(trees, 500, 30, bg, fg, units)
	if err != nil {
		t.Fatalf("Image failed: %v", err)
	}
	if img == nil {
		t.Fatal("Image returned nil image")
	}
}

func TestCanvasRenderer_MeasureNode(t *testing.T) {
	fonts, err := NewFontManager("testdata/test.ttf")
	if err != nil {
		t.Skip("test font not available, skipping")
	}
	defer fonts.Close()

	renderer, err := NewCanvasRenderer(fonts)
	if err != nil {
		t.Fatalf("failed to create canvas renderer: %v", err)
	}

	node := &module.Node{
		Type: module.NodeText,
		Text: "Test",
		Style: module.Style{
			FontSize: 12,
		},
	}

	width := renderer.MeasureNode(node)
	if width <= 0 {
		t.Errorf("expected positive width, got %d", width)
	}
}

func TestCanvasRenderer_MeasureNode_WithMargin(t *testing.T) {
	fonts, err := NewFontManager("testdata/test.ttf")
	if err != nil {
		t.Skip("test font not available, skipping")
	}
	defer fonts.Close()

	renderer, err := NewCanvasRenderer(fonts)
	if err != nil {
		t.Fatalf("failed to create canvas renderer: %v", err)
	}

	node := &module.Node{
		Type: module.NodeText,
		Text: "hi",
		Style: module.Style{
			FontSize: 12,
			Margin:   [4]int{0, 3, 0, 3},
		},
	}

	width := renderer.MeasureNode(node)
	textWidth, _, err := fonts.MeasureText("hi", 12)
	if err != nil {
		t.Fatalf("failed to measure text: %v", err)
	}
	marginWidth := 6
	want := textWidth + marginWidth
	if width != want {
		t.Errorf("MeasureNode() = %d, want %d", width, want)
	}
}

func TestCanvasRenderer_MeasureNode_WithPaddingAndMargin(t *testing.T) {
	fonts, err := NewFontManager("testdata/test.ttf")
	if err != nil {
		t.Skip("test font not available, skipping")
	}
	defer fonts.Close()

	renderer, err := NewCanvasRenderer(fonts)
	if err != nil {
		t.Fatalf("failed to create canvas renderer: %v", err)
	}

	node := &module.Node{
		Type: module.NodeText,
		Text: "x",
		Style: module.Style{
			FontSize: 12,
			Padding:  [4]int{2, 2, 2, 2},
			Margin:   [4]int{1, 1, 1, 1},
		},
	}

	width := renderer.MeasureNode(node)
	textWidth, _, err := fonts.MeasureText("x", 12)
	if err != nil {
		t.Fatalf("failed to measure text: %v", err)
	}
	paddingWidth := 4
	marginWidth := 2
	want := textWidth + paddingWidth + marginWidth
	if width != want {
		t.Errorf("MeasureNode() = %d, want %d", width, want)
	}
}

func TestCanvasRenderer_Image_ModuleNameAloneDoesNotForceInteractive(t *testing.T) {
	fonts, err := NewFontManager("testdata/test.ttf")
	if err != nil {
		t.Skip("test font not available, skipping")
	}
	defer fonts.Close()

	renderer, err := NewCanvasRenderer(fonts)
	if err != nil {
		t.Fatalf("failed to create canvas renderer: %v", err)
	}

	trees := []*module.RenderTree{
		{
			Root: &module.Node{
				Type:       module.NodeText,
				Text:       "CPU",
				ModuleName: "cpu",
				Style: module.Style{
					FontSize: 12,
				},
			},
		},
	}

	bg := &module.Color{R: 0, G: 0, B: 0, A: 255}
	fg := &module.Color{R: 255, G: 255, B: 255, A: 255}

	_, regions, err := renderer.Image(trees, 500, 30, bg, fg, nil)
	if err != nil {
		t.Fatalf("Image failed: %v", err)
	}
	if len(regions) == 0 {
		t.Fatal("expected at least one click region")
	}

	foundModule := false
	for _, region := range regions {
		if region.ModuleName != "cpu" {
			continue
		}
		foundModule = true
		if region.Interactive {
			t.Fatal("expected non-interactive region when only module name is set")
		}
	}

	if !foundModule {
		t.Fatal("expected at least one region for module cpu")
	}
}

func TestCanvasRenderer_MeasureNodeDimensions(t *testing.T) {
	fonts, err := NewFontManager("testdata/test.ttf")
	if err != nil {
		t.Skip("test font not available, skipping")
	}
	defer fonts.Close()

	renderer, err := NewCanvasRenderer(fonts)
	if err != nil {
		t.Fatalf("failed to create canvas renderer: %v", err)
	}

	node := &module.Node{
		Type: module.NodeText,
		Text: "hi",
		Style: module.Style{
			FontSize: 12,
			Padding:  [4]int{5, 5, 5, 5},
			Margin:   [4]int{3, 3, 3, 3},
		},
	}

	width, height := renderer.MeasureNodeDimensions(node)
	textWidth, textHeight, err := fonts.MeasureText("hi", 12)
	if err != nil {
		t.Fatalf("failed to measure text: %v", err)
	}
	paddingW := 10
	paddingH := 10
	marginW := 6
	marginH := 6
	wantW := textWidth + paddingW + marginW
	wantH := textHeight + paddingH + marginH
	if width != wantW || height != wantH {
		t.Errorf("MeasureNodeDimensions() = (%d, %d), want (%d, %d)", width, height, wantW, wantH)
	}
}

func TestCanvasRenderer_MeasureNodeDimensions_Container(t *testing.T) {
	fonts, err := NewFontManager("testdata/test.ttf")
	if err != nil {
		t.Skip("test font not available, skipping")
	}
	defer fonts.Close()

	renderer, err := NewCanvasRenderer(fonts)
	if err != nil {
		t.Fatalf("failed to create canvas renderer: %v", err)
	}

	node := &module.Node{
		Type: module.NodeContainer,
		Style: module.Style{
			Padding: [4]int{5, 5, 5, 5},
			Margin:  [4]int{2, 2, 2, 2},
		},
		Children: []*module.Node{
			{Type: module.NodeText, Text: "a", Style: module.Style{Padding: [4]int{1, 1, 1, 1}}},
			{Type: module.NodeText, Text: "b", Style: module.Style{Padding: [4]int{1, 1, 1, 1}}},
		},
	}

	width, height := renderer.MeasureNodeDimensions(node)
	childAW, _, err := fonts.MeasureText("a", 12)
	if err != nil {
		t.Fatalf("failed to measure text: %v", err)
	}
	childBW, _, err := fonts.MeasureText("b", 12)
	if err != nil {
		t.Fatalf("failed to measure text: %v", err)
	}
	childW := childAW + 2 + childBW + 2
	iconSpacing := 5
	childrenWidth := childW + iconSpacing
	paddingW := 10
	marginW := 4
	wantW := childrenWidth + paddingW + marginW
	_, childAH, err := fonts.MeasureText("a", 12)
	if err != nil {
		t.Fatalf("failed to measure text: %v", err)
	}
	childH := childAH + 2
	wantH := childH + 10 + 4
	if width != wantW || height != wantH {
		t.Errorf("MeasureNodeDimensions() = (%d, %d), want (%d, %d)", width, height, wantW, wantH)
	}
}

func TestCanvasRenderer_Image_NodeIconDoesNotFallbackToText(t *testing.T) {
	fonts, err := NewFontManager("testdata/test.ttf")
	if err != nil {
		t.Skip("test font not available, skipping")
	}
	defer fonts.Close()

	renderer, err := NewCanvasRendererWithIcons(fonts, nil)
	if err != nil {
		t.Fatalf("failed to create canvas renderer: %v", err)
	}

	bg := &module.Color{R: 1, G: 2, B: 3, A: 255}
	fg := &module.Color{R: 255, G: 255, B: 255, A: 255}

	tree := &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeIcon,
			Text: "X",
			Style: module.Style{
				FontSize: 16,
				Width:    16,
			},
		},
	}

	img, _, err := renderer.Image([]*module.RenderTree{tree}, 32, 20, bg, fg, nil)
	if err != nil {
		t.Fatalf("Image failed: %v", err)
	}

	if nonBackgroundPixels(img, bg) != 0 {
		t.Fatalf("expected no icon pixels without IconSrc, got %d", nonBackgroundPixels(img, bg))
	}
}

func TestCanvasRenderer_Image_NodeIconUsesIconSource(t *testing.T) {
	fonts, err := NewFontManager("testdata/test.ttf")
	if err != nil {
		t.Skip("test font not available, skipping")
	}
	defer fonts.Close()

	renderer, err := NewCanvasRendererWithIcons(fonts, NewIconProvider())
	if err != nil {
		t.Fatalf("failed to create canvas renderer: %v", err)
	}

	bg := &module.Color{R: 1, G: 2, B: 3, A: 255}
	fg := &module.Color{R: 255, G: 255, B: 255, A: 255}

	tree := &module.RenderTree{
		Root: &module.Node{
			Type:    module.NodeIcon,
			IconSrc: "cpu",
			Text:    "X",
			Style: module.Style{
				FontSize: 16,
				Width:    16,
			},
		},
	}

	img, _, err := renderer.Image([]*module.RenderTree{tree}, 32, 20, bg, fg, nil)
	if err != nil {
		t.Fatalf("Image failed: %v", err)
	}

	if nonBackgroundPixels(img, bg) == 0 {
		t.Fatal("expected icon pixels when IconSrc is provided")
	}
}

func TestCanvasRenderer_Image_NoOverlapForDatetimeAndButtonText(t *testing.T) {
	fonts, err := NewFontManager("testdata/test.ttf")
	if err != nil {
		t.Skip("test font not available, skipping")
	}
	defer fonts.Close()

	renderer, err := NewCanvasRenderer(fonts)
	if err != nil {
		t.Fatalf("failed to create canvas renderer: %v", err)
	}

	renderer.SetTheme(config.ThemeConfig{
		Background:   &config.ColorConfig{R: 30, G: 30, B: 30, A: 255},
		Foreground:   &config.ColorConfig{R: 200, G: 200, B: 200, A: 255},
		TextFontSize: 12,
		ModuleGap:    6,
	})

	trees := []*module.RenderTree{
		{Root: &module.Node{Type: module.NodeText, Text: "2026-04-16 15:04:05", Style: module.Style{FontSize: 12}}},
		{Root: &module.Node{Type: module.NodeText, Text: "Click Me", Style: module.Style{FontSize: 12}}},
	}

	bg := &module.Color{R: 30, G: 30, B: 30, A: 255}
	fg := &module.Color{R: 200, G: 200, B: 200, A: 255}

	_, regions, err := renderer.Image(trees, 600, 30, bg, fg, nil)
	if err != nil {
		t.Fatalf("Image failed: %v", err)
	}

	if len(regions) < 2 {
		t.Fatalf("expected at least 2 regions, got %d", len(regions))
	}

	first := regions[0]
	second := regions[1]
	if second.X < first.X+first.Width+renderer.Theme().ModuleGap {
		t.Fatalf(
			"expected non-overlapping regions with gap: first=(x=%d,w=%d) second=(x=%d,w=%d) gap=%d",
			first.X,
			first.Width,
			second.X,
			second.Width,
			renderer.Theme().ModuleGap,
		)
	}
}

func TestCanvasRenderer_Image_TextRespectsYOffsetAndContentHeight(t *testing.T) {
	fonts, err := NewFontManager("testdata/test.ttf")
	if err != nil {
		t.Skip("test font not available, skipping")
	}
	defer fonts.Close()

	renderer, err := NewCanvasRenderer(fonts)
	if err != nil {
		t.Fatalf("failed to create canvas renderer: %v", err)
	}

	renderer.SetTheme(config.ThemeConfig{
		Background:   &config.ColorConfig{R: 30, G: 30, B: 30, A: 255},
		Foreground:   &config.ColorConfig{R: 200, G: 200, B: 200, A: 255},
		TextFontSize: 12,
	})

	bg := &module.Color{R: 30, G: 30, B: 30, A: 255}
	fg := &module.Color{R: 200, G: 200, B: 200, A: 255}

	yOffset := 8
	contentHeight := 14
	units := []module.LayoutUnit{{
		Name:          "text",
		ModuleIndices: []int{0},
		Width:         120,
		XOffset:       0,
		YOffset:       yOffset,
		ContentHeight: contentHeight,
	}}

	img, _, err := renderer.Image(
		[]*module.RenderTree{{Root: &module.Node{Type: module.NodeText, Text: "TXT", Style: module.Style{FontSize: 12}}}},
		200,
		30,
		bg,
		fg,
		units,
	)
	if err != nil {
		t.Fatalf("Image failed: %v", err)
	}

	minY, maxY, ok := nonBackgroundYBounds(img, bg)
	if !ok {
		t.Fatal("expected rendered text pixels")
	}

	if minY < yOffset {
		t.Fatalf("text starts above layout band: minY=%d, yOffset=%d", minY, yOffset)
	}
	if maxY >= yOffset+contentHeight {
		t.Fatalf("text exceeds layout band: maxY=%d, bandEnd=%d", maxY, yOffset+contentHeight)
	}
}

func TestCanvasRenderer_Image_IconRespectsYOffsetAndContentHeight(t *testing.T) {
	fonts, err := NewFontManager("testdata/test.ttf")
	if err != nil {
		t.Skip("test font not available, skipping")
	}
	defer fonts.Close()

	renderer, err := NewCanvasRendererWithIcons(fonts, NewIconProvider())
	if err != nil {
		t.Fatalf("failed to create canvas renderer: %v", err)
	}

	renderer.SetTheme(config.ThemeConfig{
		Background: &config.ColorConfig{R: 1, G: 2, B: 3, A: 255},
		Foreground: &config.ColorConfig{R: 255, G: 255, B: 255, A: 255},
	})

	bg := &module.Color{R: 1, G: 2, B: 3, A: 255}
	fg := &module.Color{R: 255, G: 255, B: 255, A: 255}

	yOffset := 8
	contentHeight := 14
	units := []module.LayoutUnit{{
		Name:          "icon",
		ModuleIndices: []int{0},
		Width:         20,
		XOffset:       0,
		YOffset:       yOffset,
		ContentHeight: contentHeight,
	}}

	img, _, err := renderer.Image(
		[]*module.RenderTree{{Root: &module.Node{Type: module.NodeIcon, IconSrc: "cpu", Style: module.Style{FontSize: 12, Width: 12}}}},
		200,
		30,
		bg,
		fg,
		units,
	)
	if err != nil {
		t.Fatalf("Image failed: %v", err)
	}

	minY, maxY, ok := nonBackgroundYBounds(img, bg)
	if !ok {
		t.Fatal("expected rendered icon pixels")
	}

	if minY < yOffset {
		t.Fatalf("icon starts above layout band: minY=%d, yOffset=%d", minY, yOffset)
	}
	if maxY >= yOffset+contentHeight {
		t.Fatalf("icon exceeds layout band: maxY=%d, bandEnd=%d", maxY, yOffset+contentHeight)
	}
}

func TestCanvasRenderer_Image_SkipsRenderWhenYOffsetOutsideCanvas(t *testing.T) {
	fonts, err := NewFontManager("testdata/test.ttf")
	if err != nil {
		t.Skip("test font not available, skipping")
	}
	defer fonts.Close()

	renderer, err := NewCanvasRenderer(fonts)
	if err != nil {
		t.Fatalf("failed to create canvas renderer: %v", err)
	}

	renderer.SetTheme(config.ThemeConfig{
		Background:   &config.ColorConfig{R: 30, G: 30, B: 30, A: 255},
		Foreground:   &config.ColorConfig{R: 200, G: 200, B: 200, A: 255},
		TextFontSize: 12,
	})

	bg := &module.Color{R: 30, G: 30, B: 30, A: 255}
	fg := &module.Color{R: 200, G: 200, B: 200, A: 255}

	units := []module.LayoutUnit{{
		Name:          "text",
		ModuleIndices: []int{0},
		Width:         120,
		XOffset:       0,
		YOffset:       40,
		ContentHeight: 10,
	}}

	img, _, err := renderer.Image(
		[]*module.RenderTree{{Root: &module.Node{Type: module.NodeText, Text: "TXT", Style: module.Style{FontSize: 12}}}},
		200,
		30,
		bg,
		fg,
		units,
	)
	if err != nil {
		t.Fatalf("Image failed: %v", err)
	}

	if nonBackgroundPixels(img, bg) != 0 {
		t.Fatal("expected no rendered pixels when yOffset is outside canvas")
	}
}

func nonBackgroundYBounds(img interface {
	Bounds() image.Rectangle
	At(int, int) color.Color
}, bg *module.Color) (minY int, maxY int, ok bool) {
	bounds := img.Bounds()
	minY = bounds.Max.Y
	maxY = bounds.Min.Y - 1

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			if uint8(r>>8) != bg.R || uint8(g>>8) != bg.G || uint8(b>>8) != bg.B || uint8(a>>8) != bg.A {
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}

	if maxY < minY {
		return 0, 0, false
	}

	return minY, maxY, true
}

func nonBackgroundPixels(img interface {
	Bounds() image.Rectangle
	At(int, int) color.Color
}, bg *module.Color) int {
	count := 0
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			if uint8(r>>8) != bg.R || uint8(g>>8) != bg.G || uint8(b>>8) != bg.B || uint8(a>>8) != bg.A {
				count++
			}
		}
	}
	return count
}

func TestBlendRGBAOver(t *testing.T) {
	dst := color.RGBA{R: 30, G: 30, B: 30, A: 255}
	src := color.RGBA{R: 255, G: 255, B: 255, A: 128}

	got := blendRGBAOver(dst, src)

	if got.R < 140 || got.R > 143 {
		t.Fatalf("unexpected blended red: got=%d", got.R)
	}
	if got.G < 140 || got.G > 143 {
		t.Fatalf("unexpected blended green: got=%d", got.G)
	}
	if got.B < 140 || got.B > 143 {
		t.Fatalf("unexpected blended blue: got=%d", got.B)
	}
	if got.A != 255 {
		t.Fatalf("unexpected blended alpha: got=%d want=255", got.A)
	}
}
