package render

import (
	"image/color"
	"testing"

	module "bar/components"
)

func TestMarginAdjustedRect(t *testing.T) {
	style := module.Style{Margin: [4]int{2, 3, 4, 5}}

	x, y, w, h := marginAdjustedRect(style, 10, 20, 40, 30)
	if x != 15 || y != 22 || w != 32 || h != 24 {
		t.Fatalf("unexpected adjusted rect: got (%d,%d,%d,%d)", x, y, w, h)
	}
}

func TestMarginAdjustedRect_ClampsNegative(t *testing.T) {
	style := module.Style{Margin: [4]int{10, 10, 10, 10}}

	_, _, w, h := marginAdjustedRect(style, 0, 0, 8, 6)
	if w != 0 || h != 0 {
		t.Fatalf("expected clamped zero size, got (%d,%d)", w, h)
	}
}

func TestMeasureNode_TextRespectsExplicitWidth(t *testing.T) {
	r := &CanvasRenderer{theme: DefaultThemeConfig(), images: NoopImageProvider{}}
	node := &module.Node{
		Type: module.NodeText,
		Text: "this is a long text that should not grow width",
		Style: module.Style{
			Width: 100,
		},
	}

	if got := r.measureNode(node); got != 100 {
		t.Fatalf("measureNode width = %d, want 100", got)
	}
}

func TestClipTextToWidth_HeadAndTail(t *testing.T) {
	r := &CanvasRenderer{theme: DefaultThemeConfig(), images: NoopImageProvider{}}

	if got := r.clipTextToWidth("abcdefgh", 24, 12, false); got != "abcd" {
		t.Fatalf("head clip = %q, want abcd", got)
	}
	if got := r.clipTextToWidth("abcdefgh", 24, 12, true); got != "efgh" {
		t.Fatalf("tail clip = %q, want efgh", got)
	}
}

func TestNestedCenteringWithMargins(t *testing.T) {
	r := &CanvasRenderer{theme: DefaultThemeConfig(), images: NoopImageProvider{}}

	tree := &module.RenderTree{Root: &module.Node{
		Type:         module.NodeContainer,
		EventPayload: "root",
		Style: module.Style{
			Padding:     [4]int{4, 0, 4, 0},
			BorderWidth: 1,
		},
		Children: []*module.Node{{
			Type:         module.NodeContainer,
			EventPayload: "child",
			Style: module.Style{
				Margin:      [4]int{2, 0, 2, 0},
				Padding:     [4]int{1, 0, 1, 0},
				BorderWidth: 1,
			},
			Children: []*module.Node{{
				Type:         module.NodeImage,
				EventPayload: "leaf",
				ImageSrc:     "missing.svg",
				ImageAlt:     "",
				Style:        module.Style{FontSize: 10},
			}},
		}},
	}}

	_, regions, err := r.Image([]*module.RenderTree{tree}, 200, 30, nil, nil, nil)
	if err != nil {
		t.Fatalf("Image() failed: %v", err)
	}

	byPayload := map[string]ClickRegion{}
	for _, region := range regions {
		byPayload[region.EventPayload] = region
	}

	child, ok := byPayload["child"]
	if !ok {
		t.Fatalf("expected child click region, got %v", byPayload)
	}
	leaf, ok := byPayload["leaf"]
	if !ok {
		t.Fatalf("expected leaf click region, got %v", byPayload)
	}

	if child.Y != 8 {
		t.Fatalf("expected child Y=8, got %d", child.Y)
	}
	if child.Height != 14 {
		t.Fatalf("expected child height=14, got %d", child.Height)
	}
	if leaf.Y != 10 {
		t.Fatalf("expected leaf Y=10, got %d", leaf.Y)
	}
	if leaf.Height != 10 {
		t.Fatalf("expected leaf height=10, got %d", leaf.Height)
	}
}

func TestWorkspaceLikeButtonTreeCentersNestedText(t *testing.T) {
	fonts, err := NewFontManager("testdata/test.ttf")
	if err != nil {
		t.Skip("test font not available, skipping")
	}
	defer func() {
		_ = fonts.Close()
	}()

	r, err := NewCanvasRenderer(fonts)
	if err != nil {
		t.Fatalf("failed to create renderer: %v", err)
	}

	tree := &module.RenderTree{Root: &module.Node{
		Type: module.NodeContainer,
		Children: []*module.Node{{
			Type:         module.NodeContainer,
			EventPayload: "ws-button",
			Interactive:  true,
			Style: module.Style{
				Margin:      [4]int{2, 0, 2, 0},
				Padding:     [4]int{4, 7, 4, 7},
				BorderWidth: 1,
			},
			Children: []*module.Node{{
				Type:         module.NodeText,
				Text:         "1",
				EventPayload: "ws-text",
				Interactive:  true,
				Style:        module.Style{FontSize: 12},
			}},
		}},
	}}

	_, regions, err := r.Image([]*module.RenderTree{tree}, 200, 30, nil, nil, nil)
	if err != nil {
		t.Fatalf("Image() failed: %v", err)
	}

	byPayload := map[string]ClickRegion{}
	for _, region := range regions {
		byPayload[region.EventPayload] = region
	}

	textRegion, ok := byPayload["ws-text"]
	if !ok {
		t.Fatalf("expected ws-text click region, got %v", byPayload)
	}
	buttonRegion, ok := byPayload["ws-button"]
	if !ok {
		t.Fatalf("expected ws-button click region, got %v", byPayload)
	}

	buttonInnerY := buttonRegion.Y + 4 + 1
	buttonInnerH := buttonRegion.Height - 4 - 4 - 2
	expectedTextY := buttonInnerY
	if buttonInnerH > textRegion.Height {
		expectedTextY += (buttonInnerH - textRegion.Height) / 2
	}

	if textRegion.Y != expectedTextY {
		t.Fatalf("expected nested text Y=%d, got %d", expectedTextY, textRegion.Y)
	}
}

func TestContainerBackgroundUsesFullNodeHeightWithPadding(t *testing.T) {
	r := &CanvasRenderer{theme: DefaultThemeConfig(), images: NoopImageProvider{}}

	tree := &module.RenderTree{Root: &module.Node{
		Type: module.NodeContainer,
		Style: module.Style{
			Padding:    [4]int{5, 0, 5, 0},
			Background: &module.Color{R: 255, G: 0, B: 0, A: 255},
		},
		Children: []*module.Node{{
			Type: module.NodeProgress,
			Style: module.Style{
				Width:    24,
				FontSize: 12,
			},
		}},
	}}

	img, _, err := r.Image([]*module.RenderTree{tree}, 100, 30, nil, nil, nil)
	if err != nil {
		t.Fatalf("Image() failed: %v", err)
	}

	topPx := color.RGBAModel.Convert(img.At(1, 0)).(color.RGBA)
	bottomPx := color.RGBAModel.Convert(img.At(1, 29)).(color.RGBA)

	if topPx.R != 255 || topPx.G != 0 || topPx.B != 0 {
		t.Fatalf("expected top pixel red, got RGBA(%d,%d,%d,%d)", topPx.R, topPx.G, topPx.B, topPx.A)
	}
	if bottomPx.R != 255 || bottomPx.G != 0 || bottomPx.B != 0 {
		t.Fatalf("expected bottom pixel red, got RGBA(%d,%d,%d,%d)", bottomPx.R, bottomPx.G, bottomPx.B, bottomPx.A)
	}
}

func TestTopLevelGroupContainerStretchesModuleBackgroundChildren(t *testing.T) {
	r := &CanvasRenderer{theme: DefaultThemeConfig(), images: NoopImageProvider{}}

	tree := &module.RenderTree{Root: &module.Node{
		Type: module.NodeContainer,
		Children: []*module.Node{
			{
				Type:         module.NodeContainer,
				ModuleName:   "cpu",
				EventPayload: "cpu-module",
				Style: module.Style{
					Background: &module.Color{R: 0, G: 255, B: 0, A: 255},
					Padding:    [4]int{5, 4, 5, 4},
				},
				Children: []*module.Node{{
					Type: module.NodeProgress,
					Style: module.Style{
						Width:    20,
						FontSize: 12,
					},
				}},
			},
			{
				Type:         module.NodeContainer,
				ModuleName:   "ram",
				EventPayload: "ram-module",
				Style: module.Style{
					Background: &module.Color{R: 0, G: 0, B: 255, A: 255},
					Padding:    [4]int{5, 4, 5, 4},
				},
				Children: []*module.Node{{
					Type: module.NodeProgress,
					Style: module.Style{
						Width:    20,
						FontSize: 12,
					},
				}},
			},
		},
	}}

	_, regions, err := r.Image([]*module.RenderTree{tree}, 160, 30, nil, nil, nil)
	if err != nil {
		t.Fatalf("Image() failed: %v", err)
	}

	byPayload := map[string]ClickRegion{}
	for _, region := range regions {
		byPayload[region.EventPayload] = region
	}

	cpuRegion, ok := byPayload["cpu-module"]
	if !ok {
		t.Fatalf("expected cpu module click region, got %v", byPayload)
	}
	ramRegion, ok := byPayload["ram-module"]
	if !ok {
		t.Fatalf("expected ram module click region, got %v", byPayload)
	}

	if cpuRegion.Height != 30 {
		t.Fatalf("expected cpu region height=30, got %d", cpuRegion.Height)
	}
	if ramRegion.Height != 30 {
		t.Fatalf("expected ram region height=30, got %d", ramRegion.Height)
	}
}

func TestTopLevelGroupContainerUsesThemeModuleGap(t *testing.T) {
	r := &CanvasRenderer{theme: DefaultThemeConfig(), images: NoopImageProvider{}}
	theme := r.Theme()
	theme.ModuleGap = 5
	r.SetTheme(theme)

	tree := &module.RenderTree{Root: &module.Node{
		Type: module.NodeContainer,
		Children: []*module.Node{
			{
				Type:         module.NodeContainer,
				ModuleName:   "cpu",
				EventPayload: "cpu-module",
				Style: module.Style{
					Background: &module.Color{R: 0, G: 255, B: 0, A: 255},
				},
				Children: []*module.Node{{
					Type: module.NodeProgress,
					Style: module.Style{
						Width:    20,
						FontSize: 12,
					},
				}},
			},
			{
				Type:         module.NodeContainer,
				ModuleName:   "ram",
				EventPayload: "ram-module",
				Style: module.Style{
					Background: &module.Color{R: 0, G: 0, B: 255, A: 255},
				},
				Children: []*module.Node{{
					Type: module.NodeProgress,
					Style: module.Style{
						Width:    20,
						FontSize: 12,
					},
				}},
			},
		},
	}}

	_, regions, err := r.Image([]*module.RenderTree{tree}, 160, 30, nil, nil, nil)
	if err != nil {
		t.Fatalf("Image() failed: %v", err)
	}

	byPayload := map[string]ClickRegion{}
	for _, region := range regions {
		byPayload[region.EventPayload] = region
	}

	cpuRegion, ok := byPayload["cpu-module"]
	if !ok {
		t.Fatalf("expected cpu module click region, got %v", byPayload)
	}
	ramRegion, ok := byPayload["ram-module"]
	if !ok {
		t.Fatalf("expected ram module click region, got %v", byPayload)
	}

	if ramRegion.X-cpuRegion.X-cpuRegion.Width != 5 {
		t.Fatalf("expected module gap=5, got %d", ramRegion.X-cpuRegion.X-cpuRegion.Width)
	}
}
