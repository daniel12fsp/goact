package traybar

import (
	"context"
	"testing"

	module "my_bar/internal/bar/components"
	baricons "my_bar/internal/bar/icons"
	"my_bar/internal/ui_toolkit/render"
	"my_bar/internal/ui_toolkit/target/display/tray"

	"github.com/jezek/xgb/xproto"
)

func TestTraybarOutput_EmptyOutputIsVisible(t *testing.T) {
	mod := New().(*TraybarModule)

	mockHost := newMockTrayHost()
	mockHost.SetIcons([]*tray.TrayIcon{})
	mod.trayHost = mockHost

	tree, err := mod.Render(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil tree with root")
	}

	width := measureTreeWidth(tree)
	if width <= 0 {
		t.Errorf("empty traybar should have visible width for reserved bar space, got %d", width)
	}
}

func TestTraybarOutput_WithIconsHasVisibleWidth(t *testing.T) {
	mod := New().(*TraybarModule)
	mod.iconSize = 24
	mod.spacing = 4

	mockHost := newMockTrayHost()
	mockHost.SetIcons([]*tray.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: tray.IconStateEmbedded},
		{Window: xproto.Window(2), Name: "App2", State: tray.IconStateEmbedded},
		{Window: xproto.Window(3), Name: "App3", State: tray.IconStateEmbedded},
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
	mockHost.SetIcons([]*tray.TrayIcon{
		{Window: xproto.Window(1), Name: "App1", State: tray.IconStateEmbedded},
		{Window: xproto.Window(2), Name: "App2", State: tray.IconStateRemoved},
		{Window: xproto.Window(3), Name: "App3", State: tray.IconStateDocking},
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
	mod := New().(*TraybarModule)
	mod.iconSize = 24
	mod.spacing = 4

	mockHost := newMockTrayHost()
	mockHost.SetIcons([]*tray.TrayIcon{
		{Window: xproto.Window(1), Name: "Volume", State: tray.IconStateEmbedded},
		{Window: xproto.Window(2), Name: "Network", State: tray.IconStateEmbedded},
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

	bg := &module.Color{R: 30, G: 30, B: 30, A: 255}
	fg := &module.Color{R: 200, G: 200, B: 200, A: 255}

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
	mod := New().(*TraybarModule)
	mod.iconSize = 24

	mockHost := newMockTrayHost()
	mockHost.SetIcons([]*tray.TrayIcon{})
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

	bg := &module.Color{R: 30, G: 30, B: 30, A: 255}
	fg := &module.Color{R: 200, G: 200, B: 200, A: 255}

	img, regions, err := renderer.Image([]*module.RenderTree{tree}, 1920, 30, bg, fg, nil)
	if err != nil {
		t.Fatalf("canvas render failed: %v", err)
	}

	hasContent := img != nil && img.Bounds().Dx() > 0

	if !hasContent {
		t.Error("empty traybar should produce visible canvas content for reserved bar space")
	}

	_ = regions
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
	case module.NodeText:
		fontSize := node.Style.FontSize
		if fontSize <= 0 {
			fontSize = 12
		}
		return len(node.Text)*fontSize/2 + node.Style.Padding[1] + node.Style.Padding[3]
	case module.NodeImage:
		if node.Style.Width > 0 {
			return node.Style.Width
		}
		fontSize := node.Style.FontSize
		if fontSize <= 0 {
			fontSize = 12
		}
		return fontSize
	default:
		return node.Style.Width
	}
}
