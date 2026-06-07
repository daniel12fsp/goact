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

// DiffStatus classifies the overall comparison result.
type DiffStatus int

const (
	// DiffStatusChanged indicates the files differ (default).
	DiffStatusChanged DiffStatus = iota
	// DiffStatusIdentical indicates the files have identical content.
	DiffStatusIdentical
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
	// DiffModified is a line that exists in both files but with changes.
	// ModifiedSpan fields carry intra-line detail.
	DiffModified
	// DiffHeader is a diff header line (---, +++, @@).
	DiffHeader
)

// ModifyKind tags a character span inside a modified line.
type ModifyKind int

const (
	KindSame ModifyKind = iota
	KindOld
	KindNew
)

// ModifiedSpan is a contiguous run of tokens within a modified line
// that is either unchanged, old-only, or new-only.
type ModifiedSpan struct {
	Text string
	Kind ModifyKind
}

// DiffLine represents one line in a side-by-side diff view.
type DiffLine struct {
	Op          DiffOp
	LeftLineNo  int // 1-based; 0 if no left-side line (added lines)
	RightLineNo int // 1-based; 0 if no right-side line (removed lines)
	LeftText    string
	RightText   string
	// LeftSpans / RightSpans carry intra-line token breakdown for DiffModified lines.
	LeftSpans  []ModifiedSpan
	RightSpans []ModifiedSpan
}

// DiffResult holds the complete diff output for two files.
type DiffResult struct {
	LeftFile  string
	RightFile string
	Lines     []DiffLine
	Status    DiffStatus
}

// NextChunkLine returns the index of the first diff line (non-context) at or
// after start+1. Returns start if no more chunks exist.
func (r *DiffResult) NextChunkLine(start int) int {
	for i := start + 1; i < len(r.Lines); i++ {
		if r.Lines[i].Op != DiffContext {
			return i
		}
	}
	return start
}

// PrevChunkLine returns the index of the first diff line (non-context) at or
// before start-1. Returns start if no previous chunks exist.
func (r *DiffResult) PrevChunkLine(start int) int {
	for i := start - 1; i >= 0; i-- {
		if r.Lines[i].Op != DiffContext {
			return i
		}
	}
	return start
}

// FirstChunkLine returns the index of the first diff line (non-context),
// searching from start forward. Returns start if no chunks exist.
func (r *DiffResult) FirstChunkLine(start int) int {
	for i := start; i < len(r.Lines); i++ {
		if r.Lines[i].Op != DiffContext {
			return i
		}
	}
	return start
}

// LastChunkLine returns the index of the last diff line (non-context),
// searching from start backward. Returns start if no chunks exist.
func (r *DiffResult) LastChunkLine(start int) int {
	for i := start; i >= 0; i-- {
		if r.Lines[i].Op != DiffContext {
			return i
		}
	}
	return start
}

// DiffEngine computes diffs between two files or directories.
type DiffEngine interface {
	Diff(leftPath, rightPath string) (*DiffResult, error)
	DiffDirs(leftDir, rightDir string) (*DiffResult, error)
	// DiffBuffers computes a diff from in-memory line buffers.
	DiffBuffers(left, right []string) (*DiffResult, error)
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

	return diffLines(leftLines, rightLines, leftPath, rightPath), nil
}

// DiffBuffers computes a diff from in-memory line buffers.
func (e *goDifflibEngine) DiffBuffers(left, right []string) (*DiffResult, error) {
	return diffLines(left, right, "left", "right"), nil
}

// diffLines computes a diff between two line slices.
func diffLines(leftLines, rightLines []string, leftName, rightName string) *DiffResult {
	// Fast path: identical buffers produce no hunks — populate context lines directly.
	if identicalBuffers(leftLines, rightLines) {
		lines := make([]DiffLine, len(leftLines))
		for i := range leftLines {
			lines[i] = DiffLine{
				Op:          DiffContext,
				LeftLineNo:  i + 1,
				RightLineNo: i + 1,
				LeftText:    leftLines[i],
				RightText:   rightLines[i],
			}
		}
		return &DiffResult{
			LeftFile:  leftName,
			RightFile: rightName,
			Lines:     lines,
			Status:    DiffStatusIdentical,
		}
	}

	diff := difflib.UnifiedDiff{
		A:        leftLines,
		FromFile: leftName,
		B:        rightLines,
		ToFile:   rightName,
		Context:  3,
	}

	var buf bytes.Buffer
	if err := difflib.WriteUnifiedDiff(&buf, diff); err != nil {
		return &DiffResult{
			LeftFile:  leftName,
			RightFile: rightName,
			Lines:     nil,
		}
	}

	raw := parseUnifiedDiff(buf.String())
	merged := detectModified(raw)
	filtered := stripDiffMeta(merged)
	return &DiffResult{
		LeftFile:  leftName,
		RightFile: rightName,
		Lines:     filtered,
	}
}

// stripDiffMeta removes unified-diff metadata lines (---, +++, @@)
// and trailing blank context lines so the display matches Meld.
func stripDiffMeta(lines []DiffLine) []DiffLine {
	// Drop leading/trailing header lines and empty trailing lines.
	out := make([]DiffLine, 0, len(lines))
	for _, l := range lines {
		if l.Op == DiffHeader {
			continue
		}
		out = append(out, l)
	}
	// Trim trailing empty context lines.
	for len(out) > 0 && out[len(out)-1].Op == DiffContext &&
		out[len(out)-1].LeftText == "" && out[len(out)-1].RightText == "" {
		out = out[:len(out)-1]
	}
	return out
}

// detectModified walks raw diff lines and merges adjacent removed+added
// pairs that look like edits of the same line into DiffModified lines
// with intra-line token diffs.
func detectModified(raw []DiffLine) []DiffLine {
	if len(raw) == 0 {
		return raw
	}

	out := make([]DiffLine, 0, len(raw))
	i := 0
	for i < len(raw) {
		dl := raw[i]
		if dl.Op == DiffRemoved && i+1 < len(raw) && raw[i+1].Op == DiffAdded {
			// Merge into modified.
			next := raw[i+1]
			leftS, rightS := computeModifiedLine(dl.LeftText, next.RightText)
			out = append(out, DiffLine{
				Op:          DiffModified,
				LeftLineNo:  dl.LeftLineNo,
				RightLineNo: next.RightLineNo,
				LeftText:    dl.LeftText,
				RightText:   next.RightText,
				LeftSpans:   leftS,
				RightSpans:  rightS,
			})
			i += 2
			continue
		}
		out = append(out, dl)
		i++
	}
	return out
}

// tokenize splits a string into word+whitespace tokens.
func tokenize(s string) []string {
	if s == "" {
		return nil
	}
	var tokens []string
	start := 0
	inWord := false
	for i := 0; i < len(s); i++ {
		isSpace := s[i] == ' ' || s[i] == '\t'
		if isSpace == inWord {
			tokens = append(tokens, s[start:i])
			start = i
			inWord = !inWord
		}
	}
	tokens = append(tokens, s[start:])
	return tokens
}

// computeModifiedLine produces intra-line token spans for a modified
// line by computing the LCS of tokenised old and new text.
func computeModifiedLine(oldText, newText string) ([]ModifiedSpan, []ModifiedSpan) {
	oldToks := tokenize(oldText)
	newToks := tokenize(newText)

	oldInLCS := lcsTokenSet(oldToks, newToks)
	newInLCS := lcsTokenSet(newToks, oldToks)

	left := make([]ModifiedSpan, len(oldToks))
	for i, t := range oldToks {
		k := KindOld
		if oldInLCS[i] {
			k = KindSame
		}
		left[i] = ModifiedSpan{Text: t, Kind: k}
	}

	right := make([]ModifiedSpan, len(newToks))
	for i, t := range newToks {
		k := KindNew
		if newInLCS[i] {
			k = KindSame
		}
		right[i] = ModifiedSpan{Text: t, Kind: k}
	}

	return left, right
}

// lcsTokenSet returns a bool slice where true at index i means a[i]
// is part of the LCS with b.
func lcsTokenSet(a, b []string) []bool {
	m, n := len(a), len(b)
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}
	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			switch {
			case a[i-1] == b[j-1]:
				dp[i][j] = dp[i-1][j-1] + 1
			case dp[i-1][j] >= dp[i][j-1]:
				dp[i][j] = dp[i-1][j]
			default:
				dp[i][j] = dp[i][j-1]
			}
		}
	}
	inLCS := make([]bool, m)
	i, j := m, n
	for i > 0 && j > 0 {
		switch {
		case a[i-1] == b[j-1]:
			inLCS[i-1] = true
			i--
			j--
		case dp[i-1][j] >= dp[i][j-1]:
			i--
		default:
			j--
		}
	}
	return inLCS
}

// --- Directory diff (unchanged) ---

// DiffDirs compares the directory listings of two directories.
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

// --- Helpers (unchanged except parseUnifiedDiff now public for tests) ---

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

func readLines(path string) ([]string, error) {
	//nolint:gosec // path comes from user file picker — intended use
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("file contains non-UTF8 data (possibly binary)")
	}
	return difflib.SplitLines(string(data)), nil
}

// ParseUnifiedDiff is exported for tests.
func ParseUnifiedDiff(text string) []DiffLine {
	return parseUnifiedDiff(text)
}

func parseUnifiedDiff(text string) []DiffLine {
	if text == "" {
		return nil
	}

	lines := strings.Split(text, "\n")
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

func parseHunkHeader(line string) (left, right int) {
	parts := strings.SplitN(line, "@@", 3)
	if len(parts) < 2 {
		return 0, 0
	}
	inner := strings.TrimSpace(parts[1])
	fields := strings.Fields(inner)
	if len(fields) < 2 {
		return 0, 0
	}

	leftPart := strings.TrimPrefix(fields[0], "-")
	rightPart := strings.TrimPrefix(fields[1], "+")

	if n, err := parseInt(strings.SplitN(leftPart, ",", 2)[0]); err == nil {
		left = n
	}
	if n, err := parseInt(strings.SplitN(rightPart, ",", 2)[0]); err == nil {
		right = n
	}

	if left > 0 {
		left--
	}
	if right > 0 {
		right--
	}

	return left, right
}

// identicalBuffers returns true when two line slices have identical content.
func identicalBuffers(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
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
