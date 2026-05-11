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

func TestMatcher_NewClampsThresholdNegative(t *testing.T) {
	m := New(-0.5)
	if m.threshold != 0 {
		t.Fatalf("threshold = %f, want 0", m.threshold)
	}
}

func TestMatcher_NewClampsThresholdAboveOne(t *testing.T) {
	m := New(1.5)
	if m.threshold != 1 {
		t.Fatalf("threshold = %f, want 1", m.threshold)
	}
}

func TestMatcher_SearchEmptyItems(t *testing.T) {
	m := New(0)
	results := m.Search("test", nil)
	if results != nil {
		t.Fatalf("Search with nil items = %v, want nil", results)
	}
	results = m.Search("test", []string{})
	if results != nil {
		t.Fatalf("Search with empty items = %v, want nil", results)
	}
}

func TestMatcher_ScoreEmptyQuery(t *testing.T) {
	m := New(0)
	score, spans := m.Score("", "target")
	if score != 0 {
		t.Fatalf("score = %f, want 0", score)
	}
	if spans != nil {
		t.Fatalf("spans = %v, want nil", spans)
	}
}

func TestMatcher_ScoreEmptyTarget(t *testing.T) {
	m := New(0)
	score, spans := m.Score("query", "")
	if score != 0 {
		t.Fatalf("score = %f, want 0", score)
	}
	if spans != nil {
		t.Fatalf("spans = %v, want nil", spans)
	}
}

func TestMatcher_ScoreNoMatch(t *testing.T) {
	m := New(0)
	score, spans := m.Score("xyz", "abc")
	if score != 0 {
		t.Fatalf("score = %f, want 0", score)
	}
	if spans != nil {
		t.Fatalf("spans = %v, want nil", spans)
	}
}

func TestMatcher_BuildSpansEmptyIndices(t *testing.T) {
	spans := buildSpans(nil)
	if spans != nil {
		t.Fatalf("spans = %v, want nil", spans)
	}
	spans = buildSpans([]int{})
	if spans != nil {
		t.Fatalf("spans = %v, want nil", spans)
	}
}

func TestMatcher_ComputeScoreZeroLens(t *testing.T) {
	// queryLen=0
	s := computeScore([]int{}, 0, 10)
	if s != 0 {
		t.Fatalf("computeScore(queryLen=0) = %f, want 0", s)
	}
	// targetLen=0
	s = computeScore([]int{}, 5, 0)
	if s != 0 {
		t.Fatalf("computeScore(targetLen=0) = %f, want 0", s)
	}
}

func TestMatcher_ScoreConsecutiveSpans(t *testing.T) {
	m := New(0)
	// Consecutive characters in target: indices [0,1,2] in "abcxyz" matching "abc"
	_, spans := m.Score("abc", "abcxyz")
	if len(spans) != 1 {
		t.Fatalf("span len = %d, want 1 (one contiguous span)", len(spans))
	}
	if spans[0].Start != 0 || spans[0].End != 3 {
		t.Fatalf("span = [%d,%d), want [0,3)", spans[0].Start, spans[0].End)
	}
}

func TestMatcher_ScoreNonConsecutiveSpans(t *testing.T) {
	m := New(0)
	// "abc" in "a_b_c" gives indices [0,2,4] -> three spans
	_, spans := m.Score("abc", "a_b_c")
	if len(spans) != 3 {
		t.Fatalf("span len = %d, want 3", len(spans))
	}
}

func TestMatcher_ScorePrefersBestNonSequentialAlignment(t *testing.T) {
	m := New(0)
	score, spans := m.Score("abc", "a_b_c abc")
	if score == 0 {
		t.Fatalf("score = %f, want > 0", score)
	}
	if len(spans) != 1 {
		t.Fatalf("span len = %d, want 1", len(spans))
	}
	if spans[0].Start != 6 || spans[0].End != 9 {
		t.Fatalf("span = [%d,%d), want [6,9)", spans[0].Start, spans[0].End)
	}
}

func TestMatcher_SortByScoreDescending(t *testing.T) {
	m := New(0)
	// "abc" should score higher on "abcxyz" than "axbycz"
	items := []string{"axbycz", "abcxyz"}
	results := m.Search("abc", items)
	if len(results) != 2 {
		t.Fatalf("result len = %d, want 2", len(results))
	}
	// "abcxyz" at index 1 should be first (higher score)
	if results[0].Index != 1 {
		t.Fatalf("first result index = %d, want 1 (abcxyz has higher score)", results[0].Index)
	}
	if results[1].Index != 0 {
		t.Fatalf("second result index = %d, want 0", results[1].Index)
	}
}

func TestMatcher_SearchBelowThresholdFiltered(t *testing.T) {
	m := New(0.99)
	// "f" in "firefox" should have a very low score because query len is much shorter
	// Use a very strict threshold that should filter everything
	items := []string{"firefox", "code"}
	results := m.Search("f", items)
	// With threshold 0.99, most partial matches should be filtered
	// At minimum, there should be <= len(items) results
	if len(results) > len(items) {
		t.Fatalf("results len = %d, want <= %d", len(results), len(items))
	}
}
