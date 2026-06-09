package flex

// CSSLengthKind represents the parsed kind of a CSS length or value token.
type CSSLengthKind uint8

const (
	CSSLengthAuto    CSSLengthKind = iota // "auto"
	CSSLengthContent                      // "content"
	CSSLengthZero                         // "0" or "0px"
	CSSLengthPX                           // e.g. "8px", "100px"
	CSSLengthPercent                      // e.g. "25%"
	CSSLengthNone                         // "none" (for max-width etc.)
	CSSLengthNumber                       // unitless number (for flex-grow/shrink)
)

// CSSLengthValue represents a parsed CSS size token accepted by v1 flex compatibility.
// Invalid strings MUST NOT produce a resolved value; they produce a ValidationError instead.
type CSSLengthValue struct {
	Kind  CSSLengthKind
	Value float64 // numeric value for px, percent, or number kinds
	Raw   string  // original source token
}
