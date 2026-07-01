package app

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"

	"toolkit/core"
	"toolkit/ferror"
)

// shortAction mirrors one entry of short's --enumerate-actions-json output.
type shortAction struct {
	Name        string        `json:"name"`
	Type        string        `json:"type"`
	Description string        `json:"description,omitempty"`
	TOMLPath    string        `json:"toml_path,omitempty"`
	Options     []shortOption `json:"options,omitempty"`
	Error       string        `json:"error,omitempty"`
}

// shortOption mirrors one option of a short action.
type shortOption struct {
	Flag        string `json:"flag"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	Required    bool   `json:"required"`
	Default     string `json:"default,omitempty"`
	Description string `json:"description,omitempty"`
	Exists      bool   `json:"exists,omitempty"`
	Min         *int   `json:"min,omitempty"`
	Max         *int   `json:"max,omitempty"`
}

// shortDoc is the top-level shape of --enumerate-actions-json.
type shortDoc struct {
	Actions []shortAction `json:"actions"`
}

// shortRunFlags is the dry-run flag name short treats as a global,
// CLI-level switch (stripped before toml flag parsing). It must be emitted
// standalone, never as --dry-run <value>.
const shortDryRunFlag = "dry-run"

// ShortMode provides short extension commands as searchtower entries.
//
// The short binary MUST be invoked with its project root as the working
// directory because discovery walks a relative "extensions" dir.
type ShortMode struct {
	dir        string
	enumerate  func() ([]shortAction, error)
	runCommand func(args []string, dryRun bool) ([]byte, error)

	cached  bool
	actions []shortAction
}

// NewShortMode creates a short mode that shells out to ./short inside dir.
func NewShortMode(dir string) *ShortMode {
	m := &ShortMode{dir: dir}
	m.enumerate = m.defaultEnumerate
	m.runCommand = m.defaultRun
	return m
}

// Name returns "short".
func (m *ShortMode) Name() string { return "short" }

// Entries returns a single group entry that drills into the short action
// list. Enumerate errors are emitted via core.EmitError and the mode
// returns no entries rather than an error, so a failing short install
// never makes the whole tower unusable. The individual actions are
// exposed via actionEntries() for the drill-in list.
func (m *ShortMode) Entries() ([]Entry, error) {
	if !m.cached {
		actions, err := m.enumerate()
		if err != nil {
			core.EmitError("searchtower short enumerate", &ferror.FrameError{
				Op:       "enumerate short actions",
				Cause:    err,
				Input:    m.dir,
				Severity: ferror.SevWarn,
				Source:   sourceName,
			})
		}
		m.actions = actions
		m.cached = true
	}
	if len(m.actions) == 0 {
		return nil, nil
	}
	return []Entry{{
		ID:    "short",
		Label: "short",
		Meta:  "TOML command runner",
		Kind:  kindShortGroup,
		Badge: "miniapp",
	}}, nil
}

// actionEntries returns the discovered short actions as selectable entries.
// Returns nil if enumerate failed or has not been cached.
func (m *ShortMode) actionEntries() []Entry {
	if !m.cached {
		if _, err := m.Entries(); err != nil {
			return nil
		}
	}
	return buildShortEntries(m.actions)
}

// Execute is a no-op: the tower routes short entries to the parameter
// editor instead of executing them. It exists only to satisfy the Mode
// contract; it must never be reached for a short entry.
func (m *ShortMode) Execute(_ Entry) error { return nil }

// options returns the options for the named action, or nil if unknown.
func (m *ShortMode) options(name string) []shortOption {
	for _, a := range m.actions {
		if a.Name == name {
			return a.Options
		}
	}
	return nil
}

// RunShort executes a short action with the given user values.
// dryRun=true captures stdout+stderr and returns it for the output view;
// dryRun=false launches the command fire-and-forget and returns "".
func (m *ShortMode) RunShort(name string, opts []shortOption, values map[string]string, dryRun bool) (string, error) {
	args := buildShortArgs(name, opts, values)
	out, err := m.runCommand(args, dryRun)
	if err != nil {
		return "", err
	}
	if dryRun {
		return string(out), nil
	}
	return "", nil
}

// defaultEnumerate runs ./short --enumerate-actions-json in m.dir.
func (m *ShortMode) defaultEnumerate() ([]shortAction, error) {
	cmd := exec.Command("./short", "--enumerate-actions-json")
	cmd.Dir = m.dir
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("run ./short: %w", err)
	}
	var doc shortDoc
	if err := json.Unmarshal(out, &doc); err != nil {
		return nil, fmt.Errorf("parse enumerate output: %w", err)
	}
	return doc.Actions, nil
}

// defaultRun runs ./short with args in m.dir.
func (m *ShortMode) defaultRun(args []string, dryRun bool) ([]byte, error) {
	cmd := exec.Command("./short", args...)
	cmd.Dir = m.dir
	if dryRun {
		return cmd.CombinedOutput()
	}
	return nil, cmd.Start()
}

// buildShortEntries converts short actions into searchtower entries. The
// label is "name - description" so fuzzy filtering matches on both.
func buildShortEntries(actions []shortAction) []Entry {
	if len(actions) == 0 {
		return nil
	}
	entries := make([]Entry, 0, len(actions))
	for _, a := range actions {
		label := a.Name
		if a.Description != "" {
			label = a.Name + " - " + a.Description
		}
		entries = append(entries, Entry{
			ID:    a.Name,
			Label: label,
			Meta:  "",
			Icon:  "",
			Kind:  kindShort,
		})
	}
	return entries
}

// buildShortArgs builds the argv passed to ./short from the user values.
// Rules (verified against short's CLI/params contract):
//   - argv[0] is the action name.
//   - dry-run, when truthy, is emitted standalone: --dry-run (it is stripped
//     by short before toml flag parsing; a trailing value would corrupt it).
//   - every other option is emitted as --name <value>, in canonical order.
//   - bool toml options are emitted with their value (--name true|false) so
//     short's parseFlags can pair them.
//   - empty or missing values are omitted; required-check happens upstream.
func buildShortArgs(name string, opts []shortOption, values map[string]string) []string {
	args := []string{name}

	if isTruthyBool(values[shortDryRunFlag]) {
		args = append(args, "--"+shortDryRunFlag)
	}

	for _, o := range opts {
		if o.Name == shortDryRunFlag {
			continue
		}
		val, ok := values[o.Name]
		if !ok || val == "" {
			continue
		}
		args = append(args, "--"+o.Name, val)
	}
	return args
}

// isTruthyBool reports whether s is one of short's accepted true values.
func isTruthyBool(s string) bool {
	switch s {
	case "true", "1":
		return true
	default:
		return false
	}
}

// optionDefault returns the default value for an option, or "" if none.
// Used to prefill editor fields.
func optionDefault(o shortOption) string {
	return o.Default
}

// joinShortLines splits captured output into display lines.
func joinShortLines(out string) []string {
	out = strings.TrimRight(out, "\n")
	if out == "" {
		return nil
	}
	return strings.Split(out, "\n")
}
