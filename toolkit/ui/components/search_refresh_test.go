package components

import (
	"context"
	"testing"
)

type refreshingController struct {
	items    []SearchTowerItem
	version  uint64
	selected SearchTowerItem
}

func (c *refreshingController) ActiveTabID() string              { return "desktop" }
func (c *refreshingController) SwitchNextTab() string            { return "desktop" }
func (c *refreshingController) SwitchPreviousTab() string        { return "desktop" }
func (c *refreshingController) UIItems(string) []SearchTowerItem { return c.items }
func (c *refreshingController) UISelect(item SearchTowerItem)    { c.selected = item }
func (c *refreshingController) ItemsVersion() uint64             { return c.version }

func TestSearchRefreshPreservesSelectionAndQuery(t *testing.T) {
	controller := &refreshingController{items: []SearchTowerItem{{ID: "a", Exec: "a"}, {ID: "b", Exec: "b"}}}
	c := NewSearchTowerComponent(map[string]any{"controller": controller, "name": "query", "overflow": "auto", "maxVisible": 1})
	if err := c.SetState(context.Background(), ComponentStatePatch{Value: "query", Extra: map[string]any{"highlighted": 1}}); err != nil {
		t.Fatal(err)
	}
	controller.items = []SearchTowerItem{{ID: "b", Exec: "b"}, {ID: "a", Exec: "a"}}
	controller.version++
	if _, err := c.Render(context.Background()); err != nil {
		t.Fatal(err)
	}
	if c.highlighted != 0 || c.query != "query" || c.items[c.highlighted].ID != "b" {
		t.Fatalf("selection/query lost: %+v", c.GetState())
	}
}

func TestSearchRefreshDoesNotPublishFocusOrQuery(t *testing.T) {
	var patches []ComponentStatePatch
	SetStateChangeDispatcher(func(_ string, patch ComponentStatePatch) bool { patches = append(patches, patch); return true })
	defer SetStateChangeDispatcher(nil)
	controller := &refreshingController{items: []SearchTowerItem{{ID: "old", Exec: "old"}}}
	c := NewSearchTowerComponent(map[string]any{"controller": controller, "name": "query"})
	controller.items = []SearchTowerItem{{ID: "new", Exec: "new"}}
	controller.version++
	if _, err := c.Render(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(patches) != 1 {
		t.Fatalf("refresh patches=%d", len(patches))
	}
	patch := patches[0]
	if patch.Focused != nil || patch.Value != nil {
		t.Fatal("discovery refresh must not overwrite store focus or query")
	}
	if patch.Extra["itemCount"] != 1 || patch.Extra["highlighted"] != 0 {
		t.Fatalf("derived state not published: %+v", patch.Extra)
	}
}

func TestSearchRefreshBeforeEnterRejectsRemovedItem(t *testing.T) {
	controller := &refreshingController{items: []SearchTowerItem{{ID: "old", Exec: "old"}}}
	c := NewSearchTowerComponent(map[string]any{"controller": controller})
	// Refresh immediately before Enter must not launch a removed stale item.
	controller.items = nil
	controller.version++
	if !c.HandleFocusedKey(KeySymEnter) {
		t.Fatal("Enter not handled")
	}
	if controller.selected.ID != "" || c.highlighted != 0 {
		t.Fatal("removed item launched or invalid highlight")
	}
	controller.items = []SearchTowerItem{{ID: "new", Exec: "new"}}
	controller.version++
	if !c.HandleFocusedKey(KeySymEnter) || controller.selected.ID != "new" {
		t.Fatal("new item not selected")
	}
}
