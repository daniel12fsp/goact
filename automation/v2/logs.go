package v2

import "strings"

func (s *Session) ReadLogs(filter LogFilter) ([]LogEntry, error) {
	var out []LogEntry
	for _, e := range s.logs {
		if filter.Severity != "" && e.Severity != filter.Severity {
			continue
		}
		if filter.Contains != "" && !strings.Contains(e.Message, filter.Contains) {
			continue
		}
		out = append(out, e)
	}
	return out, nil
}
