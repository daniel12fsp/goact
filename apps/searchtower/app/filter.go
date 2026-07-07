package app

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Entry represents a single matchable item in any mode.
type Entry struct {
	ID          string
	Label       string
	Meta        string
	Description string
	Icon        string
	Kind        string
	Badge       string
}

// MatchRange is a half-open byte range [Start, End) in the Label field
// where a query token matched.
type MatchRange struct {
	Start int
	End   int
}

// RankedEntry is an entry with its match score and match positions for sorting.
type RankedEntry struct {
	Entry
	Score  int
	Ranges []MatchRange
}

// Filter filters and ranks entries against a query string.
// Returns ranked entries sorted by score descending (best match first).
// Zero-length query returns all entries with uniform score and nil Ranges.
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
		score, ranges := matchScore(tokens, e)
		if score >= 0 {
			ranked = append(ranked, RankedEntry{Entry: e, Score: score, Ranges: ranges})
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

// matchScore returns a non-negative score and match ranges if all tokens
// match the entry, or -1 and nil if any token fails to match.
// Higher score = better match (earlier positions, shorter gaps).
func matchScore(tokens []string, e Entry) (int, []MatchRange) {
	label := strings.ToLower(e.Label)
	meta := strings.ToLower(e.Meta)
	description := strings.ToLower(e.Description)
	searchable := label
	if meta != "" {
		searchable += " " + meta
	}
	if description != "" {
		searchable += " " + description
	}

	totalScore := 0
	ranges := make([]MatchRange, 0, len(tokens))

	for _, tok := range tokens {
		idx := strings.Index(searchable, tok)
		if idx < 0 {
			// Try prefix-matching individual words.
			wordScore, ws, _ := matchWordPrefix(tok, searchable)
			if wordScore < 0 {
				// Try fuzzy: each token char appears in order.
				fuzzyScore, fuzzyRanges := fuzzyMatch(tok, searchable)
				if fuzzyScore < 0 {
					return -1, nil
				}
				totalScore += fuzzyScore
				// Only keep ranges within the label portion.
				for _, fr := range fuzzyRanges {
					if fr.Start < len(label) {
						e := fr.End
						if e > len(label) {
							e = len(label)
						}
						ranges = append(ranges, MatchRange{Start: fr.Start, End: e})
					}
				}
				continue
			}
			totalScore += wordScore
			// Only record ranges within the label portion.
			if ws < len(label) {
				e := ws + len(tok)
				if e > len(label) {
					e = len(label)
				}
				ranges = append(ranges, MatchRange{Start: ws, End: e})
			}
			continue
		}
		// Score: earlier position + exact length match bonus.
		posScore := maxInt(0, 1000-idx)
		lengthBonus := len(tok) * 10
		// Bonus if match is at start of a word boundary.
		if idx == 0 || (idx > 0 && !isAlphaNum(previousRune(searchable, idx))) {
			posScore += 500
		}
		totalScore += posScore + lengthBonus
		// Record range only if within label.
		if idx < len(label) {
			e := idx + len(tok)
			if e > len(label) {
				e = len(label)
			}
			ranges = append(ranges, MatchRange{Start: idx, End: e})
		}
	}
	return totalScore, ranges
}

// matchWordPrefix tries to match a token as a prefix of any space-separated
// word in the searchable string. Returns a score and the match position, or -1.
func matchWordPrefix(tok, s string) (int, int, int) {
	wordIndex := 0
	wordStart := 0
	inWord := false
	for i, r := range s {
		if unicode.IsSpace(r) {
			if inWord {
				inWord = false
				wordIndex++
			}
			continue
		}
		if inWord {
			continue
		}
		inWord = true
		wordStart = i
		if strings.HasPrefix(s[wordStart:], tok) {
			return 800 - wordIndex*10 + len(tok)*5, wordStart, wordStart
		}
	}
	return -1, 0, 0
}

// fuzzyMatch checks if each rune of tok appears in s in order (not
// necessarily contiguous). Returns a score and match ranges, or -1.
func fuzzyMatch(tok, s string) (int, []MatchRange) {
	start := 0
	gaps := 0
	ranges := make([]MatchRange, 0, utf8.RuneCountInString(tok))
	for _, want := range tok {
		found := false
		for off, got := range s[start:] {
			idx := start + off
			if got == want {
				size := utf8.RuneLen(got)
				if size < 0 {
					size = 1
				}
				ranges = append(ranges, MatchRange{Start: idx, End: idx + size})
				start = idx + size
				found = true
				break
			}
			gaps++
		}
		if !found {
			return -1, nil
		}
	}
	// Fewer gaps = better match. Base score is lower than exact match.
	return 300 - gaps*2 + len(tok)*3, ranges
}

func isAlphaNum(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

func previousRune(s string, byteEnd int) rune {
	if byteEnd <= 0 || byteEnd > len(s) {
		return 0
	}
	r, _ := utf8.DecodeLastRuneInString(s[:byteEnd])
	return r
}

// sortRanked sorts by score descending. Stable-secondary: label ascending.
func sortRanked(entries []RankedEntry) {
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].Score != entries[j].Score {
			return entries[i].Score > entries[j].Score
		}
		return entries[i].Label < entries[j].Label
	})
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// PrefixFilter returns entries whose Label starts with prefix (case-sensitive).
// Empty prefix returns all entries. Used by path mode for directory browsing.
func PrefixFilter(prefix string, entries []Entry) []Entry {
	if prefix == "" {
		return entries
	}
	result := make([]Entry, 0, len(entries))
	for _, e := range entries {
		if strings.HasPrefix(e.Label, prefix) {
			result = append(result, e)
		}
	}
	return result
}
