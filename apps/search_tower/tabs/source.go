package tabs

import "search_tower/fuzzy"

// TabItem represents a single item in a tab source.
type TabItem struct {
	ID          string
	Label       string
	Description string
	Icon        string
	MatchStr    string
	Exec        string
	Matches     []fuzzy.MatchSpan `json:"-"` // Query-specific highlights never belong in the entry cache.
}
