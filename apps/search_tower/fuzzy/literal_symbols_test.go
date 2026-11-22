package fuzzy

import "testing"

func TestLiteralSymbolsRequiredByLauncherQueries(t *testing.T) {
	m := NewWithLiteralSymbols(0)
	for _, query := range []string{"%", "s%", "ss%"} {
		results := m.Search(query, []string{"Screensaver settings", "ssssssssssss", "ss%"})
		if len(results) != 1 || results[0].Index != 2 {
			t.Fatalf("query %q = %+v, want only ss%%", query, results)
		}
	}
}

func TestLiteralSymbolsKeepDistinctPunctuation(t *testing.T) {
	m := NewWithLiteralSymbols(0)
	results := m.Search("++", []string{"C++", "C--", "cpp"})
	if len(results) != 1 || results[0].Index != 0 {
		t.Fatalf("symbol matches = %+v", results)
	}
	score, spans := m.Score("CAFÉ%", "Café%")
	if score <= 0 || len(spans) != 1 || spans[0] != (MatchSpan{Start: 0, End: 5}) {
		t.Fatalf("literal symbol query lost diacritic/case matching: %f %+v", score, spans)
	}
	if got := m.Search("", []string{"one", "two"}); len(got) != 2 {
		t.Fatalf("empty query = %+v", got)
	}
}
