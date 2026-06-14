package components

import (
	"testing"

	"toolkit/styles"
	"toolkit/ui"
)

func TestResolveStyleKeepsDefaultsForNilFields(t *testing.T) {
	base := ui.NewStyle(ui.Background(ui.RGB(1, 2, 3)), ui.Foreground(ui.RGB(4, 5, 6)), ui.Radius(8))
	fg := ui.RGB(9, 10, 11)
	got := resolveStyle(base, &Style{Foreground: &fg})

	if got.Background != base.Background {
		t.Fatalf("background = %v, want default %v", got.Background, base.Background)
	}
	if got.Foreground != fg {
		t.Fatalf("foreground = %v, want override %v", got.Foreground, fg)
	}
	if got.Radius != 8 {
		t.Fatalf("radius = %v, want default 8", got.Radius)
	}
}

func TestResolveStyleAllowsExplicitZeroOverride(t *testing.T) {
	base := ui.NewStyle(ui.Background(ui.RGB(1, 2, 3)), ui.Border(ui.RGB(4, 5, 6), 2), ui.Radius(8))
	zeroColor := styles.Color{}
	zeroBorder := styles.Border{}
	zero := 0.0

	got := resolveStyle(base, &Style{Background: &zeroColor, Border: &zeroBorder, Radius: &zero})
	if got.Background != zeroColor {
		t.Fatalf("background = %v, want explicit zero", got.Background)
	}
	if got.Border != zeroBorder {
		t.Fatalf("border = %#v, want explicit zero", got.Border)
	}
	if got.Radius != 0 {
		t.Fatalf("radius = %v, want explicit zero", got.Radius)
	}
}
