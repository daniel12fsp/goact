package llmctx

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type FileCandidate struct {
	Path          string
	Tier          int
	Content       string
	Summary       string
	TokenEstimate int
	SummaryOnly   bool
}

type Catalog map[string][]string

func DefaultCatalog() Catalog {
	return Catalog{
		"startup": {
			"apps/bar/cmd/main.go",
			"apps/bar/runtime.go",
			"apps/bar/render.go",
			"ui_toolkit/dsl/dsl.go",
		},
		"render": {
			"ui_toolkit/ui/render.go",
			"ui_toolkit/ui/components/module_base.go",
			"ui_toolkit/ui/components/lifecycle_render.go",
			"ui_toolkit/render/canvas_renderer.go",
		},
		"layout": {
			"ui_toolkit/ui/layout.go",
			"ui_toolkit/flex/types.go",
			"ui_toolkit/ui/components/layout_bridge.go",
		},
		"module-lifecycle": {
			"apps/bar/components/types.go",
			"apps/bar/runtime.go",
			"ui_toolkit/ui/components/runtime_types.go",
		},
		"runtime-rebuild": {
			"apps/bar/runtime.go",
			"apps/bar/render.go",
			"ui_toolkit/dsl/dsl.go",
			"ui_toolkit/ui/components/lifecycle_render.go",
		},
	}
}

type CommandGraphProvider struct{}

type QueryOptions struct {
	Repo  string
	Limit int
}

type RetrieveOptions struct {
	Repo         string
	Limit        int
	IncludeTests bool
}

type RouteDecision struct {
	Primary    string
	Mode       string
	Confidence float64
}

type Router struct {
	catalog Catalog
	graph   CommandGraphProvider
}

func NewRouter(catalog Catalog, graph CommandGraphProvider) Router {
	return Router{catalog: catalog, graph: graph}
}

func (r Router) Route(_ context.Context, task string, _ QueryOptions) RouteDecision {
	t := strings.ToLower(task)
	switch {
	case strings.Contains(t, "layout"):
		return RouteDecision{Primary: "layout", Mode: "hybrid", Confidence: 0.7}
	case strings.Contains(t, "render"):
		return RouteDecision{Primary: "render", Mode: "hybrid", Confidence: 0.7}
	case strings.Contains(t, "module") || strings.Contains(t, "config"):
		return RouteDecision{Primary: "module-lifecycle", Mode: "hybrid", Confidence: 0.65}
	case strings.Contains(t, "dsl") || strings.Contains(t, "runtime"):
		return RouteDecision{Primary: "runtime-rebuild", Mode: "hybrid", Confidence: 0.6}
	default:
		return RouteDecision{Primary: "startup", Mode: "fallback", Confidence: 0.4}
	}
}

type Retriever struct {
	catalog Catalog
	graph   CommandGraphProvider
}

func NewRetriever(catalog Catalog, graph CommandGraphProvider) Retriever {
	return Retriever{catalog: catalog, graph: graph}
}

func (r Retriever) Retrieve(_ context.Context, _ string, route RouteDecision, opts RetrieveOptions) ([]FileCandidate, error) {
	paths := r.catalog[route.Primary]
	if len(paths) == 0 {
		for _, files := range r.catalog {
			paths = append(paths, files...)
		}
	}

	sort.Strings(paths)
	limit := opts.Limit
	if limit <= 0 || limit > len(paths) {
		limit = len(paths)
	}

	out := make([]FileCandidate, 0, limit)
	for _, path := range paths {
		if !opts.IncludeTests && strings.HasSuffix(path, "_test.go") {
			continue
		}
		out = append(out, FileCandidate{Path: path, Tier: 2})
		if len(out) >= limit {
			break
		}
	}

	if len(out) == 0 {
		return nil, fmt.Errorf("no files selected for route %q", route.Primary)
	}
	return out, nil
}

type Packer struct {
	RepoRoot string
}

func (p Packer) EstimateTokens(files []FileCandidate) []FileCandidate {
	for i := range files {
		if files[i].TokenEstimate == 0 {
			files[i].TokenEstimate = 350
		}
	}
	return files
}

type Budget struct {
	MaxTokens      int
	MaxFiles       int
	AllowSummaries bool
	StrictTier1    bool
}

type Plan struct {
	Files []FileCandidate
}

type Budgeter struct{}

func (Budgeter) Apply(files []FileCandidate, budget Budget) Plan {
	maxFiles := budget.MaxFiles
	if maxFiles <= 0 || maxFiles > len(files) {
		maxFiles = len(files)
	}

	selected := make([]FileCandidate, 0, maxFiles)
	tokens := 0
	for _, file := range files {
		if len(selected) >= maxFiles {
			break
		}
		next := file.TokenEstimate
		if budget.MaxTokens > 0 && tokens+next > budget.MaxTokens && budget.AllowSummaries {
			file.SummaryOnly = true
			file.Summary = "summarized due to token budget"
			next = 80
		}
		selected = append(selected, file)
		tokens += next
	}

	return Plan{Files: selected}
}

func (p Packer) Build(plan Plan) ([]byte, error) {
	var b strings.Builder
	b.WriteString("# context-pack\n\n")
	for _, file := range plan.Files {
		b.WriteString("## file: ")
		b.WriteString(file.Path)
		b.WriteString("\n")
		if file.SummaryOnly {
			b.WriteString("summary_only=true\n")
			b.WriteString(file.Summary)
			b.WriteString("\n\n")
			continue
		}

		fullPath := filepath.Join(p.RepoRoot, file.Path)
		content, err := os.ReadFile(fullPath)
		if err != nil {
			b.WriteString("read_error=")
			b.WriteString(err.Error())
			b.WriteString("\n\n")
			continue
		}

		text := string(content)
		if len(text) > 6000 {
			text = text[:6000]
		}
		b.WriteString("```go\n")
		b.WriteString(text)
		if !strings.HasSuffix(text, "\n") {
			b.WriteString("\n")
		}
		b.WriteString("```\n\n")
	}

	return []byte(b.String()), nil
}

type EvalTask struct {
	Name   string
	Prompt string
}

func DefaultEvalTasks() []EvalTask {
	return []EvalTask{
		{Name: "Add module", Prompt: "Add a new module."},
		{Name: "DSL prop flow", Prompt: "Modify DSL prop flow."},
		{Name: "Render defect", Prompt: "Fix render output defect."},
		{Name: "Layout change", Prompt: "Adjust layout behavior."},
		{Name: "Config path update", Prompt: "Update module config path."},
	}
}

type EvalRow struct {
	Task            string  `json:"task"`
	Route           string  `json:"route"`
	Mode            string  `json:"mode"`
	Confidence      float64 `json:"confidence"`
	PromptTokens    int     `json:"promptTokens"`
	FilesLoaded     int     `json:"filesLoaded"`
	SummarizedFiles int     `json:"summarizedFiles"`
}

type EvalReport struct {
	GeneratedAt time.Time `json:"generatedAt"`
	Rows        []EvalRow `json:"rows"`
}

func EvaluateTasks(ctx context.Context, tasks []EvalTask, runPack func(context.Context, string) ([]byte, error)) (EvalReport, error) {
	rows := make([]EvalRow, 0, len(tasks))
	for _, task := range tasks {
		out, err := runPack(ctx, task.Prompt)
		if err != nil {
			return EvalReport{}, err
		}
		text := string(out)
		rows = append(rows, EvalRow{
			Task:            task.Name,
			Route:           parseHeaderValue(text, "route"),
			Mode:            parseHeaderValue(text, "mode"),
			Confidence:      parseHeaderFloat(text, "confidence"),
			PromptTokens:    len(strings.Fields(text)),
			FilesLoaded:     strings.Count(text, "## file:"),
			SummarizedFiles: strings.Count(text, "summary_only=true"),
		})
	}

	return EvalReport{GeneratedAt: time.Now().UTC(), Rows: rows}, nil
}

func (r EvalReport) Markdown() string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("## Hybrid Routing Evaluation (%s)\n\n", r.GeneratedAt.Format("2006-01-02")))
	b.WriteString("| Task | Route | Mode | Confidence | Prompt Tokens | Files Loaded | Summarized Files |\n")
	b.WriteString("| --- | --- | --- | ---: | ---: | ---: | ---: |\n")
	for _, row := range r.Rows {
		b.WriteString(fmt.Sprintf("| %s | `%s` | %s | %.2f | %d | %d | %d |\n",
			row.Task, row.Route, row.Mode, row.Confidence, row.PromptTokens, row.FilesLoaded, row.SummarizedFiles,
		))
	}
	return b.String()
}

func (r EvalReport) JSON() ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}

func (r EvalReport) SectionMarkdown(repo string, maxTokens, maxFiles int) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("## Hybrid Routing Evaluation (%s)\n\n", r.GeneratedAt.Format("2006-01-02")))
	b.WriteString("Command used for each task:\n")
	b.WriteString(fmt.Sprintf("- `go run ./tools/context-pack --repo %s --max-files %d --max-tokens %d --task \"...\"`\n\n", repo, maxFiles, maxTokens))
	b.WriteString("| Task | Route | Mode | Confidence | Prompt Tokens | Files Loaded | Summarized Files |\n")
	b.WriteString("| --- | --- | --- | ---: | ---: | ---: | ---: |\n")
	for _, row := range r.Rows {
		b.WriteString(fmt.Sprintf("| %s | `%s` | %s | %.2f | %d | %d | %d |\n",
			row.Task, row.Route, row.Mode, row.Confidence, row.PromptTokens, row.FilesLoaded, row.SummarizedFiles,
		))
	}
	return b.String()
}

func UpsertHybridEvaluationSection(existing, section string) string {
	const start = "<!-- llmctx-eval:start -->"
	const end = "<!-- llmctx-eval:end -->"
	chunk := fmt.Sprintf("%s\n%s%s", start, strings.TrimSpace(section), "\n"+end)

	startAt := strings.Index(existing, start)
	endAt := strings.Index(existing, end)
	if startAt >= 0 && endAt > startAt {
		endAt += len(end)
		return existing[:startAt] + chunk + existing[endAt:]
	}

	trimmed := strings.TrimSpace(existing)
	if trimmed == "" {
		return chunk + "\n"
	}
	return strings.TrimRight(existing, "\n") + "\n\n" + chunk + "\n"
}

func parseHeaderValue(text, key string) string {
	line := firstLine(text)
	prefix := key + "="
	for _, field := range strings.Fields(line) {
		if strings.HasPrefix(field, prefix) {
			return strings.TrimPrefix(field, prefix)
		}
	}
	return ""
}

func parseHeaderFloat(text, key string) float64 {
	value := parseHeaderValue(text, key)
	if value == "" {
		return 0
	}
	var out float64
	_, _ = fmt.Sscanf(value, "%f", &out)
	return out
}

func firstLine(text string) string {
	if i := strings.IndexByte(text, '\n'); i >= 0 {
		return text[:i]
	}
	return text
}
