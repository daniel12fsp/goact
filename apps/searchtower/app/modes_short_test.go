package app

import (
	"errors"
	"testing"
)

func TestBuildShortEntries(t *testing.T) {
	actions := []shortAction{
		{Name: "timestamp", Description: "Print a timestamp"},
		{Name: "bare"},
	}
	entries := buildShortEntries(actions)
	if len(entries) != 2 {
		t.Fatalf("got %d entries, want 2", len(entries))
	}
	if entries[0].Label != "timestamp - Print a timestamp" {
		t.Errorf("entry0 label = %q", entries[0].Label)
	}
	if entries[0].ID != "timestamp" {
		t.Errorf("entry0 id = %q", entries[0].ID)
	}
	if entries[0].Kind != kindShort {
		t.Errorf("entry0 kind = %q, want %q", entries[0].Kind, kindShort)
	}
	if entries[1].Label != "bare" {
		t.Errorf("entry1 label = %q, want bare (no description)", entries[1].Label)
	}
}

func TestBuildShortEntriesEmpty(t *testing.T) {
	if got := buildShortEntries(nil); got != nil {
		t.Errorf("got %v, want nil", got)
	}
}

func TestBuildShortArgs(t *testing.T) {
	opts := []shortOption{
		{Name: "format", Flag: "--format", Type: "string", Default: "%Y%m%d_%H%M%S"},
		{Name: "utc", Flag: "--utc", Type: "bool", Default: "false"},
		{Name: "when", Flag: "--when", Type: "string", Default: "now"},
		{Name: "dry-run", Flag: "--dry-run", Type: "bool"},
	}

	tests := []struct {
		name   string
		action string
		opts   []shortOption
		values map[string]string
		want   []string
	}{
		{
			name:   "defaults only, no dry-run",
			action: "timestamp",
			opts:   opts,
			values: map[string]string{
				"format":  "%Y%m%d_%H%M%S",
				"utc":     "false",
				"when":    "now",
				"dry-run": "false",
			},
			want: []string{"timestamp", "--format", "%Y%m%d_%H%M%S", "--utc", "false", "--when", "now"},
		},
		{
			name:   "dry-run true is standalone",
			action: "timestamp",
			opts:   opts,
			values: map[string]string{
				"format":  "%Y%m%d_%H%M%S",
				"utc":     "true",
				"when":    "now",
				"dry-run": "true",
			},
			want: []string{"timestamp", "--dry-run", "--format", "%Y%m%d_%H%M%S", "--utc", "true", "--when", "now"},
		},
		{
			name:   "empty values omitted",
			action: "timestamp",
			opts:   opts,
			values: map[string]string{
				"format":  "",
				"utc":     "",
				"when":    "tomorrow",
				"dry-run": "false",
			},
			want: []string{"timestamp", "--when", "tomorrow"},
		},
		{
			name:   "no options",
			action: "display/three-monitors",
			opts:   []shortOption{{Name: "dry-run", Flag: "--dry-run", Type: "bool"}},
			values: map[string]string{"dry-run": "false"},
			want:   []string{"display/three-monitors"},
		},
		{
			name:   "dry-run shorthand 1 counts as true",
			action: "x",
			opts:   opts,
			values: map[string]string{"dry-run": "1"},
			want:   []string{"x", "--dry-run"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := buildShortArgs(tc.action, tc.opts, tc.values)
			if !equalStrings(got, tc.want) {
				t.Errorf("buildShortArgs =\n  got  %v\n  want %v", got, tc.want)
			}
		})
	}
}

func TestShortModeEntriesCachesAndStubsEnumerate(t *testing.T) {
	calls := 0
	m := &ShortMode{
		dir: "/tmp/unused",
		enumerate: func() ([]shortAction, error) {
			calls++
			return []shortAction{
				{Name: "timestamp", Description: "ts", Options: []shortOption{{Name: "format", Flag: "--format"}}},
			}, nil
		},
	}
	m.runCommand = m.defaultRun

	first, err := m.Entries()
	if err != nil {
		t.Fatalf("Entries error: %v", err)
	}
	second, _ := m.Entries()
	if calls != 1 {
		t.Errorf("enumerate called %d times, want 1 (cached)", calls)
	}
	// Entries returns a single drill-in group entry, not the actions.
	if len(first) != 1 || first[0].Kind != kindShortGroup || first[0].ID != "short" {
		t.Errorf("group entry = %+v", first)
	}
	if len(first) == 1 && first[0].Badge != "miniapp" {
		t.Errorf("group badge = %q, want miniapp", first[0].Badge)
	}
	if len(second) != len(first) {
		t.Errorf("cache returned different length")
	}
	// The actions themselves are exposed via actionEntries.
	actions := m.actionEntries()
	if len(actions) != 1 || actions[0].Kind != kindShort || actions[0].ID != "timestamp" {
		t.Errorf("actionEntries = %+v", actions)
	}
	if opts := m.options("timestamp"); len(opts) != 1 || opts[0].Name != "format" {
		t.Errorf("Options(timestamp) = %+v", opts)
	}
	if opts := m.options("unknown"); opts != nil {
		t.Errorf("Options(unknown) = %+v, want nil", opts)
	}
}

func TestShortModeEntriesEnumerateErrorReturnsNilNoError(t *testing.T) {
	m := &ShortMode{
		dir: "/tmp/unused",
		enumerate: func() ([]shortAction, error) {
			return nil, errors.New("boom")
		},
	}
	m.runCommand = m.defaultRun

	entries, err := m.Entries()
	if err != nil {
		t.Errorf("Entries must not propagate error; got %v", err)
	}
	if entries != nil {
		t.Errorf("Entries must be nil on error; got %v", entries)
	}
}

func TestIsTruthyBool(t *testing.T) {
	cases := map[string]bool{
		"true": true, "1": true,
		"false": false, "0": false, "": false, "yes": false,
	}
	for in, want := range cases {
		if got := isTruthyBool(in); got != want {
			t.Errorf("isTruthyBool(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestJoinShortLines(t *testing.T) {
	if got := joinShortLines(""); got != nil {
		t.Errorf("empty -> nil, got %v", got)
	}
	if got := joinShortLines("a\nb\n"); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Errorf("got %v", got)
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
