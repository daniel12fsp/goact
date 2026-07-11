package keysym

import (
	"testing"

	"github.com/BurntSushi/xgb/xproto"
)

func TestLookup_LowercaseLetters(t *testing.T) {
	t.Parallel()

	tests := []struct {
		code    uint
		wantR   rune
		wantKey string
	}{
		{38, 'a', "a"}, {56, 'b', "b"}, {54, 'c', "c"}, {40, 'd', "d"},
		{26, 'e', "e"}, {41, 'f', "f"}, {42, 'g', "g"}, {43, 'h', "h"},
		{31, 'i', "i"}, {44, 'j', "j"}, {45, 'k', "k"}, {46, 'l', "l"},
		{58, 'm', "m"}, {57, 'n', "n"}, {32, 'o', "o"}, {33, 'p', "p"},
		{24, 'q', "q"}, {27, 'r', "r"}, {39, 's', "s"}, {28, 't', "t"},
		{30, 'u', "u"}, {55, 'v', "v"}, {25, 'w', "w"}, {53, 'x', "x"},
		{29, 'y', "y"}, {52, 'z', "z"},
	}

	for _, tt := range tests {
		r, key := Lookup(tt.code, 0)
		if r != tt.wantR {
			t.Errorf("Lookup(%d,0) rune = %q (%[3]d), want %q (%[4]d)",
				tt.code, r, r, tt.wantR, tt.wantR)
		}
		if key != tt.wantKey {
			t.Errorf("Lookup(%d,0) key = %q, want %q", tt.code, key, tt.wantKey)
		}
	}
}

func TestLookup_ShiftUppercase(t *testing.T) {
	t.Parallel()

	// Without Shift, 'a' is lowercase; with Shift, it is uppercase.
	r, key := Lookup(38, 0) // 'a' key, no modifier
	if r != 'a' || key != "a" {
		t.Errorf("Lookup(38,0) = (%q, %q), want ('a', 'a')", r, key)
	}

	r, key = Lookup(38, ShiftMask) // 'a' key, Shift held
	if r != 'A' || key != "a" {
		t.Errorf("Lookup(38,ShiftMask) = (%q, %q), want ('A', 'a')", r, key)
	}
}

func TestLookup_CtrlSuppressesCaseShift(t *testing.T) {
	t.Parallel()

	r, key := Lookup(38, CtrlMask) // 'a' key, Ctrl held
	if r != 'a' || key != "a" {
		t.Errorf("Lookup(38,CtrlMask) = (%q, %q), want ('a', 'a')", r, key)
	}

	// Shift+Ctrl: still lowercase (Ctrl suppresses case shift).
	r, key = Lookup(38, ShiftMask|CtrlMask)
	if r != 'a' || key != "a" {
		t.Errorf("Lookup(38,Shift|Ctrl) = (%q, %q), want ('a', 'a')", r, key)
	}
}

func TestLookup_Numbers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		code    uint
		wantR   rune
		wantKey string
	}{
		{10, '1', "1"}, {11, '2', "2"}, {12, '3', "3"},
		{13, '4', "4"}, {14, '5', "5"}, {15, '6', "6"},
		{16, '7', "7"}, {17, '8', "8"}, {18, '9', "9"},
		{19, '0', "0"},
	}

	for _, tt := range tests {
		r, key := Lookup(tt.code, 0)
		if r != tt.wantR {
			t.Errorf("Lookup(%d,0) rune = %q, want %q", tt.code, r, tt.wantR)
		}
		if key != tt.wantKey {
			t.Errorf("Lookup(%d,0) key = %q, want %q", tt.code, key, tt.wantKey)
		}
	}
}

func TestLookup_Punctuation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		code    uint
		wantR   rune
		wantKey string
	}{
		{20, '-', "-"}, {21, '=', "="},
		{34, '[', "["}, {35, ']', "]"},
		{47, ';', ";"}, {48, '\'', "'"},
		{49, '`', "`"}, {51, '\\', "\\"},
		{59, ',', ","}, {60, '.', "."}, {61, '/', "/"},
	}

	for _, tt := range tests {
		r, key := Lookup(tt.code, 0)
		if r != tt.wantR {
			t.Errorf("Lookup(%d,0) rune = %q, want %q", tt.code, r, tt.wantR)
		}
		if key != tt.wantKey {
			t.Errorf("Lookup(%d,0) key = %q, want %q", tt.code, key, tt.wantKey)
		}
	}
}

func TestLookup_Space(t *testing.T) {
	t.Parallel()

	r, key := Lookup(65, 0)
	if r != ' ' {
		t.Errorf("Lookup(65,0) rune = %q, want space", r)
	}
	if key != KeySpace {
		t.Errorf("Lookup(65,0) key = %q, want %q", key, KeySpace)
	}
}

func TestLookup_FunctionalKeys(t *testing.T) {
	t.Parallel()

	tests := []struct {
		code    uint
		wantKey string
	}{
		{9, KeyEscape},
		{22, KeyBackspace},
		{23, KeyTab},
		{36, KeyEnter},
		{110, KeyHome},
		{115, KeyEnd},
		{119, KeyDelete},
		{111, KeyArrowUp},
		{116, KeyArrowDown},
		{113, KeyArrowLeft},
		{114, KeyArrowRight},
	}

	for _, tt := range tests {
		r, key := Lookup(tt.code, 0)
		if r != 0 {
			t.Errorf("Lookup(%d,0) rune = %q, want 0 (functional key)", tt.code, r)
		}
		if key != tt.wantKey {
			t.Errorf("Lookup(%d,0) key = %q, want %q", tt.code, key, tt.wantKey)
		}

		// Also verify with Shift modifier — functional keys ignore modifiers.
		r, key = Lookup(tt.code, ShiftMask)
		if r != 0 {
			t.Errorf("Lookup(%d,ShiftMask) rune = %q, want 0", tt.code, r)
		}
		if key != tt.wantKey {
			t.Errorf("Lookup(%d,ShiftMask) key = %q, want %q", tt.code, key, tt.wantKey)
		}
	}
}

func TestKeymap_KeypadNavigationKeysNormalizeToToolkitNames(t *testing.T) {
	t.Parallel()

	km := &Keymap{
		keysyms: []xproto.Keysym{
			0xFF96, 0xFF96, // KP_Left
			0xFF97, 0xFF97, // KP_Up
			0xFF98, 0xFF98, // KP_Right
			0xFF99, 0xFF99, // KP_Down
			0xFF8D, 0xFF8D, // KP_Enter
		},
		keysymsPerKeycode: 2,
		minKeycode:        90,
		maxKeycode:        94,
	}

	tests := []struct {
		keycode uint
		wantKey string
	}{
		{90, KeyArrowLeft},
		{91, KeyArrowUp},
		{92, KeyArrowRight},
		{93, KeyArrowDown},
		{94, KeyEnter},
	}

	for _, tt := range tests {
		r, key := km.Lookup(tt.keycode, Mod2Mask)
		if r != 0 {
			t.Errorf("Lookup(%d,Mod2Mask) rune = %q, want 0", tt.keycode, r)
		}
		if key != tt.wantKey {
			t.Errorf("Lookup(%d,Mod2Mask) key = %q, want %q", tt.keycode, key, tt.wantKey)
		}
	}
}

func TestLookup_ModifierKeys(t *testing.T) {
	t.Parallel()

	tests := []struct {
		code    uint
		wantKey string
	}{
		{50, KeyShiftLeft},
		{62, KeyShiftRight},
		{37, KeyControlLeft},
		{105, KeyControlRight},
		{64, KeyAltLeft},
		{108, KeyAltRight},
		{133, KeyMetaLeft},
		{134, KeyMetaRight},
	}

	for _, tt := range tests {
		r, key := Lookup(tt.code, 0)
		if r != 0 {
			t.Errorf("Lookup(%d,0) rune = %q, want 0 (modifier key)", tt.code, r)
		}
		if key != tt.wantKey {
			t.Errorf("Lookup(%d,0) key = %q, want %q", tt.code, key, tt.wantKey)
		}
	}
}

func TestLookup_UnmappedKeycode(t *testing.T) {
	t.Parallel()

	// Keycode 0.
	r, key := Lookup(0, 0)
	if r != 0 || key != KeyUnknown {
		t.Errorf("Lookup(0,0) = (%q, %q), want (0, %q)", r, key, KeyUnknown)
	}

	// Keycode > 255.
	r, key = Lookup(255, 0)
	if r != 0 || key != KeyUnknown {
		t.Errorf("Lookup(255,0) = (%q, %q), want (0, %q)", r, key, KeyUnknown)
	}

	// Some unused keycode in the middle.
	r, key = Lookup(90, 0)
	if r != 0 || key != KeyUnknown {
		t.Errorf("Lookup(90,0) = (%q, %q), want (0, %q)", r, key, KeyUnknown)
	}

	// Unmapped with modifiers — should still return Unknown.
	r, key = Lookup(200, ShiftMask|CtrlMask)
	if r != 0 || key != KeyUnknown {
		t.Errorf("Lookup(200,Shift|Ctrl) = (%q, %q), want (0, %q)", r, key, KeyUnknown)
	}
}

func TestLookup_AltAndMetaDoNotAffectRune(t *testing.T) {
	t.Parallel()

	// Alt or Meta alone should not change the rune.
	r, key := Lookup(38, AltMask) // 'a' key, Alt held
	if r != 'a' || key != "a" {
		t.Errorf("Lookup(38,AltMask) = (%q, %q), want ('a', 'a')", r, key)
	}

	r, key = Lookup(38, MetaMask)
	if r != 'a' || key != "a" {
		t.Errorf("Lookup(38,MetaMask) = (%q, %q), want ('a', 'a')", r, key)
	}
}

func TestLookup_ShiftNumberKeys(t *testing.T) {
	t.Parallel()

	// Shift + number key should not change the rune (numbers don't have case).
	// The spec says Shift uppercases letters only.
	r, key := Lookup(10, ShiftMask) // '1' with Shift
	if r != '1' || key != "1" {
		t.Errorf("Lookup(10,ShiftMask) = (%q, %q), want ('1', '1')", r, key)
	}
}

func TestLookup_ShiftPunctuationKeys(t *testing.T) {
	t.Parallel()

	// Punctuation keys also don't case-shift; they return the base rune.
	// The spec says only letters are uppercased.
	r, key := Lookup(59, ShiftMask) // ',' with Shift
	if r != ',' || key != "," {
		t.Errorf("Lookup(59,ShiftMask) = (%q, %q), want (',', ',')", r, key)
	}
}

// ---------------------------------------------------------------------------
// Keymap tests (dead‑key composition, AltGr level selection)
// ---------------------------------------------------------------------------

// testKeymap creates a Keymap with a minimal keysym table for testing.
// keycodes 38–40 map to 'a','s','d'; keycode 48 maps to dead_acute (0xFE51);
// 2 keysyms per keycode allows Shift‑level selection.
func testKeymap() *Keymap {
	// Simulate minKeycode=38, maxKeycode=48.
	// Per keycode: [base, shifted]
	return &Keymap{
		keysyms: []xproto.Keysym{
			// keycode 38 (a)
			0x0061, 0x0041, // 'a', 'A'
			// keycode 39 (s)
			0x0073, 0x0053, // 's', 'S'
			// keycode 40 (d)
			0x0064, 0x0044, // 'd', 'D'
			// keycodes 41–47 (unmapped — shifted down for compactness)
			// We'll use keycode 48 for dead_acute.
			// Actually we need all keycodes from 38 to 48. Let's pad.
			0, 0, // 41
			0, 0, // 42
			0, 0, // 43
			0, 0, // 44
			0, 0, // 45
			0, 0, // 46
			0, 0, // 47
			// keycode 48 (dead_acute)
			0xFE51, 0xFE51, // dead_acute, dead_acute (shift doesn't change dead keys)
		},
		keysymsPerKeycode: 2,
		minKeycode:        38,
		maxKeycode:        48,
	}
}

// testKeymapAltGr creates a Keymap with 4 keysyms per keycode for AltGr testing.
func testKeymapAltGr() *Keymap {
	return &Keymap{
		keysyms: []xproto.Keysym{
			// keycode 38 (a): base, shifted, AltGr, AltGr+Shift
			0x0061, 0x0041, 0x00E1, 0x00C1, // 'a', 'A', 'á', 'Á'
		},
		keysymsPerKeycode: 4,
		minKeycode:        38,
		maxKeycode:        38,
	}
}

func TestKeymap_BasicLookup(t *testing.T) {
	t.Parallel()

	km := testKeymap()

	// Unshifted.
	r, key := km.Lookup(38, 0)
	if r != 'a' || key != "a" {
		t.Errorf("Lookup(38,0) = (%q, %q), want ('a', 'a')", r, key)
	}

	// Shifted.
	r, key = km.Lookup(38, ShiftMask)
	if r != 'A' || key != "A" {
		t.Errorf("Lookup(38,Shift) = (%q, %q), want ('A', 'A')", r, key)
	}

	// Out of range.
	r, key = km.Lookup(37, 0)
	if r != 0 || key != KeyUnknown {
		t.Errorf("Lookup(37,0) = (%q, %q), want (0, %q)", r, key, KeyUnknown)
	}
}

func TestKeymap_DeadKeyCompose(t *testing.T) {
	t.Parallel()

	km := testKeymap()

	// Press dead_acute (keycode 48). Should return 0 (no output yet).
	r, key := km.Lookup(48, 0)
	if r != 0 || key != "" {
		t.Errorf("dead_acute press = (%q, %q), want (0, '')", r, key)
	}
	if !km.PendingDead() {
		t.Error("expected PendingDead() after dead_acute press")
	}

	// Press 'a' (keycode 38). Should compose to 'á'.
	r, key = km.Lookup(38, 0)
	if r != '\u00e1' || key != "á" {
		t.Errorf("dead_acute + 'a' = (%q [%U], %q), want ('á' [U+00E1], 'á')", r, r, key)
	}
	if km.PendingDead() {
		t.Error("expected no pending dead after composition")
	}
}

func TestKeymap_DeadKeyComposeUppercase(t *testing.T) {
	t.Parallel()

	km := testKeymap()

	// dead_acute + Shift+A → Á
	km.Lookup(48, 0) // dead_acute

	r, _ := km.Lookup(38, ShiftMask) // Shift+A
	if r != '\u00c1' {
		t.Errorf("dead_acute + Shift+A = %q [%U], want 'Á' [U+00C1]", r, r)
	}
}

func TestKeymap_DeadKeyNonComposable(t *testing.T) {
	t.Parallel()

	km := testKeymap()

	// dead_acute + '1' (keycode 10, unmapped in this Keymap → 0)
	// First press dead_acute.
	km.Lookup(48, 0)

	// Press unmapped keycode. Should emit spacing dead ('´') then return
	// unknown for the second key (the lookup returns spacing dead).
	r, key := km.Lookup(10, 0)
	if r != '\u00b4' {
		t.Errorf("dead_acute + unmapped = %q [%U], want '´' [U+00B4]", r, r)
	}
	_ = key
	if km.PendingDead() {
		t.Error("pending dead should be cleared after non-composable")
	}
}

func TestKeymap_DeadKeyReset(t *testing.T) {
	t.Parallel()

	km := testKeymap()

	// Press dead_acute.
	km.Lookup(48, 0)
	if !km.PendingDead() {
		t.Fatal("expected PendingDead")
	}

	// Reset (simulate FocusOut).
	km.ResetDead()
	if km.PendingDead() {
		t.Error("expected no pending dead after ResetDead")
	}

	// Now 'a' should just return 'a'.
	r, _ := km.Lookup(38, 0)
	if r != 'a' {
		t.Errorf("after ResetDead, 'a' = %q, want 'a'", r)
	}
}

func TestKeymap_AltGrLevel(t *testing.T) {
	t.Parallel()

	km := testKeymapAltGr()

	// No modifiers → level 0: 'a'.
	r, _ := km.Lookup(38, 0)
	if r != 'a' {
		t.Errorf("no mods = %q, want 'a'", r)
	}

	// Mod5 (AltGr) → level 2: 'á'.
	r, _ = km.Lookup(38, Mod5Mask)
	if r != '\u00e1' {
		t.Errorf("Mod5 = %q [%U], want 'á' [U+00E1]", r, r)
	}

	// Shift+Mod5 → level 3: 'Á'.
	r, _ = km.Lookup(38, ShiftMask|Mod5Mask)
	if r != '\u00c1' {
		t.Errorf("Shift+Mod5 = %q [%U], want 'Á' [U+00C1]", r, r)
	}
}

func TestKeymap_LockMask(t *testing.T) {
	t.Parallel()

	km := testKeymap()

	// Caps Lock alone: should uppercase.
	r, _ := km.Lookup(38, LockMask)
	if r != 'A' {
		t.Errorf("LockMask = %q, want 'A'", r)
	}

	// Caps Lock + Shift: should be lowercase (Shift inverts Caps Lock).
	r, _ = km.Lookup(38, LockMask|ShiftMask)
	if r != 'a' {
		t.Errorf("LockMask|ShiftMask = %q, want 'a'", r)
	}
}

func TestKeymap_DeadKeyIgnoresAutoRepeat(t *testing.T) {
	t.Parallel()

	km := testKeymap()

	// First dead_acute press.
	km.Lookup(48, 0)
	if !km.PendingDead() {
		t.Fatal("expected dead pending after first press")
	}

	// Second dead_acute press (auto-repeat). Should be ignored.
	r, key := km.Lookup(48, 0)
	if r != 0 || key != "" {
		t.Errorf("auto-repeat dead key = (%q, %q), want (0, '')", r, key)
	}
	if !km.PendingDead() {
		t.Error("dead should still be pending after auto-repeat")
	}

	// Then compose with 'a'.
	r, _ = km.Lookup(38, 0)
	if r != '\u00e1' {
		t.Errorf("after auto-repeat, dead_acute + 'a' = %q, want 'á'", r)
	}
}

func TestKeymap_DeadTildeWithN(t *testing.T) {
	t.Parallel()

	// Build a keymap with dead_tilde (0xFE53) at keycode 49 and 'n' at 57.
	km := &Keymap{
		keysyms: []xproto.Keysym{
			// keycode 38 (a) — padding to reach keycode 49 and 57
			0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, // 38–43 (6 codes * 2)
			0, 0, 0, 0, 0, 0, 0, 0, 0, 0, // 44–48 (5 codes * 2)
			// keycode 49: dead_tilde
			0xFE53, 0xFE53,
			0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, // 50–56
			// keycode 57: 'n', 'N'
			0x006E, 0x004E,
		},
		keysymsPerKeycode: 2,
		minKeycode:        38,
		maxKeycode:        57,
	}

	// dead_tilde then 'n' → 'ñ'.
	km.Lookup(49, 0)
	r, _ := km.Lookup(57, 0)
	if r != '\u00f1' {
		t.Errorf("dead_tilde + 'n' = %q [%U], want 'ñ' [U+00F1]", r, r)
	}

	// dead_tilde then Shift+N → 'Ñ'.
	km.Lookup(49, 0)
	r, _ = km.Lookup(57, ShiftMask)
	if r != '\u00d1' {
		t.Errorf("dead_tilde + 'N' = %q [%U], want 'Ñ' [U+00D1]", r, r)
	}
}
