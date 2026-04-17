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
			name:     "modern theme resolves to modern config",
			theme:    "modern",
			expected: "config/themes/modern.toml",
		},
		{
			name:     "minimalist theme resolves to minimalist config",
			theme:    "minimalist",
			expected: "config/themes/minimalist.toml",
		},
		{
			name:     "random theme resolves to random config",
			theme:    "random",
			expected: "config/themes/random.toml",
		},
		{
			name:     "obsidian theme resolves to obsidian config",
			theme:    "obsidian",
			expected: "config/themes/obsidian.toml",
		},
		{
			name:     "steel theme resolves to steel config",
			theme:    "steel",
			expected: "config/themes/steel.toml",
		},
		{
			name:     "ember theme resolves to ember config",
			theme:    "ember",
			expected: "config/themes/ember.toml",
		},
		{
			name:       "config overrides theme",
			configPath: "custom/config.toml",
			theme:      "modern",
			expected:   "custom/config.toml",
		},
		{
			name:    "invalid theme returns error",
			theme:   "nope",
			wantErr: true,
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
