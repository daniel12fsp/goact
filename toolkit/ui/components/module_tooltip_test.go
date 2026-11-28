package components

import (
	"context"
	"testing"
)

func TestModuleFallbackTooltipAndCenteredText(t *testing.T) {
	for _, existing := range []string{"", "Existing details"} {
		original := &RenderTree{Root: &RenderNode{Type: RenderNodeContainer, Tooltip: existing, Children: []*RenderNode{nil, {Type: RenderNodeText, Text: "42%"}}}}
		m := newModuleBase("volume", "", map[string]any{"fallbackTooltip": "Volume", "centerTextInk": true}, map[string]*RenderTree{"volume": original}, nil, nil)
		tree, err := m.Render(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		want := existing
		if want == "" {
			want = "Volume"
		}
		if tree.Root.Tooltip != want || tree.Root.Children[1].Style.Align != "center" {
			t.Fatalf("unexpected tree: %+v", tree.Root)
		}
		if original.Root.Tooltip != existing || original.Root.Children[1].Style.Align != "" {
			t.Fatal("must not mutate source tree")
		}
	}
}
