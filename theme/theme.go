package theme

import "toolkit/styles"

// ID is a theme identifier.
type ID string

// Theme defines colors, spacing, and typography for a visual style.
type Theme struct {
	Name       string
	Colors     Palette
	Spacing    Spacing
	Typography Typography
}

// Palette holds named colors.
type Palette struct {
	Primary   styles.Color
	Secondary styles.Color
	Surface   styles.Color
	Error     styles.Color
	OnPrimary styles.Color
	OnSurface styles.Color
}

// Spacing defines consistent spacing values.
type Spacing struct {
	Unit   float64 // base unit in pixels
	Small  float64
	Medium float64
	Large  float64
}

// Typography defines text style tokens.
type Typography struct {
	FontSize   float64
	LineHeight float64
	FontFamily string
}
