package bar

import (
	"context"
	"math"
	"testing"

	module "bar/components"
	"bar/components/shared"
	"bar/components/workspace"
)

func relativeLuminance(color module.Color) float64 {
	linear := func(channel uint8) float64 {
		value := float64(channel) / 255
		if value <= 0.04045 {
			return value / 12.92
		}
		return math.Pow((value+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(color.R) + 0.7152*linear(color.G) + 0.0722*linear(color.B)
}

func assertTextContrast(t *testing.T, foreground, background module.Color) {
	t.Helper()
	light, dark := relativeLuminance(foreground), relativeLuminance(background)
	if light < dark {
		light, dark = dark, light
	}
	if contrast := (light + 0.05) / (dark + 0.05); contrast < 4.5 || foreground.A != 255 {
		t.Errorf("insufficient text contrast: %.2f, foreground=%v background=%v", contrast, foreground, background)
	}
}

func TestDefaultMetricLegibility(t *testing.T) {
	for name, component := range injectedComponents(injectedMetrics{}) {
		t.Run(name, func(t *testing.T) {
			if err := component.Start(context.Background(), nil); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := component.Stop(); err != nil {
					t.Error(err)
				}
			})
			tree, err := component.Render(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			for _, node := range tree.Root.Children {
				if node.Type != module.NodeText {
					continue
				}
				if node.Style.FontSize < 14 || node.Style.Color == nil {
					t.Fatalf("unreadable metric text: %+v", node.Style)
				}
				assertTextContrast(t, *node.Style.Color, shared.MustColorFromHex("#262736ff"))
			}
		})
	}
}

func TestDefaultWorkspaceContrast(t *testing.T) {
	style := workspace.DefaultConfig().Style
	for _, pair := range [][2]string{
		{style.FocusedFg, style.FocusedBg},
		{style.ActiveFg, style.ActiveBg},
		{style.InactiveFg, style.InactiveBg},
		{style.UrgentFg, style.UrgentBg},
	} {
		assertTextContrast(t, shared.MustColorFromHex(pair[0]), shared.MustColorFromHex(pair[1]))
	}
}
