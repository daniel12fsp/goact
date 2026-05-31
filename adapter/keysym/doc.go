// Package keysym provides a pure-Go mapping from X11 keycode plus modifier
// state to a rune and key name string.
//
// The mapping is a static table based on a standard US QWERTY layout.
// Callers (typically an X11 adapter) provide the raw keycode and the
// current modifier bitmask.  Lookup returns the appropriate rune
// (zero for non‑printable keys) and a descriptive key name
// ("Unknown" for unmapped codes).
//
// Modifier handling
//
//   - Shift: uppercases printable letters and produces the shifted
//     punctuation character for number‑row keys.
//   - Ctrl: suppresses case‑shifting so the base (lowercase) rune is
//     returned regardless of Shift state.
//   - Alt / Meta: do not affect the returned rune.
//
// The key name is always the unshifted identifier (e.g. "a" for the
// 'a' key, "1" for the '1' key) for printable keys and a descriptive
// string for functional keys.
package keysym
