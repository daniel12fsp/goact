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

// CSSContainerConfig represents CSS-facing configuration for a flex container.
// Fields are raw CSS string values parsed at builder finalization.
type CSSContainerConfig struct {
	Direction      string
	Wrap           string
	Gap            string
	RowGap         string
	ColumnGap      string
	JustifyContent string
	AlignItems     string
	AlignContent   string
	Width          string
	Height         string
	Padding        string
	Border         string
	Margin         string
	BoxSizing      string
}

// CSSItemConfig represents CSS-facing configuration for a flex item.
// Fields are raw CSS string values parsed at builder finalization.
type CSSItemConfig struct {
	Grow      string
	Shrink    string
	Basis     string
	Order     string
	AlignSelf string
	Width     string
	Height    string
	MinWidth  string
	MaxWidth  string
	MinHeight string
	MaxHeight string
	Margin    string
	Padding   string
	Border    string
	BoxSizing string
}

// IntrinsicMeasurement holds deterministic content measurements required by CSS flex sizing.
// Measurements MUST be deterministic for identical node, font, and style inputs.
type IntrinsicMeasurement struct {
	PreferredWidth   float64
	PreferredHeight  float64
	MinContentWidth  float64
	MinContentHeight float64
	MaxContentWidth  float64
	MaxContentHeight float64
	FirstBaseline    float64
	HasBaseline      bool
}

// PreviewStatus returns the canonical flex compatibility preview status string.
// Used by tests and documentation to describe the current compatibility scope.
func PreviewStatus() string {
	return "CSS Flexbox content-box compatibility preview"
}
