// Package searchtower provides the search tower application logic.
package searchtower

// TabType represents the type of a search tab.
type TabType string

const (
	// TabTypeDrun is a tab for launching desktop applications.
	TabTypeDrun TabType = "drun"
	// TabTypeWindow is a tab for switching windows.
	TabTypeWindow TabType = "window"
	// TabTypeRun is a tab for running commands.
	TabTypeRun TabType = "run"
)

// Tab defines a single tab in the search tower.
type Tab struct {
	ID   string
	Name string
	Type TabType
}

// Config holds the configuration for the search tower.
type Config struct {
	Tabs       []Tab
	DefaultTab string
}

// DefaultConfig returns a default search tower configuration.
func DefaultConfig() Config {
	return Config{
		Tabs: []Tab{{
			ID:   "drun",
			Name: "Applications",
			Type: TabTypeDrun,
		}},
		DefaultTab: "drun",
	}
}
