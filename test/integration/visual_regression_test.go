//go:build integration

package integration

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"bar"
	baricons "bar/icons"
	"toolkit/apputil"
	displayer "toolkit/displayer"
	dsl "toolkit/dsl"
	renderpkg "toolkit/render"
	"toolkit/ui"
	"toolkit/ui/components"

	"demo"
	searchtower "search_tower"
	"search_tower/tabs"
)

func init() {
	apputil.EnsureBackendsRegistered()
}

func visualTestDataPath(appName string) string {
	dir := "testdata/visual"
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		dir = filepath.Join("..", "testdata", "visual")
	}
	return filepath.Join(dir, appName+".png")
}

func TestVisualRegression_Bar(t *testing.T) {
	// Real components receive fixed live-source inputs; every pixel is reproducible.
	runVisualRegressionTest(t, "bar", 0)
}

func TestVisualRegression_Demo(t *testing.T) {
	runVisualRegressionTest(t, "demo", 0.01)
}

func TestVisualRegression_SearchTower(t *testing.T) {
	runVisualRegressionTest(t, "search_tower", 0.01)
}

func runVisualRegressionTest(t *testing.T, appName string, tolerance float64) {
	ctx := context.Background()

	tmpDir, err := os.MkdirTemp("", "visual_regression_*")
	if err != nil {
		t.Fatalf("create temp dir: %v", err)
	}
	t.Cleanup(func() {
		if t.Failed() {
			t.Logf("visual regression artifacts retained in %s", tmpDir)
			return
		}
		if err := os.RemoveAll(tmpDir); err != nil {
			t.Errorf("remove visual regression artifacts: %v", err)
		}
	})

	outputPath := filepath.Join(tmpDir, "output.png")
	os.Setenv("UI_TOOLKIT_PNG_OUTPUT", outputPath)
	defer os.Unsetenv("UI_TOOLKIT_PNG_OUTPUT")

	runtime, rt, cleanup, err := createPngAppRuntime(appName)
	if err != nil {
		t.Fatalf("create runtime for %s: %v", appName, err)
	}
	defer cleanup()

	if err := runtime.Start(ctx); err != nil {
		t.Fatalf("start %s: %v", appName, err)
	}
	defer runtime.Stop()

	tree, err := runtime.Render(ctx)
	if err != nil {
		t.Fatalf("render %s: %v", appName, err)
	}
	if tree == nil {
		t.Fatalf("nil render tree for %s", appName)
	}

	_ = tree

	if err := rt.RenderFrame(ctx); err != nil {
		t.Fatalf("render frame %s: %v", appName, err)
	}

	goldenPath := visualTestDataPath(appName)
	goldenDir := filepath.Dir(goldenPath)

	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.MkdirAll(goldenDir, 0755); err != nil {
			t.Fatalf("create golden dir: %v", err)
		}
		if err := copyFile(outputPath, goldenPath); err != nil {
			t.Fatalf("update golden: %v", err)
		}
		t.Logf("Updated golden baseline: %s", goldenPath)
		return
	}

	goldenData, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("read golden baseline: %v", err)
	}

	currentData, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("read current output: %v", err)
	}

	goldenImg, err := png.Decode(bytes.NewReader(goldenData))
	if err != nil {
		t.Fatalf("decode golden png: %v", err)
	}

	currentImg, err := png.Decode(bytes.NewReader(currentData))
	if err != nil {
		t.Fatalf("decode current png: %v", err)
	}

	diffPath := filepath.Join(tmpDir, "diff.png")
	diffPixels, err := compareImages(goldenImg, currentImg, diffPath)
	if err != nil {
		t.Fatalf("compare images: %v", err)
	}

	totalPixels := goldenImg.Bounds().Dx() * goldenImg.Bounds().Dy()
	diffRatio := float64(diffPixels) / float64(totalPixels)

	if diffRatio > tolerance {
		t.Errorf("visual regression failed for %s: %.2f%% pixels differ (tolerance: %.2f%%), diff saved to %s",
			appName, diffRatio*100, tolerance*100, diffPath)
	}
}

// visualSearchTowerRuntime uses fixed desktop entries and fallback icons, never
// the host's installed applications, icon themes, history or PATH.
func visualSearchTowerRuntime() *searchtower.Runtime {
	names := []string{"1Password", "Accessibility", "Account details", "Actions", "Advanced Network Configuration", "Applets", "Autorun Prompt", "Backgrounds", "Bluetooth Adapters", "Bluetooth Manager", "Brave Web Browser", "Calculator", "Calendar", "Camera"}
	entries := make([]tabs.DesktopEntry, len(names))
	for i, name := range names {
		entries[i] = tabs.DesktopEntry{Name: name, Exec: name}
	}
	entries[0].GenericName = "Password Manager"
	return searchtower.NewRuntime(searchtower.DefaultConfig(), nil, map[string]tabs.TabSource{
		"desktop": tabs.NewDesktopTabSource(entries, nil),
	})
}

func createPngAppRuntime(appName string) (interface {
	Start(context.Context) error
	Stop() error
	Render(context.Context) (*components.RenderTree, error)
	RuntimeRoot() dsl.Element
}, *ui.FrameworkRuntime, func() error, error) {

	fontName := "FiraCode Nerd Font"
	if appName == "bar" {
		fontName = visualBarFont
		if _, err := os.Stat(visualBarFontPath); err != nil {
			return nil, nil, nil, fmt.Errorf("integration/bar: required snapshot font (install fonts-dejavu-core): %w", err)
		}
	}
	if appName == "search_tower" {
		fontName = "DejaVu Sans"
	}
	fonts, err := renderpkg.NewFontManager(fontName)
	if err != nil {
		return nil, nil, nil, err
	}

	var images renderpkg.ImageProvider = baricons.NewImageProvider()
	if appName == "search_tower" {
		images = searchtower.NewIconProvider(nil)
	}
	canvasRenderer, err := renderpkg.NewCanvasRendererWithImages(fonts, images)
	if err != nil {
		fonts.Close()
		return nil, nil, nil, err
	}

	backend, err := displayer.NewBackend("png")
	if err != nil {
		fonts.Close()
		return nil, nil, nil, err
	}

	deps := ui.FrameworkDeps{
		Backend:      backend,
		FontManager:  fonts,
		CanvasRender: canvasRenderer,
	}

	var runtime interface {
		Start(context.Context) error
		Stop() error
		Render(context.Context) (*components.RenderTree, error)
		RuntimeRoot() dsl.Element
	}

	switch appName {
	case "bar":
		cfg := &bar.Config{
			Display:  "png",
			Position: "bottom",
			Height:   30,
			Font:     "FiraCode Nerd Font",
		}
		cfg.Font = visualBarFont
		runtime = bar.NewWithComponents(cfg, visualBarComponents())

	case "demo":
		runtime = demo.NewRuntime(func() {})

	case "search_tower":
		runtime = visualSearchTowerRuntime()

	default:
		fonts.Close()
		backend.Close()
		return nil, nil, nil, nil
	}

	framework, err := ui.NewFrameworkRuntime(runtime, deps)
	if err != nil {
		fonts.Close()
		backend.Close()
		return nil, nil, nil, err
	}

	cleanup := func() error {
		return framework.Close()
	}

	return runtime, framework, cleanup, nil
}

func compareImages(img1, img2 image.Image, diffPath string) (int, error) {
	b1 := img1.Bounds()
	b2 := img2.Bounds()

	if b1 != b2 {
		return 0, fmt.Errorf("integration/visual: image bounds differ: golden %v, current %v", b1, b2)
	}

	diffImg := image.NewRGBA(b1)
	draw.Draw(diffImg, b1, image.Transparent, image.Point{}, draw.Src)

	diffPixels := 0

	for y := b1.Min.Y; y < b1.Max.Y; y++ {
		for x := b1.Min.X; x < b1.Max.X; x++ {
			c1 := img1.At(x, y)
			c2 := img2.At(x, y)

			r1, g1, b1a, a1 := c1.RGBA()
			r2, g2, b2a, a2 := c2.RGBA()

			if r1 != r2 || g1 != g2 || b1a != b2a || a1 != a2 {
				diffPixels++
				diffImg.Set(x, y, color.RGBA{255, 0, 0, 255})
			}
		}
	}

	if diffPixels > 0 {
		outFile, err := os.Create(diffPath)
		if err != nil {
			return diffPixels, err
		}
		defer outFile.Close()
		if err := png.Encode(outFile, diffImg); err != nil {
			return diffPixels, err
		}
	}

	return diffPixels, nil
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0644)
}
