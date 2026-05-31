package keysym

// Key name constants returned by Lookup for functional and modifier keys.
const (
	KeyBackspace    = "Backspace"
	KeyDelete       = "Delete"
	KeyHome         = "Home"
	KeyEnd          = "End"
	KeyArrowLeft    = "ArrowLeft"
	KeyArrowRight   = "ArrowRight"
	KeyArrowUp      = "ArrowUp"
	KeyArrowDown    = "ArrowDown"
	KeyTab          = "Tab"
	KeyEnter        = "Enter"
	KeyEscape       = "Escape"
	KeyShiftLeft    = "ShiftLeft"
	KeyShiftRight   = "ShiftRight"
	KeyControlLeft  = "ControlLeft"
	KeyControlRight = "ControlRight"
	KeyAltLeft      = "AltLeft"
	KeyAltRight     = "AltRight"
	KeyMetaLeft     = "MetaLeft"
	KeyMetaRight    = "MetaRight"
	KeySpace        = "Space"
)

// Lookup returns the rune and key name for the given X11 keycode and
// modifier bitmask.
//
// Modifier constants are defined in toolkit/core (ShiftMask, CtrlMask, etc.)
// and are passed via the modifiers parameter.
//
// If the keycode is unmapped the returned rune is zero and the key name
// is "Unknown".
func Lookup(keycode uint, modifiers uint16) (rune, string) {
	e, ok := mapping[keycode]
	if !ok {
		return 0, "Unknown"
	}

	r := e.baseRune
	if r != 0 && modifiers&shiftMask != 0 && modifiers&ctrlMask == 0 {
		// Shift uppercases printable runes unless Ctrl is also held.
		r = toUpper(r)
	}

	return r, e.keyName
}

// --- modifier bitmasks (must match toolkit/core constants) ----------------

const (
	shiftMask uint16 = 1 << iota
	ctrlMask
	altMask
	metaMask
)

// --- lookup entry ---------------------------------------------------------

type entry struct {
	baseRune rune
	keyName  string
}

// --- mapping --------------------------------------------------------------

var mapping = map[uint]entry{
	// ---- letter keys (lowercase base) ----
	24: {'q', "q"},
	25: {'w', "w"},
	26: {'e', "e"},
	27: {'r', "r"},
	28: {'t', "t"},
	29: {'y', "y"},
	30: {'u', "u"},
	31: {'i', "i"},
	32: {'o', "o"},
	33: {'p', "p"},
	38: {'a', "a"},
	39: {'s', "s"},
	40: {'d', "d"},
	41: {'f', "f"},
	42: {'g', "g"},
	43: {'h', "h"},
	44: {'j', "j"},
	45: {'k', "k"},
	46: {'l', "l"},
	52: {'z', "z"},
	53: {'x', "x"},
	54: {'c', "c"},
	55: {'v', "v"},
	56: {'b', "b"},
	57: {'n', "n"},
	58: {'m', "m"},

	// ---- number keys ----
	10: {'1', "1"},
	11: {'2', "2"},
	12: {'3', "3"},
	13: {'4', "4"},
	14: {'5', "5"},
	15: {'6', "6"},
	16: {'7', "7"},
	17: {'8', "8"},
	18: {'9', "9"},
	19: {'0', "0"},

	// ---- punctuation ----
	20: {'-', "-"},
	21: {'=', "="},
	34: {'[', "["},
	35: {']', "]"},
	47: {';', ";"},
	48: {'\'', "'"},
	49: {'`', "`"},
	51: {'\\', "\\"},
	59: {',', ","},
	60: {'.', "."},
	61: {'/', "/"},

	// ---- space ----
	65: {' ', KeySpace},

	// ---- functional keys ----
	9:   {0, KeyEscape},
	22:  {0, KeyBackspace},
	23:  {0, KeyTab},
	36:  {0, KeyEnter},
	110: {0, KeyHome},
	115: {0, KeyEnd},
	119: {0, KeyDelete},
	111: {0, KeyArrowUp},
	116: {0, KeyArrowDown},
	113: {0, KeyArrowLeft},
	114: {0, KeyArrowRight},

	// ---- modifier keys ----
	37:  {0, KeyControlLeft},
	105: {0, KeyControlRight},
	50:  {0, KeyShiftLeft},
	62:  {0, KeyShiftRight},
	64:  {0, KeyAltLeft},
	108: {0, KeyAltRight},
	133: {0, KeyMetaLeft},
	134: {0, KeyMetaRight},
}

// toUpper returns the uppercase equivalent of a lowercase ASCII rune.
// Non‑lowercase or non‑ASCII runes are returned unchanged.
func toUpper(r rune) rune {
	if r >= 'a' && r <= 'z' {
		return r - 32
	}
	return r
}
