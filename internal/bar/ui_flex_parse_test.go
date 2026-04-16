package bar

import (
	"testing"

	"my_bar/internal/ui"
)

func TestParseElementFlex(t *testing.T) {
	moduleWithFlex := ui.Module("cpu", map[string]any{"flex": 2})
	if got := parseElementFlex(moduleWithFlex); got != 2 {
		t.Errorf("parseElementFlex() = %d, want 2", got)
	}

	moduleWithGrow := ui.Module("ram", map[string]any{"flexGrow": 3.0})
	if got := parseElementFlex(moduleWithGrow); got != 3 {
		t.Errorf("parseElementFlex() with flexGrow = %d, want 3", got)
	}

	moduleNoFlex := ui.Module("disk", nil)
	if got := parseElementFlex(moduleNoFlex); got != 0 {
		t.Errorf("parseElementFlex() with no value = %d, want 0", got)
	}
}

func TestParseUIOrderPreservesFlex(t *testing.T) {
	tree := ui.Window(nil,
		ui.Flex(map[string]any{"direction": "row"},
			ui.Module("workspace", map[string]any{"flex": 1}),
			ui.Flex(map[string]any{"direction": "row", "flex": 4},
				ui.Module("cpu", map[string]any{"flex": 2}),
				ui.Module("datetime", nil),
			),
		),
	)

	items := parseUIOrder(tree, nil)
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	if items[0].name != "workspace" || items[0].flex != 1 {
		t.Errorf("first item = (%s, flex=%d), want (workspace, flex=1)", items[0].name, items[0].flex)
	}

	if !items[1].isGroup || items[1].flex != 4 {
		t.Errorf("second item group flex = %d, want 4", items[1].flex)
	}

	if len(items[1].children) != 2 {
		t.Fatalf("expected 2 group children, got %d", len(items[1].children))
	}

	if items[1].children[0].name != "cpu" || items[1].children[0].flex != 2 {
		t.Errorf("group child = (%s, flex=%d), want (cpu, flex=2)", items[1].children[0].name, items[1].children[0].flex)
	}
}
