package main

import "ui_toolkit_root/verify/parsers"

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
}
