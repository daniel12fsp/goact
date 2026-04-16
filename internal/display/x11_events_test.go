package display

import (
	"errors"
	"testing"
)

func TestIsTerminalX11EventError(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		expects bool
	}{
		{
			name:    "closed network connection is terminal",
			err:     errors.New("read unix: use of closed network connection"),
			expects: true,
		},
		{
			name:    "broken pipe is terminal",
			err:     errors.New("write: broken pipe"),
			expects: true,
		},
		{
			name:    "timeout is transient",
			err:     errors.New("i/o timeout"),
			expects: false,
		},
		{
			name:    "nil is not terminal",
			err:     nil,
			expects: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isTerminalX11EventError(tt.err)
			if got != tt.expects {
				t.Fatalf("isTerminalX11EventError() = %v, want %v", got, tt.expects)
			}
		})
	}
}
