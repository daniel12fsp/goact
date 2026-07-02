package app

import (
	"math"
	"strconv"
	"strings"
)

// calcMaxFracDigits caps how many fractional digits a non-terminating result
// (e.g. 1/3) is rounded to. Terminating results keep their natural digits.
const calcMaxFracDigits = 10

// calcDustThreshold: a shortest round-trip with more fractional digits than
// this is treated as binary float dust or a non-terminating decimal, and gets
// rounded instead of shown raw (e.g. 0.1+0.2 -> 0.3, not 0.30000000000000004).
const calcDustThreshold = 12

// tryEvaluate parses and evaluates an arithmetic expression from the user's
// raw query and returns its formatted result. Supports + - * / and
// parentheses with locale-tolerant numbers (PT decimal ',' and EN decimal '.'
// in the same expression). Returns ("", false) when text is not a valid
// expression.
//
// Security: the grammar accepts only [0-9 . , + - * / ( ) space]. There is no
// identifier, exponent, shell, or eval path. Division by zero and non-finite
// results (NaN/Inf) are rejected, so no calc entry is produced for them.
func tryEvaluate(text string) (string, bool) {
	toks, ok := calcTokenize(text)
	if !ok {
		return "", false
	}
	p := &calcParser{toks: toks}
	v, prec, ok := p.parse()
	if !ok {
		return "", false
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "", false
	}
	if v == 0 {
		v = 0 // normalize -0 to 0
	}
	return formatCalcResult(v, prec), true
}

// calcTokenKind identifies a token as a number or an operator/punct rune.
type calcTokenKind int

const (
	calcNum calcTokenKind = iota
	calcOp
)

// calcToken is a single lexical token. Number tokens carry their parsed value
// and the count of fractional digits in the source (for result formatting).
// Op tokens carry the operator/punct byte.
type calcToken struct {
	kind calcTokenKind
	val  float64
	prec int
	op   byte
}

// calcTokenize splits text into number and operator tokens. Any character
// outside the accepted grammar rejects the whole input.
func calcTokenize(s string) ([]calcToken, bool) {
	toks := make([]calcToken, 0, 8)
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case isCalcSpace(c):
			i++
		case isCalcOpByte(c):
			toks = append(toks, calcToken{kind: calcOp, op: c})
			i++
		case isCalcDigitOrSep(c):
			n := calcNumberSpan(s, i)
			val, prec, ok := parseCalcNumber(s[i : i+n])
			if !ok {
				return nil, false
			}
			toks = append(toks, calcToken{kind: calcNum, val: val, prec: prec})
			i += n
		default:
			// Non-ASCII and any other rune (letters, e, #, etc.) reject.
			return nil, false
		}
	}
	if len(toks) == 0 {
		return nil, false
	}
	return toks, true
}

func isCalcSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

func isCalcOpByte(c byte) bool {
	return c == '+' || c == '-' || c == '*' || c == '/' || c == '(' || c == ')'
}

func isCalcDigitOrSep(c byte) bool {
	return (c >= '0' && c <= '9') || c == '.' || c == ','
}

// calcNumberSpan returns the byte length of the numeric literal starting at i.
func calcNumberSpan(s string, i int) int {
	j := i
	for j < len(s) && isCalcDigitOrSep(s[j]) {
		j++
	}
	return j - i
}

// parseCalcNumber parses a locale-tolerant numeric literal. Separator
// classification follows calcSeparators: when both '.' and ',' appear the
// rightmost is decimal and the other is thousands; a single separator type is
// decimal by default unless it forms valid 3-digit thousands groups. Returns
// the value and the count of fractional digits in the source spelling.
func parseCalcNumber(s string) (float64, int, bool) {
	decSep, otherSep := calcSeparators(s)

	intPart, fracPart := s, ""
	if decSep != 0 {
		idx := strings.LastIndexByte(s, decSep)
		intPart, fracPart = s[:idx], s[idx+1:]
	}

	// A second decimal separator (e.g. "1.2.3" or "1,2,3") is malformed.
	if decSep != 0 && strings.ContainsRune(intPart, rune(decSep)) {
		return 0, 0, false
	}
	if !calcAllDigits(fracPart) {
		return 0, 0, false
	}

	intClean, ok := calcIntegerDigits(intPart, otherSep)
	if !ok {
		return 0, 0, false
	}
	if intClean == "" && fracPart == "" {
		return 0, 0, false
	}

	combined := intClean
	if decSep != 0 {
		combined = intClean + "." + fracPart
	}
	v, err := strconv.ParseFloat(combined, 64)
	if err != nil {
		return 0, 0, false
	}
	return v, len(fracPart), true
}

// calcSeparators classifies the decimal and thousands separators for a
// numeric literal:
//   - both '.' and ',' present: the rightmost is decimal, the other thousands;
//   - only ',': thousands when every group after the first is exactly 3 digits
//     and at least one comma group exists (1,000 -> 1000, 1,000,000 ->
//     1000000), otherwise decimal (123,45 -> 123.45, 1,5 -> 1.5);
//   - only '.': decimal by default (1.001 -> 1.001), thousands only with two or
//     more dot groups of 3 digits (1.000.000 -> 1000000).
//
// Returns the decimal separator (0 if none) and the thousands separator (0
// if none). Malformed thousands groups fall through to decimal, which the
// caller's second-separator check then rejects.
func calcSeparators(s string) (decSep, otherSep byte) {
	hasDot := strings.IndexByte(s, '.') >= 0
	hasComma := strings.IndexByte(s, ',') >= 0
	switch {
	case hasDot && hasComma:
		if strings.LastIndexByte(s, ',') > strings.LastIndexByte(s, '.') {
			return ',', '.'
		}
		return '.', ','
	case hasComma:
		if calcIsThousands(s, ',', 1) {
			return 0, ','
		}
		return ',', 0
	case hasDot:
		if calcIsThousands(s, '.', 2) {
			return 0, '.'
		}
		return '.', 0
	}
	return 0, 0
}

// calcIsThousands reports whether splitting s by sep yields valid thousands
// groups: a non-empty digit prefix followed by at least minGroups groups that
// are each exactly 3 digits. Used to disambiguate a single separator type.
func calcIsThousands(s string, sep byte, minGroups int) bool {
	parts := strings.Split(s, string(sep))
	if len(parts)-1 < minGroups {
		return false
	}
	if parts[0] == "" || !calcAllDigits(parts[0]) {
		return false
	}
	for _, g := range parts[1:] {
		if len(g) != 3 || !calcAllDigits(g) {
			return false
		}
	}
	return true
}

// calcAllDigits reports whether s contains only ASCII digits. An empty string
// is accepted; callers enforce non-emptiness where their context requires it.
func calcAllDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// calcIntegerDigits validates the integer portion of a literal and returns its
// digits with any thousands separators removed. When otherSep is absent the
// part must be pure digits (possibly empty, for a ".5" style literal); when
// present it must split into non-empty 3-digit groups (the leading group may
// be shorter).
func calcIntegerDigits(intPart string, otherSep byte) (string, bool) {
	if otherSep == 0 || !strings.ContainsRune(intPart, rune(otherSep)) {
		if !calcAllDigits(intPart) {
			return "", false
		}
		return intPart, true
	}
	groups := strings.Split(intPart, string(otherSep))
	clean := make([]byte, 0, len(intPart))
	for i, g := range groups {
		if g == "" {
			return "", false
		}
		if !calcAllDigits(g) {
			return "", false
		}
		// Every group after the first must be exactly 3 digits.
		if i > 0 && len(g) != 3 {
			return "", false
		}
		clean = append(clean, g...)
	}
	return string(clean), true
}

// calcParser is a strict recursive-descent evaluator over a token slice.
//
//	expr   := term (('+' | '-') term)*
//	term   := factor (('*' | '/') factor)*
//	factor := ('+' | '-') factor | '(' expr ')' | number
type calcParser struct {
	toks []calcToken
	pos  int
	prec int // max fractional digits seen across operands
}

func (p *calcParser) peek() calcToken {
	if p.pos < len(p.toks) {
		return p.toks[p.pos]
	}
	return calcToken{kind: calcOp} // EOF sentinel: matches no operator/number
}

func (p *calcParser) parse() (float64, int, bool) {
	v, ok := p.parseExpr()
	if !ok {
		return 0, 0, false
	}
	if p.pos != len(p.toks) {
		return 0, 0, false // trailing tokens, e.g. unbalanced ")"
	}
	return v, p.prec, true
}

func (p *calcParser) parseExpr() (float64, bool) {
	v, ok := p.parseTerm()
	if !ok {
		return 0, false
	}
	for {
		t := p.peek()
		if t.kind != calcOp || (t.op != '+' && t.op != '-') {
			break
		}
		p.pos++
		rhs, ok := p.parseTerm()
		if !ok {
			return 0, false
		}
		if t.op == '+' {
			v += rhs
		} else {
			v -= rhs
		}
	}
	return v, true
}

func (p *calcParser) parseTerm() (float64, bool) {
	v, ok := p.parseFactor()
	if !ok {
		return 0, false
	}
	for {
		t := p.peek()
		if t.kind != calcOp || (t.op != '*' && t.op != '/') {
			break
		}
		p.pos++
		rhs, ok := p.parseFactor()
		if !ok {
			return 0, false
		}
		if t.op == '*' {
			v *= rhs
		} else {
			if rhs == 0 {
				return 0, false
			}
			v /= rhs
		}
	}
	return v, true
}

func (p *calcParser) parseFactor() (float64, bool) {
	t := p.peek()
	if t.kind == calcOp && (t.op == '+' || t.op == '-') {
		p.pos++
		v, ok := p.parseFactor()
		if !ok {
			return 0, false
		}
		if t.op == '-' {
			v = -v
		}
		return v, true
	}
	if t.kind == calcOp && t.op == '(' {
		p.pos++
		v, ok := p.parseExpr()
		if !ok {
			return 0, false
		}
		closing := p.peek()
		if closing.kind != calcOp || closing.op != ')' {
			return 0, false
		}
		p.pos++
		return v, true
	}
	if t.kind == calcNum {
		p.pos++
		if t.prec > p.prec {
			p.prec = t.prec
		}
		return t.val, true
	}
	return 0, false
}

// formatCalcResult renders v as a clean decimal, preserving at least prec
// fractional digits (so "1,00 + 1.00" shows "2.00") while hiding binary float
// dust (so "0.1 + 0.2" shows "0.3").
func formatCalcResult(v float64, prec int) string {
	s := strconv.FormatFloat(v, 'f', -1, 64)

	if dot := strings.IndexByte(s, '.'); dot >= 0 {
		fDig := len(s) - dot - 1
		if fDig > calcDustThreshold {
			roundPrec := calcMaxFracDigits
			if prec > roundPrec {
				roundPrec = prec
			}
			s = strconv.FormatFloat(v, 'f', roundPrec, 64)
			s = trimCalcZeros(s)
		}
	}

	// Pad to the operands' precision so trailing-zero results keep their scale.
	if dot := strings.IndexByte(s, '.'); dot >= 0 {
		fDig := len(s) - dot - 1
		if fDig < prec {
			s += strings.Repeat("0", prec-fDig)
		}
	} else if prec > 0 {
		s += "." + strings.Repeat("0", prec)
	}
	return s
}

func trimCalcZeros(s string) string {
	if !strings.Contains(s, ".") {
		return s
	}
	s = strings.TrimRight(s, "0")
	return strings.TrimSuffix(s, ".")
}
