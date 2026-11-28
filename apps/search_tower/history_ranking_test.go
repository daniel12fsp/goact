package searchtower

import (
	"testing"

	"search_tower/tabs"
)

func TestHistoryRankingPreservesEqualScoreOrder(t *testing.T) {
	history := map[string]int{"favorite": 2}
	items := []tabs.TabItem{
		{ID: "first", Exec: "first"},
		{ID: "second", Exec: "second"},
		{ID: "favorite", Exec: "favorite"},
		{ID: "third", Exec: "third"},
	}
	ranked := applyHistoryBoost(items, history)
	for index, want := range []string{"favorite", "first", "second", "third"} {
		if ranked[index].ID != want {
			t.Fatalf("ranked[%d]=%q, want %q", index, ranked[index].ID, want)
		}
	}
	if items[0].ID != "first" {
		t.Fatal("history ranking mutated the source ordering")
	}
}
