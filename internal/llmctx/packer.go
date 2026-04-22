package llmctx

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Packer struct {
	RepoRoot string
}

func (p Packer) EstimateTokens(files []FileRef) []FileRef {
	for i := range files {
		if files[i].EstimatedTokens > 0 {
			continue
		}
		content, err := os.ReadFile(filepath.Join(p.RepoRoot, files[i].Path))
		if err != nil {
			files[i].EstimatedTokens = 200
			continue
		}
		files[i].EstimatedTokens = countWords(content)
	}

	return files
}

func (p Packer) Build(plan ContextPlan) ([]byte, error) {
	var buf bytes.Buffer
	for _, file := range plan.Included {
		abs := filepath.Join(p.RepoRoot, file.Path)
		content, err := os.ReadFile(abs)
		if err != nil {
			continue
		}
		fmt.Fprintf(&buf, "===== %s =====\n", file.Path)
		scanner := bufio.NewScanner(bytes.NewReader(content))
		line := 1
		for scanner.Scan() {
			fmt.Fprintf(&buf, "%d: %s\n", line, scanner.Text())
			line++
		}
		buf.WriteByte('\n')
	}

	if len(plan.Summarized) > 0 {
		buf.WriteString("===== summaries =====\n")
		for _, file := range plan.Summarized {
			fmt.Fprintf(&buf, "- %s (summarized)\n", file.Path)
		}
	}

	return buf.Bytes(), nil
}

func countWords(data []byte) int {
	return len(strings.Fields(string(data)))
}
