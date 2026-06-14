package components

import "toolkit/styles"

// Style is a sparse style override. Nil fields inherit the component default;
// non-nil fields replace the default, including explicit zero values.
type Style struct {
	Background *styles.Color
	Foreground *styles.Color
	Opacity    *float64
	Width      *float64
	Height     *float64
	Padding    *[4]float64
	Margin     *[4]float64
	Border     *styles.Border
	Radius     *float64
	Gradient   *styles.Gradient
	Shadow     *styles.Shadow

	FontFamily *string
	FontSize   *float64
	FontWeight *styles.FontWeight
	FontStyle  *styles.FontStyle
	Parent     *styles.ID
}

// StyleFromDescriptor converts a descriptor into a sparse override by copying
// non-zero descriptor fields. Use Style directly when an explicit zero value is
// required.
func StyleFromDescriptor(desc styles.Descriptor) *Style {
	override := &Style{}
	if desc.Background != (styles.Color{}) {
		override.Background = &desc.Background
	}
	if desc.Foreground != (styles.Color{}) {
		override.Foreground = &desc.Foreground
	}
	if desc.Opacity != 0 {
		override.Opacity = &desc.Opacity
	}
	if desc.Width != 0 {
		override.Width = &desc.Width
	}
	if desc.Height != 0 {
		override.Height = &desc.Height
	}
	if desc.Padding != [4]float64{} {
		override.Padding = &desc.Padding
	}
	if desc.Margin != [4]float64{} {
		override.Margin = &desc.Margin
	}
	if desc.Border != (styles.Border{}) {
		override.Border = &desc.Border
	}
	if desc.Radius != 0 {
		override.Radius = &desc.Radius
	}
	if !desc.Gradient.IsZero() {
		override.Gradient = &desc.Gradient
	}
	if !desc.Shadow.IsZero() {
		override.Shadow = &desc.Shadow
	}
	if desc.FontFamily != "" {
		override.FontFamily = &desc.FontFamily
	}
	if desc.FontSize != 0 {
		override.FontSize = &desc.FontSize
	}
	if desc.FontWeight != 0 {
		override.FontWeight = &desc.FontWeight
	}
	if desc.FontStyle != 0 {
		override.FontStyle = &desc.FontStyle
	}
	if desc.Parent != "" {
		override.Parent = &desc.Parent
	}
	return override
}

func resolveStyle(defaultStyle styles.Descriptor, override *Style) styles.Descriptor {
	if override == nil {
		return defaultStyle
	}
	resolved := defaultStyle
	if override.Background != nil {
		resolved.Background = *override.Background
	}
	if override.Foreground != nil {
		resolved.Foreground = *override.Foreground
	}
	if override.Opacity != nil {
		resolved.Opacity = *override.Opacity
	}
	if override.Width != nil {
		resolved.Width = *override.Width
	}
	if override.Height != nil {
		resolved.Height = *override.Height
	}
	if override.Padding != nil {
		resolved.Padding = *override.Padding
	}
	if override.Margin != nil {
		resolved.Margin = *override.Margin
	}
	if override.Border != nil {
		resolved.Border = *override.Border
	}
	if override.Radius != nil {
		resolved.Radius = *override.Radius
	}
	if override.Gradient != nil {
		resolved.Gradient = *override.Gradient
	}
	if override.Shadow != nil {
		resolved.Shadow = *override.Shadow
	}
	if override.FontFamily != nil {
		resolved.FontFamily = *override.FontFamily
	}
	if override.FontSize != nil {
		resolved.FontSize = *override.FontSize
	}
	if override.FontWeight != nil {
		resolved.FontWeight = *override.FontWeight
	}
	if override.FontStyle != nil {
		resolved.FontStyle = *override.FontStyle
	}
	if override.Parent != nil {
		resolved.Parent = *override.Parent
	}
	return resolved
}
