package components

import (
	"context"
	"testing"
)

type fakeSearchController struct {
	activeTab string
	items     []SearchTowerItem
	selected  SearchTowerItem
}

func (f *fakeSearchController) ActiveTabID() string {
	return f.activeTab
}

func (f *fakeSearchController) SwitchNextTab() string {
	f.activeTab = "next"
	return f.activeTab
}

func (f *fakeSearchController) SwitchPreviousTab() string {
	f.activeTab = "prev"
	return f.activeTab
}

func (f *fakeSearchController) UIItems(query string) []SearchTowerItem {
	if query == "f" {
		return []SearchTowerItem{{ID: "firefox", Label: "Firefox", Exec: "firefox"}}
	}
	return append([]SearchTowerItem(nil), f.items...)
}

func (f *fakeSearchController) UISelect(item SearchTowerItem) {
	f.selected = item
}

func TestSearchTowerComponent_TabSwitchAndQuery(t *testing.T) {
	controller := &fakeSearchController{
		activeTab: "drun",
		items: []SearchTowerItem{
			{ID: "code", Label: "Code", Exec: "code"},
			{ID: "firefox", Label: "Firefox", Exec: "firefox"},
		},
	}
	c := NewSearchTowerComponent(map[string]any{"controller": controller, "maxVisible": 4})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	if !c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymTab}) {
		t.Fatal("expected tab key handled")
	}
	if controller.activeTab != "next" {
		t.Fatalf("active tab = %q, want next", controller.activeTab)
	}

	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'f'})
	if len(c.items) != 1 || c.items[0].ID != "firefox" {
		t.Fatalf("filtered items = %+v, want firefox", c.items)
	}
}

func TestSearchTowerComponent_EnterSelectsHighlighted(t *testing.T) {
	controller := &fakeSearchController{
		activeTab: "drun",
		items: []SearchTowerItem{
			{ID: "code", Label: "Code", Exec: "code"},
			{ID: "firefox", Label: "Firefox", Exec: "firefox"},
		},
	}
	c := NewSearchTowerComponent(map[string]any{"controller": controller})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymArrowDown})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEnter})

	if controller.selected.ID != "firefox" {
		t.Fatalf("selected id = %q, want firefox", controller.selected.ID)
	}
}
