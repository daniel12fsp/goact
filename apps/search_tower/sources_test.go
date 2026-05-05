package searchtower

import (
	"testing"

	"ui_toolkit_root/apps/search_tower/tabs"
)

func TestBuildSources_CreatesConfiguredTabs(t *testing.T) {
	config := Config{
		Tabs: []Tab{
			{ID: "drun", Type: TabTypeDrun},
			{ID: "window", Type: TabTypeWindow},
			{ID: "run", Type: TabTypeRun},
		},
		DefaultTab: "drun",
	}

	sources := BuildSources(config, nil)
	if len(sources) != 3 {
		t.Fatalf("source len = %d, want 3", len(sources))
	}
	if sources["drun"] == nil {
		t.Fatal("expected drun source")
	}
	if sources["window"] == nil {
		t.Fatal("expected window source")
	}
	if sources["run"] == nil {
		t.Fatal("expected run source")
	}
}

type stubTabSource struct{}

func (stubTabSource) GetItems() []tabs.TabItem     { return nil }
func (stubTabSource) Filter(string) []tabs.TabItem { return nil }
func (stubTabSource) OnSelect(tabs.TabItem)        {}

func TestBuildSourcesWithFactory_UsesCustomFactory(t *testing.T) {
	config := Config{
		Tabs: []Tab{{ID: "x", Type: TabTypeRun}},
	}

	called := false
	sources := BuildSourcesWithFactory(config, nil, TabSourceFactoryFunc(func(tab Tab, entries []tabs.DesktopEntry, launcher func(string) error) tabs.TabSource {
		called = true
		if tab.ID != "x" {
			t.Fatalf("unexpected tab id: %s", tab.ID)
		}
		return stubTabSource{}
	}))

	if !called {
		t.Fatal("expected custom factory to be called")
	}
	if sources["x"] == nil {
		t.Fatal("expected source from custom factory")
	}
}
