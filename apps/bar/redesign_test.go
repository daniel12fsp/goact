package bar

import (
	"testing"

	"toolkit/runtime"
)

func TestReferencePanelLayout(t *testing.T) {
	for _, monitor := range []MonitorInfo{
		{ID: "DP-1", Width: 2560, Primary: true},
		{ID: "HDMI-1", Width: 1920, X: 2560},
	} {
		t.Run(monitor.ID, func(t *testing.T) {
			root, _ := render(&monitor)
			spec := runtime.ToElementSpec(root)
			if spec.Props["height"] != 32 || spec.Props["width"] != monitor.Width {
				t.Fatalf("unexpected panel dimensions: %v", spec.Props)
			}
			assertTransparentWindow(t, spec.Props["style"].(map[string]any))
			panel := spec.Children[0]
			style := panel.Props["style"].(map[string]any)
			if style["background"] != "#00000000" || style["borderWidth"] != nil {
				t.Fatalf("unexpected panel surface: %v", style)
			}
			if panel.Props["justify"] != "space-between" || panel.Props["align"] != "center" {
				t.Fatalf("unexpected panel alignment: %v", panel.Props)
			}
			status := panel.Children[1]
			if status.Props["gap"] != 8 {
				t.Fatalf("unexpected status spacing: %v", status.Props)
			}
			for _, chip := range status.Children {
				assertReferenceChip(t, chip.Props["style"].(map[string]any))
			}
		})
	}
}

func assertTransparentWindow(t *testing.T, style map[string]any) {
	t.Helper()
	if style["background"] != "#00000000" {
		t.Fatalf("window must remain transparent: %v", style)
	}
}

func assertReferenceChip(t *testing.T, style map[string]any) {
	t.Helper()
	if style["background"] != "#262736ff" || style["borderRadius"] != 7 || style["borderWidth"] != 1 ||
		style["padding"] != [4]int{2, 8, 2, 8} {
		t.Errorf("unexpected status surface: %v", style)
	}
}
