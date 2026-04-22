package llmctx

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var headerRE = regexp.MustCompile(`^# route=([^\s]+) mode=([^\s]+) confidence=([0-9.]+)$`)

type EvalTask struct {
	Name   string `json:"name"`
	Prompt string `json:"prompt"`
}

type EvalRow struct {
	Task            string    `json:"task"`
	Prompt          string    `json:"prompt"`
	Route           string    `json:"route"`
	Mode            RouteMode `json:"mode"`
	Confidence      float64   `json:"confidence"`
	PromptTokens    int       `json:"promptTokens"`
	FilesLoaded     int       `json:"filesLoaded"`
	SummarizedFiles int       `json:"summarizedFiles"`
}

type EvalReport struct {
	GeneratedAt time.Time `json:"generatedAt"`
	Rows        []EvalRow `json:"rows"`
}

type PackMetrics struct {
	Route           string
	Mode            RouteMode
	Confidence      float64
	PromptTokens    int
	FilesLoaded     int
	SummarizedFiles int
}

func DefaultEvalTasks() []EvalTask {
	return []EvalTask{
		{Name: "Add module", Prompt: "add a new RAM module with update cadence"},
		{Name: "DSL prop flow", Prompt: "modify DSL prop flow for module instance props"},
		{Name: "Render defect", Prompt: "fix render output defect with icon clipping"},
		{Name: "Layout change", Prompt: "adjust layout behavior for intrinsic width"},
		{Name: "Config path update", Prompt: "update module config path resolution for disk module"},
	}
}

func ParsePackMetrics(output []byte) (PackMetrics, error) {
	trimmed := bytes.TrimSpace(output)
	if len(trimmed) == 0 {
		return PackMetrics{}, errors.New("empty pack output")
	}

	lines := strings.Split(string(trimmed), "\n")
	match := headerRE.FindStringSubmatch(lines[0])
	if len(match) != 4 {
		return PackMetrics{}, fmt.Errorf("invalid pack header: %q", lines[0])
	}

	confidence, err := strconv.ParseFloat(match[3], 64)
	if err != nil {
		return PackMetrics{}, fmt.Errorf("parse confidence: %w", err)
	}

	metrics := PackMetrics{
		Route:        match[1],
		Mode:         RouteMode(match[2]),
		Confidence:   confidence,
		PromptTokens: len(strings.Fields(string(trimmed))),
	}

	for _, line := range lines {
		if strings.HasPrefix(line, "===== ") && strings.HasSuffix(line, " =====") && line != "===== summaries =====" {
			metrics.FilesLoaded++
		}
		if strings.HasPrefix(line, "- ") && strings.HasSuffix(line, "(summarized)") {
			metrics.SummarizedFiles++
		}
	}

	return metrics, nil
}

func EvaluateTasks(ctx context.Context, tasks []EvalTask, run func(context.Context, string) ([]byte, error)) (EvalReport, error) {
	rows := make([]EvalRow, 0, len(tasks))
	for _, task := range tasks {
		output, err := run(ctx, task.Prompt)
		if err != nil {
			return EvalReport{}, fmt.Errorf("task %q failed: %w", task.Name, err)
		}
		metrics, err := ParsePackMetrics(output)
		if err != nil {
			return EvalReport{}, fmt.Errorf("task %q parse failed: %w", task.Name, err)
		}
		rows = append(rows, EvalRow{
			Task:            task.Name,
			Prompt:          task.Prompt,
			Route:           metrics.Route,
			Mode:            metrics.Mode,
			Confidence:      metrics.Confidence,
			PromptTokens:    metrics.PromptTokens,
			FilesLoaded:     metrics.FilesLoaded,
			SummarizedFiles: metrics.SummarizedFiles,
		})
	}

	return EvalReport{GeneratedAt: time.Now().UTC(), Rows: rows}, nil
}

func (r EvalReport) Markdown() string {
	var b strings.Builder
	b.WriteString("| Task | Route | Mode | Confidence | Prompt Tokens | Files Loaded | Summarized Files |\n")
	b.WriteString("| --- | --- | --- | ---: | ---: | ---: | ---: |\n")
	for _, row := range r.Rows {
		fmt.Fprintf(&b, "| %s | `%s` | %s | %.2f | %d | %d | %d |\n",
			row.Task,
			row.Route,
			row.Mode,
			row.Confidence,
			row.PromptTokens,
			row.FilesLoaded,
			row.SummarizedFiles,
		)
	}
	return b.String()
}

func (r EvalReport) JSON() ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}

func (r EvalReport) SectionMarkdown(repo string, maxTokens, maxFiles int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## Hybrid Routing Evaluation (%s)\n\n", r.GeneratedAt.Format("2006-01-02"))
	fmt.Fprintf(&b, "Command used for each task:\n")
	fmt.Fprintf(&b, "- `go run ./cmd/context-pack --repo %s --max-files %d --max-tokens %d --task \"...\"`\n\n", repo, maxFiles, maxTokens)
	b.WriteString(r.Markdown())
	return b.String()
}
