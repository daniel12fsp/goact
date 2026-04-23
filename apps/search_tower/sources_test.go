package searchtower

import "testing"

func TestBuildSources_CreatesConfiguredTabs(t *testing.T) {
	config := SearchTowerConfig{
		Tabs: []SearchTowerTab{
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
