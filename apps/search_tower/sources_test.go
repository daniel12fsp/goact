package searchtower

import (
	"testing"

	"search_tower/tabs"
)

func TestBuildSources_CreatesConfiguredTabs(t *testing.T) {
	config := Config{
		Tabs: []Tab{
			{ID: "desktop", Type: TabTypeDesktop},
			{ID: "path", Type: TabTypePath},
		},
		DefaultTab: "desktop",
	}

	sources := BuildSources(config, nil)
	if len(sources) != 2 {
		t.Fatalf("source len = %d, want 2", len(sources))
	}
	if sources["desktop"] == nil {
		t.Fatal("expected desktop source")
	}
	if sources["path"] == nil {
		t.Fatal("expected run source")
	}
}

type stubTabSource struct{}

func (stubTabSource) GetItems() []tabs.TabItem     { return nil }
func (stubTabSource) Filter(string) []tabs.TabItem { return nil }
func (stubTabSource) OnSelect(tabs.TabItem)        {}

func TestTabSourceFactoryFunc_NilReceiver(t *testing.T) {
	var f TabSourceFactoryFunc = nil
	got := f.Create(Tab{ID: "x", Type: TabTypeDesktop}, nil, nil)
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
			{ID: "desktop", Type: TabTypeDesktop},
		},
		DefaultTab: "desktop",
	}

	sources := BuildSourcesWithFactory(config, nil, nil)
	if len(sources) != 1 {
		t.Fatalf("source len = %d, want 1", len(sources))
	}
	if sources["desktop"] == nil {
		t.Fatal("expected desktop source from default factory")
	}
}

func TestBuildSourcesWithFactory_UsesCustomFactory(t *testing.T) {
	config := Config{
		Tabs: []Tab{{ID: "x", Type: TabTypePath}},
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
