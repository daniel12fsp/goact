package searchtower

import (
	"testing"

	"my_bar_root/apps/search_tower/tabs"
)

type fakeSource struct {
	items    []tabs.TabItem
	selected tabs.TabItem
}

func (s *fakeSource) GetItems() []tabs.TabItem {
	return append([]tabs.TabItem(nil), s.items...)
}

func (s *fakeSource) Filter(query string) []tabs.TabItem {
	_ = query
	return append([]tabs.TabItem(nil), s.items...)
}

func (s *fakeSource) OnSelect(item tabs.TabItem) {
	s.selected = item
}

func TestSearchTower_TabSwitching(t *testing.T) {
	st, err := New(SearchTowerConfig{
		Tabs: []SearchTowerTab{
			{ID: "drun", Name: "Apps", Type: TabTypeDrun},
			{ID: "run", Name: "Run", Type: TabTypeRun},
		},
		DefaultTab: "drun",
	}, nil, map[string]tabs.TabSource{})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	if got := st.ActiveTabID(); got != "drun" {
		t.Fatalf("active tab = %q, want drun", got)
	}
	if got := st.SwitchNextTab(); got != "run" {
		t.Fatalf("next tab = %q, want run", got)
	}
	if got := st.SwitchPreviousTab(); got != "drun" {
		t.Fatalf("previous tab = %q, want drun", got)
	}
}

func TestSearchTower_SelectUpdatesHistory(t *testing.T) {
	source := &fakeSource{items: []tabs.TabItem{{ID: "firefox", Exec: "firefox", Label: "Firefox"}}}
	st, err := New(DefaultConfig(), nil, map[string]tabs.TabSource{"drun": source})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	item := source.items[0]
	st.Select(item)

	if source.selected.ID != "firefox" {
		t.Fatalf("selected id = %q, want firefox", source.selected.ID)
	}
	history := st.History()
	if len(history) != 1 || history[0].Exec != "firefox" || history[0].Count != 1 {
		t.Fatalf("history = %+v, want firefox count 1", history)
	}
}

func TestSearchTower_ItemsHistoryBoost(t *testing.T) {
	source := &fakeSource{items: []tabs.TabItem{
		{ID: "code", Exec: "code", Label: "Code"},
		{ID: "firefox", Exec: "firefox", Label: "Firefox"},
	}}
	st, err := New(DefaultConfig(), []HistoryEntry{{Exec: "firefox", Count: 5}}, map[string]tabs.TabSource{"drun": source})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	items := st.Items("")
	if len(items) != 2 {
		t.Fatalf("items len = %d, want 2", len(items))
	}
	if items[0].Exec != "firefox" {
		t.Fatalf("first item exec = %q, want firefox", items[0].Exec)
	}
}
