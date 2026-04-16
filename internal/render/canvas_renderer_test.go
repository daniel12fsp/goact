package render

import (
	"testing"

	"my_bar/internal/config"
	"my_bar/internal/module"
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
	textWidth := len("hi") * 6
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
	textWidth := len("x") * 12 / 2
	paddingWidth := 4
	marginWidth := 2
	want := textWidth + paddingWidth + marginWidth
	if width != want {
		t.Errorf("MeasureNode() = %d, want %d", width, want)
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
	textWidth := len("hi") * 6
	textHeight := 12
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
	childW := len("a")*12/2 + 2 + len("b")*12/2 + 2
	iconSpacing := 5
	childrenWidth := childW + iconSpacing
	paddingW := 10
	marginW := 4
	wantW := childrenWidth + paddingW + marginW
	childH := 12 + 2
	wantH := childH + 10 + 4
	if width != wantW || height != wantH {
		t.Errorf("MeasureNodeDimensions() = (%d, %d), want (%d, %d)", width, height, wantW, wantH)
	}
}
