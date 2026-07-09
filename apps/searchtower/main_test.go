package main

import "testing"

func TestIsEnvTruthy(t *testing.T) {
	t.Parallel()
	tests := []struct {
		value string
		want  bool
	}{
		{value: "1", want: true},
		{value: "true", want: true},
		{value: "TRUE", want: true},
		{value: "True", want: true},
		{value: "", want: false},
		{value: "0", want: false},
		{value: "false", want: false},
	}
	for _, tt := range tests {
		if got := isEnvTruthy(tt.value); got != tt.want {
			t.Fatalf("isEnvTruthy(%q) = %v, want %v", tt.value, got, tt.want)
		}
	}
}
