package llmctx

import (
	"context"
	"strings"
)

type Retriever struct {
	catalog Catalog
	graph   GraphProvider
}

func NewRetriever(catalog Catalog, graph GraphProvider) Retriever {
	return Retriever{catalog: catalog, graph: graph}
}

func (r Retriever) Retrieve(ctx context.Context, task string, route RouteResult, opts RetrieveOptions) ([]FileRef, error) {
	seen := make(map[string]struct{})
	files := make([]FileRef, 0)

	add := func(path string, tier int, source string, priority int) {
		if path == "" {
			return
		}
		if !opts.IncludeTests && strings.HasSuffix(path, "_test.go") {
			return
		}
		if _, ok := seen[path]; ok {
			return
		}
		seen[path] = struct{}{}
		files = append(files, FileRef{Path: path, Tier: tier, Source: source, Priority: priority})
	}

	for _, path := range r.catalog.Tier1 {
		add(path, 1, "route", 100)
	}

	if def, ok := r.catalog.Routes[route.Primary]; ok {
		for _, path := range def.Files {
			add(path, 2, "route", 80)
		}
	}

	if route.Secondary != "" {
		if def, ok := r.catalog.Routes[route.Secondary]; ok {
			for _, path := range def.Files {
				add(path, 2, "route", 70)
			}
		}
	}

	if r.graph != nil {
		res, err := r.graph.Query(ctx, task, QueryOptions{Repo: opts.Repo, Limit: opts.Limit})
		if err != nil {
			return files, nil
		}
		for _, path := range res.Files {
			add(path, 3, "graph", 60)
		}
	}

	return files, nil
}
