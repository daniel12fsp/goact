package searchtower

type TabType string

const (
	TabTypeDrun   TabType = "drun"
	TabTypeWindow TabType = "window"
	TabTypeRun    TabType = "run"
)

type SearchTowerTab struct {
	ID   string
	Name string
	Type TabType
}

type SearchTowerConfig struct {
	Tabs       []SearchTowerTab
	DefaultTab string
}

func DefaultConfig() SearchTowerConfig {
	return SearchTowerConfig{
		Tabs: []SearchTowerTab{{
			ID:   "drun",
			Name: "Applications",
			Type: TabTypeDrun,
		}},
		DefaultTab: "drun",
	}
}
