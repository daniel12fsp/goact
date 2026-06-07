package app

import (
	"testing"

	"toolkit/core"
)

// TestClickPanelSetsFocus verifies click-to-focus for the diff panes.
func TestClickPanelSetsFocus(t *testing.T) {
	m, pipeline := setupMeldPipeline(t)

	fm := pipeline.FocusManager()
	if fm.Focused() != m.leftPane {
		t.Fatalf("auto-focus = %v, want left pane", fm.Focused())
	}

	// Click on the right pane area, not on any gutter arrow.
	pipeline.Process([]core.Event{{
		Type: core.EventClick,
		Data: core.PointerEventData{
			X:      900,
			Y:      100,
			Button: 1,
			Source: "test",
		},
	}}, m)

	if fm.Focused() != m.rightPane {
		t.Fatalf("click did not focus right pane: got %v", fm.Focused())
	}
	t.Log("DIAG right pane focused after panel click")

	pipeline.Process([]core.Event{{
		Type: core.EventClick,
		Data: core.PointerEventData{X: 200, Y: 100, Button: 1, Source: "test"},
	}}, m)
	if fm.Focused() != m.leftPane {
		t.Fatalf("click did not focus left pane: got %v", fm.Focused())
	}
}

func TestTabMovesFocusBetweenPanels(t *testing.T) {
	m, pipeline := setupMeldPipeline(t)

	fm := pipeline.FocusManager()
	if fm.Focused() != m.leftPane {
		t.Fatalf("auto-focus = %v, want left pane", fm.Focused())
	}

	selBefore := m.SelectedLine().Get()
	if !pipeline.Process([]core.Event{{Type: core.EventKeyDown, Data: core.KeyEventData{Key: "Tab"}}}, m) {
		t.Fatal("Tab should be handled by pane focus navigation")
	}
	if fm.Focused() != m.rightPane {
		t.Fatalf("Tab focus = %v, want right pane", fm.Focused())
	}
	if !fm.FocusVisible() {
		t.Fatal("Tab focus should be focus-visible")
	}
	if m.SelectedLine().Get() != selBefore {
		t.Fatalf("Tab should not move chunk selection: before=%d after=%d", selBefore, m.SelectedLine().Get())
	}

	pipeline.Process([]core.Event{{Type: core.EventKeyDown, Data: core.KeyEventData{Key: "Tab"}}}, m)
	if fm.Focused() != m.leftPane {
		t.Fatalf("second Tab focus = %v, want left pane", fm.Focused())
	}
}
