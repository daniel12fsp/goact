package llmctx

import (
	"context"
	"testing"
)

type fakeGraphProvider struct {
	result GraphResult
	err    error
}

func (f fakeGraphProvider) Query(context.Context, string, QueryOptions) (GraphResult, error) {
	return f.result, f.err
}

func TestRouterDeterministicComponentRoute(t *testing.T) {
	router := NewRouter(DefaultCatalog(), fakeGraphProvider{})

	result := router.Route(context.Background(), "add ram module refresh cadence", QueryOptions{})

	if result.Primary != "component-ram" {
		t.Fatalf("expected primary route component-ram, got %q", result.Primary)
	}
	if result.Mode != ModeDeterministic {
		t.Fatalf("expected deterministic mode, got %q", result.Mode)
	}
	if result.Confidence <= 0 {
		t.Fatalf("expected positive confidence")
	}
}

func TestRouterGraphBoostsSecondaryRoute(t *testing.T) {
	provider := fakeGraphProvider{result: GraphResult{Files: []string{
		"internal/ui_toolkit/ui/layout.go",
		"internal/ui_toolkit/flex/types.go",
	}}}
	router := NewRouter(DefaultCatalog(), provider)

	result := router.Route(context.Background(), "fix strange width computation", QueryOptions{})

	if result.Primary != "layout" {
		t.Fatalf("expected primary route layout, got %q", result.Primary)
	}
	if result.Mode != ModeHybrid {
		t.Fatalf("expected hybrid mode, got %q", result.Mode)
	}
	if len(result.Candidates) == 0 {
		t.Fatalf("expected candidate scores")
	}
}
