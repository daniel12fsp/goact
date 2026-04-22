package llmctx

import (
	"context"
	"errors"
	"strings"
	"testing"
)

const layoutRoute = "layout"

func TestParsePackMetrics(t *testing.T) {
	input := strings.Join([]string{
		"# route=layout mode=hybrid confidence=0.40",
		"===== ARCHITECTURE.md =====",
		"1: # Architecture",
		"===== summaries =====",
		"- internal/ui_toolkit/flex/types.go (summarized)",
	}, "\n")

	metrics, err := ParsePackMetrics([]byte(input))
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if metrics.Route != layoutRoute {
		t.Fatalf("expected route layout, got %q", metrics.Route)
	}
	if metrics.Mode != ModeHybrid {
		t.Fatalf("expected hybrid mode, got %q", metrics.Mode)
	}
	if metrics.Confidence != 0.40 {
		t.Fatalf("expected confidence 0.40, got %v", metrics.Confidence)
	}
	if metrics.FilesLoaded != 1 {
		t.Fatalf("expected 1 file loaded, got %d", metrics.FilesLoaded)
	}
	if metrics.SummarizedFiles != 1 {
		t.Fatalf("expected 1 summarized file, got %d", metrics.SummarizedFiles)
	}
}

func TestEvaluateTasks(t *testing.T) {
	tasks := []EvalTask{{Name: "Layout", Prompt: "adjust layout"}}
	runner := func(context.Context, string) ([]byte, error) {
		return []byte("# route=layout mode=hybrid confidence=0.70\n===== ARCHITECTURE.md =====\n1: ok\n"), nil
	}

	report, err := EvaluateTasks(context.Background(), tasks, runner)
	if err != nil {
		t.Fatalf("evaluate failed: %v", err)
	}
	if len(report.Rows) != 1 {
		t.Fatalf("expected 1 row, got %d", len(report.Rows))
	}
	if report.Rows[0].Route != layoutRoute {
		t.Fatalf("expected layout route, got %q", report.Rows[0].Route)
	}
}

func TestEvaluateTasksReturnsRunnerError(t *testing.T) {
	tasks := []EvalTask{{Name: "Layout", Prompt: "adjust layout"}}
	runner := func(context.Context, string) ([]byte, error) {
		return nil, errors.New("boom")
	}

	_, err := EvaluateTasks(context.Background(), tasks, runner)
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestReportMarkdown(t *testing.T) {
	report := EvalReport{Rows: []EvalRow{{
		Task:            "Layout change",
		Route:           layoutRoute,
		Mode:            ModeHybrid,
		Confidence:      0.40,
		PromptTokens:    123,
		FilesLoaded:     4,
		SummarizedFiles: 1,
	}}}

	md := report.Markdown()
	if !strings.Contains(md, "| Layout change | `layout` | hybrid | 0.40 | 123 | 4 | 1 |") {
		t.Fatalf("unexpected markdown output: %s", md)
	}
}

func TestReportSectionMarkdown(t *testing.T) {
	report := EvalReport{Rows: []EvalRow{{Task: "Layout change", Route: "layout", Mode: ModeHybrid, Confidence: 0.40, PromptTokens: 100, FilesLoaded: 4}}}
	section := report.SectionMarkdown("my_bar", 5000, 12)
	if !strings.Contains(section, "go run ./cmd/context-pack --repo my_bar --max-files 12 --max-tokens 5000") {
		t.Fatalf("expected command line in section")
	}
}
