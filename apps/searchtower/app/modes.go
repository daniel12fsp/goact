package app

// Entry kind identifies which mode produced an entry and how the tower
// should route selection. Empty string is treated as "drun" (legacy).
const (
	kindDrun       = "drun"
	kindShort      = "short"
	kindShortGroup = "short-group"
	kindCalc       = "calc" // synthetic entry: arithmetic result, copies on execute
)

// sourceName identifies the searchtower component in emitted diagnostics.
const sourceName = "searchtower"

// Mode is a pluggable data source for the search tower.
// Each mode provides entries on demand and can execute a selected entry.
type Mode interface {
	// Name returns a short identifier for this mode (e.g. "drun", "run").
	Name() string

	// Entries returns all available entries for this mode.
	// Errors are logged and the mode is skipped silently for that frame.
	Entries() ([]Entry, error)

	// Execute runs the action associated with the selected entry.
	// Returns an error if execution fails.
	Execute(entry Entry) error
}

// ModeRegistry holds the active modes and tracks which one is selected.
type ModeRegistry struct {
	modes  []Mode
	active int
}

// NewModeRegistry creates a registry with the given modes.
// At least one mode must be provided.
func NewModeRegistry(modes ...Mode) *ModeRegistry {
	if len(modes) == 0 {
		// Fallback: at least one mode must exist.
		modes = []Mode{NewDrunMode()}
	}
	return &ModeRegistry{modes: modes, active: 0}
}

// Active returns the currently active mode.
func (r *ModeRegistry) Active() Mode {
	return r.modes[r.active]
}

// Entries returns all entries from all modes concatenated.
func (r *ModeRegistry) Entries() ([]Entry, error) {
	var all []Entry
	for _, m := range r.modes {
		entries, err := m.Entries()
		if err != nil {
			// Skip failing modes silently.
			continue
		}
		all = append(all, entries...)
	}
	return all, nil
}

// Execute runs Execute on each mode until one succeeds.
func (r *ModeRegistry) Execute(entry Entry) error {
	for _, m := range r.modes {
		if err := m.Execute(entry); err == nil {
			return nil
		}
	}
	return nil
}
