package components

import (
	"context"
	"testing"
)

func TestSearchTowerVerticalLayoutAndStyle(t *testing.T) {
	for _, styled := range []bool{false, true} {
		props := map[string]any{"controller": &fakeSearchController{items: []SearchTowerItem{{Label: "Firefox"}}}}
		if styled {
			props["gap"] = 6
			props["style"] = map[string]any{"width": 608, "padding": 12, "color": "#cdd6f4", "background": "#1e1e2e"}
		}
		c := NewSearchTowerComponent(props)
		tree, err := c.Render(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		root := tree.Root
		if root.Style.Direction != "column" || len(root.Children) != 3 {
			t.Fatalf("expected vertical header, results and footer: %+v", root)
		}
		if styled {
			if root.Style.Width != 608 || root.Style.Gap != 8 || root.Style.Padding != [4]int{8, 8, 5, 8} {
				t.Fatalf("layout styles lost: %+v", root.Style)
			}
			assertColorPtr(t, "foreground", root.Style.Color, 0xcd, 0xd6, 0xf4, 0xff)
			assertColorPtr(t, "background", root.Style.Background, 0x1f, 0x23, 0x2b, 0xff)
		}
	}
}
