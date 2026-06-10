package app

import (
	"strings"
	"unicode"
)

// Entry represents a single matchable item in any mode.
type Entry struct {
	ID    string
	Label string
	Meta  string
	Icon  string
}

// RankedEntry is an entry with its match score for sorting.
type RankedEntry struct {
	Entry
	Score int
}

// Filter filters and ranks entries against a query string.
// Returns ranked entries sorted by score descending (best match first).
// Zero-length query returns all entries with uniform score.
func Filter(query string, entries []Entry) []RankedEntry {
	if strings.TrimSpace(query) == "" {
		result := make([]RankedEntry, len(entries))
		for i, e := range entries {
			result[i] = RankedEntry{Entry: e, Score: 0}
		}
		return result
	}

	tokens := tokenize(query)
	ranked := make([]RankedEntry, 0, len(entries))

	for _, e := range entries {
		score := matchScore(tokens, e)
		if score >= 0 {
			ranked = append(ranked, RankedEntry{Entry: e, Score: score})
		}
	}

	// Sort descending by score, then ascending by label for stability.
	sortRanked(ranked)
	return ranked
}

// tokenize splits a query into lowercase non-empty tokens.
func tokenize(q string) []string {
	raw := strings.Fields(strings.ToLower(q))
	tokens := make([]string, 0, len(raw))
	for _, t := range raw {
		if t != "" {
			tokens = append(tokens, t)
		}
	}
	return tokens
}

// matchScore returns a non-negative score if all tokens match the entry,
// or -1 if any token fails to match.
// Higher score = better match (earlier positions, shorter gaps).
func matchScore(tokens []string, e Entry) int {
	label := strings.ToLower(e.Label)
	meta := strings.ToLower(e.Meta)
	searchable := label
	if meta != "" {
		searchable = label + " " + meta
	}

	totalScore := 0
	for _, tok := range tokens {
		idx := strings.Index(searchable, tok)
		if idx < 0 {
			// Try prefix-matching individual words.
			wordScore := matchWordPrefix(tok, searchable)
			if wordScore < 0 {
				// Try fuzzy: each token char appears in order.
				fuzzyScore := fuzzyMatch(tok, searchable)
				if fuzzyScore < 0 {
					return -1
				}
				totalScore += fuzzyScore
				continue
			}
			totalScore += wordScore
			continue
		}
		// Score: earlier position + exact length match bonus.
		posScore := maxInt(0, 1000-idx)
		lengthBonus := len(tok) * 10
		// Bonus if match is at start of a word boundary.
		if idx == 0 || (idx > 0 && !isAlphaNum(rune(searchable[idx-1]))) {
			posScore += 500
		}
		totalScore += posScore + lengthBonus
	}
	return totalScore
}

// matchWordPrefix tries to match a token as a prefix of any space-separated
// word in the searchable string. Returns a score or -1.
func matchWordPrefix(tok, s string) int {
	words := strings.Fields(s)
	for i, w := range words {
		if strings.HasPrefix(w, tok) {
			return 800 - i*10 + len(tok)*5
		}
	}
	return -1
}

// fuzzyMatch checks if each rune of tok appears in s in order (not
// necessarily contiguous). Returns a score or -1.
func fuzzyMatch(tok, s string) int {
	searchRunes := []rune(s)
	si := 0
	gaps := 0
	for _, r := range tok {
		found := false
		for si < len(searchRunes) {
			if searchRunes[si] == r {
				found = true
				si++
				break
			}
			gaps++
			si++
		}
		if !found {
			return -1
		}
	}
	// Fewer gaps = better match. Base score is lower than exact match.
	return 300 - gaps*2 + len(tok)*3
}

func isAlphaNum(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

// sortRanked sorts by score descending. Stable-secondary: label ascending.
func sortRanked(entries []RankedEntry) {
	for i := 0; i < len(entries); i++ {
		for j := i + 1; j < len(entries); j++ {
			if entries[i].Score < entries[j].Score ||
				(entries[i].Score == entries[j].Score && entries[i].Label > entries[j].Label) {
				entries[i], entries[j] = entries[j], entries[i]
			}
		}
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
