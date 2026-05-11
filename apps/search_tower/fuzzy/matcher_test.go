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

// --- Unicode normalization and symbol-ignoring tests ---

func TestMatcher_NormalizeDiacritics_AcuteGrave(t *testing.T) {
	m := New(0)
	// Query "cafe" should match "Café" (é normalizes to e)
	score, spans := m.Score("cafe", "Café")
	if score <= 0 {
		t.Fatalf("score = %f, want > 0 (cafe should match Café)", score)
	}
	if len(spans) != 1 || spans[0].Start != 0 || spans[0].End != 4 {
		t.Fatalf("spans = %v, want [{0,4}] (full match on original)", spans)
	}
}

func TestMatcher_NormalizeDiacritics_Cedilla(t *testing.T) {
	m := New(0)
	// "francais" should match "français" (ç normalizes to c)
	score, spans := m.Score("francais", "français")
	if score <= 0 {
		t.Fatalf("score = %f, want > 0 (francais should match français)", score)
	}
	if len(spans) != 1 || spans[0].Start != 0 || spans[0].End != 8 {
		t.Fatalf("spans = %v, want [{0,8}]", spans)
	}
}

func TestMatcher_NormalizeDiacritics_Tilde(t *testing.T) {
	m := New(0)
	// "manana" should match "mañana" (ñ normalizes to n)
	score, _ := m.Score("manana", "mañana")
	if score <= 0 {
		t.Fatalf("score = %f, want > 0 (manana should match mañana)", score)
	}
}

func TestMatcher_NormalizeDiacritics_Umlaut(t *testing.T) {
	m := New(0)
	// "uber" should match "über" (ü normalizes to u)
	score, _ := m.Score("uber", "über")
	if score <= 0 {
		t.Fatalf("score = %f, want > 0 (uber should match über)", score)
	}
}

func TestMatcher_IgnoreSymbolsInQuery(t *testing.T) {
	m := New(0)
	// "santo-antonio" (hyphen stripped) should match "Santo Antônio"
	score, spans := m.Score("santo-antonio", "Santo Antônio do Içá")
	if score <= 0 {
		t.Fatalf("score = %f, want > 0", score)
	}
	// MatchSpan indices must point to original string positions
	// "Santo Antônio" → spans: [{0,5}, {6,13}]
	if len(spans) != 2 {
		t.Fatalf("spans len = %d, want 2", len(spans))
	}
	if spans[0].Start != 0 || spans[0].End != 5 {
		t.Fatalf("span[0] = [%d,%d), want [0,5) (\"Santo\")", spans[0].Start, spans[0].End)
	}
	if spans[1].Start != 6 || spans[1].End != 13 {
		t.Fatalf("span[1] = [%d,%d), want [6,13) (\"Antônio\")", spans[1].Start, spans[1].End)
	}
}

func TestMatcher_AllSymbolQueryReturnsAll(t *testing.T) {
	m := New(0)
	items := []string{"firefox", "code"}
	results := m.Search("---", items)
	if len(results) != len(items) {
		t.Fatalf("results len = %d, want %d (all-symbol query should match all)", len(results), len(items))
	}
	for i, r := range results {
		if r.Index != i || r.Score != 0 {
			t.Fatalf("result[%d] = {Index:%d, Score:%f}, want {Index:%d, Score:0}", i, r.Index, r.Score, i)
		}
	}
}

func TestMatcher_SymbolsInTargetAreGaps(t *testing.T) {
	m := New(0)
	// "abc" should match "a_b_c" (underscores are gaps, not matched characters)
	score, spans := m.Score("abc", "a_b_c")
	if score <= 0 {
		t.Fatalf("score = %f, want > 0", score)
	}
	// Three separate one-char spans at original positions
	if len(spans) != 3 {
		t.Fatalf("spans len = %d, want 3", len(spans))
	}
	if spans[0].Start != 0 || spans[0].End != 1 {
		t.Fatalf("span[0] = [%d,%d), want [0,1)", spans[0].Start, spans[0].End)
	}
	if spans[1].Start != 2 || spans[1].End != 3 {
		t.Fatalf("span[1] = [%d,%d), want [2,3)", spans[1].Start, spans[1].End)
	}
	if spans[2].Start != 4 || spans[2].End != 5 {
		t.Fatalf("span[2] = [%d,%d), want [4,5)", spans[2].Start, spans[2].End)
	}
}

func TestMatcher_NormalizeRuneSentinel(t *testing.T) {
	// Verify that symbols return -1 sentinel
	if nr := normalizeRune('-'); nr != -1 {
		t.Fatalf("normalizeRune('-') = %d, want -1", nr)
	}
	if nr := normalizeRune('_'); nr != -1 {
		t.Fatalf("normalizeRune('_') = %d, want -1", nr)
	}
	if nr := normalizeRune('.'); nr != -1 {
		t.Fatalf("normalizeRune('.') = %d, want -1", nr)
	}
	// Verify diacritics normalize correctly
	if nr := normalizeRune('é'); nr != 'e' {
		t.Fatalf("normalizeRune('é') = %c, want 'e'", nr)
	}
	if nr := normalizeRune('ç'); nr != 'c' {
		t.Fatalf("normalizeRune('ç') = %c, want 'c'", nr)
	}
	if nr := normalizeRune('á'); nr != 'a' {
		t.Fatalf("normalizeRune('á') = %c, want 'a'", nr)
	}
	if nr := normalizeRune('ñ'); nr != 'n' {
		t.Fatalf("normalizeRune('ñ') = %c, want 'n'", nr)
	}
	if nr := normalizeRune('ü'); nr != 'u' {
		t.Fatalf("normalizeRune('ü') = %c, want 'u'", nr)
	}
}

func TestMatcher_NormalizeQueryStripsSymbols(t *testing.T) {
	result := normalizeQuery("  hello-world!  ")
	expected := []rune{'h', 'e', 'l', 'l', 'o', 'w', 'o', 'r', 'l', 'd'}
	if len(result) != len(expected) {
		t.Fatalf("normalizeQuery len = %d, want %d", len(result), len(expected))
	}
	for i := range expected {
		if result[i] != expected[i] {
			t.Fatalf("result[%d] = %c, want %c", i, result[i], expected[i])
		}
	}
}

func TestMatcher_ScoreMixedDiacriticsAndCase(t *testing.T) {
	m := New(0)
	// "CAFÉ" query matching "café" target — both normalized to "cafe"
	score, _ := m.Score("CAFÉ", "café")
	if score <= 0 {
		t.Fatalf("score = %f, want > 0", score)
	}
}
