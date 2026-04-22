package llmctx

import (
	"context"
	"sort"
	"strings"
)

type Router struct {
	catalog Catalog
	graph   GraphProvider
}

func NewRouter(catalog Catalog, graph GraphProvider) Router {
	return Router{catalog: catalog, graph: graph}
}

func (r Router) Route(ctx context.Context, task string, opts QueryOptions) RouteResult {
	normalized := strings.ToLower(strings.TrimSpace(task))
	if normalized == "" {
		return RouteResult{Primary: "startup", Confidence: 0.5, Mode: ModeDeterministic}
	}

	deterministic := r.scoreDeterministic(normalized)
	graphScores, graphEnabled := r.scoreGraph(ctx, normalized, opts)

	combined := make(map[string]float64, len(deterministic))
	for name, score := range deterministic {
		combined[name] = 0.6 * score
	}
	if graphEnabled {
		for name, score := range graphScores {
			combined[name] += 0.4 * score
		}
	}

	candidates := make([]CandidateScore, 0, len(combined))
	for name, score := range combined {
		if score == 0 {
			continue
		}
		candidates = append(candidates, CandidateScore{Name: name, Score: score})
	}

	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].Score == candidates[j].Score {
			return candidates[i].Name < candidates[j].Name
		}
		return candidates[i].Score > candidates[j].Score
	})

	if len(candidates) == 0 {
		mode := ModeDeterministic
		if graphEnabled {
			mode = ModeHybrid
		}
		return RouteResult{Primary: "startup", Confidence: 0.5, Mode: mode, Reasons: []string{"fallback route"}}
	}

	result := RouteResult{
		Primary:    candidates[0].Name,
		Confidence: clampScore(candidates[0].Score),
		Mode:       ModeDeterministic,
		Candidates: candidates,
		Reasons:    []string{"keyword score"},
	}
	if graphEnabled {
		result.Mode = ModeHybrid
		result.Reasons = append(result.Reasons, "graph score")
	}
	if len(candidates) > 1 && result.Confidence < 0.75 {
		result.Secondary = candidates[1].Name
	}

	return result
}

func (r Router) scoreDeterministic(task string) map[string]float64 {
	scores := make(map[string]float64)
	for name, def := range r.catalog.Routes {
		var hits int
		for _, keyword := range def.Keywords {
			if strings.Contains(task, strings.ToLower(keyword)) {
				hits++
			}
		}
		if hits > 0 {
			scores[name] = float64(hits) / float64(len(def.Keywords))
		}
	}

	if strings.Contains(task, "component") {
		for name := range r.catalog.Routes {
			if strings.HasPrefix(name, "component-") {
				component := strings.TrimPrefix(name, "component-")
				if strings.Contains(task, component) {
					scores[name] += 1
				}
			}
		}
	}

	return scores
}

func (r Router) scoreGraph(ctx context.Context, task string, opts QueryOptions) (map[string]float64, bool) {
	if r.graph == nil {
		return nil, false
	}

	if opts.Limit <= 0 {
		opts.Limit = 3
	}

	res, err := r.graph.Query(ctx, task, opts)
	if err != nil || len(res.Files) == 0 {
		return nil, false
	}

	scores := make(map[string]float64)
	for _, file := range res.Files {
		for name, def := range r.catalog.Routes {
			for _, routeFile := range def.Files {
				if file == routeFile {
					scores[name] += 1
				}
			}
		}
	}

	max := 0.0
	for _, score := range scores {
		if score > max {
			max = score
		}
	}
	if max == 0 {
		return nil, true
	}
	for name, score := range scores {
		scores[name] = score / max
	}

	return scores, true
}

func clampScore(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
