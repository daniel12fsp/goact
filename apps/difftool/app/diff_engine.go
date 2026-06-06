package app

import (
	"bytes"
	"fmt"
	"os"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/pmezard/go-difflib/difflib"
)

// DiffOp classifies a single diff line.
type DiffOp int

const (
	// DiffContext is an unchanged line present in both files.
	DiffContext DiffOp = iota
	// DiffAdded is a line only in the right file.
	DiffAdded
	// DiffRemoved is a line only in the left file.
	DiffRemoved
	// DiffHeader is a diff header line (---, +++, @@).
	DiffHeader
)

// DiffLine represents one line in a side-by-side diff view.
type DiffLine struct {
	Op          DiffOp
	LeftLineNo  int // 1-based; 0 if no left-side line (added lines)
	RightLineNo int // 1-based; 0 if no right-side line (removed lines)
	LeftText    string
	RightText   string
}

// DiffResult holds the complete diff output for two files.
type DiffResult struct {
	LeftFile  string
	RightFile string
	Lines     []DiffLine
}

// DiffEngine computes diffs between two files or directories.
type DiffEngine interface {
	Diff(leftPath, rightPath string) (*DiffResult, error)
	DiffDirs(leftDir, rightDir string) (*DiffResult, error)
}

// goDifflibEngine implements DiffEngine using go-difflib.
type goDifflibEngine struct{}

// NewDiffEngine creates a new DiffEngine backed by go-difflib.
func NewDiffEngine() DiffEngine {
	return &goDifflibEngine{}
}

// Diff reads two files, computes a unified diff, and returns aligned DiffLines.
func (e *goDifflibEngine) Diff(leftPath, rightPath string) (*DiffResult, error) {
	leftLines, err := readLines(leftPath)
	if err != nil {
		return nil, fmt.Errorf("read left file %s: %w", leftPath, err)
	}

	rightLines, err := readLines(rightPath)
	if err != nil {
		return nil, fmt.Errorf("read right file %s: %w", rightPath, err)
	}

	diff := difflib.UnifiedDiff{
		A:        leftLines,
		FromFile: leftPath,
		B:        rightLines,
		ToFile:   rightPath,
		Context:  3,
	}

	var buf bytes.Buffer
	if err := difflib.WriteUnifiedDiff(&buf, diff); err != nil {
		return nil, fmt.Errorf("write unified diff: %w", err)
	}

	result := &DiffResult{
		LeftFile:  leftPath,
		RightFile: rightPath,
		Lines:     parseUnifiedDiff(buf.String()),
	}

	return result, nil
}

// DiffDirs compares the directory listings of two directories.
// Files only in leftDir are reported as removed, only in rightDir as added,
// and files present in both as context. Subdirectories are prefixed with
// a trailing slash and sorted alongside files.
func (e *goDifflibEngine) DiffDirs(leftDir, rightDir string) (*DiffResult, error) {
	leftEntries, err := readDirEntries(leftDir)
	if err != nil {
		return nil, fmt.Errorf("read left dir %s: %w", leftDir, err)
	}
	rightEntries, err := readDirEntries(rightDir)
	if err != nil {
		return nil, fmt.Errorf("read right dir %s: %w", rightDir, err)
	}

	leftSet := make(map[string]bool, len(leftEntries))
	for _, name := range leftEntries {
		leftSet[name] = true
	}
	rightSet := make(map[string]bool, len(rightEntries))
	for _, name := range rightEntries {
		rightSet[name] = true
	}

	// Collect all names and sort.
	allNames := make(map[string]bool, len(leftSet)+len(rightSet))
	for name := range leftSet {
		allNames[name] = true
	}
	for name := range rightSet {
		allNames[name] = true
	}
	sorted := make([]string, 0, len(allNames))
	for name := range allNames {
		sorted = append(sorted, name)
	}
	sort.Strings(sorted)

	lines := make([]DiffLine, 0, len(sorted)+2)
	lines = append(lines,
		DiffLine{Op: DiffHeader, LeftText: "--- " + leftDir, RightText: "--- " + leftDir},
		DiffLine{Op: DiffHeader, LeftText: "+++ " + rightDir, RightText: "+++ " + rightDir},
	)

	for _, name := range sorted {
		inLeft := leftSet[name]
		inRight := rightSet[name]
		switch {
		case inLeft && inRight:
			lines = append(lines, DiffLine{
				Op: DiffContext, LeftText: name, RightText: name,
			})
		case inLeft && !inRight:
			lines = append(lines, DiffLine{
				Op: DiffRemoved, LeftText: name, RightText: "",
			})
		case !inLeft && inRight:
			lines = append(lines, DiffLine{
				Op: DiffAdded, LeftText: "", RightText: name,
			})
		}
	}

	return &DiffResult{
		LeftFile:  leftDir,
		RightFile: rightDir,
		Lines:     lines,
	}, nil
}

// readDirEntries returns sorted entry names from a directory,
// with a trailing "/" appended to directory entries.
func readDirEntries(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() {
			name += "/"
		}
		names = append(names, name)
	}
	sort.Strings(names)
	return names, nil
}

// readLines reads a file and returns its lines.
// Returns an error if the file contains non-UTF8 data (binary file).
func readLines(path string) ([]string, error) {
	//nolint:gosec // path comes from user file picker — intended use
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("file contains non-UTF8 data (possibly binary)")
	}
	raw := string(data)
	// SplitLines handles \n and \r\n.
	return difflib.SplitLines(raw), nil
}

// parseUnifiedDiff parses unified diff text into aligned DiffLine pairs.
func parseUnifiedDiff(text string) []DiffLine {
	if text == "" {
		return nil
	}

	lines := strings.Split(text, "\n")
	// Strip trailing empty line from Split if the text ends with \n.
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}

	var result []DiffLine
	leftLineNo := 0
	rightLineNo := 0
	inHeader := true

	for _, line := range lines {
		if line == "" {
			continue
		}

		switch {
		case strings.HasPrefix(line, "---") || strings.HasPrefix(line, "+++"):
			result = append(result, DiffLine{
				Op:          DiffHeader,
				LeftLineNo:  0,
				RightLineNo: 0,
				LeftText:    line,
				RightText:   line,
			})

		case strings.HasPrefix(line, "@@"):
			inHeader = false
			leftLineNo, rightLineNo = parseHunkHeader(line)
			result = append(result, DiffLine{
				Op:          DiffHeader,
				LeftLineNo:  0,
				RightLineNo: 0,
				LeftText:    line,
				RightText:   line,
			})

		case strings.HasPrefix(line, " "):
			if inHeader {
				continue
			}
			leftLineNo++
			rightLineNo++
			result = append(result, DiffLine{
				Op:          DiffContext,
				LeftLineNo:  leftLineNo,
				RightLineNo: rightLineNo,
				LeftText:    line[1:],
				RightText:   line[1:],
			})

		case strings.HasPrefix(line, "-"):
			if inHeader {
				continue
			}
			leftLineNo++
			result = append(result, DiffLine{
				Op:          DiffRemoved,
				LeftLineNo:  leftLineNo,
				RightLineNo: 0,
				LeftText:    line[1:],
				RightText:   "",
			})

		case strings.HasPrefix(line, "+"):
			if inHeader {
				continue
			}
			rightLineNo++
			result = append(result, DiffLine{
				Op:          DiffAdded,
				LeftLineNo:  0,
				RightLineNo: rightLineNo,
				LeftText:    "",
				RightText:   line[1:],
			})
		}
	}

	return result
}

// parseHunkHeader extracts left and right starting line numbers from an @@ hunk header.
// Format: @@ -l,s +r,s @@ optional text
func parseHunkHeader(line string) (left, right int) {
	// Find the @@ markers.
	parts := strings.SplitN(line, "@@", 3)
	if len(parts) < 2 {
		return 0, 0
	}
	inner := strings.TrimSpace(parts[1])
	fields := strings.Fields(inner)
	if len(fields) < 2 {
		return 0, 0
	}

	// First field is -l,s
	leftPart := strings.TrimPrefix(fields[0], "-")
	rightPart := strings.TrimPrefix(fields[1], "+")

	// Parse left start line.
	if n, err := parseInt(strings.SplitN(leftPart, ",", 2)[0]); err == nil {
		left = n
	}
	// Parse right start line.
	if n, err := parseInt(strings.SplitN(rightPart, ",", 2)[0]); err == nil {
		right = n
	}

	// Return 0-based offset? No — diff line numbers are 1-based from the hunk,
	// and we increment before emitting. So return one less.
	if left > 0 {
		left--
	}
	if right > 0 {
		right--
	}

	return left, right
}

func parseInt(s string) (int, error) {
	n := 0
	if s == "" {
		return 0, fmt.Errorf("empty string")
	}
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return 0, fmt.Errorf("not a number: %s", s)
		}
		n = n*10 + int(ch-'0')
	}
	return n, nil
}
