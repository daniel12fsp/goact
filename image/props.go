package image

// FitMode controls how an image scales within its bounds.
type FitMode int

const (
	FitFill    FitMode = iota // stretch to fill
	FitContain                // fit within bounds, maintain aspect ratio
	FitCover                  // cover bounds, maintain aspect ratio
)

// Props describes how to load and render an image.
type Props struct {
	Source string  // URL or path
	Width  float64 // desired width (0 = natural)
	Height float64 // desired height (0 = natural)
	Fit    FitMode // scaling mode
}
