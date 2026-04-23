package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"contextpack/internal/llmctx"
)

func main() {
	var (
		task         string
		outPath      string
		repo         string
		maxTokens    int
		maxFiles     int
		includeTests bool
		evalMode     bool
		evalFormat   string
		baselineFile string
	)

	flag.StringVar(&task, "task", "", "task prompt to route")
	flag.StringVar(&outPath, "out", "", "output file path")
	flag.StringVar(&repo, "repo", "my_bar", "gitnexus repo name")
	flag.IntVar(&maxTokens, "max-tokens", 5000, "maximum token budget")
	flag.IntVar(&maxFiles, "max-files", 12, "maximum file budget")
	flag.BoolVar(&includeTests, "include-tests", false, "include *_test.go files")
	flag.BoolVar(&evalMode, "eval", false, "evaluate hybrid routing with representative tasks")
	flag.StringVar(&evalFormat, "eval-format", "markdown", "evaluation output format: markdown|json")
	flag.StringVar(&baselineFile, "baseline-file", "", "optional baseline markdown file to update with eval section")
	flag.Parse()

	repoRoot, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "resolve repo root: %v\n", err)
		os.Exit(1)
	}
	repoRoot, err = filepath.Abs(repoRoot)
	if err != nil {
		fmt.Fprintf(os.Stderr, "resolve abs repo root: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()
	runPack := makePackRunner(repoRoot, repo, maxTokens, maxFiles, includeTests)

	if evalMode {
		runEval(ctx, runPack, outPath, repo, maxTokens, maxFiles, evalFormat, baselineFile)
		return
	}

	if task == "" {
		task = strings.Join(flag.Args(), " ")
	}
	if strings.TrimSpace(task) == "" {
		fmt.Fprintln(os.Stderr, "usage: context-pack --task \"<task prompt>\" [--out file]")
		os.Exit(1)
	}

	out, err := runPack(ctx, task)
	if err != nil {
		fmt.Fprintf(os.Stderr, "build context pack: %v\n", err)
		os.Exit(1)
	}

	if outPath == "" {
		_, _ = os.Stdout.Write(out)
		return
	}

	if err := os.WriteFile(outPath, out, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write output: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("wrote context pack: %s\n", outPath)
}

func makePackRunner(repoRoot, repo string, maxTokens, maxFiles int, includeTests bool) func(context.Context, string) ([]byte, error) {
	catalog := llmctx.DefaultCatalog()
	graph := llmctx.CommandGraphProvider{}
	router := llmctx.NewRouter(catalog, graph)
	retriever := llmctx.NewRetriever(catalog, graph)
	packer := llmctx.Packer{RepoRoot: repoRoot}
	budgeter := llmctx.Budgeter{}

	return func(ctx context.Context, task string) ([]byte, error) {
		route := router.Route(ctx, task, llmctx.QueryOptions{Repo: repo, Limit: 3})
		files, err := retriever.Retrieve(ctx, task, route, llmctx.RetrieveOptions{Repo: repo, Limit: 5, IncludeTests: includeTests})
		if err != nil {
			return nil, err
		}

		files = packer.EstimateTokens(files)
		plan := budgeter.Apply(files, llmctx.Budget{
			MaxTokens:      maxTokens,
			MaxFiles:       maxFiles,
			AllowSummaries: true,
			StrictTier1:    true,
		})

		content, err := packer.Build(plan)
		if err != nil {
			return nil, err
		}

		header := fmt.Sprintf("# route=%s mode=%s confidence=%.2f\n", route.Primary, route.Mode, route.Confidence)
		return append([]byte(header), content...), nil
	}
}

func runEval(
	ctx context.Context,
	runPack func(context.Context, string) ([]byte, error),
	outPath, repo string,
	maxTokens, maxFiles int,
	evalFormat, baselineFile string,
) {
	report, err := llmctx.EvaluateTasks(ctx, llmctx.DefaultEvalTasks(), runPack)
	if err != nil {
		fmt.Fprintf(os.Stderr, "evaluate context pack: %v\n", err)
		os.Exit(1)
	}

	var out []byte
	switch evalFormat {
	case "markdown":
		out = []byte(report.Markdown())
	case "json":
		encoded, jsonErr := report.JSON()
		if jsonErr != nil {
			fmt.Fprintf(os.Stderr, "encode json: %v\n", jsonErr)
			os.Exit(1)
		}
		out = encoded
	default:
		fmt.Fprintf(os.Stderr, "invalid eval format: %s\n", evalFormat)
		os.Exit(1)
	}

	if baselineFile != "" {
		if evalFormat != "markdown" {
			fmt.Fprintln(os.Stderr, "baseline updates require --eval-format markdown")
			os.Exit(1)
		}
		section := report.SectionMarkdown(repo, maxTokens, maxFiles)
		if err := updateBaselineFile(baselineFile, section); err != nil {
			fmt.Fprintf(os.Stderr, "update baseline file: %v\n", err)
			os.Exit(1)
		}
	}

	if outPath == "" {
		_, _ = os.Stdout.Write(out)
		return
	}

	if err := os.WriteFile(outPath, out, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write output: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("wrote evaluation: %s\n", outPath)
}

func updateBaselineFile(path, section string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			updated := llmctx.UpsertHybridEvaluationSection("", section)
			return os.WriteFile(path, []byte(updated), 0o644)
		}
		return err
	}

	updated := llmctx.UpsertHybridEvaluationSection(string(content), section)
	return os.WriteFile(path, []byte(updated), 0o644)
}
