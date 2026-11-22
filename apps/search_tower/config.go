// Package searchtower provides the search tower application logic.
package searchtower

// TabType represents the type of a search tab.
type TabType string

const (
	// TabTypeDesktop is a tab for launching desktop applications.
	TabTypeDesktop TabType = "desktop"
	// TabTypePath is a tab for running commands from PATH.
	TabTypePath TabType = "path"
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
		Tabs: []Tab{
			{ID: "desktop", Name: "Apps", Type: TabTypeDesktop},
			{ID: "path", Name: "Run", Type: TabTypePath},
		},
		DefaultTab: "desktop",
	}
}
