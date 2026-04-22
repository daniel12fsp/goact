package llmctx

import "strings"

const (
	evalStartMarker = "<!-- llmctx-eval:start -->"
	evalEndMarker   = "<!-- llmctx-eval:end -->"
)

func UpsertHybridEvaluationSection(baseContent, section string) string {
	wrapped := strings.Join([]string{
		evalStartMarker,
		strings.TrimSpace(section),
		evalEndMarker,
	}, "\n")

	start := strings.Index(baseContent, evalStartMarker)
	end := strings.Index(baseContent, evalEndMarker)
	if start == -1 || end == -1 || end < start {
		trimmed := strings.TrimRight(baseContent, "\n")
		if trimmed == "" {
			return wrapped + "\n"
		}
		return trimmed + "\n\n" + wrapped + "\n"
	}

	end += len(evalEndMarker)
	return baseContent[:start] + wrapped + baseContent[end:]
}
