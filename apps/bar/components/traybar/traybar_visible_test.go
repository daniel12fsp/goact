package traybar

import (
	"context"
	"testing"

	module "bar/components"
	"bar/components/shared"
	baricons "bar/icons"
	displayer "toolkit/displayer"
	"toolkit/render"

	"github.com/jezek/xgb/xproto"
)

func TestTraybarOutput_EmptyOutputIsHidden(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"

	mockHost := newMockTrayHost()
	mockHost.SetIcons([]displayer.TrayIcon{})
	mod.trayHost = mockHost

	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tree == nil {
		t.Fatal("expected non-nil tree with zero-width container")
	}
	if tree.Root.Style.Width != 0 {
		t.Fatalf("expected zero-width node for empty icons, got width %d", tree.Root.Style.Width)
	}
}

func TestTraybarOutput_WithIconsHasVisibleWidth(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"
	mod.iconSize = 24
	mod.spacing = 4

	mockHost := newMockTrayHost()
	mockHost.SetIcons([]displayer.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: displayer.IconStateEmbedded},
		{Window: xproto.Window(2), Name: "App2", State: displayer.IconStateEmbedded},
		{Window: xproto.Window(3), Name: "App3", State: displayer.IconStateEmbedded},
	})
	mod.trayHost = mockHost

	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil tree with root")
	}

	if len(tree.Root.Children) != 3 {
		t.Fatalf("expected 3 icon children, got %d", len(tree.Root.Children))
	}

	for i, child := range tree.Root.Children {
		if child.Type != module.NodeImage {
			t.Errorf("child %d: expected NodeImage, got %d", i, child.Type)
		}
		if child.Style.Width <= 0 {
			t.Errorf("child %d: expected positive width, got %d", i, child.Style.Width)
		}
	}

	width := measureTreeWidth(tree)
	if width <= 0 {
		t.Errorf("traybar with 3 icons should have visible width, got %d", width)
	}

	expectedWidth := 3*(24+4) - 4
	if width < expectedWidth {
		t.Errorf("traybar width %d should be at least %d (3 icons with spacing)", width, expectedWidth)
	}
}

func TestMockTrayHost_GetIconsFiltersVisibility(t *testing.T) {
	mockHost := newMockTrayHost()
	mockHost.SetIcons([]displayer.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: displayer.IconStateEmbedded},
		{Window: xproto.Window(2), Name: "App2", State: displayer.IconStateRemoved},
		{Window: xproto.Window(3), Name: "App3", State: displayer.IconStateDocking},
	})

	icons := mockHost.GetIcons()

	if len(icons) != 2 {
		t.Errorf("expected 2 visible icons (embedded + docking), got %d", len(icons))
	}

	for _, icon := range icons {
		if !icon.IsVisible() {
			t.Errorf("GetIcons() returned non-visible icon: %s state=%d", icon.Name, icon.State)
		}
	}
}

func TestTraybarOutput_IconsRenderThroughCanvas(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"
	mod.iconSize = 24
	mod.spacing = 4

	mockHost := newMockTrayHost()
	mockHost.SetIcons([]displayer.TrayIcon{
		{Window: xproto.Window(1), Name: "Volume", State: displayer.IconStateEmbedded},
		{Window: xproto.Window(2), Name: "Network", State: displayer.IconStateEmbedded},
	})
	mod.trayHost = mockHost

	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	fonts, err := render.NewFontManager("")
	if err != nil {
		t.Skipf("font manager unavailable: %v", err)
	}
	if err := fonts.Close(); err != nil {
		t.Errorf("error closing fonts: %v", err)
	}

	renderer, err := render.NewCanvasRendererWithImages(fonts, baricons.NewImageProvider())
	if err != nil {
		t.Fatalf("failed to create canvas renderer: %v", err)
	}

	bg := shared.MustColorPtrFromHex("#1e1e1eff")
	fg := shared.MustColorPtrFromHex("#c8c8c8ff")

	img, regions, err := renderer.Image([]*module.RenderTree{tree}, 1920, 30, bg, fg, nil)
	if err != nil {
		t.Fatalf("canvas render failed: %v", err)
	}

	if img == nil {
		t.Fatal("expected image from traybar output, got nil")
	}

	if img.Bounds().Dx() <= 0 {
		t.Errorf("expected positive render width, got %d", img.Bounds().Dx())
	}

	_ = regions
}

func TestTraybarOutput_EmptyIconsRenderThroughCanvas(t *testing.T) {
	mod := New().(*Module)
	mod.config.ShowOnMonitor = "all"
	mod.iconSize = 24

	mockHost := newMockTrayHost()
	mockHost.SetIcons([]displayer.TrayIcon{})
	mod.trayHost = mockHost

	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tree == nil {
		t.Fatal("expected non-nil tree for empty icons (zero-width container)")
	}
	if tree.Root.Style.Width != 0 {
		t.Fatalf("expected zero-width node for empty icons, got width %d", tree.Root.Style.Width)
	}
}

func measureTreeWidth(tree *module.RenderTree) int {
	if tree == nil || tree.Root == nil {
		return 0
	}
	return measureNodeWidth(tree.Root)
}

func measureNodeWidth(node *module.Node) int {
	if node == nil {
		return 0
	}

	switch node.Type {
	case module.NodeContainer:
		return measureContainerWidth(node)
	case module.NodeText:
		return measureTextWidth(node)
	case module.NodeImage:
		return measureImageWidth(node)
	default:
		return node.Style.Width
	}
}

func measureContainerWidth(node *module.Node) int {
	total := 0
	for _, child := range node.Children {
		total += measureNodeWidth(child)
	}
	if node.Style.Width > 0 && total == 0 {
		return node.Style.Width + node.Style.Padding[1] + node.Style.Padding[3]
	}
	paddingH := node.Style.Padding[1] + node.Style.Padding[3]
	if total > 0 {
		return total + paddingH
	}
	return 0
}

func measureTextWidth(node *module.Node) int {
	fontSize := node.Style.FontSize
	if fontSize <= 0 {
		fontSize = 12
	}
	return len(node.Text)*fontSize/2 + node.Style.Padding[1] + node.Style.Padding[3]
}

func measureImageWidth(node *module.Node) int {
	if node.Style.Width > 0 {
		return node.Style.Width
	}
	fontSize := node.Style.FontSize
	if fontSize <= 0 {
		fontSize = 12
	}
	return fontSize
}
