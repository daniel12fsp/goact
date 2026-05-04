// Package tabs provides tab sources for the search tower.
package tabs

// RunTabSource is a tab source for the "run" tab type.
type RunTabSource struct{}

// NewRunTabSource creates a new run tab source.
func NewRunTabSource() *RunTabSource {
	return &RunTabSource{}
}

// GetItems returns run tab items.
func (s *RunTabSource) GetItems() []TabItem {
	return nil
}

// Filter filters run tab items by query.
func (s *RunTabSource) Filter(query string) []TabItem {
	_ = query
	return nil
}

// OnSelect handles selection of a run tab item.
func (s *RunTabSource) OnSelect(item TabItem) {
	_ = item
}
