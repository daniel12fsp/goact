package llmctx

import "testing"

func TestBudgetTierOneAlwaysIncluded(t *testing.T) {
	b := Budgeter{}
	files := []FileRef{
		{Path: "ARCHITECTURE.md", Tier: 1, EstimatedTokens: 200},
		{Path: "internal/ui_toolkit/ui/layout.go", Tier: 2, EstimatedTokens: 300},
		{Path: "internal/ui_toolkit/flex/types.go", Tier: 3, EstimatedTokens: 300},
	}

	plan := b.Apply(files, Budget{MaxTokens: 450, MaxFiles: 2, AllowSummaries: true, StrictTier1: true})

	if len(plan.Included) == 0 || plan.Included[0].Path != "ARCHITECTURE.md" {
		t.Fatalf("expected tier1 file included first")
	}
	if len(plan.Summarized) == 0 {
		t.Fatalf("expected tier3 overflow to be summarized")
	}
}

func TestBudgetExcludesWhenSummariesDisabled(t *testing.T) {
	b := Budgeter{}
	files := []FileRef{
		{Path: "ARCHITECTURE.md", Tier: 1, EstimatedTokens: 200},
		{Path: "internal/ui_toolkit/ui/layout.go", Tier: 2, EstimatedTokens: 300},
		{Path: "internal/ui_toolkit/flex/types.go", Tier: 3, EstimatedTokens: 300},
	}

	plan := b.Apply(files, Budget{MaxTokens: 450, MaxFiles: 2, AllowSummaries: false, StrictTier1: true})

	if len(plan.Excluded) == 0 {
		t.Fatalf("expected at least one excluded file")
	}
}
