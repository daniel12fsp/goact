package microphone

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// ActivitySource reports whether the default microphone is being captured.
// This is recording activity, not a measurement of signal amplitude.
type ActivitySource interface {
	Recording(context.Context) (bool, error)
}

type systemActivitySource struct {
	output func(context.Context, ...string) ([]byte, error)
}

func newSystemActivitySource() ActivitySource {
	return systemActivitySource{output: func(ctx context.Context, args ...string) ([]byte, error) {
		return exec.CommandContext(ctx, "pactl", args...).Output()
	}}
}

func (s systemActivitySource) Recording(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	name, err := s.output(ctx, "get-default-source")
	if err != nil {
		return false, fmt.Errorf("bar/microphone: default source: %w", err)
	}
	data, err := s.output(ctx, "--format=json", "list", "sources")
	if err != nil {
		return false, fmt.Errorf("bar/microphone: source activity: %w", err)
	}
	var sources []struct {
		Name  string `json:"name"`
		State string `json:"state"`
	}
	if err := json.Unmarshal(data, &sources); err != nil {
		return false, fmt.Errorf("bar/microphone: decode source activity: %w", err)
	}
	for _, source := range sources {
		if source.Name == strings.TrimSpace(string(name)) {
			return source.State == "RUNNING", nil
		}
	}
	return false, nil
}

// WithActivitySource injects recording activity independently of microphone gain.
func WithActivitySource(source ActivitySource) Option {
	return func(m *Module) { m.activitySource = source }
}
