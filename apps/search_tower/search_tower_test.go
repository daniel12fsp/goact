package searchtower

import (
	"testing"

	"search_tower/tabs"
)

const searchTowerFirefoxExec = "firefox"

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
	st, err := New(Config{
		Tabs: []Tab{
			{ID: "desktop", Name: "Apps", Type: TabTypeDesktop},
			{ID: "path", Name: "Path", Type: TabTypePath},
		},
		DefaultTab: "desktop",
	}, nil, map[string]tabs.TabSource{})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	if got := st.ActiveTabID(); got != "desktop" {
		t.Fatalf("active tab = %q, want desktop", got)
	}
	if got := st.SwitchNextTab(); got != "path" {
		t.Fatalf("next tab = %q, want path", got)
	}
	if got := st.SwitchPreviousTab(); got != "desktop" {
		t.Fatalf("previous tab = %q, want desktop", got)
	}
}

func TestSearchTower_SelectUpdatesHistory(t *testing.T) {
	source := &fakeSource{items: []tabs.TabItem{{ID: searchTowerFirefoxExec, Exec: searchTowerFirefoxExec, Label: "Firefox"}}}
	st, err := New(DefaultConfig(), nil, map[string]tabs.TabSource{"desktop": source})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	item := source.items[0]
	st.Select(item)

	if source.selected.ID != searchTowerFirefoxExec {
		t.Fatalf("selected id = %q, want firefox", source.selected.ID)
	}
	history := st.History()
	if len(history) != 1 || history[0].Exec != searchTowerFirefoxExec || history[0].Count != 1 {
		t.Fatalf("history = %+v, want firefox count 1", history)
	}
}

func TestSearchTower_ItemsHistoryBoost(t *testing.T) {
	source := &fakeSource{items: []tabs.TabItem{
		{ID: "code", Exec: "code", Label: "Code"},
		{ID: searchTowerFirefoxExec, Exec: searchTowerFirefoxExec, Label: "Firefox"},
	}}
	st, err := New(DefaultConfig(), []HistoryEntry{{Exec: searchTowerFirefoxExec, Count: 5}}, map[string]tabs.TabSource{"desktop": source})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	items := st.Items("")
	if len(items) != 2 {
		t.Fatalf("items len = %d, want 2", len(items))
	}
	if items[0].Exec != searchTowerFirefoxExec {
		t.Fatalf("first item exec = %q, want firefox", items[0].Exec)
	}
}

func TestSearchTower_NewEmptyTabsReturnsError(t *testing.T) {
	_, err := New(Config{Tabs: nil}, nil, nil)
	if err == nil {
		t.Fatal("expected error for empty tabs")
	}
	_, err = New(Config{Tabs: []Tab{}}, nil, nil)
	if err == nil {
		t.Fatal("expected error for empty tabs")
	}
}

func TestSearchTower_NewDefaultTabNotInListReturnsError(t *testing.T) {
	_, err := New(Config{
		Tabs:       []Tab{{ID: "a", Type: TabTypeDesktop}},
		DefaultTab: "nonexistent",
	}, nil, nil)
	if err == nil {
		t.Fatal("expected error for default tab not in list")
	}
}

func TestSearchTower_NewEmptyDefaultTabUsesFirstTab(t *testing.T) {
	st, err := New(Config{
		Tabs:       []Tab{{ID: "first", Type: TabTypeDesktop}, {ID: "second", Type: TabTypePath}},
		DefaultTab: "",
	}, nil, nil)
	if err != nil {
		t.Fatalf("New error: %v", err)
	}
	if st.ActiveTabID() != "first" {
		t.Fatalf("ActiveTabID = %q, want first", st.ActiveTabID())
	}
}

func TestSearchTower_SwitchNextTabWithZeroTabs(t *testing.T) {
	st, err := New(DefaultConfig(), nil, nil)
	if err != nil {
		t.Fatalf("New error: %v", err)
	}
	// Override internal state: set empty config tabs to test edge case path
	st.config.Tabs = nil
	got := st.SwitchNextTab()
	if got != "" {
		t.Fatalf("SwitchNextTab on empty tabs = %q, want \"\"", got)
	}
	got = st.SwitchPreviousTab()
	if got != "" {
		t.Fatalf("SwitchPreviousTab on empty tabs = %q, want \"\"", got)
	}
}

func TestSearchTower_ItemsWithNilSource(t *testing.T) {
	st, err := New(DefaultConfig(), nil, map[string]tabs.TabSource{})
	if err != nil {
		t.Fatalf("New error: %v", err)
	}
	items := st.Items("anything")
	if items != nil {
		t.Fatalf("Items with nil source = %v, want nil", items)
	}
}

func TestSearchTower_SelectWithNilSource(t *testing.T) {
	st, err := New(DefaultConfig(), nil, map[string]tabs.TabSource{})
	if err != nil {
		t.Fatalf("New error: %v", err)
	}
	// Select with nil source must not panic
	st.Select(tabs.TabItem{ID: "test", Exec: "test"})
}

func TestSearchTower_SelectWithEmptyExecUsesID(t *testing.T) {
	source := &fakeSource{items: []tabs.TabItem{{ID: "app-id", Label: "App", Exec: ""}}}
	st, err := New(DefaultConfig(), nil, map[string]tabs.TabSource{"desktop": source})
	if err != nil {
		t.Fatalf("New error: %v", err)
	}

	st.Select(source.items[0])
	history := st.History()
	if len(history) != 1 || history[0].Exec != "app-id" || history[0].Count != 1 {
		t.Fatalf("history = %+v, want app-id count 1", history)
	}
}

func TestSearchTower_ApplyHistoryBoostSingleItem(t *testing.T) {
	source := &fakeSource{items: []tabs.TabItem{{ID: "code", Exec: "code", Label: "Code"}}}
	st, err := New(DefaultConfig(), []HistoryEntry{{Exec: "code", Count: 100}}, map[string]tabs.TabSource{"desktop": source})
	if err != nil {
		t.Fatalf("New error: %v", err)
	}
	// Single item should remain unchanged
	items := st.Items("")
	if len(items) != 1 || items[0].Exec != "code" {
		t.Fatalf("items = %+v, want [code]", items)
	}
}

func TestSearchTower_ApplyHistoryBoostEmptyExecUsesID(t *testing.T) {
	source := &fakeSource{items: []tabs.TabItem{
		{ID: "b", Label: "B", Exec: ""},
		{ID: "a", Label: "A", Exec: ""},
	}}
	// "a" has higher count than "b", so "a" should come first
	st, err := New(DefaultConfig(), []HistoryEntry{
		{Exec: "a", Count: 10},
		{Exec: "b", Count: 1},
	}, map[string]tabs.TabSource{"desktop": source})
	if err != nil {
		t.Fatalf("New error: %v", err)
	}

	items := st.Items("")
	if len(items) != 2 {
		t.Fatalf("items len = %d, want 2", len(items))
	}
	if items[0].ID != "a" {
		t.Fatalf("first item ID = %q, want a", items[0].ID)
	}
}

func TestSearchTower_UIAdapterMethods(t *testing.T) {
	source := &fakeSource{items: []tabs.TabItem{{ID: "code", Exec: "code", Label: "Code"}}}
	st, err := New(DefaultConfig(), nil, map[string]tabs.TabSource{"desktop": source})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	items := st.UIItems("")
	if len(items) != 1 || items[0].ID != "code" {
		t.Fatalf("ui items = %+v, want code", items)
	}

	st.UISelect(items[0])
	if source.selected.ID != "code" {
		t.Fatalf("selected id = %q, want code", source.selected.ID)
	}
}
