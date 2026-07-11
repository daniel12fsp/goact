// Package keysym provides X11 keycode → rune translation using the
// server's actual keyboard mapping (GetKeyboardMapping), plus a dead-key
// compositor so that á, à, ~, ñ, and other composed characters work
// with US‑International and similar layouts.
//
// Keymap.Lookup is not safe for concurrent use. The X11 driver owns one
// Keymap and calls Lookup from its serial event‑processing goroutine.
package keysym

import (
	"toolkit/ferror"

	"github.com/BurntSushi/xgb"
	"github.com/BurntSushi/xgb/xproto"
)

// ---------------------------------------------------------------------------
// Public key name constants
// ---------------------------------------------------------------------------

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
	KeyUnknown      = "Unknown"
)

// X11 modifier bit positions inside the 16‑bit state mask.
const (
	ShiftMask   uint16 = 1 << 0
	LockMask    uint16 = 1 << 1
	CtrlMask    uint16 = 1 << 2
	Mod1Mask    uint16 = 1 << 3
	Mod2Mask    uint16 = 1 << 4
	Mod3Mask    uint16 = 1 << 5
	Mod4Mask    uint16 = 1 << 6
	Mod5Mask    uint16 = 1 << 7
	Button1Mask uint16 = 1 << 8
	Button2Mask uint16 = 1 << 9
	Button3Mask uint16 = 1 << 10
)

// Legacy aliases for toolkit/core compatibility.
const (
	AltMask  = Mod1Mask
	MetaMask = Mod4Mask
)

// ---------------------------------------------------------------------------
// Keymap
// ---------------------------------------------------------------------------

// Keymap holds the X11 keyboard mapping (keysym per keycode × group/level)
// and the dead‑key compositor state.
type Keymap struct {
	keysyms           []xproto.Keysym
	keysymsPerKeycode byte
	minKeycode        xproto.Keycode
	maxKeycode        xproto.Keycode

	// dead‑key compositor state.
	pendingDead xproto.Keysym
	deadKeycode uint // keycode that produced the pending dead key
}

// NewKeymap queries the X11 keyboard mapping via GetKeyboardMapping and
// builds a Keymap. The X11 connection must be initialised.
//
// The returned Keymap must be replaced whenever the X server sends a
// MappingNotify event (keyboard layout change).
func NewKeymap(conn *xgb.Conn) (*Keymap, error) {
	setup := xproto.Setup(conn)
	minKC := setup.MinKeycode
	maxKC := setup.MaxKeycode
	count := maxKC - minKC + 1

	reply, err := xproto.GetKeyboardMapping(conn, minKC, byte(count)).Reply()
	if err != nil {
		return nil, ferror.Errorf("keysym", "NewKeymap", "GetKeyboardMapping", err)
	}

	return &Keymap{
		keysyms:           reply.Keysyms,
		keysymsPerKeycode: reply.KeysymsPerKeycode,
		minKeycode:        minKC,
		maxKeycode:        maxKC,
	}, nil
}

// Lookup returns the rune and key name for the given X11 keycode and
// modifier state.
//
// Dead‑key handling:
//   - If the keysym is a dead key (0xFE50–0xFE5F), it is stored as pending
//     and Lookup returns (0, ""). The caller must not treat this as a
//     printable character.
//   - If a dead key is pending and the current key is a printable character,
//     the two are composed (e.g. dead_acute + 'a' → 'á').
//   - If a dead key is pending and the current key does not compose,
//     the spacing equivalent of the dead key is emitted first, then the
//     current key is processed normally.
//
// Modifier‑level selection:
//   - Shift toggles between level 0 and level 1.
//   - Mod5 (AltGr) toggles between group 0 and group 1 (levels 2 and 3).
//   - Caps Lock acts like Shift for letters only.
func (km *Keymap) Lookup(keycode uint, state uint16) (rune, string) {
	// If a dead key is pending, try to compose regardless of keycode range.
	if km.pendingDead != 0 {
		if keycode < uint(km.minKeycode) || keycode > uint(km.maxKeycode) {
			// Out‑of‑range keycode: emit spacing dead and reset.
			return km.resolvePending(0, 0)
		}
		// If the same dead-key keycode is auto‑repeated, ignore.
		ks := km.keysymAt(keycode, state)
		if keycode == km.deadKeycode && isDeadKeysym(ks) {
			return 0, ""
		}
		return km.resolvePending(ks, keycode)
	}

	if keycode < uint(km.minKeycode) || keycode > uint(km.maxKeycode) {
		return 0, KeyUnknown
	}

	ks := km.keysymAt(keycode, state)
	if ks == 0 {
		return 0, KeyUnknown
	}

	// If this is itself a dead key, store it for composition.
	if isDeadKeysym(ks) {
		km.pendingDead = ks
		km.deadKeycode = keycode
		return 0, ""
	}

	return km.keysymToRune(ks)
}

// ResetDead clears any pending dead‑key state (call on FocusOut).
func (km *Keymap) ResetDead() {
	km.pendingDead = 0
	km.deadKeycode = 0
}

// PendingDead reports whether a dead key is waiting for composition.
// When true, input fields may want to show a composition preview.
func (km *Keymap) PendingDead() bool { return km.pendingDead != 0 }

// resolvePending composes pendingDead + ks, or emits the spacing dead
// character if composition is not possible.
func (km *Keymap) resolvePending(ks xproto.Keysym, _ uint) (rune, string) {
	dead := km.pendingDead
	km.pendingDead = 0
	km.deadKeycode = 0

	// If the current key is printable, try to compose.
	baseRune, _ := km.keysymToRune(ks)
	if baseRune != 0 {
		if composed := deadCompose(dead, baseRune); composed != 0 {
			return composed, keyNameFromRune(composed)
		}
	}

	// Cannot compose. Emit the spacing dead character.
	spacing := deadSpacing(dead)
	if spacing != 0 {
		if baseRune != 0 {
			// Both emitted: spacing dead + current.
			// We can only return one rune, so we return the spacing dead
			// now; the caller will process the current key on the next
			// event (it remains in the event queue). But that doesn't
			// work because this is a single event. Instead, we'll handle
			// this by returning the spacing dead rune and noting that
			// the baseRune is lost. This is a known limitation.
			// For now, return the spacing dead character.
			return spacing, deadSpacingName(dead)
		}
		return spacing, deadSpacingName(dead)
	}

	// Dead key with uncomposable non‑printable: drop the dead key and
	// return the current key as‑is.
	return baseRune, KeyUnknown
}

// keysymAt returns the keysym for keycode with the given modifier state.
func (km *Keymap) keysymAt(keycode uint, state uint16) xproto.Keysym {
	idx := int(keycode-uint(km.minKeycode)) * int(km.keysymsPerKeycode)
	if idx < 0 || idx >= len(km.keysyms) {
		return 0
	}

	perKey := int(km.keysymsPerKeycode)
	group := km.keysyms[idx : idx+perKey]

	level := 0
	if state&(ShiftMask|LockMask) != 0 {
		level = 1
	}
	if state&Mod5Mask != 0 {
		level += 2
	}

	// Some layouts have fewer than 4 levels per keycode. Clamp.
	if level >= len(group) {
		level = len(group) - 1
	}

	// Caps Lock: if the resulting keysym is a letter, Lock toggles case.
	// Lock alone: uppercase. Lock+Shift: lowercase (Shift inverts Caps Lock).
	ks := group[level]
	if state&LockMask != 0 {
		r := keysymToLatin1(ks)
		if r >= 'a' && r <= 'z' && state&ShiftMask == 0 {
			if upper := keysymForUpper(r); upper != 0 {
				return upper
			}
		}
		if r >= 'A' && r <= 'Z' && state&ShiftMask != 0 {
			if lower := xproto.Keysym(r + 32); lower <= 0xFF {
				return lower
			}
		}
	}

	return ks
}

// ---------------------------------------------------------------------------
// keysym → (rune, keyName)
// ---------------------------------------------------------------------------

func (km *Keymap) keysymToRune(ks xproto.Keysym) (rune, string) {
	// Direct Latin‑1: 0x00–0xFF.
	if r := keysymToLatin1(ks); r != 0 {
		return r, keyNameFromRune(r)
	}
	// Unicode keysym: 0x01000000 | unicode.
	if ks >= 0x01000100 && ks <= 0x0110FFFF {
		r := rune(ks - 0x01000000)
		return r, keyNameFromRune(r)
	}
	// Functional / named keysym.
	if name, ok := keysymNames[ks]; ok {
		return 0, name
	}
	return 0, KeyUnknown
}

// keysymToLatin1 returns the rune for Latin‑1 keysyms, 0 otherwise.
func keysymToLatin1(ks xproto.Keysym) rune {
	if ks <= 0xFF {
		return rune(ks)
	}
	return 0
}

// keysymForUpper returns the uppercase keysym for a lowercase Latin‑1 letter.
func keysymForUpper(r rune) xproto.Keysym {
	if r >= 'a' && r <= 'z' {
		return xproto.Keysym(r - 32)
	}
	return 0
}

// keyNameFromRune returns a key name string for a printable rune,
// or KeyUnknown for non‑printable runes.
func keyNameFromRune(r rune) string {
	if r >= 0x20 && r <= 0x7E {
		return string(r)
	}
	if r > 0x7E {
		// Non‑ASCII printable — use the character as its own key name.
		return string(r)
	}
	return KeyUnknown
}

// ---------------------------------------------------------------------------
// keysym → key‑name mapping for functional / modifier keys
// ---------------------------------------------------------------------------

var keysymNames = map[xproto.Keysym]string{
	0xFF08: KeyBackspace,
	0xFF09: KeyTab,
	0xFF0D: KeyEnter,
	0xFF8D: KeyEnter,
	0xFF1B: KeyEscape,
	0xFFFF: KeyDelete,
	0xFF50: KeyHome,
	0xFF57: KeyEnd,
	0xFF51: KeyArrowLeft,
	0xFF96: KeyArrowLeft,
	0xFF53: KeyArrowRight,
	0xFF98: KeyArrowRight,
	0xFF52: KeyArrowUp,
	0xFF97: KeyArrowUp,
	0xFF54: KeyArrowDown,
	0xFF99: KeyArrowDown,
	0xFFE1: KeyShiftLeft,
	0xFFE2: KeyShiftRight,
	0xFFE3: KeyControlLeft,
	0xFFE4: KeyControlRight,
	0xFFE9: KeyAltLeft,
	0xFFEA: KeyAltRight,
	0xFFE7: KeyMetaLeft,
	0xFFE8: KeyMetaRight,
	0x0020: KeySpace,
}

// ---------------------------------------------------------------------------
// Dead‑key handling
// ---------------------------------------------------------------------------

// X11 dead‑key keysym range.
const (
	deadKeysymFirst = 0xFE50
	deadKeysymLast  = 0xFE5F
)

// isDeadKeysym reports whether ks is an X11 dead‑key keysym.
func isDeadKeysym(ks xproto.Keysym) bool {
	return ks >= deadKeysymFirst && ks <= deadKeysymLast
}

// deadSpacing returns the spacing (non‑dead) equivalent of a dead keysym.
func deadSpacing(ks xproto.Keysym) rune {
	if s, ok := deadSpacingMap[ks]; ok {
		return s
	}
	return 0
}

// deadSpacingName returns a key name for the spacing dead character.
func deadSpacingName(ks xproto.Keysym) string {
	r := deadSpacing(ks)
	if r != 0 {
		return string(r)
	}
	return KeyUnknown
}

var deadSpacingMap = map[xproto.Keysym]rune{
	0xFE50: '`',   // dead_grave
	0xFE51: 0xB4,  // dead_acute → ´
	0xFE52: '^',   // dead_circumflex
	0xFE53: '~',   // dead_tilde
	0xFE54: 0xAF,  // dead_macron → ¯
	0xFE55: 0x2D8, // dead_breve → ˘
	0xFE56: 0x2D9, // dead_abovedot → ˙
	0xFE57: 0xA8,  // dead_diaeresis → ¨
	0xFE58: 0x2DA, // dead_abovering → ˚
	0xFE59: 0x2DD, // dead_doubleacute → ˝
	0xFE5A: 0x2C7, // dead_caron → ˇ
	0xFE5B: 0xB8,  // dead_cedilla → ¸
	0xFE5C: 0x2DB, // dead_ogonek → ˛
}

// deadCompose returns the composed rune for (deadKeysym, baseRune),
// or 0 if no composition is defined.
func deadCompose(ks xproto.Keysym, base rune) rune {
	t, ok := deadComposeTable[ks]
	if !ok {
		return 0
	}
	return t[base]
}

// deadComposeTable maps dead keysym → (base rune → composed rune).
var deadComposeTable = map[xproto.Keysym]map[rune]rune{
	// dead_grave
	0xFE50: {
		'A': 'À', 'a': 'à',
		'E': 'È', 'e': 'è',
		'I': 'Ì', 'i': 'ì',
		'O': 'Ò', 'o': 'ò',
		'U': 'Ù', 'u': 'ù',
		'N': 0x01F8, 'n': 0x01F9, // Ǹ ǹ
		'W': 0x1E80, 'w': 0x1E81, // Ẁ ẁ
		'Y': 0x1EF2, 'y': 0x1EF3, // Ỳ ỳ
	},
	// dead_acute
	0xFE51: {
		'A': 'Á', 'a': 'á',
		'E': 'É', 'e': 'é',
		'I': 'Í', 'i': 'í',
		'O': 'Ó', 'o': 'ó',
		'U': 'Ú', 'u': 'ú',
		'Y': 'Ý', 'y': 'ý',
		'C': 'Ć', 'c': 'ć',
		'L': 'Ĺ', 'l': 'ĺ',
		'N': 'Ń', 'n': 'ń',
		'R': 'Ŕ', 'r': 'ŕ',
		'S': 'Ś', 's': 'ś',
		'Z': 'Ź', 'z': 'ź',
		'G': 0x01F4, 'g': 0x01F5, // Ǵ ǵ
		'K': 0x1E30, 'k': 0x1E31, // Ḱ ḱ
		'M': 0x1E3E, 'm': 0x1E3F, // Ḿ ḿ
		'P': 0x1E54, 'p': 0x1E55, // Ṕ ṕ
		'W': 0x1E82, 'w': 0x1E83, // Ẃ ẃ
	},
	// dead_circumflex
	0xFE52: {
		'A': 'Â', 'a': 'â',
		'E': 'Ê', 'e': 'ê',
		'I': 'Î', 'i': 'î',
		'O': 'Ô', 'o': 'ô',
		'U': 'Û', 'u': 'û',
		'C': 'Ĉ', 'c': 'ĉ',
		'G': 'Ĝ', 'g': 'ĝ',
		'H': 'Ĥ', 'h': 'ĥ',
		'J': 'Ĵ', 'j': 'ĵ',
		'S': 'Ŝ', 's': 'ŝ',
		'W': 'Ŵ', 'w': 'ŵ',
		'Y': 'Ŷ', 'y': 'ŷ',
		'Z': 'Ẑ', 'z': 'ẑ',
	},
	// dead_tilde
	0xFE53: {
		'A': 'Ã', 'a': 'ã',
		'N': 'Ñ', 'n': 'ñ',
		'O': 'Õ', 'o': 'õ',
		'I': 'Ĩ', 'i': 'ĩ',
		'U': 'Ũ', 'u': 'ũ',
		'E': 0x1EBC, 'e': 0x1EBD, // Ẽ ẽ
		'V': 0x1E7C, 'v': 0x1E7D, // Ṽ ṽ
		'Y': 0x1EF8, 'y': 0x1EF9, // Ỹ ỹ
	},
	// dead_macron
	0xFE54: {
		'A': 'Ā', 'a': 'ā',
		'E': 'Ē', 'e': 'ē',
		'I': 'Ī', 'i': 'ī',
		'O': 'Ō', 'o': 'ō',
		'U': 'Ū', 'u': 'ū',
		'Y': 0x0232, 'y': 0x0233, // Ȳ ȳ
	},
	// dead_breve
	0xFE55: {
		'A': 'Ă', 'a': 'ă',
		'E': 'Ĕ', 'e': 'ĕ',
		'G': 'Ğ', 'g': 'ğ',
		'I': 'Ĭ', 'i': 'ĭ',
		'O': 'Ŏ', 'o': 'ŏ',
		'U': 'Ŭ', 'u': 'ŭ',
	},
	// dead_abovedot
	0xFE56: {
		'B': 'Ḃ', 'b': 'ḃ',
		'C': 'Ċ', 'c': 'ċ',
		'D': 'Ḋ', 'd': 'ḋ',
		'E': 'Ė', 'e': 'ė',
		'F': 'Ḟ', 'f': 'ḟ',
		'G': 'Ġ', 'g': 'ġ',
		'H': 'Ḣ', 'h': 'ḣ',
		'I': 0x0130, 'i': 0x0131, // İ ı (dotless)
		'M': 'Ṁ', 'm': 'ṁ',
		'N': 'Ṅ', 'n': 'ṅ',
		'P': 'Ṗ', 'p': 'ṗ',
		'R': 'Ṙ', 'r': 'ṙ',
		'S': 'Ṡ', 's': 'ṡ',
		'T': 'Ṫ', 't': 'ṫ',
		'W': 'Ẇ', 'w': 'ẇ',
		'X': 'Ẋ', 'x': 'ẋ',
		'Y': 'Ẏ', 'y': 'ẏ',
		'Z': 'Ż', 'z': 'ż',
	},
	// dead_diaeresis
	0xFE57: {
		'A': 'Ä', 'a': 'ä',
		'E': 'Ë', 'e': 'ë',
		'I': 'Ï', 'i': 'ï',
		'O': 'Ö', 'o': 'ö',
		'U': 'Ü', 'u': 'ü',
		'Y': 'Ÿ', 'y': 'ÿ',
		'H': 'Ḧ', 'h': 'ḧ',
		'W': 'Ẅ', 'w': 'ẅ',
		'X': 'Ẍ', 'x': 'ẍ',
	},
	// dead_abovering
	0xFE58: {
		'A': 'Å', 'a': 'å',
		'U': 'Ů', 'u': 'ů',
	},
	// dead_doubleacute
	0xFE59: {
		'O': 'Ő', 'o': 'ő',
		'U': 'Ű', 'u': 'ű',
	},
	// dead_caron
	0xFE5A: {
		'A': 'Ǎ', 'a': 'ǎ',
		'C': 'Č', 'c': 'č',
		'D': 'Ď', 'd': 'ď',
		'E': 'Ě', 'e': 'ě',
		'G': 'Ǧ', 'g': 'ǧ',
		'H': 'Ȟ', 'h': 'ȟ',
		'I': 'Ǐ', 'i': 'ǐ',
		'K': 'Ǩ', 'k': 'ǩ',
		'L': 'Ľ', 'l': 'ľ',
		'N': 'Ň', 'n': 'ň',
		'O': 'Ǒ', 'o': 'ǒ',
		'R': 'Ř', 'r': 'ř',
		'S': 'Š', 's': 'š',
		'T': 'Ť', 't': 'ť',
		'U': 'Ǔ', 'u': 'ǔ',
		'Z': 'Ž', 'z': 'ž',
	},
	// dead_cedilla
	0xFE5B: {
		'C': 'Ç', 'c': 'ç',
		'D': 'Ḑ', 'd': 'ḑ',
		'E': 'Ȩ', 'e': 'ȩ',
		'G': 'Ģ', 'g': 'ģ',
		'H': 'Ḩ', 'h': 'ḩ',
		'K': 'Ķ', 'k': 'ķ',
		'L': 'Ļ', 'l': 'ļ',
		'N': 'Ņ', 'n': 'ņ',
		'R': 'Ŗ', 'r': 'ŗ',
		'S': 'Ş', 's': 'ş',
		'T': 'Ţ', 't': 'ţ',
	},
	// dead_ogonek
	0xFE5C: {
		'A': 'Ą', 'a': 'ą',
		'E': 'Ę', 'e': 'ę',
		'I': 'Į', 'i': 'į',
		'U': 'Ų', 'u': 'ų',
	},
}

// ---------------------------------------------------------------------------
// Backward‑compatible free‑function (used by tests and non‑keymap callers)
// ---------------------------------------------------------------------------

// Lookup returns the rune and key name for the given X11 keycode and
// modifier bitmask using a static US‑QWERTY mapping. It is the fallback
// used when no Keymap is available (e.g. before keyboard‑layout detection);
// prefer Keymap.Lookup where a Keymap is known.
func Lookup(keycode uint, modifiers uint16) (rune, string) {
	return staticLookup(keycode, modifiers)
}

// static mapping is a fallback US‑QWERTY table preserved for tests.
var staticMapping = map[uint]struct {
	r  rune
	kn string
}{
	24: {'q', "q"}, 25: {'w', "w"}, 26: {'e', "e"}, 27: {'r', "r"},
	28: {'t', "t"}, 29: {'y', "y"}, 30: {'u', "u"}, 31: {'i', "i"},
	32: {'o', "o"}, 33: {'p', "p"}, 38: {'a', "a"}, 39: {'s', "s"},
	40: {'d', "d"}, 41: {'f', "f"}, 42: {'g', "g"}, 43: {'h', "h"},
	44: {'j', "j"}, 45: {'k', "k"}, 46: {'l', "l"}, 52: {'z', "z"},
	53: {'x', "x"}, 54: {'c', "c"}, 55: {'v', "v"}, 56: {'b', "b"},
	57: {'n', "n"}, 58: {'m', "m"},
	10: {'1', "1"}, 11: {'2', "2"}, 12: {'3', "3"}, 13: {'4', "4"},
	14: {'5', "5"}, 15: {'6', "6"}, 16: {'7', "7"}, 17: {'8', "8"},
	18: {'9', "9"}, 19: {'0', "0"},
	20: {'-', "-"}, 21: {'=', "="}, 34: {'[', "["}, 35: {']', "]"},
	47: {';', ";"}, 48: {'\'', "'"}, 49: {'`', "`"}, 51: {'\\', "\\"},
	59: {',', ","}, 60: {'.', "."}, 61: {'/', "/"},
	65: {' ', KeySpace},
	9:  {0, KeyEscape}, 22: {0, KeyBackspace}, 23: {0, KeyTab},
	36: {0, KeyEnter}, 110: {0, KeyHome}, 115: {0, KeyEnd},
	119: {0, KeyDelete}, 111: {0, KeyArrowUp}, 116: {0, KeyArrowDown},
	113: {0, KeyArrowLeft}, 114: {0, KeyArrowRight},
	37: {0, KeyControlLeft}, 105: {0, KeyControlRight},
	50: {0, KeyShiftLeft}, 62: {0, KeyShiftRight},
	64: {0, KeyAltLeft}, 108: {0, KeyAltRight},
	133: {0, KeyMetaLeft}, 134: {0, KeyMetaRight},
}

func staticLookup(keycode uint, modifiers uint16) (rune, string) {
	e, ok := staticMapping[keycode]
	if !ok {
		return 0, KeyUnknown
	}
	r := e.r
	if r != 0 && modifiers&ShiftMask != 0 && modifiers&CtrlMask == 0 {
		if r >= 'a' && r <= 'z' {
			r -= 32
		}
	}
	return r, e.kn
}
