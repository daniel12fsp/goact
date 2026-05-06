package render

import (
	"testing"

	module "bar/components"
)

func TestTopLevelGroupContainer_DoesNotStretchNonModuleBackgroundContainers(t *testing.T) {
	r := &canvasRenderer{theme: DefaultThemeConfig(), images: NoopImageProvider{}}

	// This container has a background, but no ModuleName; it should keep its
	// intrinsic height rather than stretching to the full parent height.
	tree := &module.RenderTree{Root: &module.Node{
		Type: module.NodeContainer,
		Children: []*module.Node{{
			Type:         module.NodeContainer,
			EventPayload: "bg-container",
			Interactive:  true,
			Style: module.Style{
				Background: &module.Color{R: 0, G: 0, B: 0, A: 255},
				Padding:    [4]int{2, 2, 2, 2},
			},
			Children: []*module.Node{{
				Type:         module.NodeText,
				Text:         "hi",
				EventPayload: "inner-text",
				Interactive:  true,
				Style:        module.Style{FontSize: 12},
			}},
		}},
	}}

	_, regions, err := r.Image([]*module.RenderTree{tree}, 300, 120, nil, nil, nil)
	if err != nil {
		t.Fatalf("Image() failed: %v", err)
	}

	var bg *ClickRegion
	for i := range regions {
		if regions[i].EventPayload == "bg-container" {
			bg = &regions[i]
			break
		}
	}
	if bg == nil {
		t.Fatal("expected bg-container click region")
	}
	if bg.Height >= 120 {
		t.Fatalf("bg-container height stretched to parent: got %d, want < 120", bg.Height)
	}
}
