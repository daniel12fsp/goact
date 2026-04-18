package main

import "testing"

func TestResolveConfigPath(t *testing.T) {
	tests := []struct {
		name       string
		configPath string
		theme      string
		expected   string
		wantErr    bool
	}{
		{
			name:     "default path when no flags set",
			expected: "config/default.toml",
		},
		{
			name:     "theme path is used directly",
			theme:    "config/themes/modern.toml",
			expected: "config/themes/modern.toml",
		},
		{
			name:     "theme path is trimmed",
			theme:    "  config/themes/minimalist.toml  ",
			expected: "config/themes/minimalist.toml",
		},
		{
			name:       "config overrides theme",
			configPath: "custom/config.toml",
			theme:      "config/themes/modern.toml",
			expected:   "custom/config.toml",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resolveConfigPath(tt.configPath, tt.theme)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("resolveConfigPath() returned error: %v", err)
			}
			if got != tt.expected {
				t.Fatalf("resolveConfigPath() = %q, want %q", got, tt.expected)
			}
		})
	}
}
