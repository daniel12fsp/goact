package llmctx

import (
	"strings"
	"testing"
)

func TestUpsertHybridEvaluationSectionAddsSection(t *testing.T) {
	base := "# LLM Context Baseline\n"
	section := "## Hybrid Routing Evaluation (2026-04-22)\n\ncontent\n"

	updated := UpsertHybridEvaluationSection(base, section)

	if !strings.Contains(updated, "<!-- llmctx-eval:start -->") {
		t.Fatalf("expected start marker")
	}
	if !strings.Contains(updated, "content") {
		t.Fatalf("expected section content")
	}
}

func TestUpsertHybridEvaluationSectionReplacesExisting(t *testing.T) {
	base := strings.Join([]string{
		"# LLM Context Baseline",
		"<!-- llmctx-eval:start -->",
		"old",
		"<!-- llmctx-eval:end -->",
	}, "\n")
	section := "## Hybrid Routing Evaluation (2026-04-22)\n\nnew\n"

	updated := UpsertHybridEvaluationSection(base, section)

	if strings.Contains(updated, "old") {
		t.Fatalf("expected old section removed")
	}
	if !strings.Contains(updated, "new") {
		t.Fatalf("expected new section present")
	}
}
