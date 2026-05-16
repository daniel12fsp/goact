package parsers

import "ui_toolkit_root/verify/report"

// TaskInfo is minimal task context passed to parsers.
type TaskInfo struct {
	Step string
	Dir  string
}

// Parser turns raw stdout/stderr into a normalized ParsedResult.
type Parser interface {
	Name() string
	Parse(t TaskInfo, stdout []byte, stderr []byte) (report.ParsedResult, error)
}
