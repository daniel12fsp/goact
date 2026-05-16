package report

// Finding is a normalized verification issue (lint/build/test/etc).
type Finding struct {
	Step    string `json:"step"`
	Kind    string `json:"kind"` // lint|build|test|gofmt|boundary|coverage|integration|parser
	File    string `json:"file"`
	Line    int    `json:"line,omitempty"`
	Column  int    `json:"column,omitempty"`
	Message string `json:"message"`

	Package string `json:"package,omitempty"`
	Test    string `json:"test,omitempty"`
	Subtest string `json:"subtest,omitempty"`

	Rerun string `json:"rerun,omitempty"`
}

// ParsedResult is the normalized output of a parser for a single task.
type ParsedResult struct {
	Findings      []Finding      `json:"findings"`
	RerunCommands []string       `json:"rerunCommands,omitempty"`
	Meta          map[string]any `json:"meta,omitempty"`
}
