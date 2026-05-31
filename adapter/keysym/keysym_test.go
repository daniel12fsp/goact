package keysym

import (
	"testing"
)

// Modifier bitmasks matching toolkit/core values (imported here directly
// to avoid a dependency on core).
const (
	ShiftMask uint16 = 1 << iota
	CtrlMask
	AltMask
	MetaMask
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
	if r != 0 || key != "Unknown" {
		t.Errorf("Lookup(0,0) = (%q, %q), want (0, 'Unknown')", r, key)
	}

	// Keycode > 255.
	r, key = Lookup(255, 0)
	if r != 0 || key != "Unknown" {
		t.Errorf("Lookup(255,0) = (%q, %q), want (0, 'Unknown')", r, key)
	}

	// Some unused keycode in the middle.
	r, key = Lookup(90, 0)
	if r != 0 || key != "Unknown" {
		t.Errorf("Lookup(90,0) = (%q, %q), want (0, 'Unknown')", r, key)
	}

	// Unmapped with modifiers — should still return Unknown.
	r, key = Lookup(200, ShiftMask|CtrlMask)
	if r != 0 || key != "Unknown" {
		t.Errorf("Lookup(200,Shift|Ctrl) = (%q, %q), want (0, 'Unknown')", r, key)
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
