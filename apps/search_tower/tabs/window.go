package tabs

// WindowTabSource is a tab source for the "window" tab type.
type WindowTabSource struct{}

// NewWindowTabSource creates a new window tab source.
func NewWindowTabSource() *WindowTabSource {
	return &WindowTabSource{}
}

// GetItems returns window tab items.
func (s *WindowTabSource) GetItems() []TabItem {
	return nil
}

// Filter filters window tab items by query.
func (s *WindowTabSource) Filter(query string) []TabItem {
	_ = query
	return nil
}

// OnSelect handles selection of a window tab item.
func (s *WindowTabSource) OnSelect(item TabItem) {
	_ = item
}
