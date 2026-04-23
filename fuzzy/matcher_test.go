package fuzzy

import "testing"

func TestMatcher_EmptyQueryReturnsAllWithZeroScore(t *testing.T) {
	m := New(0)
	items := []string{"firefox", "code", "alacritty"}

	results := m.Search("", items)
	if len(results) != len(items) {
		t.Fatalf("result len = %d, want %d", len(results), len(items))
	}
	for i, result := range results {
		if result.Index != i {
			t.Fatalf("result[%d].Index = %d, want %d", i, result.Index, i)
		}
		if result.Score != 0 {
			t.Fatalf("result[%d].Score = %f, want 0", i, result.Score)
		}
	}
}

func TestMatcher_CaseInsensitive(t *testing.T) {
	m := New(0)
	scoreUpper, _ := m.Score("FF", "Firefox")
	scoreLower, _ := m.Score("ff", "firefox")

	if scoreUpper == 0 || scoreLower == 0 {
		t.Fatalf("expected non-zero scores, got upper=%f lower=%f", scoreUpper, scoreLower)
	}
	if scoreUpper != scoreLower {
		t.Fatalf("expected equal case-insensitive score, got upper=%f lower=%f", scoreUpper, scoreLower)
	}
}

func TestMatcher_ConsecutiveCharsScoreHigherThanSparse(t *testing.T) {
	m := New(0)
	consecutive, _ := m.Score("abc", "abcxyz")
	sparse, _ := m.Score("abc", "a_x_b_y_c")

	if consecutive <= sparse {
		t.Fatalf("expected consecutive score > sparse, got consecutive=%f sparse=%f", consecutive, sparse)
	}
}

func TestMatcher_StableSortByIndexOnScoreTie(t *testing.T) {
	m := New(0)
	items := []string{"ab", "ab", "ab"}

	results := m.Search("ab", items)
	if len(results) != 3 {
		t.Fatalf("result len = %d, want 3", len(results))
	}
	for i := range results {
		if results[i].Index != i {
			t.Fatalf("result[%d].Index = %d, want %d", i, results[i].Index, i)
		}
	}
}

func TestMatcher_ThresholdFiltersResults(t *testing.T) {
	m := New(0.5)
	items := []string{"firefox", "fz", "terminal"}

	results := m.Search("fz", items)
	if len(results) != 1 {
		t.Fatalf("result len = %d, want 1", len(results))
	}
	if results[0].Index != 1 {
		t.Fatalf("result index = %d, want 1", results[0].Index)
	}
}

func TestMatcher_ReturnsExpectedMatchSpans(t *testing.T) {
	m := New(0)
	_, spans := m.Score("term", "my terminal")

	if len(spans) != 1 {
		t.Fatalf("span len = %d, want 1", len(spans))
	}
	if spans[0].Start != 3 || spans[0].End != 7 {
		t.Fatalf("span = [%d,%d), want [3,7)", spans[0].Start, spans[0].End)
	}
}
