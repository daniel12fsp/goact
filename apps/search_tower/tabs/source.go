package tabs

type TabSource interface {
	GetItems() []TabItem
	Filter(query string) []TabItem
	OnSelect(item TabItem)
}

type TabItem struct {
	ID       string
	Label    string
	Icon     string
	MatchStr string
	Exec     string
}
