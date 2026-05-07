// Package fuzzy provides a fuzzy string matching engine.
package fuzzy

import (
	"sort"
	"strings"
)

// Matcher performs fuzzy string matching with a score threshold.
type Matcher struct {
	threshold float32
}

// MatchSpan represents a contiguous matched region in a string.
type MatchSpan struct {
	Start int
	End   int
}

// Result holds the outcome of a fuzzy search for a single item.
type Result struct {
	Index   int
	Score   float32
	Matches []MatchSpan
}

// New creates a new Matcher with the given threshold (clamped 0-1).
func New(threshold float32) *Matcher {
	if threshold < 0 {
		threshold = 0
	}
	if threshold > 1 {
		threshold = 1
	}
	return &Matcher{threshold: threshold}
}

// Search performs fuzzy matching against a list of items.
func (m *Matcher) Search(query string, items []string) []Result {
	if len(items) == 0 {
		return nil
	}

	if query == "" {
		results := make([]Result, 0, len(items))
		for i := range items {
			results = append(results, Result{Index: i, Score: 0})
		}
		return results
	}

	results := make([]Result, 0, len(items))
	for i, item := range items {
		score, spans := m.Score(query, item)
		if score <= 0 {
			continue
		}
		if score < m.threshold {
			continue
		}
		results = append(results, Result{Index: i, Score: score, Matches: spans})
	}

	sort.SliceStable(results, func(i, j int) bool {
		if results[i].Score == results[j].Score {
			return results[i].Index < results[j].Index
		}
		return results[i].Score > results[j].Score
	})

	return results
}

// Score computes a fuzzy match score and match spans for a single target.
func (m *Matcher) Score(query, target string) (float32, []MatchSpan) {
	queryRunes := []rune(strings.ToLower(strings.TrimSpace(query)))
	targetRunes := []rune(strings.ToLower(target))

	if len(queryRunes) == 0 {
		return 0, nil
	}
	if len(targetRunes) == 0 {
		return 0, nil
	}

	indices := make([]int, 0, len(queryRunes))
	q := 0
	for i := 0; i < len(targetRunes) && q < len(queryRunes); i++ {
		if targetRunes[i] == queryRunes[q] {
			indices = append(indices, i)
			q++
		}
	}

	if len(indices) != len(queryRunes) {
		return 0, nil
	}

	spans := buildSpans(indices)
	score := computeScore(indices, len(queryRunes), len(targetRunes))

	return score, spans
}

func buildSpans(indices []int) []MatchSpan {
	if len(indices) == 0 {
		return nil
	}

	spans := make([]MatchSpan, 0, len(indices))
	start := indices[0]
	prev := indices[0]

	for i := 1; i < len(indices); i++ {
		if indices[i] == prev+1 {
			prev = indices[i]
			continue
		}
		spans = append(spans, MatchSpan{Start: start, End: prev + 1})
		start = indices[i]
		prev = indices[i]
	}

	spans = append(spans, MatchSpan{Start: start, End: prev + 1})
	return spans
}

func computeScore(indices []int, queryLen, targetLen int) float32 {
	if queryLen == 0 || targetLen == 0 || len(indices) == 0 {
		return 0
	}

	coverage := float32(queryLen) / float32(targetLen)

	consecutivePairs := 0
	for i := 1; i < len(indices); i++ {
		if indices[i] == indices[i-1]+1 {
			consecutivePairs++
		}
	}

	consecutiveBonus := float32(0)
	if queryLen > 1 {
		consecutiveBonus = float32(consecutivePairs) / float32(queryLen-1)
	}

	if len(indices) == 0 {
		return 0
	}
	lastIdx := indices[len(indices)-1]
	firstIdx := indices[0]
	spanLen := lastIdx - firstIdx + 1
	compactness := float32(queryLen) / float32(spanLen)

	startBonus := float32(0)
	if firstIdx == 0 {
		startBonus = 1
	}

	return coverage*0.45 + consecutiveBonus*0.30 + compactness*0.20 + startBonus*0.05
}
