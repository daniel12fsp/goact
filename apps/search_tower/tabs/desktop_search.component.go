package tabs

import (
	"strings"

	"search_tower/fuzzy"
)

// Each candidate is a complete searchable field. Keeping boundaries prevents
// fuzzy matches assembled from characters scattered across unrelated metadata.
type desktopSearchField struct {
	text      string
	itemIndex int
	label     bool
}

func appendDesktopFields(fields []desktopSearchField, entry DesktopEntry, label string, index int) []desktopSearchField {
	fields = append(fields, desktopSearchField{text: label, itemIndex: index, label: true})
	metadata := []string{entry.GenericName, entry.Comment}
	metadata = append(metadata, entry.Categories...)
	metadata = append(metadata, entry.Keywords...)
	for _, text := range metadata {
		text = strings.TrimSpace(text)
		if text == "" || text == label {
			continue
		}
		fields = append(fields, desktopSearchField{text: text, itemIndex: index})
	}
	return fields
}

func desktopSearchResults(items []TabItem, fields []desktopSearchField, results []fuzzy.Result) []TabItem {
	filtered := make([]TabItem, 0, min(len(items), len(results)))
	positions := make(map[int]int, len(items))
	for _, result := range results {
		field := fields[result.Index]
		position, exists := positions[field.itemIndex]
		if !exists {
			position = len(filtered)
			positions[field.itemIndex] = position
			filtered = append(filtered, items[field.itemIndex])
		}
		// Only label-relative spans may reach the label renderer. Metadata spans
		// have different rune coordinates and must never be applied to the name.
		if field.label {
			filtered[position].Matches = result.Matches
		}
	}
	return filtered
}
