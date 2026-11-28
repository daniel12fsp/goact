package components

import (
	"context"
	"strings"
	"testing"
)

type statusSearchController struct {
	refreshingController
	status SearchTowerStatus
}

func (c *statusSearchController) UISearchStatus() SearchTowerStatus { return c.status }

func TestSearchBackgroundStatusRendering(t *testing.T) {
	controller := &statusSearchController{}
	c := NewSearchTowerComponent(map[string]any{"controller": controller})
	for _, status := range []SearchTowerStatus{
		{Label: "Loading…", Busy: true}, {Label: "Ready"}, {Label: "Refresh failed", Failed: true}, {Label: "Cache save failed", Failed: true},
	} {
		t.Run(status.Label, func(t *testing.T) {
			controller.status = status
			tree, err := c.Render(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			text := searchStatusText(tree.Root)
			if strings.Contains(text, status.Label) {
				t.Fatalf("status rendered as words: %s", text)
			}
			assertStatusIcon(t, c.launcherStatusIndicator(), status)
			if strings.Contains(text, "No results") == status.Busy {
				t.Fatalf("incorrect empty state: %s", text)
			}
		})
	}
}

func TestSearchBackgroundStatusKeepsCachedResults(t *testing.T) {
	controller := &statusSearchController{refreshingController: refreshingController{items: []SearchTowerItem{{ID: "cached", Label: "Cached editor"}}}, status: SearchTowerStatus{Label: "Loading…", Busy: true}}
	c := NewSearchTowerComponent(map[string]any{"controller": controller})
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	text := searchStatusText(tree.Root)
	if !strings.Contains(text, "Cached editor") {
		t.Fatalf("cached results missing: %s", text)
	}
	assertStatusIcon(t, c.launcherStatusIndicator(), controller.status)
	if strings.Contains(text, "Loading") {
		t.Fatal("loading status should be icon-only")
	}
	legacy := NewSearchTowerComponent(map[string]any{"controller": &refreshingController{}})
	if label := legacy.launcherStatusIndicator().Text; label != "switch mode" {
		t.Fatalf("legacy footer changed: %s", label)
	}
}

func assertStatusIcon(t *testing.T, node *RenderNode, status SearchTowerStatus) {
	t.Helper()
	if node.Type != RenderNodeImage || node.Image == nil {
		t.Fatal("missing inline status image")
	}
	if node.ImageSrc != "" || node.Text != "" || node.ImageAlt != status.Label {
		t.Fatalf("icon should be font/theme independent with alternative text: %+v", node)
	}
	if node.Style.Width != 16 || node.Style.Height != 16 {
		t.Fatal("unexpected status icon dimensions")
	}
}

func TestStatusIconShapes(t *testing.T) {
	for _, sample := range []struct {
		status           SearchTowerStatus
		x, y             int
		red, green, blue uint32
	}{
		{SearchTowerStatus{Busy: true}, 4, 16, 113, 181, 235},
		{SearchTowerStatus{}, 12, 24, 133, 201, 153},
		{SearchTowerStatus{Failed: true}, 16, 24, 235, 178, 100},
	} {
		icon := searchStatusIcon(sample.status)
		r, g, b, a := icon.At(sample.x, sample.y).RGBA()
		if r != sample.red*257 || g != sample.green*257 || b != sample.blue*257 || a != 65535 {
			t.Fatalf("incorrect status artwork/color: %v", sample.status)
		}
		_, _, _, corner := icon.At(0, 0).RGBA()
		if corner != 0 {
			t.Fatal("status icon background must be transparent")
		}
	}
}

func searchStatusText(node *RenderNode) string {
	if node == nil {
		return ""
	}
	var out strings.Builder
	out.WriteString(node.Text)
	for _, child := range node.Children {
		out.WriteString("\n")
		out.WriteString(searchStatusText(child))
	}
	return out.String()
}
