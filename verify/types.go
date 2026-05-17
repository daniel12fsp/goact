package main

import "ui_toolkit_root/verify/parsers"

type phase struct {
	Name      string
	Tasks     []task
	Parallel  bool
	DependsOn []string // phase names that must complete before this phase
}

type task struct {
	Step string // stable id used for file names
	Name string // human name
	Dir  string

	Command []string
	Env     []string

	Parser parsers.Parser

	// If true, any parsed findings make the task fail (even if the command exit code is 0).
	FailOnFindings bool

	// If false, findings are informational and do not fail the run.
	Enabled bool

	// If set, transforms stdout before writing the raw log file.
	// The parser still sees the original, unfiltered stdout.
	StdoutFilter func([]byte) []byte

	// SkipTaskTimeout disables the task-level context timeout for this task.
	// Use when the command has its own timeout (e.g., go test -timeout) and the
	// task-level wrapper would race with it and preempt cleanup.
	SkipTaskTimeout bool
}
