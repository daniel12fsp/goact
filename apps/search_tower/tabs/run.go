package tabs

type RunTabSource struct{}

func NewRunTabSource() *RunTabSource {
	return &RunTabSource{}
}

func (s *RunTabSource) GetItems() []TabItem {
	return nil
}

func (s *RunTabSource) Filter(query string) []TabItem {
	_ = query
	return nil
}

func (s *RunTabSource) OnSelect(item TabItem) {
	_ = item
}
