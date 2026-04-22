package llmctx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

type CommandGraphProvider struct {
	Command string
}

type gitNexusQueryOutput struct {
	ProcessSymbols []struct {
		FilePath string `json:"filePath"`
	} `json:"process_symbols"`
	Definitions []struct {
		FilePath string `json:"filePath"`
	} `json:"definitions"`
}

func (p CommandGraphProvider) Query(ctx context.Context, search string, opts QueryOptions) (GraphResult, error) {
	command := strings.TrimSpace(p.Command)
	if command == "" {
		command = "npx"
	}

	args := []string{"gitnexus", "query", search}
	if opts.Repo != "" {
		args = append(args, "-r", opts.Repo)
	}
	if opts.Limit > 0 {
		args = append(args, "-l", fmt.Sprintf("%d", opts.Limit))
	}

	cmd := exec.CommandContext(ctx, command, args...)
	out, err := cmd.Output()
	if err != nil {
		return GraphResult{}, err
	}

	var payload gitNexusQueryOutput
	if err := json.Unmarshal(out, &payload); err != nil {
		return GraphResult{}, errors.New("gitnexus query did not return json")
	}

	seen := map[string]struct{}{}
	files := make([]string, 0, len(payload.ProcessSymbols)+len(payload.Definitions))
	for _, symbol := range payload.ProcessSymbols {
		path := strings.TrimSpace(symbol.FilePath)
		if path == "" {
			continue
		}
		if _, ok := seen[path]; ok {
			continue
		}
		seen[path] = struct{}{}
		files = append(files, path)
	}
	for _, def := range payload.Definitions {
		path := strings.TrimSpace(def.FilePath)
		if path == "" {
			continue
		}
		if _, ok := seen[path]; ok {
			continue
		}
		seen[path] = struct{}{}
		files = append(files, path)
	}

	return GraphResult{Files: files}, nil
}
