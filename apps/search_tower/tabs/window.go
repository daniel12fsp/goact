package tabs

type WindowTabSource struct{}

func NewWindowTabSource() *WindowTabSource {
	return &WindowTabSource{}
}

func (s *WindowTabSource) GetItems() []TabItem {
	return nil
}

func (s *WindowTabSource) Filter(query string) []TabItem {
	_ = query
	return nil
}

func (s *WindowTabSource) OnSelect(item TabItem) {
	_ = item
}
