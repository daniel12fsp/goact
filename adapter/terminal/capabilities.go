// Package terminal defines capability limits for terminal-based rendering.
//
// Terminal capabilities go beyond the core Capabilities struct by
// specifying concrete cell-grid dimensions, color depth, and input
// limits that are specific to terminal emulators.
package terminal

// ColorDepth enumerates the color support level of a terminal.
type ColorDepth int

const (
	// ColorNone indicates no color support (monochrome).
	ColorNone ColorDepth = iota
	// Color16 indicates 16-color ANSI support (4-bit).
	Color16
	// Color256 indicates 256-color support (8-bit).
	Color256
	// ColorTrue indicates 24-bit true color support.
	ColorTrue
)

// Grid describes the cell-based dimensions of a terminal.
type Grid struct {
	// Rows is the number of visible text rows.
	Rows int
	// Cols is the number of visible text columns.
	Cols int
}

// InputLimit describes what input the terminal supports.
type InputLimit struct {
	// Keyboard reports whether the terminal supports keyboard input.
	Keyboard bool
	// Mouse reports whether the terminal supports mouse events (SGR, X10, etc.).
	Mouse bool
	// BracketedPaste reports whether the terminal supports bracketed paste mode.
	BracketedPaste bool
	// FocusEvents reports whether the terminal reports focus in/out events.
	FocusEvents bool
}

// Profile describes the full capability limits of a terminal emulator.
type Profile struct {
	// Name identifies the terminal profile (e.g. "xterm-256color", "kitty").
	Name string

	// Grid is the cell dimensions.
	Grid Grid

	// Color is the maximum color depth supported.
	Color ColorDepth

	// Input describes supported input features.
	Input InputLimit
}

// Default returns a baseline terminal profile with modern terminal assumptions:
// 80x24 grid, 256-color support, keyboard and mouse input, no bracketed paste.
func Default() Profile {
	return Profile{
		Name:  "default",
		Grid:  Grid{Rows: 24, Cols: 80},
		Color: Color256,
		Input: InputLimit{
			Keyboard: true,
			Mouse:    true,
		},
	}
}

// Modern returns a profile for a feature-rich terminal (kitty, wezterm, etc.).
// It assumes 80x24 grid, true color, and full input support.
func Modern() Profile {
	return Profile{
		Name:  "modern",
		Grid:  Grid{Rows: 24, Cols: 80},
		Color: ColorTrue,
		Input: InputLimit{
			Keyboard:       true,
			Mouse:          true,
			BracketedPaste: true,
			FocusEvents:    true,
		},
	}
}

// Simple returns a profile for a minimal terminal (serial console, TTY, etc.).
// It assumes 80x24 grid, 16-color, and keyboard-only input.
func Simple() Profile {
	return Profile{
		Name:  "simple",
		Grid:  Grid{Rows: 24, Cols: 80},
		Color: Color16,
		Input: InputLimit{
			Keyboard: true,
		},
	}
}
