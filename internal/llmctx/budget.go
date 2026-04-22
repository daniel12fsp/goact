package llmctx

import "sort"

type Budgeter struct{}

func (Budgeter) Apply(files []FileRef, budget Budget) ContextPlan {
	plan := ContextPlan{}
	if len(files) == 0 {
		return plan
	}

	sorted := append([]FileRef(nil), files...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Tier != sorted[j].Tier {
			return sorted[i].Tier < sorted[j].Tier
		}
		if sorted[i].Priority != sorted[j].Priority {
			return sorted[i].Priority > sorted[j].Priority
		}
		return sorted[i].Path < sorted[j].Path
	})

	for _, file := range sorted {
		tokens := file.EstimatedTokens
		if tokens <= 0 {
			tokens = 200
		}

		fitsFiles := budget.MaxFiles <= 0 || len(plan.Included) < budget.MaxFiles
		fitsTokens := budget.MaxTokens <= 0 || plan.EstimatedTotal+tokens <= budget.MaxTokens

		if fitsFiles && fitsTokens {
			plan.Included = append(plan.Included, file)
			plan.EstimatedTotal += tokens
			continue
		}

		if budget.StrictTier1 && file.Tier == 1 {
			plan.Included = append(plan.Included, file)
			plan.EstimatedTotal += tokens
			continue
		}

		if budget.AllowSummaries && file.Tier >= 3 {
			plan.Summarized = append(plan.Summarized, file)
			continue
		}

		plan.Excluded = append(plan.Excluded, file)
	}

	return plan
}
