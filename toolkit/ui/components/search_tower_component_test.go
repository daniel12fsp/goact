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
		activeTab: "desktop",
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
		activeTab: "desktop",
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

type flowController struct {
	activeTab string
	selected  SearchTowerItem
}

func (f *flowController) ActiveTabID() string { return f.activeTab }
func (f *flowController) SwitchNextTab() string {
	f.activeTab = "path"
	return f.activeTab
}
func (f *flowController) SwitchPreviousTab() string {
	f.activeTab = "desktop"
	return f.activeTab
}
func (f *flowController) UIItems(query string) []SearchTowerItem {
	if f.activeTab == "path" {
		base := []SearchTowerItem{{ID: "htop", Label: "htop", Exec: "htop"}, {ID: "history", Label: "history", Exec: "history"}}
		if query == "ht" {
			return []SearchTowerItem{{ID: "htop", Label: "htop", Exec: "htop"}}
		}
		return base
	}
	return []SearchTowerItem{{ID: "firefox", Label: "Firefox", Exec: "firefox"}}
}
func (f *flowController) UISelect(item SearchTowerItem) { f.selected = item }

func TestSearchTowerComponent_RuntimeIntegrationFlow(t *testing.T) {
	controller := &flowController{activeTab: "desktop"}
	c := NewSearchTowerComponent(map[string]any{"controller": controller, "maxVisible": 3})

	if !c.Handle(context.Background(), Event{Type: EventButtonPress}) {
		t.Fatal("expected click focus handled")
	}
	if !c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymTab}) {
		t.Fatal("expected tab switch handled")
	}
	if controller.activeTab != "path" {
		t.Fatalf("active tab = %q, want path", controller.activeTab)
	}

	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'h'})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 't'})
	if len(c.items) != 1 || c.items[0].ID != "htop" {
		t.Fatalf("filtered items = %+v, want htop", c.items)
	}

	if !c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEnter}) {
		t.Fatal("expected enter handled")
	}
	if controller.selected.ID != "htop" {
		t.Fatalf("selected id = %q, want htop", controller.selected.ID)
	}
}

func TestSearchTowerComponent_TypingWorksWithoutClickFocus(t *testing.T) {
	controller := &fakeSearchController{
		activeTab: "desktop",
		items: []SearchTowerItem{
			{ID: "code", Label: "Code", Exec: "code"},
			{ID: "firefox", Label: "Firefox", Exec: "firefox"},
		},
	}
	c := NewSearchTowerComponent(map[string]any{"controller": controller})

	if !c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'f'}) {
		t.Fatal("expected first keypress handled without prior click")
	}
	if c.query != "f" {
		t.Fatalf("query = %q, want f", c.query)
	}
	if len(c.items) != 1 || c.items[0].ID != "firefox" {
		t.Fatalf("filtered items = %+v, want firefox", c.items)
	}
}
