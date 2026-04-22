package llmctx

import (
	"context"
	"testing"
)

func TestRetrieverMergesRouteAndGraphFiles(t *testing.T) {
	catalog := DefaultCatalog()
	provider := fakeGraphProvider{result: GraphResult{Files: []string{
		"internal/ui_toolkit/ui/layout.go",
		"internal/ui_toolkit/flex/types.go",
		"internal/ui_toolkit/flex/align_test.go",
	}}}
	router := NewRouter(catalog, provider)
	retriever := NewRetriever(catalog, provider)

	result := router.Route(context.Background(), "fix layout width", QueryOptions{})
	files, err := retriever.Retrieve(context.Background(), "fix layout width", result, RetrieveOptions{})
	if err != nil {
		t.Fatalf("retrieve failed: %v", err)
	}

	if !containsPath(files, "ARCHITECTURE.md") {
		t.Fatalf("expected tier1 baseline file")
	}
	if !containsPath(files, "internal/ui_toolkit/flex/types.go") {
		t.Fatalf("expected route/graph file")
	}
	if containsPath(files, "internal/ui_toolkit/flex/align_test.go") {
		t.Fatalf("expected test file excluded by default")
	}
}

func containsPath(files []FileRef, path string) bool {
	for _, file := range files {
		if file.Path == path {
			return true
		}
	}
	return false
}
