package searchtower

import (
	"testing"

	"search_tower/tabs"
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

func TestTabSourceFactoryFunc_NilReceiver(t *testing.T) {
	var f TabSourceFactoryFunc = nil
	got := f.Create(Tab{ID: "x", Type: TabTypeDrun}, nil, nil)
	if got != nil {
		t.Fatalf("Create with nil function = %v, want nil", got)
	}
}

func TestDefaultTabSourceFactory_UnknownTabType(t *testing.T) {
	factory := defaultTabSourceFactory()
	got := factory.Create(Tab{ID: "x", Type: TabType("unknown")}, nil, nil)
	if got != nil {
		t.Fatalf("Create with unknown tab type = %v, want nil", got)
	}
}

func TestBuildSourcesWithFactory_NilFactoryUsesDefault(t *testing.T) {
	config := Config{
		Tabs: []Tab{
			{ID: "drun", Type: TabTypeDrun},
			{ID: "window", Type: TabTypeWindow},
		},
		DefaultTab: "drun",
	}

	sources := BuildSourcesWithFactory(config, nil, nil)
	if len(sources) != 2 {
		t.Fatalf("source len = %d, want 2", len(sources))
	}
	if sources["drun"] == nil {
		t.Fatal("expected drun source from default factory")
	}
	if sources["window"] == nil {
		t.Fatal("expected window source from default factory")
	}
}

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
