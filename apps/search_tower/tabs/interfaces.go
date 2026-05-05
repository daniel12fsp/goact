package tabs

import "ui_toolkit_root/apps/search_tower/fuzzy"

// TabSource provides tab items for filtering and selection.
type TabSource interface {
	GetItems() []TabItem
	Filter(query string) []TabItem
	OnSelect(item TabItem)
}

// matcher abstracts fuzzy matching.
type matcher interface {
	Search(query string, items []string) []fuzzy.Result
}
