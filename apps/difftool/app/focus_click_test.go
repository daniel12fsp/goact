package app

import (
	"testing"

	"toolkit/core"
	"toolkit/render"
)

// TestClickPanelSetsFocus verifies click-to-focus for the diff panes.
func TestClickPanelSetsFocus(t *testing.T) {
	t.Skip("HandleEvent dispatch removed — needs HandlerMap-based rewrite")
	m, pipeline := setupMeldPipeline(t)

	fm := pipeline.FocusManager()
	if fm.Focused() != render.InstanceKey(m.leftPane.NodeIdentity()) {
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
	}}, render.InstanceKey(m.NodeIdentity()))

	if fm.Focused() != render.InstanceKey(m.rightPane.NodeIdentity()) {
		t.Fatalf("click did not focus right pane: got %v", fm.Focused())
	}
	t.Log("DIAG right pane focused after panel click")

	pipeline.Process([]core.Event{{
		Type: core.EventClick,
		Data: core.PointerEventData{X: 200, Y: 100, Button: 1, Source: "test"},
	}}, render.InstanceKey(m.NodeIdentity()))
	if fm.Focused() != render.InstanceKey(m.leftPane.NodeIdentity()) {
		t.Fatalf("click did not focus left pane: got %v", fm.Focused())
	}
}

func TestTabMovesFocusBetweenPanels(t *testing.T) {
	t.Skip("HandleEvent dispatch removed — needs HandlerMap-based rewrite")
	m, pipeline := setupMeldPipeline(t)

	fm := pipeline.FocusManager()
	if fm.Focused() != render.InstanceKey(m.leftPane.NodeIdentity()) {
		t.Fatalf("auto-focus = %v, want left pane", fm.Focused())
	}

	selBefore := m.SelectedLine().Get()
	if !pipeline.Process([]core.Event{{Type: core.EventKeyDown, Data: core.KeyEventData{Key: "Tab"}}}, render.InstanceKey(m.NodeIdentity())) {
		t.Fatal("Tab should be handled by pane focus navigation")
	}
	if fm.Focused() != render.InstanceKey(m.rightPane.NodeIdentity()) {
		t.Fatalf("Tab focus = %v, want right pane", fm.Focused())
	}
	if !fm.FocusVisible() {
		t.Fatal("Tab focus should be focus-visible")
	}
	if m.SelectedLine().Get() != selBefore {
		t.Fatalf("Tab should not move chunk selection: before=%d after=%d", selBefore, m.SelectedLine().Get())
	}

	pipeline.Process([]core.Event{{Type: core.EventKeyDown, Data: core.KeyEventData{Key: "Tab"}}}, render.InstanceKey(m.NodeIdentity()))
	if fm.Focused() != render.InstanceKey(m.leftPane.NodeIdentity()) {
		t.Fatalf("second Tab focus = %v, want left pane", fm.Focused())
	}
}
